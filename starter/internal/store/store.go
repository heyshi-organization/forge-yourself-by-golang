// Package store は作成要求の保存先。
// 実装は Memory(インメモリ。課題05)と SQLite(課題12)の2つで、同じ契約テスト(storetest)を通る。
package store

import (
	"context"
	"errors"
	"time"

	"example.com/rps/internal/domain"
	"example.com/rps/internal/page"
)

// NewRequest は、新しく保存する作成要求。
type NewRequest struct {
	ID             string
	IdempotencyKey string
	RequestHash    string
	Spec           domain.RepositorySpec
	Now            time.Time
}

// Transition は状態遷移の内容。遷移前の状態(from)は Store.Transition の引数で別に渡す。
//   - To = PROCESSING: Now だけを使う(StartedAt になる)
//   - To = SUCCEEDED: Repository(必須)と Warnings を使う
//   - To = FAILED: Error(必須)を使う
type Transition struct {
	To         domain.RequestStatus
	Now        time.Time
	Repository *domain.GitHubRepository
	Warnings   []string
	Error      *domain.RequestError
}

// ListFilter は一覧の条件。Status が空なら全状態。
type ListFilter struct {
	Limit  int
	Offset int
	Status domain.RequestStatus
}

var (
	// ErrNotFound は、指定の ID の要求が無いことを表す。
	ErrNotFound = errors.New("作成要求が見つかりません")
	// ErrInFlightConflict は、同じリポジトリ(owner/name。大文字・小文字を区別しない)について、
	// 処理中(PENDING / PROCESSING)の要求が別にあることを表す。
	ErrInFlightConflict = errors.New("同じリポジトリの処理中の要求が既に存在します")
)

// Store は作成要求の保存先。すべてのメソッドは複数の goroutine から同時に呼ばれてもよい。
// 戻り値の RepositoryRequest は呼び出し側が自由に書き換えてよい(保存されている値とは共有しない)。
type Store interface {
	// CreateOrGet は、同じ IdempotencyKey が無ければ PENDING で保存して (要求, true, nil) を、
	// 既にあれば既存の要求を (要求, false, nil) を返す。確認と保存は原子的に行う。
	// 同じ owner/name の処理中の要求が別にあれば ErrInFlightConflict。
	CreateOrGet(ctx context.Context, in NewRequest) (domain.RepositoryRequest, bool, error)

	// FindByID は ID で要求を探す。無ければ ErrNotFound。
	FindByID(ctx context.Context, id string) (domain.RepositoryRequest, error)

	// List は作成日時の新しい順(同じなら ID の降順)で一覧を返す。
	List(ctx context.Context, f ListFilter) (page.Page[domain.RepositoryRequest], error)

	// Transition は、現在の状態が from のときだけ t の内容で遷移させる(compare-and-set)。
	//   - 遷移した: (遷移後の要求, true, nil)
	//   - 現在の状態が from でない: (ゼロ値, false, nil)。何も変更しない
	//   - from -> t.To が許されない遷移: *domain.InvalidTransitionError
	//   - 要求が無い: ErrNotFound
	// UpdatedAt は t.Now になる。
	Transition(ctx context.Context, id string, from domain.RequestStatus, t Transition) (domain.RepositoryRequest, bool, error)

	// FindStale は、状態が statuses のいずれかで、UpdatedAt が olderThan より前の要求を、
	// UpdatedAt の古い順に返す。
	FindStale(ctx context.Context, statuses []domain.RequestStatus, olderThan time.Time) ([]domain.RepositoryRequest, error)
}

// Apply は、要求 r に遷移 t を適用した新しい要求を返す(r は変更しない)。
// 遷移が許されるかの検査はしない。Store の実装から使う共通の部品。
func Apply(r domain.RepositoryRequest, t Transition) domain.RepositoryRequest {
	next := r.Clone()
	now := t.Now.UTC()
	next.Status = t.To
	next.UpdatedAt = now
	switch t.To {
	case domain.StatusProcessing:
		next.StartedAt = &now
	case domain.StatusSucceeded:
		next.FinishedAt = &now
		repo := *t.Repository
		next.Repository = &repo
		next.Warnings = append([]string{}, t.Warnings...)
	case domain.StatusFailed:
		next.FinishedAt = &now
		e := *t.Error
		next.Error = &e
	}
	return next
}
