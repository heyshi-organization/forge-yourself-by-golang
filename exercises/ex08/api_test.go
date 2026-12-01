//forge:target internal/httpapi

package httpapi_test

import (
	"bytes"
	"context"
	json "encoding/json/v2"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/rps/internal/apperr"
	"example.com/rps/internal/domain"
	"example.com/rps/internal/httpapi"
	"example.com/rps/internal/page"
	"example.com/rps/internal/service"
	"example.com/rps/internal/store"
)

// stubService は httpapi.Service のスタブ。呼ばれた引数を記録し、決めておいた結果を返す。
type stubService struct {
	mu         sync.Mutex
	submitSpec domain.RepositorySpec
	submitKey  string
	submits    int
	submit     func() (service.SubmitResult, error)
	getID      string
	get        func() (domain.RepositoryRequest, error)
	listFilter store.ListFilter
	list       func() (page.Page[domain.RepositoryRequest], error)
}

func (s *stubService) Submit(_ context.Context, spec domain.RepositorySpec, key string) (service.SubmitResult, error) {
	s.mu.Lock()
	s.submitSpec, s.submitKey = spec, key
	s.submits++
	s.mu.Unlock()
	return s.submit()
}

func (s *stubService) Get(_ context.Context, id string) (domain.RepositoryRequest, error) {
	s.getID = id
	return s.get()
}

func (s *stubService) List(_ context.Context, f store.ListFilter) (page.Page[domain.RepositoryRequest], error) {
	s.listFilter = f
	return s.list()
}

var t0 = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func succeeded(id string) domain.RepositoryRequest {
	return domain.RepositoryRequest{
		ID: id, Status: domain.StatusSucceeded, IdempotencyKey: "secret-key-1", RequestHash: "hash",
		Spec:      domain.RepositorySpec{Owner: "acme", OwnerType: domain.OwnerOrganization, Name: "hello", Visibility: domain.VisibilityPrivate, Topics: []string{}},
		CreatedAt: t0, UpdatedAt: t0, StartedAt: &t0, FinishedAt: &t0,
		Repository: &domain.GitHubRepository{ID: 7, FullName: "acme/hello", HTMLURL: "https://github.com/acme/hello", CreatedAt: t0},
	}
}

type harness struct {
	svc    *stubService
	h      http.Handler
	logBuf *bytes.Buffer
}

func newHarness() *harness {
	svc := &stubService{
		submit: func() (service.SubmitResult, error) { return service.SubmitResult{Request: succeeded("r1")}, nil },
		get:    func() (domain.RepositoryRequest, error) { return succeeded("r1"), nil },
		list: func() (page.Page[domain.RepositoryRequest], error) {
			return page.Page[domain.RepositoryRequest]{Items: []domain.RepositoryRequest{succeeded("r1")}, Total: 1, Limit: 20}, nil
		},
	}
	buf := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(&syncWriter{w: buf}, nil))
	return &harness{svc: svc, h: httpapi.NewHandler(svc, logger), logBuf: buf}
}

type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

func (h *harness) do(method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.h.ServeHTTP(rec, req)
	return rec
}

func (h *harness) post(body string, headers map[string]string) *httptest.ResponseRecorder {
	all := map[string]string{"Content-Type": "application/json", "Idempotency-Key": "key-00000001"}
	for k, v := range headers {
		all[k] = v
	}
	return h.do(http.MethodPost, "/v1/repository-requests", body, all)
}

const validBody = `{"owner":"acme","ownerType":"organization","name":"hello","visibility":"private"}`

type errorJSON struct {
	Error struct {
		Code          string              `json:"code"`
		Message       string              `json:"message"`
		CorrelationID string              `json:"correlationId"`
		RequestID     string              `json:"requestId"`
		Details       []apperr.FieldIssue `json:"details"`
	} `json:"error"`
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode apperr.Code) errorJSON {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d: %s", rec.Code, wantStatus, rec.Body)
	}
	var e errorJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &e, json.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("エラー形式の JSON でない: %v: %s", err, rec.Body)
	}
	if e.Error.Code != string(wantCode) || e.Error.Message != apperr.Message(wantCode) {
		t.Fatalf("code/message が違う: %+v", e.Error)
	}
	if e.Error.CorrelationID == "" || e.Error.CorrelationID != rec.Header().Get("X-Correlation-Id") {
		t.Fatalf("correlationId がヘッダと一致しない: %q / %q", e.Error.CorrelationID, rec.Header().Get("X-Correlation-Id"))
	}
	return e
}

func TestEx08_Basics(t *testing.T) {
	h := newHarness()
	t.Run("GET /healthz は 200 {\"status\":\"ok\"}", func(t *testing.T) {
		rec := h.do(http.MethodGet, "/healthz", "", nil)
		if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"status":"ok"}` {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		if !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
			t.Fatal("Content-Type が application/json でない")
		}
	})
	t.Run("すべての応答に Cache-Control: no-store と X-Content-Type-Options: nosniff", func(t *testing.T) {
		for _, path := range []string{"/healthz", "/nope"} {
			rec := h.do(http.MethodGet, path, "", nil)
			if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Fatalf("%s: %v", path, rec.Header())
			}
		}
	})
	t.Run("存在しないパスは 404 NOT_FOUND(エラー形式)", func(t *testing.T) {
		decodeError(t, h.do(http.MethodGet, "/nope", "", nil), 404, apperr.CodeNotFound)
	})
	t.Run("メソッドが違えば 405 METHOD_NOT_ALLOWED と Allow ヘッダ", func(t *testing.T) {
		rec := h.do(http.MethodDelete, "/v1/repository-requests", "", nil)
		decodeError(t, rec, 405, apperr.CodeMethodNotAllowed)
		if allow := rec.Header().Get("Allow"); !strings.Contains(allow, "POST") || !strings.Contains(allow, "GET") {
			t.Fatalf("Allow = %q", allow)
		}
		rec = h.do(http.MethodPut, "/v1/repository-requests/r1", "", nil)
		decodeError(t, rec, 405, apperr.CodeMethodNotAllowed)
	})
}

func TestEx08_CorrelationID(t *testing.T) {
	h := newHarness()
	t.Run("安全な X-Correlation-Id は引き継ぐ", func(t *testing.T) {
		rec := h.do(http.MethodGet, "/healthz", "", map[string]string{"X-Correlation-Id": "client-id-123"})
		if rec.Header().Get("X-Correlation-Id") != "client-id-123" {
			t.Fatalf("got %q", rec.Header().Get("X-Correlation-Id"))
		}
	})
	t.Run("不正な X-Correlation-Id は使わず、新しく作る(リクエストごとに違う)", func(t *testing.T) {
		a := h.do(http.MethodGet, "/healthz", "", map[string]string{"X-Correlation-Id": "bad id<script>"}).Header().Get("X-Correlation-Id")
		b := h.do(http.MethodGet, "/healthz", "", nil).Header().Get("X-Correlation-Id")
		if a == "" || b == "" || a == b || strings.Contains(a, "script") {
			t.Fatalf("a=%q b=%q", a, b)
		}
	})
}

func TestEx08_Create(t *testing.T) {
	t.Run("201 Created + Location + 作成要求の JSON(Idempotency-Key と requestHash は返さない)", func(t *testing.T) {
		h := newHarness()
		rec := h.post(validBody, nil)
		if rec.Code != 201 || rec.Header().Get("Location") != "/v1/repository-requests/r1" {
			t.Fatalf("%d %v %s", rec.Code, rec.Header(), rec.Body)
		}
		if rec.Header().Get("Idempotent-Replayed") != "" {
			t.Fatal("新規なのに Idempotent-Replayed がある")
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body["id"] != "r1" || body["status"] != "SUCCEEDED" || body["createdAt"] != "2026-01-02T03:04:05.000Z" {
			t.Fatalf("body=%v", body)
		}
		if strings.Contains(rec.Body.String(), "secret-key-1") || strings.Contains(rec.Body.String(), `"hash"`) {
			t.Fatal("Idempotency-Key か requestHash が含まれている")
		}
		if h.svc.submitKey != "key-00000001" || h.svc.submitSpec.Name != "hello" || h.svc.submitSpec.Topics == nil {
			t.Fatalf("Submit に渡した値が違う: %q %+v", h.svc.submitKey, h.svc.submitSpec)
		}
	})
	t.Run("過去の結果の再送は 200 と Idempotent-Replayed: true", func(t *testing.T) {
		h := newHarness()
		h.svc.submit = func() (service.SubmitResult, error) {
			return service.SubmitResult{Request: succeeded("r1"), Replayed: true}, nil
		}
		rec := h.post(validBody, nil)
		if rec.Code != 200 || rec.Header().Get("Idempotent-Replayed") != "true" {
			t.Fatalf("%d %v", rec.Code, rec.Header())
		}
	})
	t.Run("結果が FAILED なら、保存されたエラーコードのエラー応答(requestId つき)", func(t *testing.T) {
		h := newHarness()
		h.svc.submit = func() (service.SubmitResult, error) {
			r := succeeded("r9")
			r.Status, r.Repository = domain.StatusFailed, nil
			r.Error = &domain.RequestError{Code: string(apperr.CodeRepositoryAlreadyExists), Message: "x"}
			return service.SubmitResult{Request: r, Replayed: true}, nil
		}
		rec := h.post(validBody, nil)
		e := decodeError(t, rec, 409, apperr.CodeRepositoryAlreadyExists)
		if e.Error.RequestID != "r9" || rec.Header().Get("Idempotent-Replayed") != "true" {
			t.Fatalf("%+v %v", e, rec.Header())
		}
	})
	t.Run("Content-Type が JSON でなければ 415(サービスは呼ばない)", func(t *testing.T) {
		h := newHarness()
		decodeError(t, h.post(validBody, map[string]string{"Content-Type": "text/plain"}), 415, apperr.CodeUnsupportedMediaType)
		if rec := h.post(validBody, map[string]string{"Content-Type": "application/json; charset=utf-8"}); rec.Code != 201 {
			t.Fatalf("charset 付きは受け付ける: %d", rec.Code)
		}
		h2 := newHarness()
		h2.post(validBody, map[string]string{"Content-Type": "application/xml"})
		if h2.svc.submits != 0 {
			t.Fatal("サービスが呼ばれた")
		}
	})
	t.Run("Idempotency-Key が無ければ 400 IDEMPOTENCY_KEY_REQUIRED、不正なら 400 IDEMPOTENCY_KEY_INVALID", func(t *testing.T) {
		h := newHarness()
		decodeError(t, h.post(validBody, map[string]string{"Idempotency-Key": ""}), 400, apperr.CodeIdempotencyKeyRequired)
		decodeError(t, h.post(validBody, map[string]string{"Idempotency-Key": "bad"}), 400, apperr.CodeIdempotencyKeyInvalid)
	})
	t.Run("入力が不正なら 400 VALIDATION_ERROR と details", func(t *testing.T) {
		h := newHarness()
		e := decodeError(t, h.post(`{"owner":"acme"}`, nil), 400, apperr.CodeValidation)
		if len(e.Error.Details) != 3 {
			t.Fatalf("details = %+v", e.Error.Details)
		}
	})
	t.Run("ボディが 16KiB を超えたら 413", func(t *testing.T) {
		h := newHarness()
		big := strings.Replace(validBody, `}`, `,"description":"`+strings.Repeat("a", 17<<10)+`"}`, 1)
		decodeError(t, h.post(big, nil), 413, apperr.CodePayloadTooLarge)
	})
	t.Run("サービスの *apperr.Error は、そのコード・requestId・Retry-After(秒)で返す", func(t *testing.T) {
		h := newHarness()
		h.svc.submit = func() (service.SubmitResult, error) {
			return service.SubmitResult{}, &apperr.Error{Code: apperr.CodeRequestInProgress, RequestID: "r5", RetryAfter: 4500 * time.Millisecond}
		}
		rec := h.post(validBody, nil)
		e := decodeError(t, rec, 409, apperr.CodeRequestInProgress)
		if e.Error.RequestID != "r5" || rec.Header().Get("Retry-After") != "5" {
			t.Fatalf("requestId=%q Retry-After=%q(切り上げ)", e.Error.RequestID, rec.Header().Get("Retry-After"))
		}
	})
	t.Run("想定外のエラーは 500 INTERNAL_ERROR。中身は返さず、ログに出す", func(t *testing.T) {
		h := newHarness()
		h.svc.submit = func() (service.SubmitResult, error) {
			return service.SubmitResult{}, errors.New("db password=hunter2 で接続失敗")
		}
		rec := h.post(validBody, nil)
		decodeError(t, rec, 500, apperr.CodeInternal)
		if strings.Contains(rec.Body.String(), "hunter2") {
			t.Fatal("内部のエラーが応答に含まれている")
		}
		if !strings.Contains(h.logBuf.String(), "接続失敗") {
			t.Fatal("内部のエラーがログに出ていない")
		}
	})
	t.Run("ハンドラが panic しても 500 INTERNAL_ERROR(サーバーは落ちない)", func(t *testing.T) {
		h := newHarness()
		h.svc.submit = func() (service.SubmitResult, error) { panic("バグ") }
		decodeError(t, h.post(validBody, nil), 500, apperr.CodeInternal)
	})
}

func TestEx08_GetAndList(t *testing.T) {
	t.Run("GET /v1/repository-requests/{id} は、パスの id でサービスを呼ぶ", func(t *testing.T) {
		h := newHarness()
		rec := h.do(http.MethodGet, "/v1/repository-requests/abc-123", "", nil)
		if rec.Code != 200 || h.svc.getID != "abc-123" {
			t.Fatalf("%d id=%q", rec.Code, h.svc.getID)
		}
	})
	t.Run("見つからなければ 404", func(t *testing.T) {
		h := newHarness()
		h.svc.get = func() (domain.RepositoryRequest, error) {
			return domain.RepositoryRequest{}, apperr.New(apperr.CodeNotFound)
		}
		decodeError(t, h.do(http.MethodGet, "/v1/repository-requests/x", "", nil), 404, apperr.CodeNotFound)
	})
	t.Run("一覧はクエリを検証してサービスに渡し、items/total/limit/offset を返す", func(t *testing.T) {
		h := newHarness()
		rec := h.do(http.MethodGet, "/v1/repository-requests?limit=5&status=SUCCEEDED", "", nil)
		if rec.Code != 200 || h.svc.listFilter != (store.ListFilter{Limit: 5, Status: domain.StatusSucceeded}) {
			t.Fatalf("%d %+v", rec.Code, h.svc.listFilter)
		}
		var body struct {
			Items []map[string]any `json:"items"`
			Total int              `json:"total"`
			Limit int              `json:"limit"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Items) != 1 || body.Total != 1 || body.Limit != 20 {
			t.Fatalf("%v %s", err, rec.Body)
		}
	})
	t.Run("一覧のクエリが不正なら 400", func(t *testing.T) {
		h := newHarness()
		decodeError(t, h.do(http.MethodGet, "/v1/repository-requests?limit=0", "", nil), 400, apperr.CodeValidation)
	})
}

func TestEx08_AccessLog(t *testing.T) {
	h := newHarness()
	h.do(http.MethodGet, "/v1/repository-requests/r1?token=secret123", "", map[string]string{"X-Correlation-Id": "corr-12345678"})
	var found bool
	for _, line := range strings.Split(strings.TrimSpace(h.logBuf.String()), "\n") {
		var entry map[string]any
		if json.Unmarshal([]byte(line), &entry) != nil {
			continue
		}
		if entry["path"] == "/v1/repository-requests/r1" {
			found = true
			if entry["method"] != "GET" || entry["status"] != float64(200) || entry["correlationId"] != "corr-12345678" {
				t.Fatalf("アクセスログの項目が違う: %v", entry)
			}
			if _, ok := entry["duration"]; !ok {
				t.Fatalf("duration が無い: %v", entry)
			}
		}
	}
	if !found {
		t.Fatalf("path(クエリなし)のアクセスログが無い:\n%s", h.logBuf)
	}
	if strings.Contains(h.logBuf.String(), "secret123") {
		t.Fatal("クエリ文字列がログに出ている")
	}
}

func TestEx08_Server(t *testing.T) {
	t.Run("NewServer はタイムアウトと MaxHeaderBytes を設定する", func(t *testing.T) {
		s := httpapi.NewServer("127.0.0.1:0", http.NotFoundHandler())
		if s.ReadHeaderTimeout != 5*time.Second || s.ReadTimeout != 15*time.Second || s.WriteTimeout != 60*time.Second ||
			s.IdleTimeout != 60*time.Second || s.MaxHeaderBytes != 64<<10 || s.Addr != "127.0.0.1:0" {
			t.Fatalf("%+v", s)
		}
	})
	t.Run("Serve: ctx が終わったら、処理中のリクエストを最後まで返してから nil で止まる", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		started := make(chan struct{})
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			close(started)
			time.Sleep(300 * time.Millisecond)
			_, _ = io.WriteString(w, "done")
		})
		ctx, cancel := context.WithCancel(context.Background())
		served := make(chan error, 1)
		go func() {
			served <- httpapi.Serve(ctx, httpapi.NewServer(ln.Addr().String(), handler), ln, 5*time.Second)
		}()

		got := make(chan string, 1)
		go func() {
			resp, err := http.Get("http://" + ln.Addr().String() + "/")
			if err != nil {
				got <- "error: " + err.Error()
				return
			}
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			got <- string(b)
		}()
		<-started
		cancel()
		if body := <-got; body != "done" {
			t.Fatalf("処理中のリクエストが打ち切られた: %q", body)
		}
		select {
		case err := <-served:
			if err != nil {
				t.Fatalf("Serve のエラー: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("Serve が止まらない")
		}
	})
}
