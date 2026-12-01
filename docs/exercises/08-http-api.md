# 課題08: HTTP API(net/http)

**週8** / 実装場所: `starter/internal/httpapi/server.go`・`middleware.go`

## 1. 課題の目的

標準ライブラリの `net/http` だけで、HTTP API を作る。**受け取る・検証する・サービスを呼ぶ・返す**だけを担当し、ビジネスロジックは書かない。
利用者に優しく安全な**エラー形式**と、**ミドルウェア**・**サーバーのタイムアウト**・**graceful shutdown** を実装する。

## 2. 学習する概念

`http.Handler`・`http.HandlerFunc` / `http.ServeMux` のパターン(Go 1.22〜: `"POST /v1/x/{id}"`・`r.PathValue`)/ ミドルウェア(`func(http.Handler) http.Handler`)/
構造体の埋め込み(`http.ResponseWriter` を包む)/ `context.WithValue` とキーの型 / `http.MaxBytesReader` / `mime.ParseMediaType` /
`http.Server` のタイムアウト / `signal.NotifyContext`・`Server.Shutdown` / `httptest` / `log/slog`

## 3. 背景知識

**Handler**: `ServeHTTP(w http.ResponseWriter, r *http.Request)` を持つものが `http.Handler`。関数は `http.HandlerFunc(f)` で Handler になる。

**ServeMux のパターン(Go 1.22〜)**: メソッドとパスの変数を書ける。外部のルーター(chi・gorilla/mux など)が無くても、たいていの API は作れる。

```go
mux.HandleFunc("GET /v1/repository-requests/{id}", h.get) // r.PathValue("id") で取り出す
mux.HandleFunc("/v1/repository-requests", h.methodNotAllowed) // メソッド無しは、メソッド付きに合わなかったときに使われる
```

メソッドが合わないとき、ServeMux は自動で 405 を返すが、本文はテキスト。このプロジェクトではエラー形式(JSON)に揃えるため、メソッド無しのパターンで自分で 405 を返す。

**ミドルウェア**: Handler を包んで、前後に処理を足す。相関 ID・panic の回復・アクセスログ・セキュリティヘッダなど、どのエンドポイントにも共通の処理を書く。

```go
func WithX(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 前
		next.ServeHTTP(w, r)
		// 後
	})
}
```

**ステータスを記録する ResponseWriter**: アクセスログにステータスを出すには、`WriteHeader` を横取りする。`http.ResponseWriter` を**埋め込んだ構造体**を作ると、
上書きしたメソッド以外はそのまま使える(`statusRecorder`。用意済み)。

**context に値を入れる**: 相関 ID はリクエストの間ずっと使うので、`context.WithValue` で入れる。キーは**公開しない専用の型**(`type correlationKey struct{}`)にする(他のパッケージのキーとぶつからない)。
ただし、関数の引数で渡せるものを context に入れないこと(依存が見えなくなる)。

**サーバーのタイムアウト**: `http.ListenAndServe(addr, h)` は**タイムアウトが無い**。ゆっくりヘッダを送り続けるクライアントに接続を占有される(Slowloris)。
`http.Server` を作り、`ReadHeaderTimeout` などを必ず設定する(gosec も G112 で警告する)。

**graceful shutdown**: Ctrl-C や SIGTERM を受けたら、新しい接続を受けるのをやめ、処理中のリクエストを最後まで返してから止まる。

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()
// ctx が終わったら srv.Shutdown(shutdownCtx)
```

**エラー形式**(全エンドポイント共通。[API 仕様](../api-specification.md)):

```json
{"error":{"code":"VALIDATION_ERROR","message":"入力値が不正です。","correlationId":"...","requestId":"...","details":[{"path":"name","message":"..."}]}}
```

`message` は**定型文だけ**。想定外のエラーの中身(DB のパスなど)は返さず、ログにだけ出す(セキュリティ演習06)。

## 4. 実装する機能

### `middleware.go`

`WithCorrelationID`・`WithRecover`・`WithAccessLog`・`WithSecurityHeaders`。仕様はコメント。`Chain`・`statusRecorder` は用意済み。

### `server.go`

- `writeError(w, r, logger, err)` — `*apperr.Error` ならそのコード、それ以外は INTERNAL_ERROR。500 以上はログ。`RetryAfter` は `Retry-After` ヘッダ(秒・切り上げ)
- `NewHandler(svc, logger)` — ルーティングとミドルウェア。`POST` の処理順はコメントのとおり(415 → Idempotency-Key → ボディ → Submit → FAILED の扱い → 201/200)
- `NewServer(addr, handler)` — タイムアウトを設定した `*http.Server`
- `Serve(ctx, srv, ln, shutdownTimeout)` — graceful shutdown

`Service` インターフェース(使う側で定義)・`writeJSON`・`toResource`(`resource.go`)は用意済み。テストでは `Service` をスタブに差し替える(Submit は課題13で作る)。

## 5. 実装対象ファイル

`starter/internal/httpapi/server.go`・`middleware.go`

## 6. 受け入れ条件

`exercises/ex08/api_test.go` のテスト名。例: 「想定外のエラーは 500 INTERNAL_ERROR。中身は返さず、ログに出す」「Serve: ctx が終わったら、処理中のリクエストを最後まで返してから nil で止まる」

## 7. テスト方法

```bash
go run ./scripts/exercise 08
```

## 8. 段階的なヒント

<details><summary>ヒント1</summary>

まず `writeError` と `NewHandler` の `/healthz` と 404 だけを作り、テストの一部を通す。次にミドルウェア、最後に POST。
ハンドラはメソッドにすると、依存(`svc`・`logger`)を構造体で持てる: `type handlers struct{ svc Service; logger *slog.Logger }`。
</details>

<details><summary>ヒント2</summary>

- Content-Type: `mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))`。`application/json; charset=utf-8` も受け付ける
- ボディの上限: `input.DecodeCreateRequest(http.MaxBytesReader(w, r.Body, input.MaxBodyBytes))`
- panic の回復: `defer func() { if v := recover(); v != nil { ... } }()`。`http.ErrAbortHandler` は `panic(v)` で投げ直す
</details>

<details><summary>ヒント3</summary>

`Serve` は、`srv.Serve(ln)` を goroutine で動かし、そのエラーをバッファ1の channel で受ける。
`select` で「サーバーが先に止まった(異常)」と「ctx が終わった」を待ち、後者なら `srv.Shutdown(期限つきの ctx)`。最後に `http.ErrServerClosed` は正常とみなす。
</details>

## 9. 発展課題

- `net/http.CrossOriginProtection`(Go 1.25〜)を入れる。この API に必要?
- ETag と `If-None-Match` で、変わっていない詳細を 304 で返す
- `net/http/pprof` を、別のポート(ループバックだけ)で公開する(課題15)
- OpenAPI の仕様を書き、`httptest` のテストで応答が仕様に合うか確かめる

## 10. 完了後に理解しておくべきこと

1. ハンドラにビジネスロジックを書かない理由は?
2. サーバーのタイムアウトを設定しないと、何が起きる?
3. 認証エラー(GitHub)を 401/403 ではなく 502 で返すのはなぜ?
4. ミドルウェアの順番(相関 ID を一番外側にする)にはどんな意味がある?
5. 処理中のリクエストがあるときに、プロセスをすぐに止めると何が起きる?
