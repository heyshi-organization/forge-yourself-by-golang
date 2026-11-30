# 課題11: 外部API連携とエラー分類・ログ

**週11** / 実装場所: `starter/internal/github/classify.go`、`starter/internal/logging/logging.go`、`starter/internal/provision/provision.go`

## 1. 課題の目的

GitHub API の失敗を**分類**し、再試行してよいものだけを再試行する。**結果が分からない失敗**(タイムアウトなど)の後でも、リポジトリを二重に作ったり、
作れたのに失敗扱いにしたりしない。**ログに秘密情報を出さない**。

## 2. 学習する概念

go-github(`*gh.ErrorResponse`・`*gh.RateLimitError`・`*gh.AbuseRateLimitError`)/ HTTP のエラーの分類 / `Retry-After`・`X-RateLimit-*` ヘッダ /
`net.Error` / `errors.AsType` でインターフェース型を取り出す / `iota` と `String()` / `log/slog`(構造化ログ・`With`・`Group`・`ReplaceAttr`・`LogValuer`)/
`regexp`(RE2)/ ジェネリックな共通の呼び出し口

## 3. 背景知識

**go-github のエラー**: go-github は、HTTP の応答の種類に応じて違う型のエラーを返す。`errors.As` で型を見て分類する。

| エラー | いつ |
|---|---|
| `*gh.ErrorResponse` | 4xx・5xx の応答(`Response.StatusCode`・`Errors[].Message` を持つ) |
| `*gh.RateLimitError` | レート制限(`Rate.Reset` が解除時刻) |
| `*gh.AbuseRateLimitError` | 二次レート制限(`RetryAfter` を持つことがある) |
| `*url.Error`(`net.Error`) | 接続できない・DNS など(HTTP の応答が無い) |
| `context.DeadlineExceeded` | こちらで決めた時間切れ |

**分類表**(`Classify`)

| 条件 | Kind | 再試行 | 利用者へのコード |
|---|---|---|---|
| 既に `*APIError` | そのまま | | |
| `retry.ErrTimeout` / `context.DeadlineExceeded` | timeout | ✅ | GITHUB_TIMEOUT |
| `*gh.RateLimitError` | rate_limit(`RetryAfter = Reset - now`、負なら0) | ✅ | GITHUB_RATE_LIMITED |
| `*gh.AbuseRateLimitError` | rate_limit(`RetryAfter` があれば) | ✅ | GITHUB_RATE_LIMITED |
| 401 | auth | ❌ | GITHUB_AUTH_FAILED |
| 403・429 で、429 か `Retry-After` がある か `X-RateLimit-Remaining: 0` か メッセージに "rate limit" | rate_limit(`Retry-After` 秒、無ければ `X-RateLimit-Reset`) | ✅ | GITHUB_RATE_LIMITED |
| 403(それ以外) | permission | ❌ | GITHUB_PERMISSION_DENIED |
| 404 | not_found | ❌ | GITHUB_REJECTED |
| 422 で `Errors[].Message` に "already exists" | conflict | ❌ | REPOSITORY_ALREADY_EXISTS |
| 422(それ以外)・その他の 4xx | rejected | ❌ | GITHUB_REJECTED |
| 5xx | unavailable | ✅ | GITHUB_UNAVAILABLE |
| `net.Error` | network | ✅ | GITHUB_UNAVAILABLE |
| それ以外(Response が nil の `ErrorResponse` を含む) | unknown | ❌ | INTERNAL_ERROR |

**結果が分からない失敗**: タイムアウト・接続エラー・5xx では、リクエストが GitHub に届いて**リポジトリが作られているかもしれない**(`APIError.Ambiguous()`)。
その後の再試行で「既に存在する(conflict)」と言われても、**他人が作ったとは限らない**。GitHub 上のリポジトリの**作成日時**が今回の処理の開始(から60秒前)以降なら、今回作ったものと判断する([ADR-0007](../adr/0007-idempotency.md))。

**構造化ログ(`log/slog`)**: キーと値の組でログを書き、JSON で出す。後で検索・集計できる。

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: logging.ReplaceAttr}))
log := logger.With("requestId", id)          // 以降のログに必ず付く
log.Warn("GitHub API 呼び出し失敗", "attempt", 2, "kind", "timeout", "err", err)
```

**ログから秘密情報を守る3つの段**

1. 値の型で守る: `secret.String` は `LogValue()`(`slog.LogValuer`)で `[REDACTED]` を返す(用意済み)
2. キーの名前で守る: `token`・`password`・`authorization` などのキーは、値を見ずに隠す
3. 値の形で守る: 文字列やエラーの中の `ghp_...`・`Bearer ...`・URL の認証情報を正規表現で隠す

`ReplaceAttr` は、ログに出る直前の**すべての属性**(`With` で付けたもの・グループの中のものも)に呼ばれる。

**Go の正規表現は RE2**: 処理時間が入力の長さに比例することが保証されていて、ReDoS(正規表現による DoS)が起きない。その代わり、後方参照などは使えない。

## 4. 実装する機能

### `github/classify.go`

`Classify(err, now)`・`Retryable(err)`・`DelayHint(err)`・`ToCode(kind)`。上の表のとおり。どんなエラーでも panic しないこと。

### `logging/logging.go`

`RedactString(s)`・`ReplaceAttr(groups, a)`。パターンはコメントとテストを参照。

### `provision/provision.go`

`Provision`・`Reconcile`。手順はコメント。GitHub の呼び出しはすべて「タイムアウト(`retry.WithTimeout`)+ リトライ(`retry.Do`)+ 分類(`Classify`)+ ログ」を通す。
この共通の入口は、ジェネリックな関数(`func call[T any](...) (T, error)`)にするとよい。失敗は `apperr.Wrap(github.ToCode(kind), err)`。

## 5. 実装対象ファイル

上の3ファイル。`github.Fake`(テスト用の GitHub)・`github.REST`(go-github を使う本物)・`APIError`・`Kind` は用意済み。

## 6. 受け入れ条件

`exercises/ex11/` のテスト名。例: 「タイムアウト(実は作成済み)→ 再試行で conflict → 作成日時から「今回作った」と判断して成功」「logger.With で付けた属性も隠す」

## 7. テスト方法

```bash
go run ./scripts/exercise 11
```

## 8. 段階的なヒント

<details><summary>ヒント1</summary>

`Classify` は、上の表を**上から順に** `if` で書く。型で判定するものは `errors.AsType[*gh.RateLimitError](err)` の形。
`net.Error` はインターフェースなので `errors.AsType[net.Error](err)` で取り出せる。
</details>

<details><summary>ヒント2</summary>

`call` の形:

```go
func call[T any](ctx context.Context, p *Resilient, job Job, op string,
	fn func(context.Context) (T, error),
	recover func(*github.APIError) (T, bool, error)) (T, error) {
	return retry.Do(ctx, retry.Options{Policy: p.policy, Retryable: github.Retryable, DelayHint: github.DelayHint, Random: p.random},
		func(ctx context.Context, attempt int) (T, error) {
			v, err := retry.WithTimeout(ctx, p.timeout, "GitHub "+op, fn)
			if err == nil { return v, nil }
			apiErr := github.Classify(err, p.clock.Now())
			// ログ、recover の呼び出し
			return v, apiErr
		})
}
```
</details>

<details><summary>ヒント3</summary>

`Provision` の作成の部分: `ambiguousSeen` を外側の変数にして、`recover` の中で `ambiguousSeen = ambiguousSeen || e.Ambiguous()`。
conflict かつ `ambiguousSeen` なら `GetRepository` で確かめ、作成日時が `job.StartedAt - 60秒` 以降なら成功として返す。
最後まで失敗して `ambiguousSeen` なら、もう一度だけ確かめる。
</details>

## 9. 発展課題

- サーキットブレーカー(連続で失敗したら、しばらく GitHub を呼ばない)を足す
- `X-RateLimit-Remaining` が少なくなったら、呼ぶ前に待つ
- `github.REST` のテストを `httptest.NewServer` で書く(go-github の接続先は `gh.WithURLs` で差し替えられる)
- GitHub App のインストールトークンで認証する方式を調べ、PAT と比べる

## 10. 完了後に理解しておくべきこと

1. タイムアウト後の再試行で conflict が返ったら、なぜすぐに「重複」と決めつけない?
2. 認証エラーを再試行しない理由は?
3. ログのマスクで防げないものは?
4. `ReplaceAttr` と `LogValuer` は、どう使い分ける?
5. 「作成日時で判断する」方法の弱点は?
