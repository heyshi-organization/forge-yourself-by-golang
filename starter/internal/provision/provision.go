// Package provision は「GitHub 上にリポジトリを用意する」処理。
// タイムアウト・リトライ・「結果が分からない失敗」への対処を持つ。
package provision

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"time"

	"example.com/rps/internal/clock"
	"example.com/rps/internal/domain"
	"example.com/rps/internal/github"
	"example.com/rps/internal/logging"
	"example.com/rps/internal/notimpl"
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

// TODO(ex11): docs/exercises/11-external-api-and-logging.md の仕様に従って実装する。
// 共通の呼び出し口(タイムアウト + リトライ + 分類 + ログ)を、ジェネリックな関数として自分で作るとよい。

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
	panic(notimpl.Ex("11"))
}

// Reconcile は、処理の途中で中断された要求の後始末をする。
//   - GitHub にリポジトリがあり、今回の処理で作られたもの: 成功(topics も設定し直す)
//   - あるが、今回の処理より前からあった: CodeRepositoryAlreadyExists
//   - 無い: CodeInterrupted(自動で作り直さない)
func (p *Resilient) Reconcile(ctx context.Context, spec domain.RepositorySpec, job Job) (Result, error) {
	panic(notimpl.Ex("11"))
}
