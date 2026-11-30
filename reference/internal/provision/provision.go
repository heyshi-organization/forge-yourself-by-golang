// Package provision は「GitHub 上にリポジトリを用意する」処理。
// タイムアウト・リトライ・「結果が分からない失敗」への対処を持つ。
package provision

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"strings"
	"time"

	"example.com/rps/internal/apperr"
	"example.com/rps/internal/clock"
	"example.com/rps/internal/domain"
	"example.com/rps/internal/github"
	"example.com/rps/internal/logging"
	"example.com/rps/internal/retry"
)

// WarningTopicsNotApplied は、リポジトリは作れたが topics の設定に失敗したことを表す警告。
const WarningTopicsNotApplied = "TOPICS_NOT_APPLIED"

// Job は1件の作成要求の処理に関する情報。
type Job struct {
	// RequestID は作成要求の ID(ログの相関用)。
	RequestID string
	// StartedAt は処理を開始した時刻。GitHub 上のリポジトリが「今回の処理で作られたもの」かの判定の基準。
	StartedAt time.Time
	// Logger はこの要求のログを書く先。nil なら何も出さない。
	Logger *slog.Logger
}

// Result は成功したときの結果。
type Result struct {
	Repository domain.GitHubRepository
	// Warnings は例えば ["TOPICS_NOT_APPLIED"]。
	Warnings []string
}

// Resilient は、障害に強いプロビジョナー。NewResilient で作る。
type Resilient struct {
	client  github.Client
	timeout time.Duration
	policy  retry.Policy
	skew    time.Duration
	clock   clock.Clock
	random  func() float64
}

// Option は Resilient の設定を変える(Functional Options パターン)。
type Option func(*Resilient)

// WithTimeout は、1回の GitHub 呼び出しのタイムアウトを設定する(既定 10秒)。
func WithTimeout(d time.Duration) Option { return func(r *Resilient) { r.timeout = d } }

// WithRetryPolicy はリトライの方針を設定する(既定 最大4回・初回の待ち 500ms・待ちの上限 10秒)。
func WithRetryPolicy(p retry.Policy) Option { return func(r *Resilient) { r.policy = p } }

// WithSkewTolerance は、作成日時を比べるときに許す時計のずれを設定する(既定 60秒)。
func WithSkewTolerance(d time.Duration) Option { return func(r *Resilient) { r.skew = d } }

// WithClock は時計を差し替える。
func WithClock(c clock.Clock) Option { return func(r *Resilient) { r.clock = c } }

// WithRandom はバックオフの乱数を差し替える(テストで待ち時間を固定する)。
func WithRandom(f func() float64) Option { return func(r *Resilient) { r.random = f } }

// NewResilient は client を使う Resilient を作る。
func NewResilient(client github.Client, opts ...Option) *Resilient {
	r := &Resilient{
		client:  client,
		timeout: 10 * time.Second,
		policy:  retry.Policy{MaxAttempts: 4, BaseDelay: 500 * time.Millisecond, MaxDelay: 10 * time.Second},
		skew:    time.Minute,
		clock:   clock.System{},
		random:  rand.Float64,
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

func loggerOf(job Job) *slog.Logger {
	if job.Logger == nil {
		return logging.Discard()
	}
	return job.Logger
}

// @starter-begin ex11

// Provision はリポジトリを作る。
//  1. OwnerType が user なら、認証ユーザーのログイン名と Owner が一致するか確かめる(大文字・小文字は区別しない)。
//     違えば CodeOwnerMismatch
//  2. リポジトリを作る(タイムアウト・リトライつき)。
//     「結果が分からない失敗」の後に conflict が返ったら、GitHub 上のリポジトリの作成日時を見て、
//     今回の処理で作られたものなら成功として扱う
//  3. topics があれば設定する。失敗しても、リポジトリは作れているので成功(警告 TOPICS_NOT_APPLIED を付ける)
//
// 失敗したときは *apperr.Error(Code は github.ToCode で決める。原因を Err に持つ)を返す。
func (p *Resilient) Provision(ctx context.Context, spec domain.RepositorySpec, job Job) (Result, error) {
	if spec.OwnerType == domain.OwnerUser {
		login, err := call(ctx, p, job, "authenticatedLogin", p.client.AuthenticatedLogin, nil)
		if err != nil {
			return Result{}, p.failure(err)
		}
		if !strings.EqualFold(login, spec.Owner) {
			return Result{}, apperr.New(apperr.CodeOwnerMismatch)
		}
	}

	ambiguousSeen := false
	repo, err := call(ctx, p, job, "createRepository",
		func(ctx context.Context) (domain.GitHubRepository, error) {
			return p.client.CreateRepository(ctx, spec)
		},
		func(e *github.APIError) (domain.GitHubRepository, bool, error) {
			ambiguousSeen = ambiguousSeen || e.Ambiguous()
			if e.Kind != github.KindConflict || !ambiguousSeen {
				return domain.GitHubRepository{}, false, nil
			}
			existing, found, err := p.lookup(ctx, spec, job)
			if err != nil {
				return domain.GitHubRepository{}, false, err
			}
			if found && p.createdByThisRun(existing, job) {
				loggerOf(job).Warn("再試行中に conflict を受信。作成日時から、以前の試行で作成済みと判断", "requestId", job.RequestID)
				return existing, true, nil
			}
			return domain.GitHubRepository{}, false, nil
		})
	if err != nil {
		failure := p.failure(err)
		// 結果が分からない失敗で終わった場合、最後に一度だけ「作られていないか」確かめる
		if ambiguousSeen && apperr.CodeOf(failure) != apperr.CodeRepositoryAlreadyExists {
			if existing, ok := p.tryLookup(ctx, spec, job); ok {
				return p.finish(ctx, spec, existing, job), nil
			}
		}
		return Result{}, failure
	}
	return p.finish(ctx, spec, repo, job), nil
}

// Reconcile は、処理の途中で中断された要求の後始末をする。
//   - GitHub にリポジトリがあり、今回の処理で作られたもの: 成功(topics も設定し直す)
//   - あるが、今回の処理より前からあった: CodeRepositoryAlreadyExists
//   - 無い: CodeInterrupted(自動で作り直さない)
func (p *Resilient) Reconcile(ctx context.Context, spec domain.RepositorySpec, job Job) (Result, error) {
	existing, found, err := p.lookup(ctx, spec, job)
	switch {
	case err != nil:
		return Result{}, p.failure(err)
	case !found:
		return Result{}, apperr.New(apperr.CodeInterrupted)
	case !p.createdByThisRun(existing, job):
		return Result{}, apperr.New(apperr.CodeRepositoryAlreadyExists)
	}
	return p.finish(ctx, spec, existing, job), nil
}

// finish は topics を設定する。失敗しても、リポジトリ自体は作成済みなので警告にする。
func (p *Resilient) finish(ctx context.Context, spec domain.RepositorySpec, repo domain.GitHubRepository, job Job) Result {
	warnings := []string{}
	if len(spec.Topics) > 0 {
		_, err := call(ctx, p, job, "replaceTopics", func(ctx context.Context) (struct{}, error) {
			return struct{}{}, p.client.ReplaceTopics(ctx, spec.Owner, spec.Name, spec.Topics)
		}, nil)
		if err != nil {
			warnings = append(warnings, WarningTopicsNotApplied)
			loggerOf(job).Warn("topics の設定に失敗", "requestId", job.RequestID, "err", err)
		}
	}
	return Result{Repository: repo, Warnings: warnings}
}

func (p *Resilient) createdByThisRun(repo domain.GitHubRepository, job Job) bool {
	return !repo.CreatedAt.Before(job.StartedAt.Add(-p.skew))
}

type lookupResult struct {
	repo  domain.GitHubRepository
	found bool
}

func (p *Resilient) lookup(ctx context.Context, spec domain.RepositorySpec, job Job) (domain.GitHubRepository, bool, error) {
	r, err := call(ctx, p, job, "getRepository", func(ctx context.Context) (lookupResult, error) {
		repo, found, err := p.client.GetRepository(ctx, spec.Owner, spec.Name)
		return lookupResult{repo, found}, err
	}, nil)
	return r.repo, r.found, err
}

// tryLookup はリトライせずに1回だけ確かめる。失敗したら「見つからない」とみなす。
func (p *Resilient) tryLookup(ctx context.Context, spec domain.RepositorySpec, job Job) (domain.GitHubRepository, bool) {
	r, err := retry.WithTimeout(ctx, p.timeout, "GitHub getRepository", func(ctx context.Context) (lookupResult, error) {
		repo, found, err := p.client.GetRepository(ctx, spec.Owner, spec.Name)
		return lookupResult{repo, found}, err
	})
	if err != nil || !r.found || !p.createdByThisRun(r.repo, job) {
		return domain.GitHubRepository{}, false
	}
	return r.repo, true
}

// failure はエラーを、利用者に返す *apperr.Error にする。
func (p *Resilient) failure(err error) error {
	if e, ok := errors.AsType[*apperr.Error](err); ok {
		return e
	}
	if e, ok := errors.AsType[*github.APIError](err); ok {
		return apperr.Wrap(github.ToCode(e.Kind), err)
	}
	return apperr.Wrap(apperr.CodeInternal, err)
}

// call は「タイムアウト + リトライ + エラー分類 + ログ」をまとめた、GitHub 呼び出しの共通の入口。
// recover が (値, true, nil) を返したら、その値を成功として扱う。
func call[T any](ctx context.Context, p *Resilient, job Job, op string,
	fn func(context.Context) (T, error),
	recover func(*github.APIError) (T, bool, error),
) (T, error) {
	log := loggerOf(job).With("requestId", job.RequestID, "operation", op)
	return retry.Do(ctx, retry.Options{
		Policy:    p.policy,
		Retryable: github.Retryable,
		DelayHint: github.DelayHint,
		Random:    p.random,
		OnRetry: func(attempt int, delay time.Duration, err error) {
			log.Info("GitHub API 呼び出しを再試行", "attempt", attempt, "delay", delay)
		},
	}, func(ctx context.Context, attempt int) (T, error) {
		started := time.Now()
		v, err := retry.WithTimeout(ctx, p.timeout, "GitHub "+op, fn)
		if err == nil {
			log.Info("GitHub API 呼び出し成功", "attempt", attempt, "duration", time.Since(started))
			return v, nil
		}
		apiErr := github.Classify(err, p.clock.Now())
		log.Warn("GitHub API 呼び出し失敗", "attempt", attempt, "kind", apiErr.Kind.String(),
			"status", apiErr.Status, "duration", time.Since(started), "err", err)
		if recover != nil {
			recovered, ok, rerr := recover(apiErr)
			if rerr != nil {
				return recovered, rerr
			}
			if ok {
				return recovered, nil
			}
		}
		var zero T
		return zero, apiErr
	})
}

// @starter-else
//| // TODO(ex11): docs/exercises/11-external-api-and-logging.md の仕様に従って実装する。
//| // 共通の呼び出し口(タイムアウト + リトライ + 分類 + ログ)を、ジェネリックな関数として自分で作るとよい。
//|
//| // Provision はリポジトリを作る。
//| //  1. OwnerType が user なら、認証ユーザーのログイン名と Owner が一致するか確かめる(大文字・小文字は区別しない)。
//| //     違えば CodeOwnerMismatch
//| //  2. リポジトリを作る(タイムアウト・リトライつき)。
//| //     「結果が分からない失敗」の後に conflict が返ったら、GitHub 上のリポジトリの作成日時を見て、
//| //     今回の処理で作られたものなら成功として扱う
//| //  3. topics があれば設定する。失敗しても、リポジトリは作れているので成功(警告 TOPICS_NOT_APPLIED を付ける)
//| //
//| // 失敗したときは *apperr.Error(Code は github.ToCode で決める。原因を Err に持つ)を返す。
//| func (p *Resilient) Provision(ctx context.Context, spec domain.RepositorySpec, job Job) (Result, error) {
//| 	panic(notimpl.Ex("11"))
//| }
//|
//| // Reconcile は、処理の途中で中断された要求の後始末をする。
//| //   - GitHub にリポジトリがあり、今回の処理で作られたもの: 成功(topics も設定し直す)
//| //   - あるが、今回の処理より前からあった: CodeRepositoryAlreadyExists
//| //   - 無い: CodeInterrupted(自動で作り直さない)
//| func (p *Resilient) Reconcile(ctx context.Context, spec domain.RepositorySpec, job Job) (Result, error) {
//| 	panic(notimpl.Ex("11"))
//| }
// @starter-end
