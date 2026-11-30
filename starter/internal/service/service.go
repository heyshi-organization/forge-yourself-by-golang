// Package service は、リポジトリ作成要求のユースケース。
// HTTP にも DB にも GitHub にも直接は依存せず、コンストラクタで受け取ったインターフェースだけを使う(依存性の注入)。
package service

import (
	"context"
	"log/slog"
	"time"

	"example.com/rps/internal/clock"
	"example.com/rps/internal/domain"
	"example.com/rps/internal/ids"
	"example.com/rps/internal/notimpl"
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

// TODO(ex09): Functional Options と、Get / List / Process を実装する(docs/exercises/09-packages-and-di.md)。
// ex13 で使うので、「結果を保存して終端状態にする」処理は、別のメソッド(例: finalize)に分けておくとよい。

// WithClock は時計を差し替える(既定 clock.System)。
func WithClock(c clock.Clock) Option {
	panic(notimpl.Ex("09"))
}

// WithIDs は ID の生成を差し替える(既定 ids.UUID)。
func WithIDs(g ids.Generator) Option {
	panic(notimpl.Ex("09"))
}

// WithLogger はログの出力先を設定する(既定、または nil なら何も出さない)。
func WithLogger(l *slog.Logger) Option {
	panic(notimpl.Ex("09"))
}

// WithLease は、PROCESSING / PENDING のまま放置された要求を「中断された」とみなすまでの時間(既定 5分)。
func WithLease(d time.Duration) Option {
	panic(notimpl.Ex("09"))
}

// WithRecoverConcurrency は、RecoverStale で同時に復旧する数(既定 3)。
func WithRecoverConcurrency(n int) Option {
	panic(notimpl.Ex("09"))
}

// New は Service を作る。st と p は必須。それ以外は既定値を、opts で上書きできる。
func New(st store.Store, p Provisioner, opts ...Option) *Service {
	panic(notimpl.Ex("09"))
}

// Get は ID で要求を返す。無ければ CodeNotFound の *apperr.Error。
func (s *Service) Get(ctx context.Context, id string) (domain.RepositoryRequest, error) {
	panic(notimpl.Ex("09"))
}

// List は一覧を返す。
func (s *Service) List(ctx context.Context, f store.ListFilter) (page.Page[domain.RepositoryRequest], error) {
	panic(notimpl.Ex("09"))
}

// Process は PENDING の要求を処理する: PENDING -> PROCESSING -> (GitHub) -> SUCCEEDED | FAILED。
// 詳しい仕様は課題文を参照。
func (s *Service) Process(ctx context.Context, r domain.RepositoryRequest) (domain.RepositoryRequest, error) {
	panic(notimpl.Ex("09"))
}

// TODO(ex13): 冪等性と復旧を実装する(docs/exercises/13-idempotency-and-recovery.md)

// Submit は作成要求を受け付ける(冪等)。詳しい仕様は課題文を参照。
func (s *Service) Submit(ctx context.Context, spec domain.RepositorySpec, idempotencyKey string) (SubmitResult, error) {
	panic(notimpl.Ex("13"))
}

// Recover は中断された要求を後始末する。
//   - PENDING: まだ GitHub を呼んでいない。通常どおり処理する(Process)
//   - PROCESSING: GitHub を呼んだかもしれない。Reconcile で「実際に作られたか」を確かめて、終端状態にする
//   - それ以外(終端状態): 何もせずそのまま返す
func (s *Service) Recover(ctx context.Context, r domain.RepositoryRequest) (domain.RepositoryRequest, error) {
	panic(notimpl.Ex("13"))
}

// RecoverStale は、中断されたまま(UpdatedAt がリースより古い PENDING / PROCESSING)の要求を、
// 並行数を制限してまとめて復旧する(起動時に呼ぶ)。1件の失敗で全体を止めない(その要求の Status を "ERROR" にする)。
func (s *Service) RecoverStale(ctx context.Context) (RecoveryReport, error) {
	panic(notimpl.Ex("13"))
}
