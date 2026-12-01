# 課題06: context とタイムアウト・リトライ

**週6** / 実装場所: `starter/internal/retry/retry.go`・`timeout.go`

## 1. 課題の目的

外部 API を呼ぶときに必ず必要な2つの部品を、`context` を使って自分で作る。

- **タイムアウト**(いつまでも待たない)
- **リトライ**(一時的な失敗は、指数バックオフで再試行する)

## 2. 学習する概念

`context.Context`(キャンセル・期限・原因・値)/ `context.WithTimeoutCause`・`WithCancelCause`・`context.Cause` / `context.WithoutCancel` / `time.Timer` と後始末 /
`select` で待つ / 指数バックオフ + Full Jitter / `math/rand/v2` / ジェネリックな関数 / `testing/synctest` で時間を制御する

## 3. 背景知識

**context**: 「この処理をいつまで続けてよいか」を、呼び出しの連鎖で伝える仕組み。

```go
ctx, cancel := context.WithTimeout(parent, 10*time.Second)
defer cancel()                       // 必ず呼ぶ(タイマーなどの資源を解放する)
resp, err := client.Do(req.WithContext(ctx))
```

- 親がキャンセルされると、子もキャンセルされる(HTTP のクライアントが切断 → ハンドラの ctx → DB や GitHub の呼び出しまで止まる)
- 受け取った側は `ctx.Done()`(閉じられる channel)と `ctx.Err()` を見て、やめる
- **`context` は第1引数で渡し、構造体に保存しない**(呼び出しごとに期限が違うため)
- `context.Cause(ctx)` で「なぜ終わったか」(`WithTimeoutCause` で指定した原因)を取り出せる
- `context.WithoutCancel(ctx)` は、値は引き継ぐが、キャンセルは引き継がない(課題09で使う)

**Go の関数は外から止められない**: goroutine を外から殺す方法は無い。タイムアウトは「**待つのをやめる**」ことと「**ctx で中断をお願いする**」ことの組み合わせ。
ctx を無視する行儀の悪い関数がいても、呼び出し側は時間どおりに戻れるようにする。ただし、その関数を動かしている goroutine が**後で終われる**ようにしておかないとリークする。

```go
done := make(chan result, 1) // バッファ1: 受け取る側が先に戻っても、送る側は止まらずに終われる
go func() { v, err := fn(ctx); done <- result{v, err} }()
select {
case r := <-done:   // 時間内に終わった
case <-ctx.Done():  // 時間切れ。fn の goroutine は、終わったら done に書いて終了する
}
```

**リトライの要点**

- 再試行するのは「一時的な失敗」だけ
- 待ち時間は**指数的に**増やし、上限を設ける。**Jitter**(乱数)を混ぜて、多数のクライアントが同時に再試行するのを避ける
  - Full Jitter: `待ち時間 = 上限 × random()`、`上限 = min(MaxDelay, BaseDelay × 2^(失敗回数-1))`
- サーバーが「◯秒後に」と指示したら(`Retry-After`)従う。ただし長すぎるなら諦める
- 待っている間も ctx を見る(`time.Sleep` は ctx を見ないので使わない)

**`time.Timer` の後始末**: `time.NewTimer` を作ったら、途中で戻るときも `Stop()` する(`defer timer.Stop()`)。
`time.After` は手軽だが、Go 1.23 より前は時間が来るまでタイマーが解放されなかった。

## 4. 実装する機能

### `retry.go`

```go
func Backoff(failedAttempt int, p Policy, random func() float64) time.Duration
func Do[T any](ctx context.Context, opts Options, fn func(ctx context.Context, attempt int) (T, error)) (T, error)
```

`Policy`・`Options`・`ExhaustedError` は用意済み。`Do` の仕様はコメントを読むこと(`Retryable` が false ならラップせずに返す、使い切ったら `*ExhaustedError`、
ヒントが MaxDelay を超えたら待たずに諦める、待つ前に `OnRetry`、待っている間に ctx が終わったら `errors.Join(ctx.Err(), 最後のエラー)`)。

`Backoff` は `2^(n-1)` を浮動小数点で計算すると、大きな n であふれる。**ループで2倍にしていき、上限に達したら止める**こと。

### `timeout.go`

```go
func WithTimeout[T any](ctx context.Context, d time.Duration, op string, fn func(ctx context.Context) (T, error)) (T, error)
```

- d が経ったら `*TimeoutError`(用意済み。`errors.Is(err, ErrTimeout)` が true)
- fn が ctx を無視していても、待たずに戻る。fn の goroutine をリークさせない
- 親の ctx が先に終わったら、親の ctx のエラー(`context.Cause`)

## 5. 実装対象ファイル

`starter/internal/retry/retry.go`・`timeout.go`

## 6. 受け入れ条件

`exercises/ex06/` のテスト名。例: 「ctx を無視する fn でも、時間が来たら待たずに戻る(fn の goroutine はリークさせない)」

テストは `testing/synctest` の中で動く。`time.Sleep(time.Hour)` も一瞬で終わり、`time.Since` は偽の時計で正確に測れる。

## 7. テスト方法

```bash
go run ./scripts/exercise 06
```

## 8. 段階的なヒント

<details><summary>ヒント1</summary>

`Do` はループ。`for attempt := 1; ; attempt++ { v, err := fn(ctx, attempt); ... }`。
成功・再試行しない・使い切った・ヒントが長すぎる、の4つの「ループを抜ける」条件を順に書き、最後に待つ。
</details>

<details><summary>ヒント2</summary>

ctx を見ながら待つ関数を作っておくと読みやすい。

```go
func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
```
</details>

<details><summary>ヒント3</summary>

`WithTimeout` の ctx は `context.WithTimeoutCause(ctx, d, timeoutErr)` で作る。時間切れのとき `context.Cause(ctx)` が `timeoutErr` になり、親のキャンセルのときは親の原因になる。
fn がエラーを返したときも、`errors.Is(context.Cause(ctx), timeoutErr)` ならタイムアウトとして扱う。
</details>

## 9. 発展課題

- `Do` に「全体の締め切り」を足す(ctx に期限があれば、それを超える待ち時間は待たない)
- `context.AfterFunc` を使って、ctx が終わったときに後片付けを登録する
- 待ち時間の分布をヒストグラムにして、Full Jitter と Equal Jitter を比べる

## 10. 完了後に理解しておくべきこと

1. Go で「タイムアウトさせる」とは、具体的に何をすること?
2. `context` を構造体のフィールドに入れないのはなぜ?
3. channel のバッファを1にしないと、何が起きる?
4. なぜ Jitter を混ぜる?
5. 再試行してはいけない失敗の例は?
