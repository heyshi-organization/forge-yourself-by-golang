// Package storetest は store.Store の「契約テスト」。
// 同じテストを Memory(課題05)と SQLite(課題12)の両方に当て、どちらも同じ振る舞いをすることを確かめる。
// このファイルは最初から用意された部分(given)。読んで、Store に求められる振る舞いを理解すること。
package storetest

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"example.com/rps/internal/domain"
	"example.com/rps/internal/store"
)

// T0 はテストの基準時刻。
var T0 = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

// Spec はテスト用の RepositorySpec を作る。
func Spec(owner, name string) domain.RepositorySpec {
	desc := "説明"
	return domain.RepositorySpec{
		Owner: owner, OwnerType: domain.OwnerOrganization, Name: name, Description: &desc,
		Visibility: domain.VisibilityPrivate, Topics: []string{"b", "a"},
	}
}

// NewReq はテスト用の NewRequest を作る。
func NewReq(id, key string, spec domain.RepositorySpec, now time.Time) store.NewRequest {
	return store.NewRequest{ID: id, IdempotencyKey: key, RequestHash: "hash-" + key, Spec: spec, Now: now}
}

// Run は契約テストを実行する。newStore は、テストごとに空の Store を作る関数。
func Run(t *testing.T, newStore func(t *testing.T) store.Store) {
	ctx := context.Background()

	t.Run("CreateOrGet: 新しいキーなら PENDING で保存し created=true", func(t *testing.T) {
		s := newStore(t)
		r, created, err := s.CreateOrGet(ctx, NewReq("r1", "key-0001", Spec("acme", "repo"), T0))
		must(t, err)
		if !created {
			t.Fatal("created が false")
		}
		if r.ID != "r1" || r.Status != domain.StatusPending || r.IdempotencyKey != "key-0001" || r.RequestHash != "hash-key-0001" {
			t.Fatalf("保存内容が違う: %+v", r)
		}
		if !r.CreatedAt.Equal(T0) || !r.UpdatedAt.Equal(T0) {
			t.Fatalf("日時が違う: %v %v", r.CreatedAt, r.UpdatedAt)
		}
		if r.StartedAt != nil || r.FinishedAt != nil || r.Repository != nil || r.Error != nil {
			t.Fatalf("PENDING に余計なフィールドがある: %+v", r)
		}
		if r.Spec.Description == nil || *r.Spec.Description != "説明" || len(r.Spec.Topics) != 2 {
			t.Fatalf("Spec が保存されていない: %+v", r.Spec)
		}
	})

	t.Run("CreateOrGet: 同じキーなら既存を返し created=false(内容は上書きしない)", func(t *testing.T) {
		s := newStore(t)
		_, _, err := s.CreateOrGet(ctx, NewReq("r1", "key-0001", Spec("acme", "repo"), T0))
		must(t, err)
		r, created, err := s.CreateOrGet(ctx, NewReq("r2", "key-0001", Spec("acme", "other"), T0.Add(time.Second)))
		must(t, err)
		if created || r.ID != "r1" || r.Spec.Name != "repo" {
			t.Fatalf("既存が返っていない: created=%v %+v", created, r)
		}
	})

	t.Run("CreateOrGet: 同じ owner/name の処理中の要求があれば ErrInFlightConflict(大文字・小文字は区別しない)", func(t *testing.T) {
		s := newStore(t)
		_, _, err := s.CreateOrGet(ctx, NewReq("r1", "key-0001", Spec("acme", "repo"), T0))
		must(t, err)
		_, _, err = s.CreateOrGet(ctx, NewReq("r2", "key-0002", Spec("ACME", "Repo"), T0))
		if !errors.Is(err, store.ErrInFlightConflict) {
			t.Fatalf("ErrInFlightConflict でない: %v", err)
		}
	})

	t.Run("CreateOrGet: 前の要求が終端状態なら、同じ owner/name でも保存できる", func(t *testing.T) {
		s := newStore(t)
		_, _, err := s.CreateOrGet(ctx, NewReq("r1", "key-0001", Spec("acme", "repo"), T0))
		must(t, err)
		toProcessing(t, s, "r1")
		_, ok, err := s.Transition(ctx, "r1", domain.StatusProcessing, store.Transition{
			To: domain.StatusFailed, Now: T0, Error: &domain.RequestError{Code: "X", Message: "m"},
		})
		must(t, err)
		if !ok {
			t.Fatal("FAILED にできない")
		}
		_, created, err := s.CreateOrGet(ctx, NewReq("r2", "key-0002", Spec("acme", "repo"), T0))
		must(t, err)
		if !created {
			t.Fatal("保存されない")
		}
	})

	t.Run("CreateOrGet: 返した値や渡した値を書き換えても、保存内容は変わらない", func(t *testing.T) {
		s := newStore(t)
		in := NewReq("r1", "key-0001", Spec("acme", "repo"), T0)
		r, _, err := s.CreateOrGet(ctx, in)
		must(t, err)
		in.Spec.Topics[0] = "changed-by-caller"
		r.Spec.Topics[1] = "changed-by-result"
		*r.Spec.Description = "changed"
		got, err := s.FindByID(ctx, "r1")
		must(t, err)
		if got.Spec.Topics[0] != "b" || got.Spec.Topics[1] != "a" || *got.Spec.Description != "説明" {
			t.Fatalf("保存内容が書き換わった: %+v", got.Spec)
		}
	})

	t.Run("FindByID: 無ければ ErrNotFound", func(t *testing.T) {
		s := newStore(t)
		_, err := s.FindByID(ctx, "missing")
		if !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("ErrNotFound でない: %v", err)
		}
	})

	t.Run("Transition: PENDING -> PROCESSING -> SUCCEEDED", func(t *testing.T) {
		s := newStore(t)
		_, _, err := s.CreateOrGet(ctx, NewReq("r1", "key-0001", Spec("acme", "repo"), T0))
		must(t, err)
		p, ok, err := s.Transition(ctx, "r1", domain.StatusPending, store.Transition{To: domain.StatusProcessing, Now: T0.Add(time.Second)})
		must(t, err)
		if !ok || p.Status != domain.StatusProcessing || p.StartedAt == nil || !p.StartedAt.Equal(T0.Add(time.Second)) || !p.UpdatedAt.Equal(T0.Add(time.Second)) {
			t.Fatalf("PROCESSING になっていない: ok=%v %+v", ok, p)
		}
		repo := &domain.GitHubRepository{ID: 42, FullName: "acme/repo", HTMLURL: "https://github.com/acme/repo", CreatedAt: T0}
		done, ok, err := s.Transition(ctx, "r1", domain.StatusProcessing, store.Transition{
			To: domain.StatusSucceeded, Now: T0.Add(2 * time.Second), Repository: repo, Warnings: []string{"TOPICS_NOT_APPLIED"},
		})
		must(t, err)
		if !ok || done.Status != domain.StatusSucceeded || done.Repository == nil || done.Repository.ID != 42 ||
			!done.Repository.CreatedAt.Equal(T0) || done.FinishedAt == nil || len(done.Warnings) != 1 {
			t.Fatalf("SUCCEEDED になっていない: %+v", done)
		}
		if err := done.Validate(); err != nil {
			t.Fatalf("状態とフィールドが矛盾: %v", err)
		}
		got, err := s.FindByID(ctx, "r1")
		must(t, err)
		if got.Status != domain.StatusSucceeded || got.Repository.FullName != "acme/repo" || got.Warnings[0] != "TOPICS_NOT_APPLIED" {
			t.Fatalf("保存されていない: %+v", got)
		}
	})

	t.Run("Transition: 現在の状態が from でなければ何もせず ok=false(compare-and-set)", func(t *testing.T) {
		s := newStore(t)
		_, _, err := s.CreateOrGet(ctx, NewReq("r1", "key-0001", Spec("acme", "repo"), T0))
		must(t, err)
		_, ok, err := s.Transition(ctx, "r1", domain.StatusProcessing, store.Transition{
			To: domain.StatusFailed, Now: T0, Error: &domain.RequestError{Code: "X", Message: "m"},
		})
		must(t, err)
		if ok {
			t.Fatal("from が違うのに遷移した")
		}
		got, err := s.FindByID(ctx, "r1")
		must(t, err)
		if got.Status != domain.StatusPending {
			t.Fatalf("状態が変わった: %s", got.Status)
		}
	})

	t.Run("Transition: 許されない遷移は *domain.InvalidTransitionError", func(t *testing.T) {
		s := newStore(t)
		_, _, err := s.CreateOrGet(ctx, NewReq("r1", "key-0001", Spec("acme", "repo"), T0))
		must(t, err)
		_, _, err = s.Transition(ctx, "r1", domain.StatusPending, store.Transition{To: domain.StatusSucceeded, Now: T0,
			Repository: &domain.GitHubRepository{ID: 1}})
		var invalid *domain.InvalidTransitionError
		if !errors.As(err, &invalid) {
			t.Fatalf("InvalidTransitionError でない: %v", err)
		}
	})

	t.Run("Transition: 要求が無ければ ErrNotFound", func(t *testing.T) {
		s := newStore(t)
		_, _, err := s.Transition(ctx, "missing", domain.StatusPending, store.Transition{To: domain.StatusProcessing, Now: T0})
		if !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("ErrNotFound でない: %v", err)
		}
	})

	t.Run("Transition: 同時に10個の goroutine が同じ要求を PROCESSING にしても、成功するのは1つだけ", func(t *testing.T) {
		s := newStore(t)
		_, _, err := s.CreateOrGet(ctx, NewReq("r1", "key-0001", Spec("acme", "repo"), T0))
		must(t, err)
		var mu sync.Mutex
		wins := 0
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				_, ok, err := s.Transition(ctx, "r1", domain.StatusPending, store.Transition{To: domain.StatusProcessing, Now: T0})
				if err != nil {
					t.Error(err)
					return
				}
				if ok {
					mu.Lock()
					wins++
					mu.Unlock()
				}
			})
		}
		wg.Wait()
		if wins != 1 {
			t.Fatalf("成功した数が %d(1であるべき)", wins)
		}
	})

	t.Run("CreateOrGet: 同時に同じキーで10回呼んでも、created=true は1回だけ", func(t *testing.T) {
		s := newStore(t)
		var mu sync.Mutex
		created := 0
		var wg sync.WaitGroup
		for i := range 10 {
			wg.Go(func() {
				_, c, err := s.CreateOrGet(ctx, NewReq(fmt.Sprintf("r%d", i), "key-same", Spec("acme", "repo"), T0))
				if err != nil {
					t.Error(err)
					return
				}
				if c {
					mu.Lock()
					created++
					mu.Unlock()
				}
			})
		}
		wg.Wait()
		if created != 1 {
			t.Fatalf("created=true が %d 回(1回であるべき)", created)
		}
	})

	t.Run("List: 新しい順・状態で絞り込み・limit と offset", func(t *testing.T) {
		s := newStore(t)
		for i := range 5 {
			_, _, err := s.CreateOrGet(ctx, NewReq(fmt.Sprintf("r%d", i), fmt.Sprintf("key-%04d", i),
				Spec("acme", fmt.Sprintf("repo%d", i)), T0.Add(time.Duration(i)*time.Second)))
			must(t, err)
		}
		toProcessing(t, s, "r1")
		toProcessing(t, s, "r3")

		all, err := s.List(ctx, store.ListFilter{Limit: 10})
		must(t, err)
		if all.Total != 5 || len(all.Items) != 5 || all.Items[0].ID != "r4" || all.Items[4].ID != "r0" {
			t.Fatalf("新しい順でない: total=%d %v", all.Total, ids(all.Items))
		}
		p, err := s.List(ctx, store.ListFilter{Limit: 2, Offset: 1})
		must(t, err)
		if p.Total != 5 || p.Limit != 2 || p.Offset != 1 || fmt.Sprint(ids(p.Items)) != "[r3 r2]" {
			t.Fatalf("limit/offset が違う: %+v %v", p, ids(p.Items))
		}
		proc, err := s.List(ctx, store.ListFilter{Limit: 10, Status: domain.StatusProcessing})
		must(t, err)
		if proc.Total != 2 || fmt.Sprint(ids(proc.Items)) != "[r3 r1]" {
			t.Fatalf("状態で絞り込めていない: %d %v", proc.Total, ids(proc.Items))
		}
		empty, err := s.List(ctx, store.ListFilter{Limit: 10, Offset: 10})
		must(t, err)
		if empty.Total != 5 || len(empty.Items) != 0 {
			t.Fatalf("offset が件数以上なら空: %+v", empty)
		}
	})

	t.Run("List: 作成日時が同じなら ID の降順", func(t *testing.T) {
		s := newStore(t)
		for _, id := range []string{"a", "c", "b"} {
			_, _, err := s.CreateOrGet(ctx, NewReq(id, "key-"+id+"-0000", Spec("acme", "repo-"+id), T0))
			must(t, err)
		}
		p, err := s.List(ctx, store.ListFilter{Limit: 10})
		must(t, err)
		if fmt.Sprint(ids(p.Items)) != "[c b a]" {
			t.Fatalf("ID の降順でない: %v", ids(p.Items))
		}
	})

	t.Run("FindStale: 指定の状態で、UpdatedAt が基準より前のものを古い順に", func(t *testing.T) {
		s := newStore(t)
		for i := range 4 {
			_, _, err := s.CreateOrGet(ctx, NewReq(fmt.Sprintf("r%d", i), fmt.Sprintf("key-%04d", i),
				Spec("acme", fmt.Sprintf("repo%d", i)), T0.Add(time.Duration(i)*time.Minute)))
			must(t, err)
		}
		// r1 は PROCESSING(更新は T0+10分)。r2 は FAILED(終端)。
		_, _, err := s.Transition(ctx, "r1", domain.StatusPending, store.Transition{To: domain.StatusProcessing, Now: T0.Add(10 * time.Minute)})
		must(t, err)
		toProcessing(t, s, "r2")
		_, _, err = s.Transition(ctx, "r2", domain.StatusProcessing, store.Transition{To: domain.StatusFailed, Now: T0, Error: &domain.RequestError{Code: "X", Message: "m"}})
		must(t, err)

		stale, err := s.FindStale(ctx, []domain.RequestStatus{domain.StatusPending, domain.StatusProcessing}, T0.Add(5*time.Minute))
		must(t, err)
		if fmt.Sprint(ids(stale)) != "[r0 r3]" {
			t.Fatalf("FindStale の結果が違う: %v", ids(stale))
		}
	})

	t.Run("キャンセル済みの context ではエラーを返す", func(t *testing.T) {
		s := newStore(t)
		cctx, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := s.FindByID(cctx, "r1"); !errors.Is(err, context.Canceled) {
			t.Fatalf("context.Canceled でない: %v", err)
		}
	})
}

func toProcessing(t *testing.T, s store.Store, id string) {
	t.Helper()
	_, ok, err := s.Transition(context.Background(), id, domain.StatusPending, store.Transition{To: domain.StatusProcessing, Now: T0})
	must(t, err)
	if !ok {
		t.Fatalf("%s を PROCESSING にできない", id)
	}
}

func ids(rs []domain.RepositoryRequest) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.ID
	}
	return out
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("予期しないエラー: %v", err)
	}
}
