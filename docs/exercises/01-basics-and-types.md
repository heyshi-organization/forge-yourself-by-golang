# 課題01: Go の基本と型(ドメインモデル・状態遷移)

**週1** / 実装場所: `starter/internal/domain/request.go`・`statemachine.go`

## 1. 課題の目的

リポジトリ作成要求(`RepositoryRequest`)を **Go の型で表し**、状態遷移(PENDING → PROCESSING → SUCCEEDED / FAILED)を実装する。
あわせて、Go の開発の基本(モジュール・パッケージ・`go` コマンド)に慣れる。

Go には TypeScript の判別可能 Union 型がない。**Union がない言語で「ありえない状態」をどう防ぐか**を考えるのが、この課題の中心。

## 2. 学習する概念

モジュールとパッケージ(`go.mod`)/ `go run`・`go test`・`go vet`・`gofmt`・`go doc` / 公開・非公開(名前の大文字・小文字)/ 定義型(`type RequestStatus string`)/ 定数 / 構造体 / メソッド / ポインタ / ゼロ値 / `switch` / `for range` / 複数の戻り値と `error`

## 3. 背景知識

**モジュールとパッケージ**: `go.mod` があるディレクトリが**モジュール**(配布・バージョン管理の単位)。その中の各ディレクトリが**パッケージ**(コンパイルの単位)。
`starter/` は `example.com/rps` というモジュールで、`starter/internal/domain` は `example.com/rps/internal/domain` というパッケージ。
`internal/` の下のパッケージは、そのモジュールの中からしか import できない(Go が強制する)。

**公開・非公開**: 名前が**大文字で始まると公開**(他のパッケージから使える)、小文字なら非公開。`public` / `private` のキーワードは無い。

**定義型**: `type RequestStatus string` は、string を元にした**別の型**。`RequestStatus` と `string` は混ざらない(代入には変換 `RequestStatus(s)` が必要)。
定義型にはメソッドを付けられる(`func (s RequestStatus) Valid() bool`)。

**ゼロ値**: Go の変数は必ず初期化される。`string` は `""`、`int` は `0`、`bool` は `false`、ポインタ・スライス・マップは `nil`、構造体は各フィールドがゼロ値。
「値が無い」を表したいときは、ゼロ値で表せるか(`""` で十分か)、ポインタ(`*time.Time` の `nil`)が必要かを考える。

**Union 型がない**: TS版では `status` で絞り込むと、その状態のフィールドだけが使えた。Go では次のような方法がある。

| 方法 | 例 | 良い点 / 悪い点 |
|---|---|---|
| 1つの構造体 + ポインタ + 検査 | このプロジェクトの `RepositoryRequest` + `Validate()` | 単純・JSON や DB と変換しやすい / 不正な組み合わせを**コンパイル時**には防げない |
| インターフェース + 状態ごとの型 | `type State interface{ isState() }` と `Pending{}`・`Succeeded{Repo ...}` | 状態ごとのフィールドが型で決まる / 型スイッチが増え、網羅性はコンパイラが検査しない |
| 非公開フィールド + コンストラクタ | `func NewSucceeded(...) RepositoryRequest` だけで作らせる | 作り方を制限できる / 他のパッケージから自由に組み立てられない |

このプロジェクトは1つ目を選んだ([ADR-0004](../adr/0004-domain-model-without-unions.md))。

**`switch` の網羅性**: Go のコンパイラは `switch` が全ケースを網羅しているかを検査しない。`default` で「未知の値」を必ず扱うこと
(`exhaustive` などのリンターで検査する方法もある)。

**`for` のループ変数**: Go 1.22 から、ループ変数は**反復ごとに新しく作られる**。以前は全反復で共有されていて、goroutine やクロージャで捕まえるとバグになった。

```go
for _, s := range domain.AllStatuses {
	go func() { fmt.Println(s) }() // Go 1.22 以降は、各 goroutine がそれぞれの s を見る
}
```

## 4. 実装する機能

型の定義(`RequestStatus`・`RepositorySpec`・`RepositoryRequest` など)は**用意済み**。読んで理解すること。
Go は**パッケージ単位でコンパイル**するので、型が無いと他のすべてがコンパイルできない。そのため、この教材では型とシグネチャを用意し、中身を書いてもらう([ADR-0003](../adr/0003-starter-generation.md))。

### `request.go`

- `(RequestStatus) Valid() bool` — 定義済みの4つの状態なら true
- `ParseRequestStatus(s string) (RequestStatus, error)` — 未知の値ならエラー(大文字・小文字は区別する)
- `(Visibility) Valid()`・`(OwnerType) Valid()`
- `(RepositoryRequest) Validate() error` — 状態ごとに「持つべきフィールド」を持っているか。表は `request.go` のコメント。
  不正なら `ErrInvalidRequest` を **`%w` でラップ**したエラーを返す(`fmt.Errorf("%w: ...", ErrInvalidRequest, ...)`)

### `statemachine.go`

- `CanTransition(from, to) bool` — 許される遷移は PENDING→PROCESSING、PROCESSING→SUCCEEDED、PROCESSING→FAILED の3つだけ
- `IsTerminal(s) bool` — SUCCEEDED と FAILED。未知の状態は false
- `CheckTransition(from, to) error` — 遷移できなければ `*InvalidTransitionError`(用意済み)

## 5. 実装対象ファイル

`starter/internal/domain/request.go`・`starter/internal/domain/statemachine.go` の `panic(notimpl.Ex("01"))` の箇所。

## 6. 受け入れ条件

`exercises/ex01/domain_test.go` の `t.Run` の名前が受け入れ条件。例: 「許される遷移は PENDING→PROCESSING、PROCESSING→SUCCEEDED / FAILED の3つだけ」

## 7. テスト方法

```bash
go run ./scripts/exercise 01
cd starter && go vet ./... && gofmt -l .   # 静的検査とフォーマット
```

## 8. 段階的なヒント

<details><summary>ヒント1(考え方)</summary>

遷移の表は `map[RequestStatus][]RequestStatus` で表せる。`CanTransition` は表を引いて探すだけ、`IsTerminal` は「次の状態が無い」こと。
`Validate` は `switch r.Status` で状態ごとに条件を書き、`default` で未知の状態を扱う。
</details>

<details><summary>ヒント2(Go の書き方)</summary>

- マップの「キーがあるか」は `next, ok := m[key]`(カンマ ok)。無いキーを引くとゼロ値(ここでは nil スライス)が返る
- スライスに含まれるかは `slices.Contains(next, to)` でも書ける
- ポインタが nil かは `r.StartedAt == nil`
</details>

<details><summary>ヒント3(ほぼ答え)</summary>

```go
var allowedTransitions = map[RequestStatus][]RequestStatus{
	StatusPending:    {StatusProcessing},
	StatusProcessing: {StatusSucceeded, StatusFailed},
	StatusSucceeded:  {},
	StatusFailed:     {},
}

func IsTerminal(s RequestStatus) bool {
	next, ok := allowedTransitions[s]
	return ok && len(next) == 0
}
```
</details>

## 9. 発展課題

- 状態ごとの型(`type Succeeded struct{...}`)とインターフェースで `RepositoryRequest` を設計し直し、今の設計と比べる
- `RequestStatus` を `string` ではなく `int` + `iota` で定義し、`String()` を `go generate`(`stringer`)で生成する。JSON や DB との変換はどうなる?
- `golangci-lint` の `exhaustive` リンターを有効にして、`switch` の網羅性を検査する

## 10. 完了後に理解しておくべきこと

1. 定義型 `type RequestStatus string` と `string` の違いは? なぜ定義型にするのか
2. 名前の大文字・小文字で何が変わる?
3. `RepositoryRequest` の `StartedAt` をポインタ(`*time.Time`)にしたのはなぜ? ゼロ値の `time.Time{}` で表すと何が困る?
4. Union 型がない Go で、不正な状態をどこで防いでいる?(コンパイル時・実行時・DB)
5. `switch` に `default` を書かないと、何が起きうる?
