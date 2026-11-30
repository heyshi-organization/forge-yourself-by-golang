package httpapi

import (
	"context"
	json "encoding/json/v2"
	"log/slog"
	"net"
	"net/http"
	"time"

	"example.com/rps/internal/apperr"
	"example.com/rps/internal/domain"
	"example.com/rps/internal/notimpl"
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

// TODO(ex08): docs/exercises/08-http-api.md の仕様に従って実装する。

// writeError は err を、利用者に返してよいエラーのレスポンスにする。仕様は課題文を参照。
func writeError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	panic(notimpl.Ex("08"))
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
	panic(notimpl.Ex("08"))
}

// NewServer は handler を返す http.Server を作る。タイムアウトを必ず設定する。
//
//	ReadHeaderTimeout 5秒 / ReadTimeout 15秒 / WriteTimeout 60秒 / IdleTimeout 60秒 / MaxHeaderBytes 64KiB
func NewServer(addr string, handler http.Handler) *http.Server {
	panic(notimpl.Ex("08"))
}

// Serve は ln で srv を動かし、ctx が終わったら graceful shutdown する。
//   - ctx が終わったら、新しい接続を受け付けるのをやめ、処理中のリクエストが終わるまで最大 shutdownTimeout 待つ
//   - 正常に止まったら nil。サーバーが起動に失敗した・shutdown が時間内に終わらなかったら、そのエラー
func Serve(ctx context.Context, srv *http.Server, ln net.Listener, shutdownTimeout time.Duration) error {
	panic(notimpl.Ex("08"))
}
