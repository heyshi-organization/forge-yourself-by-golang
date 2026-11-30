//forge:target internal/domain

// 課題01の受け入れテスト。テスト名(t.Run の文字列)が受け入れ条件。
package domain_test

import (
	"errors"
	"testing"
	"time"

	"example.com/rps/internal/domain"
)

func TestEx01_RequestStatus(t *testing.T) {
	t.Run("定義済みの4つの状態は Valid", func(t *testing.T) {
		for _, s := range domain.AllStatuses {
			if !s.Valid() {
				t.Errorf("%q が Valid でない", s)
			}
		}
	})
	t.Run("未知の値・小文字・空文字は Valid でない", func(t *testing.T) {
		for _, s := range []domain.RequestStatus{"", "pending", "DONE", " PENDING"} {
			if s.Valid() {
				t.Errorf("%q が Valid になっている", s)
			}
		}
	})
	t.Run("ParseRequestStatus は既知の値を変換し、未知の値はエラー", func(t *testing.T) {
		got, err := domain.ParseRequestStatus("SUCCEEDED")
		if err != nil || got != domain.StatusSucceeded {
			t.Fatalf("got %q, %v", got, err)
		}
		if _, err := domain.ParseRequestStatus("succeeded"); err == nil {
			t.Fatal("未知の値でエラーにならない")
		}
	})
}

func TestEx01_VisibilityAndOwnerType(t *testing.T) {
	cases := []struct {
		name string
		got  bool
		want bool
	}{
		{"public", domain.Visibility("public").Valid(), true},
		{"private", domain.Visibility("private").Valid(), true},
		{"internal は不可", domain.Visibility("internal").Valid(), false},
		{"Public(大文字)は不可", domain.Visibility("Public").Valid(), false},
		{"user", domain.OwnerType("user").Valid(), true},
		{"organization", domain.OwnerType("organization").Valid(), true},
		{"org は不可", domain.OwnerType("org").Valid(), false},
		{"空は不可", domain.OwnerType("").Valid(), false},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, c.got, c.want)
		}
	}
}

func TestEx01_StateMachine(t *testing.T) {
	allowed := map[[2]domain.RequestStatus]bool{
		{domain.StatusPending, domain.StatusProcessing}:   true,
		{domain.StatusProcessing, domain.StatusSucceeded}: true,
		{domain.StatusProcessing, domain.StatusFailed}:    true,
	}
	t.Run("許される遷移は PENDING→PROCESSING、PROCESSING→SUCCEEDED / FAILED の3つだけ", func(t *testing.T) {
		for _, from := range domain.AllStatuses {
			for _, to := range domain.AllStatuses {
				want := allowed[[2]domain.RequestStatus{from, to}]
				if got := domain.CanTransition(from, to); got != want {
					t.Errorf("CanTransition(%s, %s) = %v, want %v", from, to, got, want)
				}
			}
		}
	})
	t.Run("未知の状態からは遷移できない", func(t *testing.T) {
		if domain.CanTransition("UNKNOWN", domain.StatusProcessing) {
			t.Error("未知の状態から遷移できてしまう")
		}
	})
	t.Run("終端状態は SUCCEEDED と FAILED だけ(未知の状態は終端でない)", func(t *testing.T) {
		want := map[domain.RequestStatus]bool{domain.StatusSucceeded: true, domain.StatusFailed: true}
		for _, s := range append(domain.AllStatuses, "UNKNOWN") {
			if got := domain.IsTerminal(s); got != want[s] {
				t.Errorf("IsTerminal(%s) = %v", s, got)
			}
		}
	})
	t.Run("CheckTransition は許される遷移で nil、不正な遷移で *InvalidTransitionError(From と To つき)", func(t *testing.T) {
		if err := domain.CheckTransition(domain.StatusPending, domain.StatusProcessing); err != nil {
			t.Fatalf("許される遷移でエラー: %v", err)
		}
		err := domain.CheckTransition(domain.StatusSucceeded, domain.StatusFailed)
		var invalid *domain.InvalidTransitionError
		if !errors.As(err, &invalid) {
			t.Fatalf("*InvalidTransitionError でない: %#v", err)
		}
		if invalid.From != domain.StatusSucceeded || invalid.To != domain.StatusFailed {
			t.Fatalf("From / To が違う: %+v", invalid)
		}
	})
}

func TestEx01_RequestValidate(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	repo := &domain.GitHubRepository{ID: 1, FullName: "acme/x"}
	rerr := &domain.RequestError{Code: "X", Message: "m"}
	cases := []struct {
		name  string
		r     domain.RepositoryRequest
		valid bool
	}{
		{"PENDING: 何も持たない", domain.RepositoryRequest{Status: domain.StatusPending}, true},
		{"PENDING: StartedAt を持つのは不正", domain.RepositoryRequest{Status: domain.StatusPending, StartedAt: &now}, false},
		{"PROCESSING: StartedAt を持つ", domain.RepositoryRequest{Status: domain.StatusProcessing, StartedAt: &now}, true},
		{"PROCESSING: StartedAt が無いのは不正", domain.RepositoryRequest{Status: domain.StatusProcessing}, false},
		{"PROCESSING: Repository を持つのは不正", domain.RepositoryRequest{Status: domain.StatusProcessing, StartedAt: &now, Repository: repo}, false},
		{"SUCCEEDED: StartedAt・FinishedAt・Repository を持つ", domain.RepositoryRequest{Status: domain.StatusSucceeded, StartedAt: &now, FinishedAt: &now, Repository: repo}, true},
		{"SUCCEEDED: Repository が無いのは不正", domain.RepositoryRequest{Status: domain.StatusSucceeded, StartedAt: &now, FinishedAt: &now}, false},
		{"SUCCEEDED: Error を持つのは不正", domain.RepositoryRequest{Status: domain.StatusSucceeded, StartedAt: &now, FinishedAt: &now, Repository: repo, Error: rerr}, false},
		{"FAILED: StartedAt・FinishedAt・Error を持つ", domain.RepositoryRequest{Status: domain.StatusFailed, StartedAt: &now, FinishedAt: &now, Error: rerr}, true},
		{"FAILED: FinishedAt が無いのは不正", domain.RepositoryRequest{Status: domain.StatusFailed, StartedAt: &now, Error: rerr}, false},
		{"FAILED: Repository を持つのは不正", domain.RepositoryRequest{Status: domain.StatusFailed, StartedAt: &now, FinishedAt: &now, Error: rerr, Repository: repo}, false},
		{"未知の状態は不正", domain.RepositoryRequest{Status: "UNKNOWN"}, false},
		{"ゼロ値(状態が空)は不正", domain.RepositoryRequest{}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.r.Validate()
			if c.valid && err != nil {
				t.Fatalf("正しいのにエラー: %v", err)
			}
			if !c.valid && !errors.Is(err, domain.ErrInvalidRequest) {
				t.Fatalf("ErrInvalidRequest をラップしたエラーでない: %v", err)
			}
		})
	}
}
