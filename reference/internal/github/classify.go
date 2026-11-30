package github

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	gh "github.com/google/go-github/v93/github"

	"example.com/rps/internal/apperr"
	"example.com/rps/internal/retry"
)

// @starter-begin ex11

// Classify は、Client が返した「生の」エラーを *APIError に分類する。
// now は、レート制限の解除時刻から待ち時間を計算するために使う。
// err が nil なら nil。どんなエラーでも panic せず、必ず *APIError を返すこと。
//
// 分類表は docs/exercises/11-external-api-and-logging.md を参照。
func Classify(err error, now time.Time) *APIError {
	if err == nil {
		return nil
	}
	if e, ok := errors.AsType[*APIError](err); ok {
		return e
	}
	if errors.Is(err, retry.ErrTimeout) || errors.Is(err, context.DeadlineExceeded) {
		return &APIError{Kind: KindTimeout, Err: err}
	}
	if e, ok := errors.AsType[*gh.RateLimitError](err); ok {
		return &APIError{Kind: KindRateLimit, Status: statusOf(e.Response), RetryAfter: until(e.Rate.Reset.Time, now), Err: err}
	}
	if e, ok := errors.AsType[*gh.AbuseRateLimitError](err); ok {
		var wait time.Duration
		if e.RetryAfter != nil {
			wait = max(*e.RetryAfter, 0)
		}
		return &APIError{Kind: KindRateLimit, Status: statusOf(e.Response), RetryAfter: wait, Err: err}
	}
	if e, ok := errors.AsType[*gh.ErrorResponse](err); ok && e.Response != nil {
		return classifyResponse(e, now, err)
	}
	if _, ok := errors.AsType[net.Error](err); ok {
		return &APIError{Kind: KindNetwork, Err: err}
	}
	return &APIError{Kind: KindUnknown, Err: err}
}

func classifyResponse(e *gh.ErrorResponse, now time.Time, err error) *APIError {
	status := e.Response.StatusCode
	switch {
	case status == http.StatusUnauthorized:
		return &APIError{Kind: KindAuth, Status: status, Err: err}
	case status == http.StatusForbidden || status == http.StatusTooManyRequests:
		h := e.Response.Header
		rateLimited := status == http.StatusTooManyRequests || h.Get("Retry-After") != "" ||
			h.Get("X-RateLimit-Remaining") == "0" || strings.Contains(strings.ToLower(e.Message), "rate limit")
		if rateLimited {
			return &APIError{Kind: KindRateLimit, Status: status, RetryAfter: retryAfter(h, now), Err: err}
		}
		return &APIError{Kind: KindPermission, Status: status, Err: err}
	case status == http.StatusNotFound:
		return &APIError{Kind: KindNotFound, Status: status, Err: err}
	case status == http.StatusUnprocessableEntity:
		for _, d := range e.Errors {
			if strings.Contains(strings.ToLower(d.Message), "already exists") {
				return &APIError{Kind: KindConflict, Status: status, Err: err}
			}
		}
		return &APIError{Kind: KindRejected, Status: status, Err: err}
	case status >= 500:
		return &APIError{Kind: KindUnavailable, Status: status, Err: err}
	case status >= 400:
		return &APIError{Kind: KindRejected, Status: status, Err: err}
	default:
		return &APIError{Kind: KindUnknown, Status: status, Err: err}
	}
}

// retryAfter は、Retry-After(秒)か X-RateLimit-Reset(UNIX 時刻・秒)から待ち時間を読む。分からなければ 0。
func retryAfter(h http.Header, now time.Time) time.Duration {
	if secs, err := strconv.Atoi(h.Get("Retry-After")); err == nil && secs >= 0 {
		return time.Duration(secs) * time.Second
	}
	if reset, err := strconv.ParseInt(h.Get("X-RateLimit-Reset"), 10, 64); err == nil {
		return until(time.Unix(reset, 0), now)
	}
	return 0
}

func until(t, now time.Time) time.Duration { return max(t.Sub(now), 0) }

func statusOf(r *http.Response) int {
	if r == nil {
		return 0
	}
	return r.StatusCode
}

// Retryable は、再試行してよい失敗かを返す。
// レート制限・一時的な障害・接続エラー・タイムアウトだけを再試行する。
// 入力や権限の問題は、何度やっても結果は変わらないので再試行しない。*APIError でなければ false。
func Retryable(err error) bool {
	e, ok := errors.AsType[*APIError](err)
	if !ok {
		return false
	}
	switch e.Kind {
	case KindRateLimit, KindUnavailable, KindNetwork, KindTimeout:
		return true
	default:
		return false
	}
}

// DelayHint は、*APIError に待ち時間の指示(RetryAfter > 0)があれば、それと true を返す。
func DelayHint(err error) (time.Duration, bool) {
	if e, ok := errors.AsType[*APIError](err); ok && e.RetryAfter > 0 {
		return e.RetryAfter, true
	}
	return 0, false
}

// ToCode は、失敗の種類を利用者に返すエラーコードに対応づける。
func ToCode(k Kind) apperr.Code {
	switch k {
	case KindAuth:
		return apperr.CodeGitHubAuthFailed
	case KindPermission:
		return apperr.CodeGitHubPermissionDenied
	case KindRateLimit:
		return apperr.CodeGitHubRateLimited
	case KindConflict:
		return apperr.CodeRepositoryAlreadyExists
	case KindRejected, KindNotFound:
		return apperr.CodeGitHubRejected
	case KindUnavailable, KindNetwork:
		return apperr.CodeGitHubUnavailable
	case KindTimeout:
		return apperr.CodeGitHubTimeout
	default:
		return apperr.CodeInternal
	}
}

// @starter-else
//| // TODO(ex11): docs/exercises/11-external-api-and-logging.md の分類表に従って実装する。
//|
//| // Classify は、Client が返した「生の」エラーを *APIError に分類する。
//| // now は、レート制限の解除時刻から待ち時間を計算するために使う。
//| // err が nil なら nil。どんなエラーでも panic せず、必ず *APIError を返すこと。
//| func Classify(err error, now time.Time) *APIError {
//| 	panic(notimpl.Ex("11"))
//| }
//|
//| // Retryable は、再試行してよい失敗かを返す。
//| // レート制限・一時的な障害・接続エラー・タイムアウトだけを再試行する。*APIError でなければ false。
//| func Retryable(err error) bool {
//| 	panic(notimpl.Ex("11"))
//| }
//|
//| // DelayHint は、*APIError に待ち時間の指示(RetryAfter > 0)があれば、それと true を返す。
//| func DelayHint(err error) (time.Duration, bool) {
//| 	panic(notimpl.Ex("11"))
//| }
//|
//| // ToCode は、失敗の種類を利用者に返すエラーコードに対応づける。
//| func ToCode(k Kind) apperr.Code {
//| 	panic(notimpl.Ex("11"))
//| }
// @starter-end
