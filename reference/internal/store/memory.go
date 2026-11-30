package store

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"example.com/rps/internal/domain"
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

// @starter-begin ex05

// CreateOrGet は Store.CreateOrGet を参照。
func (m *Memory) CreateOrGet(ctx context.Context, in NewRequest) (domain.RepositoryRequest, bool, error) {
	if err := ctx.Err(); err != nil {
		return domain.RepositoryRequest{}, false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock() // 「確認して保存」全体を1つのロックで守るので、原子的になる

	if id, ok := m.byKey[in.IdempotencyKey]; ok {
		return m.byID[id].Clone(), false, nil
	}
	for _, r := range m.byID {
		inFlight := r.Status == domain.StatusPending || r.Status == domain.StatusProcessing
		if inFlight && strings.EqualFold(r.Spec.Owner, in.Spec.Owner) && strings.EqualFold(r.Spec.Name, in.Spec.Name) {
			return domain.RepositoryRequest{}, false, ErrInFlightConflict
		}
	}

	now := in.Now.UTC()
	r := domain.RepositoryRequest{
		ID:             in.ID,
		IdempotencyKey: in.IdempotencyKey,
		RequestHash:    in.RequestHash,
		Spec:           in.Spec,
		Status:         domain.StatusPending,
		CreatedAt:      now,
		UpdatedAt:      now,
	}.Clone() // 呼び出し側の Topics などと共有しないようにコピーして保存する
	m.byID[r.ID] = r
	m.byKey[r.IdempotencyKey] = r.ID
	return r.Clone(), true, nil
}

// FindByID は Store.FindByID を参照。
func (m *Memory) FindByID(ctx context.Context, id string) (domain.RepositoryRequest, error) {
	if err := ctx.Err(); err != nil {
		return domain.RepositoryRequest{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.byID[id]
	if !ok {
		return domain.RepositoryRequest{}, ErrNotFound
	}
	return r.Clone(), nil
}

// List は Store.List を参照。
func (m *Memory) List(ctx context.Context, f ListFilter) (page.Page[domain.RepositoryRequest], error) {
	if err := ctx.Err(); err != nil {
		return page.Page[domain.RepositoryRequest]{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	matched := page.Filter(maps.Values(m.byID), func(r domain.RepositoryRequest) bool {
		return f.Status == "" || r.Status == f.Status
	})
	all := slices.SortedFunc(matched, func(a, b domain.RepositoryRequest) int {
		return cmp.Or(b.CreatedAt.Compare(a.CreatedAt), cmp.Compare(b.ID, a.ID)) // 新しい順
	})
	p := page.Slice(all, f.Limit, f.Offset)
	for i := range p.Items {
		p.Items[i] = p.Items[i].Clone()
	}
	return p, nil
}

// Transition は Store.Transition を参照。
func (m *Memory) Transition(ctx context.Context, id string, from domain.RequestStatus, t Transition) (domain.RepositoryRequest, bool, error) {
	if err := ctx.Err(); err != nil {
		return domain.RepositoryRequest{}, false, err
	}
	if err := domain.CheckTransition(from, t.To); err != nil {
		return domain.RepositoryRequest{}, false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	current, ok := m.byID[id]
	if !ok {
		return domain.RepositoryRequest{}, false, ErrNotFound
	}
	if current.Status != from { // compare-and-set: 期待した状態でなければ何もしない
		return domain.RepositoryRequest{}, false, nil
	}
	next := Apply(current, t)
	m.byID[id] = next
	return next.Clone(), true, nil
}

// FindStale は Store.FindStale を参照。
func (m *Memory) FindStale(ctx context.Context, statuses []domain.RequestStatus, olderThan time.Time) ([]domain.RepositoryRequest, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	var stale []domain.RepositoryRequest
	for _, r := range m.byID {
		if slices.Contains(statuses, r.Status) && r.UpdatedAt.Before(olderThan) {
			stale = append(stale, r.Clone())
		}
	}
	slices.SortFunc(stale, func(a, b domain.RepositoryRequest) int {
		return cmp.Or(a.UpdatedAt.Compare(b.UpdatedAt), cmp.Compare(a.ID, b.ID))
	})
	return stale, nil
}

// @starter-else
//| // TODO(ex05): 複数の goroutine から安全に使える Store を実装する(docs/exercises/05-goroutines-and-channels.md)。
//| // 仕様は store.go の Store インターフェースのコメント。storetest の契約テストを通すこと。
//|
//| // CreateOrGet は Store.CreateOrGet を参照。
//| func (m *Memory) CreateOrGet(ctx context.Context, in NewRequest) (domain.RepositoryRequest, bool, error) {
//| 	panic(notimpl.Ex("05"))
//| }
//|
//| // FindByID は Store.FindByID を参照。
//| func (m *Memory) FindByID(ctx context.Context, id string) (domain.RepositoryRequest, error) {
//| 	panic(notimpl.Ex("05"))
//| }
//|
//| // List は Store.List を参照。
//| func (m *Memory) List(ctx context.Context, f ListFilter) (page.Page[domain.RepositoryRequest], error) {
//| 	panic(notimpl.Ex("05"))
//| }
//|
//| // Transition は Store.Transition を参照。
//| func (m *Memory) Transition(ctx context.Context, id string, from domain.RequestStatus, t Transition) (domain.RepositoryRequest, bool, error) {
//| 	panic(notimpl.Ex("05"))
//| }
//|
//| // FindStale は Store.FindStale を参照。
//| func (m *Memory) FindStale(ctx context.Context, statuses []domain.RequestStatus, olderThan time.Time) ([]domain.RepositoryRequest, error) {
//| 	panic(notimpl.Ex("05"))
//| }
// @starter-end
