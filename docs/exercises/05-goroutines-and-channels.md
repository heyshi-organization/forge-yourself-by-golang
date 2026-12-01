# 課題05: goroutine と channel

**週5** / 実装場所: `starter/internal/conc/conc.go`、`starter/internal/store/memory.go`

## 1. 課題の目的

Go の一番の特徴である**並行処理**(goroutine・channel・`sync`)を、2つの部品を作りながら身につける。

- `conc.MapLimit` — 並行数を制限して処理する(GitHub に一度に大量のリクエストを送らない。課題13の復旧で使う)
- `store.Memory` — 複数の goroutine から同時に使っても壊れない、メモリ上の保存先(HTTP サーバーは、リクエストごとに goroutine を作る)

## 2. 学習する概念

goroutine / channel(バッファあり・なし、`close`、`range`)/ `select` / `sync.WaitGroup`(`wg.Go`, Go 1.25)/ `sync.Mutex`・`sync.Once` / `sync/atomic` /
並行処理のパターン(ワーカープール・セマフォ・パイプライン・ファンアウト/ファンイン)/ `golang.org/x/sync/errgroup` / データ競合と `go test -race` / デッドロック / goroutine リーク / `testing/synctest`

## 3. 背景知識

**goroutine**: `go f()` で、f を**並行に**動かす。とても軽い(数 KB から始まる)ので、数千〜数万個作れる。
ただし、**終わらせ方**を考えずに作ると、残り続けてメモリを食う(**goroutine リーク**)。

**channel**: goroutine の間で値を受け渡す管。

```go
ch := make(chan int)      // バッファなし: 送る側と受ける側が出会うまで、どちらも待つ
ch := make(chan int, 3)   // バッファあり: 3個までは、受ける側がいなくても送れる
close(ch)                 // もう送らないという合図。受ける側の range が終わる。閉じた channel に送ると panic
```

**select**: 複数の channel のうち、準備ができたものを処理する。`ctx.Done()` と組み合わせて「待つのをやめる」を書く。

**データ競合**: 複数の goroutine が同じ変数を同時に読み書きし、少なくとも1つが書き込みなら、結果は保証されない。
`go test -race` は実行中に検出する(このプロジェクトの受け入れテストは、可能なら `-race` 付きで動く)。対策は2つ。

| 方法 | 例 | 向いている場面 |
|---|---|---|
| ロックで守る | `sync.Mutex` | 共有の状態(マップなど)を、短い間だけ触る |
| 通信で渡す | channel | 仕事や結果を、別の goroutine に「渡す」 |

「メモリを共有して通信するな、通信してメモリを共有せよ」という Go の格言があるが、**Mutex の方が単純な場面も多い**(`store.Memory` はそう)。

**セマフォ**: バッファ付き channel は「同時に N 個まで」の制限に使える。

```go
sem := make(chan struct{}, limit)
sem <- struct{}{}   // 空きができるまで待つ(取る)
<-sem               // 返す
```

**errgroup**: `golang.org/x/sync/errgroup` は「goroutine を起動し、最初のエラーで ctx をキャンセルし、全部の終わりを待つ」をまとめたもの(`SetLimit` で並行数も制限できる)。
この課題では仕組みを理解するために自分で書く。書けたら errgroup で書き直して比べるとよい(発展課題)。

**`testing/synctest`(Go 1.25〜)**: テストの中の時計を偽物にし、`time.Sleep` を一瞬で進める。また、テストが終わったときに**止まったままの goroutine が残っていると失敗**する(リークの検出)。

## 4. 実装する機能

### `conc.MapLimit`

```go
func MapLimit[T, R any](ctx context.Context, items []T, limit int, fn func(context.Context, T) (R, error)) ([]R, error)
```

- 結果は items と**同じ順番**。同時に動く fn は**最大 limit 個**(limit < 1 なら fn を呼ばずに `ErrInvalidLimit`)
- fn がエラーを返したら、**まだ始まっていない要素は処理しない**。実行中の fn に渡した ctx は**キャンセル**する。最初のエラーを返す
- ctx がキャンセルされたら、残りは処理せず、ctx のエラー
- 戻る前に、**起動したすべての goroutine の終了を待つ**
- items が空なら、長さ0の結果と nil

### `store.Memory`

`store.Store` インターフェース(`internal/store/store.go`。コメントが仕様)を満たす。契約テスト(`internal/store/storetest`)を通すこと。

- 1つの `sync.Mutex` で、`byID`・`byKey` を守る。**「確認して保存」全体を1つのロックの中で行う**(原子的にする)
- 返す値・保存する値は `Clone()`(課題02)でコピーする(呼び出し側と共有しない)
- `Transition` は **compare-and-set**: 現在の状態が `from` のときだけ遷移する

## 5. 実装対象ファイル

`starter/internal/conc/conc.go`・`starter/internal/store/memory.go`

## 6. 受け入れ条件

`exercises/ex05/` のテスト名と、契約テストのテスト名。例: 「同時に10個の goroutine が同じ要求を PROCESSING にしても、成功するのは1つだけ」

## 7. テスト方法

```bash
go run ./scripts/exercise 05
# データ競合の検出は cgo(C コンパイラ)が必要。使えない環境では: go run ./scripts/exercise 05 -norace
```

## 8. 段階的なヒント

<details><summary>ヒント1</summary>

`MapLimit` の部品: 結果を入れるスライス(`make([]R, len(items))`。各 goroutine は**自分の添字にだけ**書くので、ロックは要らない)、
セマフォ(バッファ付き channel)、終わりを待つ `sync.WaitGroup`、最初のエラーを1回だけ記録する `sync.Once`、キャンセルできる ctx(`context.WithCancelCause`)。
</details>

<details><summary>ヒント2</summary>

ループの中で、セマフォを取るのを `select` で待つと、キャンセルにも気づける。

```go
for i, item := range items {
	select {
	case sem <- struct{}{}:
	case <-ctx.Done():
		// もう始めない
	}
	wg.Go(func() {
		defer func() { <-sem }()
		r, err := fn(ctx, item)
		...
	})
}
wg.Wait()
```
</details>

<details><summary>ヒント3</summary>

`Memory.CreateOrGet`: ロックを取る → `byKey` にあれば既存を返す → 処理中(PENDING / PROCESSING)で同じ owner/name(`strings.EqualFold`)のものがあれば `ErrInFlightConflict` → 保存。
`Transition`: 先に `domain.CheckTransition(from, t.To)`。ロックの中で現在の状態が `from` か確かめ、`store.Apply`(用意済み)で新しい値を作って保存する。
</details>

## 9. 発展課題

- `MapLimit` を `errgroup.WithContext` + `SetLimit` で書き直し、違いを比べる
- ワーカープール版(N 個の goroutine が、仕事の channel から取り出す)で書き、どちらが分かりやすいか考える
- `sync.RWMutex` にして、読み込みを並行にできるようにする。速くなる?(ベンチマークで測る)
- わざとロックを外して `go test -race` を実行し、競合の報告を読む

## 10. 完了後に理解しておくべきこと

1. goroutine リークは、どんなときに起きる? どうすれば防げる?
2. バッファなし channel とバッファ付き channel の違いは?
3. 誰が channel を閉じるべき?(送る側・受ける側)
4. `store.Memory` で、確認と保存の間にロックを外すと、何が起きうる?
5. Mutex と channel は、どう使い分ける?
