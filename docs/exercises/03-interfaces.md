# 課題03: インターフェース

**週3** / 実装場所: `starter/internal/domain/hash.go`、`starter/internal/clock/clock.go`、`starter/internal/ids/ids.go`

## 1. 課題の目的

Go の設計の中心である**インターフェース**を、標準ライブラリの代表的なもの(`fmt.Stringer`・`io.Writer`・`hash.Hash`)と、
このアプリで差し替えたいもの(時計・ID の生成)を通して理解する。

## 2. 学習する概念

暗黙的な実装(`implements` が無い)/ 小さなインターフェース / 「使う側」で定義する / `fmt.Stringer`・`io.Writer`・`io.Reader`・`hash.Hash`・`error` /
値レシーバとポインタレシーバ / メソッドセット / 埋め込み / 型アサーション・型スイッチ / nil を入れたインターフェースの罠 / `sync.Mutex`・`sync/atomic`(さわりだけ)

## 3. 背景知識

**暗黙的な実装**: 型が、インターフェースのメソッドをすべて持っていれば、それだけでそのインターフェースを満たす。宣言は要らない。

```go
type Clock interface{ Now() time.Time }
type Fake struct{ ... }
func (f *Fake) Now() time.Time { ... } // これだけで *Fake は Clock を満たす
var _ Clock = (*Fake)(nil)              // 満たしていることを、コンパイル時に確かめる慣用句
```

**小さなインターフェース**: 標準ライブラリのインターフェースはメソッドが1〜2個のものが多い(`io.Reader` は `Read` だけ)。
小さいほど、満たす型が増え、組み合わせやすい。`io.Writer` を受け取る関数は、ファイル・ネットワーク・バッファ・**ハッシュ**のどれにも書ける。

**「使う側」で定義する**: Go では、インターフェースは**それを使うパッケージ**で、必要なメソッドだけを書いて定義することが多い
(「受け取るのはインターフェース、返すのは具体的な型」)。課題09の `service.Provisioner`・課題08の `httpapi.Service` がその例。

**値レシーバとポインタレシーバ**:

| | `func (s Sequence) NewID()` | `func (s *Sequence) NewID()` |
|---|---|---|
| メソッドの中の `s` | **コピー** | 元の値へのポインタ |
| 中身を書き換えると | 呼び出し側には反映されない | 反映される |
| インターフェースを満たすのは | `Sequence` と `*Sequence` | `*Sequence` だけ |

状態を書き換える・コピーしてはいけない値(`sync.Mutex` を含む構造体)はポインタレシーバにする。`go vet` は Mutex のコピーを警告する。

**nil インターフェースの罠**: インターフェースの値は (型, 値) の組。`var p *MyErr = nil; var err error = p` は、型が入っているので **`err != nil`** になる。
課題04で実際に踏む。

**`hash.Hash` は `io.Writer`**: SHA-256 は `sha256.New()` で作り、`Write` で少しずつ書き込んで、最後に `Sum(nil)`。`fmt.Fprintf(h, ...)` で書き込める。

## 4. 実装する機能

### `domain/hash.go`

- `(RepositorySpec) String() string` — `"owner/name"`(`fmt.Stringer`)
- `HashSpec(spec) string` — SHA-256 の16進数64文字。**topics の順番は無視**(課題02の `SortedTopics`)。**Description の nil と "" を区別**。
  **区切りがあいまいにならない**こと(owner="ab",name="c" と owner="a",name="bc" が別のハッシュになる)。同じ Idempotency-Key で内容が違う要求を検出するのに使う(課題13)

### `clock/clock.go`

`*Fake` の `Now`・`Set`・`Advance`。時刻は UTC にする。複数の goroutine から使われるので、**`mu`(`sync.Mutex`)で保護**する。

### `ids/ids.go`

`(*Sequence) NewID()` — `"<Prefix>-1"`、`"<Prefix>-2"`…。Prefix が空なら `"id"`。複数の goroutine から呼ばれても重複しない(`n` は `atomic.Int64`)。

## 5. 実装対象ファイル

上の3ファイルの `panic(notimpl.Ex("03"))` の箇所。

## 6. 受け入れ条件

`exercises/ex03/` のテスト名。例: 「フィールドの区切りがあいまいにならない」「複数の goroutine から同時に使ってもデータ競合しない(-race で検査)」

## 7. テスト方法

```bash
go run ./scripts/exercise 03    # -race(データ競合の検出)つきで実行される
```

## 8. 段階的なヒント

<details><summary>ヒント1</summary>

区切りをあいまいにしないには、各フィールドを「名前:長さ:値;」のように**長さ付き**で書く。長さが分かれば、値の中にどんな文字があっても区切りと混ざらない。
</details>

<details><summary>ヒント2</summary>

```go
h := sha256.New()
fmt.Fprintf(h, "%s:%d:%s;", "owner", len(s.Owner), s.Owner)
// ...
return hex.EncodeToString(h.Sum(nil))
```

Mutex は `f.mu.Lock(); defer f.mu.Unlock()` の2行をメソッドの先頭に書く。
</details>

<details><summary>ヒント3</summary>

`NewID` は `fmt.Sprintf("%s-%d", prefix, s.n.Add(1))`。`atomic.Int64` の `Add` は、加算と読み出しを**分割できない1つの操作**として行う。
</details>

## 9. 発展課題

- `ids.Sequence` を値レシーバに変えて、テストがどう失敗するか確かめる(`go vet` は何と言う?)
- `io.MultiWriter` を使って、ハッシュを計算しながら同じ内容をログにも書く
- `HashSpec` を `encoding/json` で正規化した JSON のハッシュにする方式と比べる(順番・空白・数値の表現の違いに注意)

## 10. 完了後に理解しておくべきこと

1. `*Fake` は Clock を満たすが、`Fake`(値)は満たさない。なぜ?
2. インターフェースを先に作らず、必要になったら作るのはなぜ?
3. `fmt.Println(spec)` で `"acme/hello"` と表示されるのはなぜ?
4. `sync.Mutex` を含む構造体をコピーすると、何が起きる?
