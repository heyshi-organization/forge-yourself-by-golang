//forge:target internal/github

package github_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"testing"
	"time"

	gh "github.com/google/go-github/v93/github"

	"example.com/rps/internal/apperr"
	"example.com/rps/internal/github"
	"example.com/rps/internal/retry"
)

var now = time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)

func TestEx11_Classify(t *testing.T) {
	dnsErr := &url.Error{Op: "Post", URL: "https://api.github.com", Err: &net.DNSError{Err: "no such host", Name: "api.github.com"}}
	retryAfter := 45 * time.Second
	cases := []struct {
		name       string
		err        error
		kind       github.Kind
		status     int
		retryAfter time.Duration
	}{
		{"401 は auth", github.HTTPError(401, "Bad credentials", nil), github.KindAuth, 401, 0},
		{"403 は permission", github.HTTPError(403, "Resource not accessible by integration", nil), github.KindPermission, 403, 0},
		{"403 + X-RateLimit-Remaining: 0 は rate_limit(X-RateLimit-Reset から待ち時間)", github.HTTPError(403, "forbidden",
			map[string]string{"X-RateLimit-Remaining": "0", "X-RateLimit-Reset": fmt.Sprint(now.Add(90 * time.Second).Unix())}), github.KindRateLimit, 403, 90 * time.Second},
		{"403 + Retry-After は rate_limit(秒)", github.HTTPError(403, "secondary", map[string]string{"Retry-After": "30"}), github.KindRateLimit, 403, 30 * time.Second},
		{"403 でメッセージに rate limit を含めば rate_limit", github.HTTPError(403, "You have exceeded a secondary rate limit", nil), github.KindRateLimit, 403, 0},
		{"429 は rate_limit", github.HTTPError(429, "Too Many Requests", map[string]string{"Retry-After": "5"}), github.KindRateLimit, 429, 5 * time.Second},
		{"*gh.RateLimitError は rate_limit(解除時刻までの時間)", github.RateLimitError(now.Add(2 * time.Minute)), github.KindRateLimit, 403, 2 * time.Minute},
		{"解除時刻が過去なら待ち時間は 0", github.RateLimitError(now.Add(-time.Minute)), github.KindRateLimit, 403, 0},
		{"*gh.AbuseRateLimitError は rate_limit(RetryAfter)", &gh.AbuseRateLimitError{Message: "abuse", RetryAfter: &retryAfter}, github.KindRateLimit, 0, 45 * time.Second},
		{"404 は not_found", github.HTTPError(404, "Not Found", nil), github.KindNotFound, 404, 0},
		{"422 + already exists は conflict", github.HTTPError(422, "Repository creation failed.", nil, "name already exists on this account"), github.KindConflict, 422, 0},
		{"422 のそれ以外は rejected", github.HTTPError(422, "Validation Failed", nil, "description control characters are not allowed"), github.KindRejected, 422, 0},
		{"400 は rejected", github.HTTPError(400, "Problems parsing JSON", nil), github.KindRejected, 400, 0},
		{"500 は unavailable", github.HTTPError(500, "Server Error", nil), github.KindUnavailable, 500, 0},
		{"503 は unavailable", github.HTTPError(503, "Service Unavailable", nil), github.KindUnavailable, 503, 0},
		{"接続エラー(net.Error)は network", dnsErr, github.KindNetwork, 0, 0},
		{"retry.ErrTimeout は timeout", fmt.Errorf("x: %w", &retry.TimeoutError{Op: "op", After: time.Second}), github.KindTimeout, 0, 0},
		{"context.DeadlineExceeded は timeout", fmt.Errorf("Post: %w", context.DeadlineExceeded), github.KindTimeout, 0, 0},
		{"分類できないものは unknown", io.ErrUnexpectedEOF, github.KindUnknown, 0, 0},
		{"Response が nil の ErrorResponse でも panic しない(unknown)", &gh.ErrorResponse{Message: "?"}, github.KindUnknown, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := github.Classify(c.err, now)
			if got == nil || got.Kind != c.kind || got.Status != c.status || got.RetryAfter != c.retryAfter {
				t.Fatalf("got %+v, want kind=%s status=%d retryAfter=%v", got, c.kind, c.status, c.retryAfter)
			}
			if !errors.Is(got, c.err) && got.Err != c.err {
				t.Fatal("元のエラーを Err に持っていない")
			}
		})
	}
	t.Run("nil は nil", func(t *testing.T) {
		if github.Classify(nil, now) != nil {
			t.Fatal("nil でない")
		}
	})
	t.Run("既に *APIError なら(ラップされていても)そのまま返す", func(t *testing.T) {
		orig := &github.APIError{Kind: github.KindConflict}
		if github.Classify(fmt.Errorf("x: %w", orig), now) != orig {
			t.Fatal("別の値になった")
		}
	})
}

func TestEx11_RetryableAndHint(t *testing.T) {
	retryable := map[github.Kind]bool{github.KindRateLimit: true, github.KindUnavailable: true, github.KindNetwork: true, github.KindTimeout: true}
	for k := github.KindUnknown; k <= github.KindTimeout; k++ {
		err := fmt.Errorf("wrapped: %w", &github.APIError{Kind: k})
		if got := github.Retryable(err); got != retryable[k] {
			t.Errorf("Retryable(%s) = %v", k, got)
		}
	}
	if github.Retryable(io.EOF) {
		t.Error("*APIError でなければ false")
	}
	if d, ok := github.DelayHint(&github.APIError{Kind: github.KindRateLimit, RetryAfter: 3 * time.Second}); !ok || d != 3*time.Second {
		t.Errorf("DelayHint: %v %v", d, ok)
	}
	if _, ok := github.DelayHint(&github.APIError{Kind: github.KindRateLimit}); ok {
		t.Error("RetryAfter が 0 ならヒントなし")
	}
	if _, ok := github.DelayHint(io.EOF); ok {
		t.Error("*APIError でなければヒントなし")
	}
}

func TestEx11_ToCode(t *testing.T) {
	want := map[github.Kind]apperr.Code{
		github.KindAuth: apperr.CodeGitHubAuthFailed, github.KindPermission: apperr.CodeGitHubPermissionDenied,
		github.KindRateLimit: apperr.CodeGitHubRateLimited, github.KindConflict: apperr.CodeRepositoryAlreadyExists,
		github.KindRejected: apperr.CodeGitHubRejected, github.KindNotFound: apperr.CodeGitHubRejected,
		github.KindUnavailable: apperr.CodeGitHubUnavailable, github.KindNetwork: apperr.CodeGitHubUnavailable,
		github.KindTimeout: apperr.CodeGitHubTimeout, github.KindUnknown: apperr.CodeInternal,
	}
	for k, code := range want {
		if got := github.ToCode(k); got != code {
			t.Errorf("ToCode(%s) = %s, want %s", k, got, code)
		}
	}
}
