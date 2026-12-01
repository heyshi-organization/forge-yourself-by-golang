//forge:target internal/config

package config_test

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/rps/internal/config"
)

func env(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func badVars(t *testing.T, err error) []string {
	t.Helper()
	if err == nil {
		t.Fatal("エラーにならない")
	}
	var vars []string
	var walk func(error)
	walk = func(err error) {
		if e, ok := err.(*config.Error); ok {
			vars = append(vars, e.Var)
		}
		if j, ok := err.(interface{ Unwrap() []error }); ok {
			for _, inner := range j.Unwrap() {
				walk(inner)
			}
		}
	}
	walk(err)
	slices.Sort(vars)
	return vars
}

func TestEx07_ConfigLoad(t *testing.T) {
	t.Run("既定値(GITHUB_CLIENT=fake の場合)", func(t *testing.T) {
		c, err := config.Load(env(map[string]string{"GITHUB_CLIENT": "fake"}))
		if err != nil {
			t.Fatal(err)
		}
		if c.Host != "127.0.0.1" || c.Port != 3000 || c.AllowPublicBind || c.DBPath != "./data/app.sqlite" || c.LogLevel != slog.LevelInfo ||
			c.GitHubClient != "fake" || !c.GitHubToken.Empty() || c.GitHubTimeout != 10*time.Second || c.GitHubMaxAttempts != 4 ||
			c.ProcessingLease != 5*time.Minute || c.ShutdownTimeout != 10*time.Second {
			t.Fatalf("got %+v", c)
		}
	})
	t.Run("すべて指定", func(t *testing.T) {
		c, err := config.Load(env(map[string]string{
			"HOST": "0.0.0.0", "ALLOW_PUBLIC_BIND": "true", "PORT": "8080", "DB_PATH": ":memory:", "LOG_LEVEL": "debug",
			"GITHUB_CLIENT": "github", "GITHUB_TOKEN": "tok", "GITHUB_TIMEOUT": "2s", "GITHUB_MAX_ATTEMPTS": "1",
			"PROCESSING_LEASE": "30s", "SHUTDOWN_TIMEOUT": "1m",
		}))
		if err != nil {
			t.Fatal(err)
		}
		if c.Host != "0.0.0.0" || !c.AllowPublicBind || c.Port != 8080 || c.DBPath != ":memory:" || c.LogLevel != slog.LevelDebug ||
			c.GitHubToken.Reveal() != "tok" || c.GitHubTimeout != 2*time.Second || c.GitHubMaxAttempts != 1 ||
			c.ProcessingLease != 30*time.Second || c.ShutdownTimeout != time.Minute {
			t.Fatalf("got %+v", c)
		}
	})
	t.Run("空文字の変数は、設定されていないものとして扱う", func(t *testing.T) {
		c, err := config.Load(env(map[string]string{"GITHUB_CLIENT": "fake", "PORT": "", "HOST": ""}))
		if err != nil || c.Port != 3000 || c.Host != "127.0.0.1" {
			t.Fatalf("got %+v %v", c, err)
		}
	})
	t.Run("ループバック(127.0.0.1 / ::1 / localhost)以外は ALLOW_PUBLIC_BIND=true が必要", func(t *testing.T) {
		for _, h := range []string{"127.0.0.1", "::1", "localhost"} {
			if _, err := config.Load(env(map[string]string{"GITHUB_CLIENT": "fake", "HOST": h})); err != nil {
				t.Errorf("%s: %v", h, err)
			}
		}
		_, err := config.Load(env(map[string]string{"GITHUB_CLIENT": "fake", "HOST": "0.0.0.0"}))
		if got := badVars(t, err); !slices.Equal(got, []string{"HOST"}) {
			t.Fatalf("got %v", got)
		}
	})
	t.Run("GITHUB_CLIENT=github(既定)では GITHUB_TOKEN が必須", func(t *testing.T) {
		_, err := config.Load(env(map[string]string{}))
		if got := badVars(t, err); !slices.Equal(got, []string{"GITHUB_TOKEN"}) {
			t.Fatalf("got %v", got)
		}
	})
	t.Run("すべての問題を、*config.Error を errors.Join でまとめて返す", func(t *testing.T) {
		_, err := config.Load(env(map[string]string{
			"GITHUB_CLIENT": "octokit", "PORT": "70000", "LOG_LEVEL": "verbose", "GITHUB_TIMEOUT": "10", "GITHUB_MAX_ATTEMPTS": "0",
			"PROCESSING_LEASE": "500ms", "SHUTDOWN_TIMEOUT": "2m", "ALLOW_PUBLIC_BIND": "yes",
		}))
		want := []string{"ALLOW_PUBLIC_BIND", "GITHUB_CLIENT", "GITHUB_MAX_ATTEMPTS", "GITHUB_TIMEOUT", "LOG_LEVEL", "PORT", "PROCESSING_LEASE", "SHUTDOWN_TIMEOUT"}
		if got := badVars(t, err); !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		var ce *config.Error
		if !errors.As(err, &ce) {
			t.Fatal("errors.As で *config.Error を取り出せない")
		}
	})
	t.Run("エラーメッセージに値を含めない", func(t *testing.T) {
		_, err := config.Load(env(map[string]string{"GITHUB_CLIENT": "fake", "PORT": "secret-port-value", "HOST": "evil-host.example"}))
		if err == nil || strings.Contains(err.Error(), "secret-port-value") || strings.Contains(err.Error(), "evil-host.example") {
			t.Fatalf("値が含まれている: %v", err)
		}
	})
	t.Run("トークンは fmt で表示しても出ない(secret.String)", func(t *testing.T) {
		c, err := config.Load(env(map[string]string{"GITHUB_TOKEN": "ghp_supersecret"}))
		if err != nil {
			t.Fatal(err)
		}
		if s := fmt.Sprintf("%v %+v %#v", c, c, c); strings.Contains(s, "ghp_supersecret") {
			t.Fatalf("トークンが表示された: %s", s)
		}
	})
}
