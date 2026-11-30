package store

import (
	"context"
	"sync"
	"time"

	"example.com/rps/internal/domain"
	"example.com/rps/internal/notimpl"
	"example.com/rps/internal/page"
)

// Memory はメモリ上の Store。プロセスが終わると内容は消える(テストとローカルの動作確認用)。
// NewMemory で作ること(ゼロ値ではマップが nil なので使えない)。
type Memory struct {
	mu    sync.Mutex
	byID  map[string]domain.RepositoryRequest
	byKey map[string]string // Idempotency-Key -> ID
}

// Memory が Store を実装していることを、コンパイル時に確かめる。
var _ Store = (*Memory)(nil)

// NewMemory は空の Memory を作る。
func NewMemory() *Memory {
	return &Memory{
		byID:  make(map[string]domain.RepositoryRequest),
		byKey: make(map[string]string),
	}
}

// TODO(ex05): 複数の goroutine から安全に使える Store を実装する(docs/exercises/05-goroutines-and-channels.md)。
// 仕様は store.go の Store インターフェースのコメント。storetest の契約テストを通すこと。

// CreateOrGet は Store.CreateOrGet を参照。
func (m *Memory) CreateOrGet(ctx context.Context, in NewRequest) (domain.RepositoryRequest, bool, error) {
	panic(notimpl.Ex("05"))
}

// FindByID は Store.FindByID を参照。
func (m *Memory) FindByID(ctx context.Context, id string) (domain.RepositoryRequest, error) {
	panic(notimpl.Ex("05"))
}

// List は Store.List を参照。
func (m *Memory) List(ctx context.Context, f ListFilter) (page.Page[domain.RepositoryRequest], error) {
	panic(notimpl.Ex("05"))
}

// Transition は Store.Transition を参照。
func (m *Memory) Transition(ctx context.Context, id string, from domain.RequestStatus, t Transition) (domain.RepositoryRequest, bool, error) {
	panic(notimpl.Ex("05"))
}

// FindStale は Store.FindStale を参照。
func (m *Memory) FindStale(ctx context.Context, statuses []domain.RequestStatus, olderThan time.Time) ([]domain.RepositoryRequest, error) {
	panic(notimpl.Ex("05"))
}
