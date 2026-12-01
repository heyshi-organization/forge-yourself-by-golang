package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"example.com/rps/internal/input"
)

// Middleware は http.Handler を包んで、前後に処理を足す。
type Middleware func(http.Handler) http.Handler

// Chain は、mws を外側から順に h に被せる。Chain(h, a, b) は a(b(h)) になる。
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// correlationKey は context に相関 ID を入れるときのキー。
// 他のパッケージのキーとぶつからないように、公開しない専用の型にする。
type correlationKey struct{}

// CorrelationID は ctx に入っている相関 ID を返す(無ければ "")。
func CorrelationID(ctx context.Context) string {
	id, _ := ctx.Value(correlationKey{}).(string)
	return id
}

// statusRecorder は、書き込まれたステータスとバイト数を記録する ResponseWriter。
// http.ResponseWriter を「埋め込む」ので、上書きしていないメソッド(Header など)はそのまま使える。
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// Unwrap は元の ResponseWriter を返す(http.ResponseController が使う)。
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// @starter-begin ex08

// WithCorrelationID は相関 ID を決めて、context とレスポンスヘッダ X-Correlation-Id に入れる。
// リクエストの X-Correlation-Id が input.ValidCorrelationID を満たせばそれを使い、そうでなければ新しく作る(newID)。
func WithCorrelationID(newID func() string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get("X-Correlation-Id")
			if !input.ValidCorrelationID(id) {
				id = newID()
			}
			w.Header().Set("X-Correlation-Id", id)
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), correlationKey{}, id)))
		})
	}
}

// WithRecover は、ハンドラの panic を回復して、ログを出し、500(INTERNAL_ERROR)を返す。
// ただし http.ErrAbortHandler の panic は、net/http に任せる(もう一度 panic する)。
func WithRecover(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				v := recover()
				if v == nil {
					return
				}
				if err, ok := v.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(v)
				}
				writeError(w, r, logger, fmt.Errorf("ハンドラが panic しました: %v", v))
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// WithAccessLog は、1リクエストごとにアクセスログを1行出す。
// 出すもの: method, path(クエリ文字列は含めない), status, bytes, duration, correlationId
func WithAccessLog(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			rec := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)
			logger.LogAttrs(r.Context(), slog.LevelInfo, "HTTP リクエスト",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rec.status),
				slog.Int("bytes", rec.bytes),
				slog.Duration("duration", time.Since(started)),
				slog.String("correlationId", CorrelationID(r.Context())),
			)
		})
	}
}

// WithSecurityHeaders は、すべてのレスポンスに Cache-Control: no-store と X-Content-Type-Options: nosniff を付ける。
func WithSecurityHeaders() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			next.ServeHTTP(w, r)
		})
	}
}

// @starter-else
//| // TODO(ex08): ミドルウェアを実装する(docs/exercises/08-http-api.md)。
//|
//| // WithCorrelationID は相関 ID を決めて、context とレスポンスヘッダ X-Correlation-Id に入れる。
//| // リクエストの X-Correlation-Id が input.ValidCorrelationID を満たせばそれを使い、そうでなければ新しく作る(newID)。
//| func WithCorrelationID(newID func() string) Middleware {
//| 	panic(notimpl.Ex("08"))
//| }
//|
//| // WithRecover は、ハンドラの panic を回復して、ログを出し、500(INTERNAL_ERROR)を返す。
//| // ただし http.ErrAbortHandler の panic は、net/http に任せる(もう一度 panic する)。
//| func WithRecover(logger *slog.Logger) Middleware {
//| 	panic(notimpl.Ex("08"))
//| }
//|
//| // WithAccessLog は、1リクエストごとにアクセスログを1行出す。
//| // 出すもの: method, path(クエリ文字列は含めない), status, bytes, duration, correlationId
//| func WithAccessLog(logger *slog.Logger) Middleware {
//| 	panic(notimpl.Ex("08"))
//| }
//|
//| // WithSecurityHeaders は、すべてのレスポンスに Cache-Control: no-store と X-Content-Type-Options: nosniff を付ける。
//| func WithSecurityHeaders() Middleware {
//| 	panic(notimpl.Ex("08"))
//| }
// @starter-end

// newCorrelationID は既定の相関 ID(UUID v4)を作る。
func newCorrelationID() string { return uuid.NewV4().String() }
