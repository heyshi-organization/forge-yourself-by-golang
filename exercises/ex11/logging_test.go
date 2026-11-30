//forge:target internal/logging

package logging_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"example.com/rps/internal/logging"
)

func TestEx11_RedactString(t *testing.T) {
	cases := map[string]string{
		"token ghp_abcdefghijklmnopqrstuvwxyz0123 used":       "token [REDACTED] used",
		"github_pat_11ABCDEFG0123456789_abcdefghijklmnop end": "[REDACTED] end",
		"Authorization: Bearer abc.def.ghi-123456":            "Authorization: [REDACTED]",
		"header token 0123456789abcdef":                       "header [REDACTED]",
		"clone https://user:p4ssw0rd@github.com/acme/x.git":   "clone https://[REDACTED]@github.com/acme/x.git",
		"短い ghp_short は対象外":                                   "短い ghp_short は対象外",
		"普通の文章はそのまま":                                          "普通の文章はそのまま",
	}
	for in, want := range cases {
		if got := logging.RedactString(in); got != want {
			t.Errorf("RedactString(%q)\n got  %q\n want %q", in, got, want)
		}
	}
}

func logJSON(t *testing.T, f func(*slog.Logger)) string {
	t.Helper()
	var buf bytes.Buffer
	f(logging.New(&buf, slog.LevelDebug))
	return buf.String()
}

func TestEx11_ReplaceAttr(t *testing.T) {
	const secret = "ghp_abcdefghijklmnopqrstuvwxyz0123"
	t.Run("キーの名前が秘密情報らしければ、値を隠す(大文字・小文字は区別しない)", func(t *testing.T) {
		out := logJSON(t, func(l *slog.Logger) {
			l.Info("x", "token", "plain", "Authorization", "Basic abc", "dbPassword", "hunter2", "api_key", "k", "owner", "acme")
		})
		for _, leaked := range []string{"plain", "Basic abc", "hunter2", `"k"`} {
			if strings.Contains(out, leaked) {
				t.Errorf("%q が出ている: %s", leaked, out)
			}
		}
		if !strings.Contains(out, `"owner":"acme"`) {
			t.Errorf("関係ない値まで隠している: %s", out)
		}
	})
	t.Run("文字列の値の中の秘密情報を隠す", func(t *testing.T) {
		out := logJSON(t, func(l *slog.Logger) { l.Info("x", "detail", "used "+secret) })
		if strings.Contains(out, secret) || !strings.Contains(out, "used [REDACTED]") {
			t.Fatalf("%s", out)
		}
	})
	t.Run("error の値は、メッセージの中の秘密情報を隠した文字列にする", func(t *testing.T) {
		err := fmt.Errorf("GitHub: %w", errors.New("401 with token "+secret))
		out := logJSON(t, func(l *slog.Logger) { l.Error("x", "err", err) })
		if strings.Contains(out, secret) || !strings.Contains(out, "401 with") {
			t.Fatalf("%s", out)
		}
	})
	t.Run("グループの中の属性も隠す", func(t *testing.T) {
		out := logJSON(t, func(l *slog.Logger) {
			l.Info("x", slog.Group("request", slog.String("authorization", "Bearer xyz12345678"), slog.String("path", "/v1")))
		})
		if strings.Contains(out, "xyz12345678") || !strings.Contains(out, `"path":"/v1"`) {
			t.Fatalf("%s", out)
		}
	})
	t.Run("logger.With で付けた属性も隠す", func(t *testing.T) {
		out := logJSON(t, func(l *slog.Logger) { l.With("secret", "s3cr3t").Info("x") })
		if strings.Contains(out, "s3cr3t") {
			t.Fatalf("%s", out)
		}
	})
}
