package httpapi

import (
	"context"
	json "encoding/json/v2"
	"errors"
	"log/slog"
	"math"
	"mime"
	"net"
	"net/http"
	"strconv"
	"time"

	"example.com/rps/internal/apperr"
	"example.com/rps/internal/domain"
	"example.com/rps/internal/input"
	"example.com/rps/internal/page"
	"example.com/rps/internal/service"
	"example.com/rps/internal/store"
)

// Service は、HTTP 層が必要とするユースケースの操作(使う側で定義するインターフェース)。
// *service.Service はこれを満たす。テストではスタブに差し替える。
type Service interface {
	Submit(ctx context.Context, spec domain.RepositorySpec, idempotencyKey string) (service.SubmitResult, error)
	Get(ctx context.Context, id string) (domain.RepositoryRequest, error)
	List(ctx context.Context, f store.ListFilter) (page.Page[domain.RepositoryRequest], error)
}

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code          string              `json:"code"`
	Message       string              `json:"message"`
	CorrelationID string              `json:"correlationId"`
	RequestID     string              `json:"requestId,omitempty"`
	Details       []apperr.FieldIssue `json:"details,omitempty"`
}

// writeJSON は v を JSON にして status で返す。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.MarshalWrite(w, v) // ヘッダを送った後なので、失敗してもできることは無い
}

// @starter-begin ex08

// writeError は err を、利用者に返してよいエラーのレスポンスにする。
//   - err に *apperr.Error があれば、そのコード・RequestID・Issues(details)を返す
//   - そうでなければ(想定外のエラー) INTERNAL_ERROR
//   - HTTP ステータスは apperr.Status で決める。500 以上ならエラーログを出す(原因 err も含める)
//   - RetryAfter があれば、Retry-After ヘッダ(秒。切り上げ)を付ける
//   - correlationId には、context の相関 ID を入れる
//   - message は apperr.Message の定型文だけ。err の文字列は返さない
func writeError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	code := apperr.CodeInternal
	detail := errorDetail{CorrelationID: CorrelationID(r.Context())}
	if e, ok := errors.AsType[*apperr.Error](err); ok {
		code = e.Code
		detail.RequestID = e.RequestID
		detail.Details = e.Issues
		if e.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(e.RetryAfter.Seconds()))))
		}
	}
	if !apperr.Known(code) {
		code = apperr.CodeInternal
	}
	status := apperr.Status(code)
	if status >= 500 {
		logger.ErrorContext(r.Context(), "エラー応答", "code", code, "correlationId", detail.CorrelationID, "err", err)
	}
	detail.Code, detail.Message = string(code), apperr.Message(code)
	writeJSON(w, status, errorBody{Error: detail})
}

// NewHandler は API の http.Handler を作る。
//
//	GET  /healthz                         200 {"status":"ok"}
//	POST /v1/repository-requests          作成要求(冪等)
//	GET  /v1/repository-requests          一覧
//	GET  /v1/repository-requests/{id}     詳細
//
// それ以外のパスは 404(NOT_FOUND)、パスは合っているがメソッドが違えば 405(METHOD_NOT_ALLOWED。Allow ヘッダ付き)。
// ミドルウェアは外側から順に: 相関ID → panic の回復 → アクセスログ → セキュリティヘッダ。
func NewHandler(svc Service, logger *slog.Logger) http.Handler {
	h := &handlers{svc: svc, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/repository-requests", h.create)
	mux.HandleFunc("GET /v1/repository-requests", h.list)
	mux.HandleFunc("GET /v1/repository-requests/{id}", h.get)
	// メソッドの無いパターンは、メソッド付きのパターンに合わなかったときだけ使われる
	mux.HandleFunc("/healthz", h.methodNotAllowed("GET, HEAD"))
	mux.HandleFunc("/v1/repository-requests", h.methodNotAllowed("GET, HEAD, POST"))
	mux.HandleFunc("/v1/repository-requests/{id}", h.methodNotAllowed("GET, HEAD"))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, logger, apperr.New(apperr.CodeNotFound))
	})
	return Chain(mux,
		WithCorrelationID(newCorrelationID),
		WithRecover(logger),
		WithAccessLog(logger),
		WithSecurityHeaders(),
	)
}

type handlers struct {
	svc    Service
	logger *slog.Logger
}

func (h *handlers) methodNotAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		writeError(w, r, h.logger, apperr.New(apperr.CodeMethodNotAllowed))
	}
}

// create は POST /v1/repository-requests。
//  1. Content-Type が application/json でなければ 415
//  2. Idempotency-Key ヘッダを検証
//  3. ボディを http.MaxBytesReader で input.MaxBodyBytes に制限して読み、検証
//  4. Submit。結果が FAILED なら、保存されたエラーコードのエラー応答(RequestID 付き)
//  5. 新規なら 201 + Location、過去の結果の再送なら 200。どちらも再送なら Idempotent-Replayed: true
func (h *handlers) create(w http.ResponseWriter, r *http.Request) {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		writeError(w, r, h.logger, apperr.New(apperr.CodeUnsupportedMediaType))
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if err := input.ValidateIdempotencyKey(key); err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	spec, err := input.DecodeCreateRequest(http.MaxBytesReader(w, r.Body, input.MaxBodyBytes))
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	res, err := h.svc.Submit(r.Context(), spec, key)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	if res.Replayed {
		w.Header().Set("Idempotent-Replayed", "true")
	}
	if res.Request.Status == domain.StatusFailed && res.Request.Error != nil {
		writeError(w, r, h.logger, &apperr.Error{Code: apperr.Code(res.Request.Error.Code), RequestID: res.Request.ID})
		return
	}
	if res.Replayed {
		writeJSON(w, http.StatusOK, toResource(res.Request))
		return
	}
	w.Header().Set("Location", "/v1/repository-requests/"+res.Request.ID)
	writeJSON(w, http.StatusCreated, toResource(res.Request))
}

func (h *handlers) list(w http.ResponseWriter, r *http.Request) {
	f, err := input.ParseListQuery(r.URL.Query())
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	p, err := h.svc.List(r.Context(), f)
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	rp := page.Map(p, toResource)
	writeJSON(w, http.StatusOK, listResource{Items: rp.Items, Total: rp.Total, Limit: rp.Limit, Offset: rp.Offset})
}

func (h *handlers) get(w http.ResponseWriter, r *http.Request) {
	req, err := h.svc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, r, h.logger, err)
		return
	}
	writeJSON(w, http.StatusOK, toResource(req))
}

// NewServer は handler を返す http.Server を作る。タイムアウトを必ず設定する
// (設定しないと、ゆっくり送り続けるクライアントに接続を占有される = Slowloris 攻撃)。
//
//	ReadHeaderTimeout 5秒 / ReadTimeout 15秒 / WriteTimeout 60秒 / IdleTimeout 60秒 / MaxHeaderBytes 64KiB
func NewServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}
}

// Serve は ln で srv を動かし、ctx が終わったら graceful shutdown する。
//   - ctx が終わったら、新しい接続を受け付けるのをやめ、処理中のリクエストが終わるまで最大 shutdownTimeout 待つ
//   - 正常に止まったら nil。サーバーが起動に失敗した・shutdown が時間内に終わらなかったら、そのエラー
func Serve(ctx context.Context, srv *http.Server, ln net.Listener, shutdownTimeout time.Duration) error {
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()

	select {
	case err := <-errCh: // ctx が終わる前にサーバーが止まった(異常)
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// @starter-else
//| // TODO(ex08): docs/exercises/08-http-api.md の仕様に従って実装する。
//|
//| // writeError は err を、利用者に返してよいエラーのレスポンスにする。仕様は課題文を参照。
//| func writeError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
//| 	panic(notimpl.Ex("08"))
//| }
//|
//| // NewHandler は API の http.Handler を作る。
//| //
//| //	GET  /healthz                         200 {"status":"ok"}
//| //	POST /v1/repository-requests          作成要求(冪等)
//| //	GET  /v1/repository-requests          一覧
//| //	GET  /v1/repository-requests/{id}     詳細
//| //
//| // それ以外のパスは 404(NOT_FOUND)、パスは合っているがメソッドが違えば 405(METHOD_NOT_ALLOWED。Allow ヘッダ付き)。
//| // ミドルウェアは外側から順に: 相関ID → panic の回復 → アクセスログ → セキュリティヘッダ。
//| func NewHandler(svc Service, logger *slog.Logger) http.Handler {
//| 	panic(notimpl.Ex("08"))
//| }
//|
//| // NewServer は handler を返す http.Server を作る。タイムアウトを必ず設定する。
//| //
//| //	ReadHeaderTimeout 5秒 / ReadTimeout 15秒 / WriteTimeout 60秒 / IdleTimeout 60秒 / MaxHeaderBytes 64KiB
//| func NewServer(addr string, handler http.Handler) *http.Server {
//| 	panic(notimpl.Ex("08"))
//| }
//|
//| // Serve は ln で srv を動かし、ctx が終わったら graceful shutdown する。
//| //   - ctx が終わったら、新しい接続を受け付けるのをやめ、処理中のリクエストが終わるまで最大 shutdownTimeout 待つ
//| //   - 正常に止まったら nil。サーバーが起動に失敗した・shutdown が時間内に終わらなかったら、そのエラー
//| func Serve(ctx context.Context, srv *http.Server, ln net.Listener, shutdownTimeout time.Duration) error {
//| 	panic(notimpl.Ex("08"))
//| }
// @starter-end
