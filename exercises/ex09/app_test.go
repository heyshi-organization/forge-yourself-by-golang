//forge:target internal/app

package app_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/rps/internal/app"
	"example.com/rps/internal/clock"
	"example.com/rps/internal/config"
	"example.com/rps/internal/domain"
	"example.com/rps/internal/github"
	"example.com/rps/internal/logging"
	"example.com/rps/internal/store"
)

func fakeConfig() config.Config {
	return config.Config{
		Host: "127.0.0.1", DBPath: ":memory:", GitHubClient: config.GitHubClientFake,
		GitHubTimeout: time.Second, GitHubMaxAttempts: 2, ProcessingLease: time.Minute, ShutdownTimeout: time.Second,
	}
}

func TestEx09_Build(t *testing.T) {
	ctx := context.Background()
	t.Run("GITHUB_CLIENT=fake・DB_PATH=:memory: で組み立て、HTTP で応答できる", func(t *testing.T) {
		a, err := app.Build(ctx, fakeConfig(), logging.Discard(), app.Overrides{})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		srv := httptest.NewServer(a.Handler)
		defer srv.Close()
		for _, path := range []string{"/healthz", "/v1/repository-requests"} {
			resp, err := http.Get(srv.URL + path)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("%s: status=%d %s", path, resp.StatusCode, body)
			}
			if path != "/healthz" && !strings.Contains(string(body), `"total":0`) {
				t.Fatalf("%s: %s", path, body)
			}
		}
	})
	t.Run("Overrides で Store を差し替えられる(差し替えた Store の内容が API で見える)", func(t *testing.T) {
		c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
		st := store.NewMemory()
		a, err := app.Build(ctx, fakeConfig(), logging.Discard(), app.Overrides{GitHub: github.NewFake("someone", c), Store: st, Clock: c})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		_, _, err = st.CreateOrGet(ctx, store.NewRequest{ID: "r1", IdempotencyKey: "key-0001", RequestHash: "h",
			Spec: domain.RepositorySpec{Owner: "acme", OwnerType: domain.OwnerOrganization, Name: "x", Visibility: domain.VisibilityPrivate, Topics: []string{}}, Now: c.Now()})
		if err != nil {
			t.Fatal(err)
		}
		srv := httptest.NewServer(a.Handler)
		defer srv.Close()
		resp, err := http.Get(srv.URL + "/v1/repository-requests/r1")
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"createdAt":"2026-01-01T00:00:00.000Z"`) {
			t.Fatalf("status=%d %s", resp.StatusCode, body)
		}
	})
	t.Run("DB_PATH のディレクトリが無ければ作る(SQLite。課題12の後で通る)", func(t *testing.T) {
		t.Skip("課題12(SQLite)の後で、自分で確かめる: DB_PATH=./data/x.sqlite で起動できること")
	})
}
