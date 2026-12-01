//forge:target internal/provision

package provision_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"example.com/rps/internal/apperr"
	"example.com/rps/internal/clock"
	"example.com/rps/internal/domain"
	"example.com/rps/internal/github"
	"example.com/rps/internal/provision"
	"example.com/rps/internal/retry"
)

var t0 = time.Date(2026, 6, 1, 9, 0, 0, 0, time.UTC)

type env struct {
	fake *github.Fake
	p    *provision.Resilient
	job  provision.Job
}

// newEnv は Fake の GitHub と、待ち時間0・タイムアウト1秒・最大4回のプロビジョナーを作る。
func newEnv() env {
	c := clock.NewFake(t0)
	fake := github.NewFake("octocat", c)
	p := provision.NewResilient(fake,
		provision.WithTimeout(time.Second),
		provision.WithRetryPolicy(retry.Policy{MaxAttempts: 4, BaseDelay: 100 * time.Millisecond, MaxDelay: 10 * time.Second}),
		provision.WithClock(c),
		provision.WithRandom(func() float64 { return 0 }),
	)
	return env{fake: fake, p: p, job: provision.Job{RequestID: "r1", StartedAt: t0}}
}

func orgSpec(topics ...string) domain.RepositorySpec {
	return domain.RepositorySpec{Owner: "acme", OwnerType: domain.OwnerOrganization, Name: "hello", Visibility: domain.VisibilityPrivate, Topics: topics}
}

func wantCode(t *testing.T, err error, code apperr.Code) {
	t.Helper()
	var e *apperr.Error
	if !errors.As(err, &e) || e.Code != code {
		t.Fatalf("got %v, want %s の *apperr.Error", err, code)
	}
}

func TestEx11_Provision(t *testing.T) {
	ctx := context.Background()
	t.Run("Organization のリポジトリを作り、topics を設定する", func(t *testing.T) {
		e := newEnv()
		res, err := e.p.Provision(ctx, orgSpec("go", "api"), e.job)
		if err != nil || res.Repository.FullName != "acme/hello" || len(res.Warnings) != 0 {
			t.Fatalf("%+v %v", res, err)
		}
		_, topics, _ := e.fake.Repository("acme", "hello")
		if !slices.Equal(topics, []string{"go", "api"}) || e.fake.Calls(github.OpLogin) != 0 {
			t.Fatalf("topics=%v login calls=%d", topics, e.fake.Calls(github.OpLogin))
		}
	})
	t.Run("topics が無ければ設定しない", func(t *testing.T) {
		e := newEnv()
		if _, err := e.p.Provision(ctx, orgSpec(), e.job); err != nil || e.fake.Calls(github.OpTopics) != 0 {
			t.Fatalf("%v calls=%d", err, e.fake.Calls(github.OpTopics))
		}
	})
	t.Run("ownerType=user: 認証ユーザーと一致すれば作る(大文字・小文字は区別しない)", func(t *testing.T) {
		e := newEnv()
		spec := orgSpec()
		spec.Owner, spec.OwnerType = "OctoCat", domain.OwnerUser
		if _, err := e.p.Provision(ctx, spec, e.job); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("ownerType=user: 一致しなければ OWNER_MISMATCH(作成しない)", func(t *testing.T) {
		e := newEnv()
		spec := orgSpec()
		spec.Owner, spec.OwnerType = "someone-else", domain.OwnerUser
		_, err := e.p.Provision(ctx, spec, e.job)
		wantCode(t, err, apperr.CodeOwnerMismatch)
		if e.fake.Calls(github.OpCreate) != 0 {
			t.Fatal("作成した")
		}
	})
	t.Run("認証エラーは再試行せず GITHUB_AUTH_FAILED(原因の *github.APIError をたどれる)", func(t *testing.T) {
		e := newEnv()
		e.fake.Script(github.OpCreate, github.Failure{Err: github.HTTPError(401, "Bad credentials", nil)})
		_, err := e.p.Provision(ctx, orgSpec(), e.job)
		wantCode(t, err, apperr.CodeGitHubAuthFailed)
		var api *github.APIError
		if !errors.As(err, &api) || api.Kind != github.KindAuth || e.fake.Calls(github.OpCreate) != 1 {
			t.Fatalf("api=%+v calls=%d", api, e.fake.Calls(github.OpCreate))
		}
	})
	t.Run("一時的な障害(503)は再試行して成功する", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := newEnv()
			e.fake.Script(github.OpCreate, github.Failure{Err: github.HTTPError(503, "x", nil)}, github.Failure{Err: github.HTTPError(502, "x", nil)})
			res, err := e.p.Provision(ctx, orgSpec(), e.job)
			if err != nil || res.Repository.ID == 0 || e.fake.Calls(github.OpCreate) != 3 {
				t.Fatalf("%v calls=%d", err, e.fake.Calls(github.OpCreate))
			}
		})
	})
	t.Run("再試行を使い切ったら GITHUB_UNAVAILABLE", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := newEnv()
			f := github.Failure{Err: github.HTTPError(503, "x", nil)}
			e.fake.Script(github.OpCreate, f, f, f, f)
			e.fake.Script(github.OpGet, github.Failure{Err: github.HTTPError(503, "x", nil)}) // 最後の確認も失敗させる
			_, err := e.p.Provision(ctx, orgSpec(), e.job)
			wantCode(t, err, apperr.CodeGitHubUnavailable)
			if e.fake.Calls(github.OpCreate) != 4 {
				t.Fatalf("calls=%d", e.fake.Calls(github.OpCreate))
			}
		})
	})
	t.Run("レート制限の待ち時間が上限(10秒)を超えるなら、待たずに GITHUB_RATE_LIMITED", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := newEnv()
			e.fake.Script(github.OpCreate, github.Failure{Err: github.HTTPError(429, "x", map[string]string{"Retry-After": "60"})})
			start := time.Now()
			_, err := e.p.Provision(ctx, orgSpec(), e.job)
			wantCode(t, err, apperr.CodeGitHubRateLimited)
			if e.fake.Calls(github.OpCreate) != 1 || time.Since(start) != 0 {
				t.Fatalf("calls=%d elapsed=%v", e.fake.Calls(github.OpCreate), time.Since(start))
			}
		})
	})
	t.Run("応答が無ければ1回あたり1秒でタイムアウトし、使い切ったら GITHUB_TIMEOUT", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := newEnv()
			hang := github.Failure{Hang: true}
			e.fake.Script(github.OpCreate, hang, hang, hang, hang)
			e.fake.Script(github.OpGet, hang)
			start := time.Now()
			_, err := e.p.Provision(ctx, orgSpec(), e.job)
			wantCode(t, err, apperr.CodeGitHubTimeout)
			if elapsed := time.Since(start); elapsed != 5*time.Second { // 作成4回 + 最後の確認1回
				t.Fatalf("elapsed=%v", elapsed)
			}
		})
	})
	t.Run("前からある同名のリポジトリと衝突したら REPOSITORY_ALREADY_EXISTS", func(t *testing.T) {
		e := newEnv()
		e.fake.Seed("acme", "hello", t0.Add(-24*time.Hour))
		_, err := e.p.Provision(ctx, orgSpec(), e.job)
		wantCode(t, err, apperr.CodeRepositoryAlreadyExists)
	})
	t.Run("タイムアウト(実は作成済み)→ 再試行で conflict → 作成日時から「今回作った」と判断して成功", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := newEnv()
			e.fake.Script(github.OpCreate, github.Failure{ApplyFirst: true, Hang: true})
			res, err := e.p.Provision(ctx, orgSpec("go"), e.job)
			if err != nil || res.Repository.FullName != "acme/hello" || e.fake.RepositoryCount() != 1 {
				t.Fatalf("%+v %v count=%d", res, err, e.fake.RepositoryCount())
			}
			if _, topics, _ := e.fake.Repository("acme", "hello"); !slices.Equal(topics, []string{"go"}) {
				t.Fatalf("topics=%v", topics)
			}
		})
	})
	t.Run("タイムアウト → 再試行で conflict でも、前からあったリポジトリなら REPOSITORY_ALREADY_EXISTS", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := newEnv()
			e.fake.Seed("acme", "hello", t0.Add(-24*time.Hour))
			e.fake.Script(github.OpCreate, github.Failure{Hang: true})
			_, err := e.p.Provision(ctx, orgSpec(), e.job)
			wantCode(t, err, apperr.CodeRepositoryAlreadyExists)
		})
	})
	t.Run("結果が分からない失敗のまま使い切っても、最後に確かめて作られていれば成功", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			e := newEnv()
			bad := github.Failure{Err: github.HTTPError(502, "x", nil)}
			e.fake.Script(github.OpCreate, github.Failure{ApplyFirst: true, Err: github.HTTPError(502, "x", nil)}, bad, bad, bad)
			res, err := e.p.Provision(ctx, orgSpec(), e.job)
			if err != nil || res.Repository.ID == 0 {
				t.Fatalf("%+v %v", res, err)
			}
		})
	})
	t.Run("topics の設定に失敗しても成功(警告 TOPICS_NOT_APPLIED)", func(t *testing.T) {
		e := newEnv()
		e.fake.Script(github.OpTopics, github.Failure{Err: github.HTTPError(422, "Invalid topics", nil)})
		res, err := e.p.Provision(ctx, orgSpec("go"), e.job)
		if err != nil || !slices.Equal(res.Warnings, []string{provision.WarningTopicsNotApplied}) {
			t.Fatalf("%+v %v", res, err)
		}
	})
}

func TestEx11_Reconcile(t *testing.T) {
	ctx := context.Background()
	t.Run("今回の処理で作られたリポジトリがあれば成功(topics も設定し直す)", func(t *testing.T) {
		e := newEnv()
		e.fake.Seed("acme", "hello", t0.Add(30*time.Second))
		res, err := e.p.Reconcile(ctx, orgSpec("go"), e.job)
		if err != nil || res.Repository.FullName != "acme/hello" || e.fake.Calls(github.OpTopics) != 1 {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("時計のずれ(60秒)以内なら、今回の処理で作られたとみなす", func(t *testing.T) {
		e := newEnv()
		e.fake.Seed("acme", "hello", t0.Add(-59*time.Second))
		if _, err := e.p.Reconcile(ctx, orgSpec(), e.job); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("無ければ INTERRUPTED(自動で作り直さない)", func(t *testing.T) {
		e := newEnv()
		_, err := e.p.Reconcile(ctx, orgSpec(), e.job)
		wantCode(t, err, apperr.CodeInterrupted)
		if e.fake.Calls(github.OpCreate) != 0 {
			t.Fatal("作り直した")
		}
	})
	t.Run("前からあったリポジトリなら REPOSITORY_ALREADY_EXISTS", func(t *testing.T) {
		e := newEnv()
		e.fake.Seed("acme", "hello", t0.Add(-2*time.Minute))
		_, err := e.p.Reconcile(ctx, orgSpec(), e.job)
		wantCode(t, err, apperr.CodeRepositoryAlreadyExists)
	})
	t.Run("確認に失敗したら、その分類のコード", func(t *testing.T) {
		e := newEnv()
		e.fake.Script(github.OpGet, github.Failure{Err: github.HTTPError(401, "Bad credentials", nil)})
		_, err := e.p.Reconcile(ctx, orgSpec(), e.job)
		wantCode(t, err, apperr.CodeGitHubAuthFailed)
	})
}
