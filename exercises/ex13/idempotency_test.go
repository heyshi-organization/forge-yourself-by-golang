//forge:target internal/service

package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"example.com/rps/internal/apperr"
	"example.com/rps/internal/clock"
	"example.com/rps/internal/domain"
	"example.com/rps/internal/github"
	"example.com/rps/internal/ids"
	"example.com/rps/internal/provision"
	"example.com/rps/internal/retry"
	"example.com/rps/internal/service"
	"example.com/rps/internal/store"
)

var t0 = time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)

type world struct {
	clock *clock.Fake
	gh    *github.Fake
	mem   *store.Memory
	st    store.Store
	svc   *service.Service
}

// newWorld は、本物の Resilient プロビジョナー + Fake の GitHub + インメモリの Store で Service を組み立てる。
// wrap を渡すと、Store を包んで障害を起こせる。
func newWorld(wrap func(store.Store) store.Store) *world {
	w := &world{clock: clock.NewFake(t0), mem: store.NewMemory()}
	w.gh = github.NewFake("octocat", w.clock)
	w.st = w.mem
	if wrap != nil {
		w.st = wrap(w.mem)
	}
	prov := provision.NewResilient(w.gh, provision.WithClock(w.clock), provision.WithTimeout(time.Second),
		provision.WithRetryPolicy(retry.Policy{MaxAttempts: 3, BaseDelay: time.Millisecond, MaxDelay: time.Second}),
		provision.WithRandom(func() float64 { return 0 }))
	w.svc = service.New(w.st, prov, service.WithClock(w.clock), service.WithIDs(&ids.Sequence{Prefix: "req"}),
		service.WithLease(5*time.Minute), service.WithRecoverConcurrency(2))
	return w
}

func spec(name string) domain.RepositorySpec {
	return domain.RepositorySpec{Owner: "acme", OwnerType: domain.OwnerOrganization, Name: name, Visibility: domain.VisibilityPrivate, Topics: []string{"go"}}
}

func code(err error) apperr.Code { return apperr.CodeOf(err) }

func TestEx13_Submit(t *testing.T) {
	ctx := context.Background()
	t.Run("初めてのキー: 保存して処理し、SUCCEEDED を返す(Replayed=false)", func(t *testing.T) {
		w := newWorld(nil)
		res, err := w.svc.Submit(ctx, spec("a"), "key-0001")
		if err != nil || res.Replayed || res.Request.ID != "req-1" || res.Request.Status != domain.StatusSucceeded ||
			res.Request.RequestHash != domain.HashSpec(spec("a")) || res.Request.IdempotencyKey != "key-0001" {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("同じキー・同じ内容: 前回の結果を返し(Replayed=true)、GitHub は呼ばない", func(t *testing.T) {
		w := newWorld(nil)
		first, _ := w.svc.Submit(ctx, spec("a"), "key-0001")
		again, err := w.svc.Submit(ctx, spec("a"), "key-0001")
		if err != nil || !again.Replayed || again.Request.ID != first.Request.ID || w.gh.Calls(github.OpCreate) != 1 {
			t.Fatalf("%+v %v calls=%d", again, err, w.gh.Calls(github.OpCreate))
		}
	})
	t.Run("topics の順番だけが違うのは「同じ内容」", func(t *testing.T) {
		w := newWorld(nil)
		s1, s2 := spec("a"), spec("a")
		s1.Topics, s2.Topics = []string{"x", "y"}, []string{"y", "x"}
		_, _ = w.svc.Submit(ctx, s1, "key-0001")
		if res, err := w.svc.Submit(ctx, s2, "key-0001"); err != nil || !res.Replayed {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("同じキー・違う内容: IDEMPOTENCY_KEY_REUSED(RequestID つき)", func(t *testing.T) {
		w := newWorld(nil)
		_, _ = w.svc.Submit(ctx, spec("a"), "key-0001")
		_, err := w.svc.Submit(ctx, spec("b"), "key-0001")
		var e *apperr.Error
		if !errors.As(err, &e) || e.Code != apperr.CodeIdempotencyKeyReused || e.RequestID != "req-1" {
			t.Fatalf("got %#v", err)
		}
	})
	t.Run("FAILED の要求を再送しても再実行しない(同じ FAILED を返す)", func(t *testing.T) {
		w := newWorld(nil)
		w.gh.Script(github.OpCreate, github.Failure{Err: github.HTTPError(401, "Bad credentials", nil)})
		first, _ := w.svc.Submit(ctx, spec("a"), "key-0001")
		again, err := w.svc.Submit(ctx, spec("a"), "key-0001")
		if err != nil || first.Request.Status != domain.StatusFailed || !again.Replayed || again.Request.Status != domain.StatusFailed ||
			w.gh.Calls(github.OpCreate) != 1 {
			t.Fatalf("%+v %v calls=%d", again, err, w.gh.Calls(github.OpCreate))
		}
	})
	t.Run("同じリポジトリへの別のキーの要求を処理中なら REPOSITORY_REQUEST_IN_PROGRESS", func(t *testing.T) {
		w := newWorld(nil)
		if _, _, err := w.mem.CreateOrGet(ctx, store.NewRequest{ID: "other", IdempotencyKey: "key-other", RequestHash: "h", Spec: spec("a"), Now: t0}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.svc.Submit(ctx, spec("a"), "key-0001"); code(err) != apperr.CodeRepositoryRequestInProgress {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("同じキーの要求が処理中(リース内)なら REQUEST_IN_PROGRESS(RetryAfter つき)", func(t *testing.T) {
		w := newWorld(nil)
		r, _, _ := w.mem.CreateOrGet(ctx, store.NewRequest{ID: "r1", IdempotencyKey: "key-0001", RequestHash: domain.HashSpec(spec("a")), Spec: spec("a"), Now: t0})
		_, _, _ = w.mem.Transition(ctx, r.ID, domain.StatusPending, store.Transition{To: domain.StatusProcessing, Now: t0})
		w.clock.Advance(4 * time.Minute)
		_, err := w.svc.Submit(ctx, spec("a"), "key-0001")
		var e *apperr.Error
		if !errors.As(err, &e) || e.Code != apperr.CodeRequestInProgress || e.RequestID != "r1" || e.RetryAfter <= 0 {
			t.Fatalf("got %#v", err)
		}
	})
	t.Run("同時に同じキーで10回送っても、GitHub に作るのは1回だけ(-race で検査)", func(t *testing.T) {
		w := newWorld(nil)
		var wg sync.WaitGroup
		var mu sync.Mutex
		results := map[string]int{}
		for range 10 {
			wg.Go(func() {
				res, err := w.svc.Submit(ctx, spec("a"), "key-0001")
				mu.Lock()
				defer mu.Unlock()
				switch {
				case err == nil && res.Request.Status == domain.StatusSucceeded:
					results["ok"]++
				case code(err) == apperr.CodeRequestInProgress:
					results["in-progress"]++
				default:
					results["unexpected"]++
					t.Errorf("想定外: %+v %v", res, err)
				}
			})
		}
		wg.Wait()
		if w.gh.Calls(github.OpCreate) != 1 || w.gh.RepositoryCount() != 1 || results["ok"] < 1 {
			t.Fatalf("create calls=%d repos=%d results=%v", w.gh.Calls(github.OpCreate), w.gh.RepositoryCount(), results)
		}
	})
}

// failingStore は、ON にしている間だけ SUCCEEDED / FAILED への遷移を失敗させる Store。
type failingStore struct {
	store.Store
	mu   sync.Mutex
	fail bool
}

func (s *failingStore) set(fail bool) { s.mu.Lock(); s.fail = fail; s.mu.Unlock() }

func (s *failingStore) Transition(ctx context.Context, id string, from domain.RequestStatus, t store.Transition) (domain.RepositoryRequest, bool, error) {
	s.mu.Lock()
	fail := s.fail
	s.mu.Unlock()
	if fail && (t.To == domain.StatusSucceeded || t.To == domain.StatusFailed) {
		return domain.RepositoryRequest{}, false, errors.New("disk full")
	}
	return s.Store.Transition(ctx, id, from, t)
}

func TestEx13_Recovery(t *testing.T) {
	ctx := context.Background()
	t.Run("GitHub では作れたが保存に失敗 → 再送でリース切れなら復旧して SUCCEEDED(作り直さない)", func(t *testing.T) {
		var fs *failingStore
		w := newWorld(func(s store.Store) store.Store { fs = &failingStore{Store: s}; return fs })
		fs.set(true)
		if _, err := w.svc.Submit(ctx, spec("a"), "key-0001"); code(err) != apperr.CodeInternal {
			t.Fatalf("保存の失敗が INTERNAL_ERROR にならない: %v", err)
		}
		fs.set(false)
		if _, err := w.svc.Submit(ctx, spec("a"), "key-0001"); code(err) != apperr.CodeRequestInProgress {
			t.Fatalf("リース内なのに処理中にならない: %v", err)
		}
		w.clock.Advance(6 * time.Minute)
		res, err := w.svc.Submit(ctx, spec("a"), "key-0001")
		if err != nil || !res.Replayed || res.Request.Status != domain.StatusSucceeded || w.gh.Calls(github.OpCreate) != 1 {
			t.Fatalf("%+v %v calls=%d", res, err, w.gh.Calls(github.OpCreate))
		}
	})
	t.Run("Recover: PENDING は通常どおり処理する", func(t *testing.T) {
		w := newWorld(nil)
		r, _, _ := w.mem.CreateOrGet(ctx, store.NewRequest{ID: "r1", IdempotencyKey: "key-0001", RequestHash: "h", Spec: spec("a"), Now: t0})
		got, err := w.svc.Recover(ctx, r)
		if err != nil || got.Status != domain.StatusSucceeded {
			t.Fatalf("%+v %v", got, err)
		}
	})
	t.Run("Recover: PROCESSING で GitHub に無ければ FAILED(INTERRUPTED)", func(t *testing.T) {
		w := newWorld(nil)
		r, _, _ := w.mem.CreateOrGet(ctx, store.NewRequest{ID: "r1", IdempotencyKey: "key-0001", RequestHash: "h", Spec: spec("a"), Now: t0})
		r, _, _ = w.mem.Transition(ctx, r.ID, domain.StatusPending, store.Transition{To: domain.StatusProcessing, Now: t0})
		got, err := w.svc.Recover(ctx, r)
		if err != nil || got.Status != domain.StatusFailed || got.Error.Code != string(apperr.CodeInterrupted) || w.gh.Calls(github.OpCreate) != 0 {
			t.Fatalf("%+v %v", got, err)
		}
	})
	t.Run("Recover: 終端状態はそのまま返す", func(t *testing.T) {
		w := newWorld(nil)
		res, _ := w.svc.Submit(ctx, spec("a"), "key-0001")
		got, err := w.svc.Recover(ctx, res.Request)
		if err != nil || got.Status != domain.StatusSucceeded || w.gh.Calls(github.OpGet) != 0 {
			t.Fatalf("%+v %v", got, err)
		}
	})
	t.Run("RecoverStale: リースより古い PENDING / PROCESSING だけを復旧し、1件の失敗で止まらない", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := newWorld(nil)
			mk := func(id, name string, processing bool) {
				r, _, err := w.mem.CreateOrGet(ctx, store.NewRequest{ID: id, IdempotencyKey: "key-" + id, RequestHash: "h", Spec: spec(name), Now: w.clock.Now()})
				if err != nil {
					t.Fatal(err)
				}
				if processing {
					_, _, _ = w.mem.Transition(ctx, r.ID, domain.StatusPending, store.Transition{To: domain.StatusProcessing, Now: t0})
				}
			}
			mk("p1", "a", false)                        // PENDING → 処理して SUCCEEDED
			mk("p2", "b", true)                         // PROCESSING・GitHub に無い → FAILED(INTERRUPTED)
			mk("p3", "c", true)                         // PROCESSING・GitHub にある → SUCCEEDED
			w.gh.Seed("acme", "c", t0.Add(time.Second)) // p3 は実は作成済みだった
			w.clock.Advance(10 * time.Minute)
			mk("fresh", "d", false) // まだ新しいので対象外

			report, err := w.svc.RecoverStale(ctx)
			if err != nil || report.Checked != 3 || len(report.Outcomes) != 3 {
				t.Fatalf("%+v %v", report, err)
			}
			got := map[string]string{}
			for _, o := range report.Outcomes {
				got[o.ID] = o.Status
			}
			if got["p1"] != "SUCCEEDED" || got["p2"] != "FAILED" || got["p3"] != "SUCCEEDED" {
				t.Fatalf("outcomes=%v", got)
			}
			if fresh, _ := w.mem.FindByID(ctx, "fresh"); fresh.Status != domain.StatusPending {
				t.Fatal("新しい要求まで処理した")
			}
		})
	})
	t.Run("RecoverStale: 復旧に失敗した要求は ERROR として報告する", func(t *testing.T) {
		var fs *failingStore
		w := newWorld(func(s store.Store) store.Store { fs = &failingStore{Store: s}; return fs })
		_, _, _ = w.mem.CreateOrGet(ctx, store.NewRequest{ID: "p1", IdempotencyKey: "key-p1", RequestHash: "h", Spec: spec("a"), Now: t0})
		w.clock.Advance(10 * time.Minute)
		fs.set(true)
		report, err := w.svc.RecoverStale(ctx)
		if err != nil || len(report.Outcomes) != 1 || report.Outcomes[0].Status != "ERROR" {
			t.Fatalf("%+v %v", report, err)
		}
	})
}
