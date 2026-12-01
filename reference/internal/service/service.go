// Package service は、リポジトリ作成要求のユースケース。
// HTTP にも DB にも GitHub にも直接は依存せず、コンストラクタで受け取ったインターフェースだけを使う(依存性の注入)。
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"example.com/rps/internal/apperr"
	"example.com/rps/internal/clock"
	"example.com/rps/internal/conc"
	"example.com/rps/internal/domain"
	"example.com/rps/internal/ids"
	"example.com/rps/internal/logging"
	"example.com/rps/internal/page"
	"example.com/rps/internal/provision"
	"example.com/rps/internal/store"
)

// Provisioner は、service が必要とする「GitHub 上にリポジトリを用意する」操作。
// インターフェースは「使う側」で定義する。provision.Resilient はこれを満たす(明示的な宣言は要らない)。
type Provisioner interface {
	Provision(ctx context.Context, spec domain.RepositorySpec, job provision.Job) (provision.Result, error)
	Reconcile(ctx context.Context, spec domain.RepositorySpec, job provision.Job) (provision.Result, error)
}

// RetryAfterInProgress は、処理中の要求に再送されたとき、クライアントに待ってもらう時間。
const RetryAfterInProgress = 5 * time.Second

// Service はリポジトリ作成要求のユースケース。New で作る。
type Service struct {
	store              store.Store
	provisioner        Provisioner
	clock              clock.Clock
	ids                ids.Generator
	logger             *slog.Logger
	lease              time.Duration
	recoverConcurrency int
}

// Option は Service の設定を変える(Functional Options パターン)。
type Option func(*Service)

// SubmitResult は Submit の結果。
type SubmitResult struct {
	Request domain.RepositoryRequest
	// Replayed は、過去の同じ Idempotency-Key の結果を返した場合に true。
	Replayed bool
}

// Outcome は、復旧した1件の結果。Status は復旧後の状態、または失敗したら "ERROR"。
type Outcome struct {
	ID     string
	Status string
}

// RecoveryReport は RecoverStale の結果。
type RecoveryReport struct {
	Checked  int
	Outcomes []Outcome
}

// @starter-begin ex09

// WithClock は時計を差し替える(既定 clock.System)。
func WithClock(c clock.Clock) Option { return func(s *Service) { s.clock = c } }

// WithIDs は ID の生成を差し替える(既定 ids.UUID)。
func WithIDs(g ids.Generator) Option { return func(s *Service) { s.ids = g } }

// WithLogger はログの出力先を設定する(既定、または nil なら何も出さない)。
func WithLogger(l *slog.Logger) Option {
	return func(s *Service) {
		if l != nil {
			s.logger = l
		}
	}
}

// WithLease は、PROCESSING / PENDING のまま放置された要求を「中断された」とみなすまでの時間(既定 5分)。
func WithLease(d time.Duration) Option { return func(s *Service) { s.lease = d } }

// WithRecoverConcurrency は、RecoverStale で同時に復旧する数(既定 3)。
func WithRecoverConcurrency(n int) Option { return func(s *Service) { s.recoverConcurrency = n } }

// New は Service を作る。st と p は必須。それ以外は既定値を、opts で上書きできる。
func New(st store.Store, p Provisioner, opts ...Option) *Service {
	s := &Service{
		store: st, provisioner: p,
		clock: clock.System{}, ids: ids.UUID{}, logger: logging.Discard(),
		lease: 5 * time.Minute, recoverConcurrency: 3,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Get は ID で要求を返す。無ければ CodeNotFound の *apperr.Error。
func (s *Service) Get(ctx context.Context, id string) (domain.RepositoryRequest, error) {
	r, err := s.store.FindByID(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return domain.RepositoryRequest{}, apperr.New(apperr.CodeNotFound)
	}
	if err != nil {
		return domain.RepositoryRequest{}, apperr.Wrap(apperr.CodeInternal, err)
	}
	return r, nil
}

// List は一覧を返す。
func (s *Service) List(ctx context.Context, f store.ListFilter) (page.Page[domain.RepositoryRequest], error) {
	p, err := s.store.List(ctx, f)
	if err != nil {
		return page.Page[domain.RepositoryRequest]{}, apperr.Wrap(apperr.CodeInternal, err)
	}
	return p, nil
}

// Process は PENDING の要求を処理する: PENDING -> PROCESSING -> (GitHub) -> SUCCEEDED | FAILED。
//   - PROCESSING への遷移は compare-and-set。遷移できなければ(他が処理中)、
//     CodeRequestInProgress(RequestID と RetryAfter つき)の *apperr.Error
//   - プロビジョナーが失敗したら、要求を FAILED にする(エラーコードと定型文を保存する)。
//     これは「処理としては正常に終わった」ので、Process 自体はエラーを返さない
//   - プロビジョナーが panic しても、要求を PROCESSING のまま残さない(INTERNAL_ERROR で FAILED にする)
//   - 結果の保存に失敗したら、エラーログを出し、CodeInternal の *apperr.Error を返す(要求は PROCESSING のまま残り、復旧処理で解決される)
//   - HTTP のクライアントが切断しても処理を中断しないよう、ctx のキャンセルを引き継がない(context.WithoutCancel)
func (s *Service) Process(ctx context.Context, r domain.RepositoryRequest) (domain.RepositoryRequest, error) {
	ctx = context.WithoutCancel(ctx)
	claimed, ok, err := s.store.Transition(ctx, r.ID, domain.StatusPending, store.Transition{To: domain.StatusProcessing, Now: s.clock.Now()})
	if err != nil {
		return domain.RepositoryRequest{}, apperr.Wrap(apperr.CodeInternal, err)
	}
	if !ok {
		return domain.RepositoryRequest{}, &apperr.Error{Code: apperr.CodeRequestInProgress, RequestID: r.ID, RetryAfter: RetryAfterInProgress}
	}
	log := s.logger.With("requestId", claimed.ID)
	log.Info("要求の処理を開始", "repository", claimed.Spec.String())
	result, perr := s.safely(func() (provision.Result, error) {
		return s.provisioner.Provision(ctx, claimed.Spec, provision.Job{RequestID: claimed.ID, StartedAt: *claimed.StartedAt, Logger: log})
	})
	return s.finalize(ctx, claimed, result, perr)
}

// safely は fn を呼び、fn が panic したらエラーに変える。
func (s *Service) safely(fn func() (provision.Result, error)) (res provision.Result, err error) {
	defer func() {
		if v := recover(); v != nil {
			err = apperr.Wrap(apperr.CodeInternal, fmt.Errorf("プロビジョナーが panic しました: %v", v))
		}
	}()
	return fn()
}

// finalize は結果を保存して、要求を終端状態にする。
func (s *Service) finalize(ctx context.Context, processing domain.RepositoryRequest, result provision.Result, perr error) (domain.RepositoryRequest, error) {
	log := s.logger.With("requestId", processing.ID)
	t := store.Transition{Now: s.clock.Now()}
	if perr == nil {
		t.To, t.Repository, t.Warnings = domain.StatusSucceeded, &result.Repository, result.Warnings
	} else {
		code := apperr.CodeOf(perr)
		if !apperr.Known(code) {
			code = apperr.CodeInternal
		}
		t.To, t.Error = domain.StatusFailed, &domain.RequestError{Code: string(code), Message: apperr.Message(code)}
	}

	saved, ok, err := s.store.Transition(ctx, processing.ID, domain.StatusProcessing, t)
	if err != nil {
		// 最悪のケース: GitHub では作れたのに、結果を保存できなかった。
		// 要求は PROCESSING のまま残り、再送か起動時の復旧(reconcile)で解決される。
		log.Error("処理結果の保存に失敗。要求は PROCESSING のまま残る(復旧処理で解決される)", "err", err)
		return domain.RepositoryRequest{}, apperr.Wrap(apperr.CodeInternal, err)
	}
	if !ok {
		// 別の処理(復旧など)が先に終端状態にした。その結果を返す
		return s.Get(ctx, processing.ID)
	}
	if perr == nil {
		log.Info("要求の処理が完了", "status", saved.Status, "repository", result.Repository.FullName, "warnings", result.Warnings)
	} else {
		level := slog.LevelWarn
		if t.Error.Code == string(apperr.CodeInternal) {
			level = slog.LevelError
		}
		log.Log(ctx, level, "要求の処理が失敗", "status", saved.Status, "code", t.Error.Code, "err", perr)
	}
	return saved, nil
}

// @starter-else
//| // TODO(ex09): Functional Options と、Get / List / Process を実装する(docs/exercises/09-packages-and-di.md)。
//| // ex13 で使うので、「結果を保存して終端状態にする」処理は、別のメソッド(例: finalize)に分けておくとよい。
//|
//| // WithClock は時計を差し替える(既定 clock.System)。
//| func WithClock(c clock.Clock) Option {
//| 	panic(notimpl.Ex("09"))
//| }
//|
//| // WithIDs は ID の生成を差し替える(既定 ids.UUID)。
//| func WithIDs(g ids.Generator) Option {
//| 	panic(notimpl.Ex("09"))
//| }
//|
//| // WithLogger はログの出力先を設定する(既定、または nil なら何も出さない)。
//| func WithLogger(l *slog.Logger) Option {
//| 	panic(notimpl.Ex("09"))
//| }
//|
//| // WithLease は、PROCESSING / PENDING のまま放置された要求を「中断された」とみなすまでの時間(既定 5分)。
//| func WithLease(d time.Duration) Option {
//| 	panic(notimpl.Ex("09"))
//| }
//|
//| // WithRecoverConcurrency は、RecoverStale で同時に復旧する数(既定 3)。
//| func WithRecoverConcurrency(n int) Option {
//| 	panic(notimpl.Ex("09"))
//| }
//|
//| // New は Service を作る。st と p は必須。それ以外は既定値を、opts で上書きできる。
//| func New(st store.Store, p Provisioner, opts ...Option) *Service {
//| 	panic(notimpl.Ex("09"))
//| }
//|
//| // Get は ID で要求を返す。無ければ CodeNotFound の *apperr.Error。
//| func (s *Service) Get(ctx context.Context, id string) (domain.RepositoryRequest, error) {
//| 	panic(notimpl.Ex("09"))
//| }
//|
//| // List は一覧を返す。
//| func (s *Service) List(ctx context.Context, f store.ListFilter) (page.Page[domain.RepositoryRequest], error) {
//| 	panic(notimpl.Ex("09"))
//| }
//|
//| // Process は PENDING の要求を処理する: PENDING -> PROCESSING -> (GitHub) -> SUCCEEDED | FAILED。
//| // 詳しい仕様は課題文を参照。
//| func (s *Service) Process(ctx context.Context, r domain.RepositoryRequest) (domain.RepositoryRequest, error) {
//| 	panic(notimpl.Ex("09"))
//| }
// @starter-end

// @starter-begin ex13

// Submit は作成要求を受け付ける(冪等)。
//   - 初めてのキー: 保存して処理する(Process)
//   - 同じ owner/name の別の要求を処理中: CodeRepositoryRequestInProgress
//   - 同じキー・違う内容(RequestHash が違う): CodeIdempotencyKeyReused(RequestID つき)
//   - 同じキー・同じ内容: 前回の結果を返す(Replayed = true)。ただし
//   - 終端状態(SUCCEEDED / FAILED): そのまま返す(再実行しない)
//   - 処理中でリース内: CodeRequestInProgress(RequestID と RetryAfter つき)
//   - 処理中でリース切れ(中断された): Recover してから返す
func (s *Service) Submit(ctx context.Context, spec domain.RepositorySpec, idempotencyKey string) (SubmitResult, error) {
	hash := domain.HashSpec(spec)
	stored, created, err := s.store.CreateOrGet(ctx, store.NewRequest{
		ID: s.ids.NewID(), IdempotencyKey: idempotencyKey, RequestHash: hash, Spec: spec, Now: s.clock.Now(),
	})
	if errors.Is(err, store.ErrInFlightConflict) {
		return SubmitResult{}, apperr.New(apperr.CodeRepositoryRequestInProgress)
	}
	if err != nil {
		return SubmitResult{}, apperr.Wrap(apperr.CodeInternal, err)
	}
	if created {
		r, err := s.Process(ctx, stored)
		return SubmitResult{Request: r}, err
	}
	if stored.RequestHash != hash {
		return SubmitResult{}, &apperr.Error{Code: apperr.CodeIdempotencyKeyReused, RequestID: stored.ID}
	}
	if domain.IsTerminal(stored.Status) {
		return SubmitResult{Request: stored, Replayed: true}, nil
	}
	if !s.isStale(stored) {
		return SubmitResult{}, &apperr.Error{Code: apperr.CodeRequestInProgress, RequestID: stored.ID, RetryAfter: RetryAfterInProgress}
	}
	r, err := s.Recover(ctx, stored)
	return SubmitResult{Request: r, Replayed: true}, err
}

func (s *Service) isStale(r domain.RepositoryRequest) bool {
	return r.UpdatedAt.Before(s.clock.Now().Add(-s.lease))
}

// Recover は中断された要求を後始末する。
//   - PENDING: まだ GitHub を呼んでいない。通常どおり処理する(Process)
//   - PROCESSING: GitHub を呼んだかもしれない。Reconcile で「実際に作られたか」を確かめて、終端状態にする
//   - それ以外(終端状態): 何もせずそのまま返す
func (s *Service) Recover(ctx context.Context, r domain.RepositoryRequest) (domain.RepositoryRequest, error) {
	switch r.Status {
	case domain.StatusPending:
		return s.Process(ctx, r)
	case domain.StatusProcessing:
	default:
		return r, nil
	}
	ctx = context.WithoutCancel(ctx)
	log := s.logger.With("requestId", r.ID)
	log.Warn("中断された要求を復旧します")
	result, perr := s.safely(func() (provision.Result, error) {
		return s.provisioner.Reconcile(ctx, r.Spec, provision.Job{RequestID: r.ID, StartedAt: *r.StartedAt, Logger: log})
	})
	return s.finalize(ctx, r, result, perr)
}

// RecoverStale は、中断されたまま(UpdatedAt がリースより古い PENDING / PROCESSING)の要求を、
// 並行数を制限してまとめて復旧する(起動時に呼ぶ)。1件の失敗で全体を止めない(その要求の Status を "ERROR" にする)。
func (s *Service) RecoverStale(ctx context.Context) (RecoveryReport, error) {
	cutoff := s.clock.Now().Add(-s.lease)
	stale, err := s.store.FindStale(ctx, []domain.RequestStatus{domain.StatusPending, domain.StatusProcessing}, cutoff)
	if err != nil {
		return RecoveryReport{}, apperr.Wrap(apperr.CodeInternal, err)
	}
	outcomes, err := conc.MapLimit(ctx, stale, s.recoverConcurrency, func(ctx context.Context, r domain.RepositoryRequest) (Outcome, error) {
		recovered, err := s.Recover(ctx, r)
		if err != nil {
			s.logger.Error("復旧に失敗", "requestId", r.ID, "err", err)
			return Outcome{ID: r.ID, Status: "ERROR"}, nil
		}
		return Outcome{ID: r.ID, Status: string(recovered.Status)}, nil
	})
	if err != nil {
		return RecoveryReport{}, err
	}
	return RecoveryReport{Checked: len(stale), Outcomes: outcomes}, nil
}

// @starter-else
//| // TODO(ex13): 冪等性と復旧を実装する(docs/exercises/13-idempotency-and-recovery.md)
//|
//| // Submit は作成要求を受け付ける(冪等)。詳しい仕様は課題文を参照。
//| func (s *Service) Submit(ctx context.Context, spec domain.RepositorySpec, idempotencyKey string) (SubmitResult, error) {
//| 	panic(notimpl.Ex("13"))
//| }
//|
//| // Recover は中断された要求を後始末する。
//| //   - PENDING: まだ GitHub を呼んでいない。通常どおり処理する(Process)
//| //   - PROCESSING: GitHub を呼んだかもしれない。Reconcile で「実際に作られたか」を確かめて、終端状態にする
//| //   - それ以外(終端状態): 何もせずそのまま返す
//| func (s *Service) Recover(ctx context.Context, r domain.RepositoryRequest) (domain.RepositoryRequest, error) {
//| 	panic(notimpl.Ex("13"))
//| }
//|
//| // RecoverStale は、中断されたまま(UpdatedAt がリースより古い PENDING / PROCESSING)の要求を、
//| // 並行数を制限してまとめて復旧する(起動時に呼ぶ)。1件の失敗で全体を止めない(その要求の Status を "ERROR" にする)。
//| func (s *Service) RecoverStale(ctx context.Context) (RecoveryReport, error) {
//| 	panic(notimpl.Ex("13"))
//| }
// @starter-end
