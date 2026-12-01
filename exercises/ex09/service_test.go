//forge:target internal/service

package service_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"example.com/rps/internal/apperr"
	"example.com/rps/internal/clock"
	"example.com/rps/internal/domain"
	"example.com/rps/internal/ids"
	"example.com/rps/internal/provision"
	"example.com/rps/internal/service"
	"example.com/rps/internal/store"
)

var t0 = time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

// stubProvisioner は service.Provisioner のスタブ。
type stubProvisioner struct {
	calls     atomic.Int32
	provision func(spec domain.RepositorySpec, job provision.Job) (provision.Result, error)
}

func (p *stubProvisioner) Provision(_ context.Context, spec domain.RepositorySpec, job provision.Job) (provision.Result, error) {
	p.calls.Add(1)
	return p.provision(spec, job)
}

func (p *stubProvisioner) Reconcile(context.Context, domain.RepositorySpec, provision.Job) (provision.Result, error) {
	return provision.Result{}, errors.New("この課題では使わない")
}

func okProvisioner() *stubProvisioner {
	return &stubProvisioner{provision: func(spec domain.RepositorySpec, _ provision.Job) (provision.Result, error) {
		return provision.Result{Repository: domain.GitHubRepository{ID: 1, FullName: spec.String(), CreatedAt: t0}, Warnings: []string{}}, nil
	}}
}

// failingTransitionStore は、指定の遷移だけ失敗させる Store。
// store.Store を「埋め込む」ので、上書きしていないメソッドは中の Store のものがそのまま使われる。
type failingTransitionStore struct {
	store.Store
	failTo domain.RequestStatus
}

func (s *failingTransitionStore) Transition(ctx context.Context, id string, from domain.RequestStatus, t store.Transition) (domain.RepositoryRequest, bool, error) {
	if t.To == s.failTo {
		return domain.RepositoryRequest{}, false, errors.New("disk I/O error")
	}
	return s.Store.Transition(ctx, id, from, t)
}

func spec() domain.RepositorySpec {
	return domain.RepositorySpec{Owner: "acme", OwnerType: domain.OwnerOrganization, Name: "hello", Visibility: domain.VisibilityPrivate, Topics: []string{}}
}

func pending(t *testing.T, st store.Store) domain.RepositoryRequest {
	t.Helper()
	r, _, err := st.CreateOrGet(context.Background(), store.NewRequest{ID: "r1", IdempotencyKey: "key-0001", RequestHash: "h", Spec: spec(), Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestEx09_Get(t *testing.T) {
	st := store.NewMemory()
	svc := service.New(st, okProvisioner())
	pending(t, st)
	t.Run("ある要求を返す", func(t *testing.T) {
		r, err := svc.Get(context.Background(), "r1")
		if err != nil || r.ID != "r1" {
			t.Fatalf("%+v %v", r, err)
		}
	})
	t.Run("無ければ NOT_FOUND の *apperr.Error", func(t *testing.T) {
		_, err := svc.Get(context.Background(), "missing")
		if apperr.CodeOf(err) != apperr.CodeNotFound {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("一覧を返す", func(t *testing.T) {
		p, err := svc.List(context.Background(), store.ListFilter{Limit: 10})
		if err != nil || p.Total != 1 {
			t.Fatalf("%+v %v", p, err)
		}
	})
}

func TestEx09_Process(t *testing.T) {
	ctx := context.Background()
	t.Run("PENDING -> PROCESSING -> SUCCEEDED。時計の時刻で記録する", func(t *testing.T) {
		st, prov, c := store.NewMemory(), okProvisioner(), clock.NewFake(t0.Add(time.Minute))
		var gotJob provision.Job
		prov.provision = func(s domain.RepositorySpec, job provision.Job) (provision.Result, error) {
			gotJob = job
			return provision.Result{Repository: domain.GitHubRepository{ID: 9, FullName: "acme/hello", CreatedAt: t0}, Warnings: []string{"TOPICS_NOT_APPLIED"}}, nil
		}
		svc := service.New(st, prov, service.WithClock(c))
		r, err := svc.Process(ctx, pending(t, st))
		if err != nil || r.Status != domain.StatusSucceeded || r.Repository.ID != 9 || len(r.Warnings) != 1 || !r.FinishedAt.Equal(t0.Add(time.Minute)) {
			t.Fatalf("%+v %v", r, err)
		}
		if gotJob.RequestID != "r1" || !gotJob.StartedAt.Equal(t0.Add(time.Minute)) || gotJob.Logger == nil {
			t.Fatalf("プロビジョナーに渡した Job が違う: %+v", gotJob)
		}
		saved, _ := st.FindByID(ctx, "r1")
		if saved.Status != domain.StatusSucceeded {
			t.Fatal("保存されていない")
		}
	})
	t.Run("プロビジョナーが失敗したら FAILED(コードと定型文を保存)。Process 自体はエラーにしない", func(t *testing.T) {
		st, prov := store.NewMemory(), okProvisioner()
		prov.provision = func(domain.RepositorySpec, provision.Job) (provision.Result, error) {
			return provision.Result{}, apperr.Wrap(apperr.CodeGitHubAuthFailed, errors.New("401 Bad credentials"))
		}
		r, err := service.New(st, prov).Process(ctx, pending(t, st))
		if err != nil || r.Status != domain.StatusFailed || r.Error.Code != string(apperr.CodeGitHubAuthFailed) ||
			r.Error.Message != apperr.Message(apperr.CodeGitHubAuthFailed) {
			t.Fatalf("%+v %v", r, err)
		}
	})
	t.Run("想定外のエラーは INTERNAL_ERROR で FAILED", func(t *testing.T) {
		st, prov := store.NewMemory(), okProvisioner()
		prov.provision = func(domain.RepositorySpec, provision.Job) (provision.Result, error) {
			return provision.Result{}, errors.New("bug")
		}
		r, err := service.New(st, prov).Process(ctx, pending(t, st))
		if err != nil || r.Error == nil || r.Error.Code != string(apperr.CodeInternal) {
			t.Fatalf("%+v %v", r, err)
		}
	})
	t.Run("プロビジョナーが panic しても、PROCESSING のまま残さず INTERNAL_ERROR で FAILED にする", func(t *testing.T) {
		st, prov := store.NewMemory(), okProvisioner()
		prov.provision = func(domain.RepositorySpec, provision.Job) (provision.Result, error) { panic("nil pointer") }
		r, err := service.New(st, prov).Process(ctx, pending(t, st))
		if err != nil || r.Status != domain.StatusFailed || r.Error.Code != string(apperr.CodeInternal) {
			t.Fatalf("%+v %v", r, err)
		}
	})
	t.Run("既に処理中なら REQUEST_IN_PROGRESS(RequestID・RetryAfter つき)。プロビジョナーは呼ばない", func(t *testing.T) {
		st, prov := store.NewMemory(), okProvisioner()
		r := pending(t, st)
		if _, _, err := st.Transition(ctx, r.ID, domain.StatusPending, store.Transition{To: domain.StatusProcessing, Now: t0}); err != nil {
			t.Fatal(err)
		}
		_, err := service.New(st, prov).Process(ctx, r)
		var e *apperr.Error
		if !errors.As(err, &e) || e.Code != apperr.CodeRequestInProgress || e.RequestID != "r1" || e.RetryAfter <= 0 {
			t.Fatalf("got %#v", err)
		}
		if prov.calls.Load() != 0 {
			t.Fatal("プロビジョナーが呼ばれた")
		}
	})
	t.Run("結果の保存に失敗したら INTERNAL_ERROR を返し、要求は PROCESSING のまま残る", func(t *testing.T) {
		mem := store.NewMemory()
		st := &failingTransitionStore{Store: mem, failTo: domain.StatusSucceeded}
		r := pending(t, mem)
		_, err := service.New(st, okProvisioner()).Process(ctx, r)
		if apperr.CodeOf(err) != apperr.CodeInternal {
			t.Fatalf("got %v", err)
		}
		saved, _ := mem.FindByID(ctx, "r1")
		if saved.Status != domain.StatusProcessing {
			t.Fatalf("状態が %s", saved.Status)
		}
	})
	t.Run("HTTP のクライアントが切断しても(ctx がキャンセルされても)、処理と保存を最後まで行う", func(t *testing.T) {
		st, prov := store.NewMemory(), okProvisioner()
		cctx, cancel := context.WithCancel(ctx)
		prov.provision = func(spec domain.RepositorySpec, _ provision.Job) (provision.Result, error) {
			cancel() // GitHub の呼び出し中に切断された
			return provision.Result{Repository: domain.GitHubRepository{ID: 1, CreatedAt: t0}}, nil
		}
		r, err := service.New(st, prov).Process(cctx, pending(t, st))
		if err != nil || r.Status != domain.StatusSucceeded {
			t.Fatalf("%+v %v", r, err)
		}
	})
}

func TestEx09_Options(t *testing.T) {
	t.Run("Functional Options で時計と ID を差し替えられる(Submit では ex13 で使う)", func(t *testing.T) {
		st := store.NewMemory()
		c := clock.NewFake(t0.Add(time.Hour))
		svc := service.New(st, okProvisioner(), service.WithClock(c), service.WithIDs(&ids.Sequence{Prefix: "x"}),
			service.WithLease(time.Minute), service.WithRecoverConcurrency(1), service.WithLogger(nil))
		if svc == nil {
			t.Fatal("nil")
		}
		r, err := svc.Process(context.Background(), pending(t, st))
		if err != nil || !r.StartedAt.Equal(t0.Add(time.Hour)) {
			t.Fatalf("時計が差し替わっていない: %+v %v", r, err)
		}
	})
}
