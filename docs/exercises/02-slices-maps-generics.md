# 課題02: スライス・マップ・ジェネリクス

**週2** / 実装場所: `starter/internal/domain/names.go`・`clone.go`、`starter/internal/page/page.go`

## 1. 課題の目的

Go で一番よく使うデータ構造(**スライス・マップ・文字列**)の性質と落とし穴を、入力の検査・コピー・ページングを書きながら身につける。
あわせて **ジェネリクス**と **イテレータ**(`range` over func)で、型に依存しない部品を書く。

## 2. 学習する概念

配列とスライス(`len`・`cap`・`append`・`copy`)/ スライスが配列を共有する問題 / nil スライスと空スライス / マップ(カンマ ok・順番が決まっていない・nil マップへの書き込みは panic)/
`string`・`[]byte`・`rune`・UTF-8 / `strings` / 組み込みの `min`・`max` / ジェネリクス(型パラメータ・制約 `any`・`comparable`)/ `slices`・`maps` パッケージ / `iter.Seq` と `range` over func

## 3. 背景知識

**スライスは「配列の窓」**: スライスは (配列へのポインタ, 長さ, 容量) の3つ組。代入や関数への受け渡しでコピーされるのは3つ組だけで、**中の配列は共有**される。

```go
a := make([]string, 2, 10)
b := a                 // b と a は同じ配列を見ている
b[0] = "x"             // a[0] も "x" になる
c := append(a, "y")    // 容量に余裕があるので、同じ配列に書き込まれる
```

だから「引数を変更しない」「呼び出し側と共有しない」を守るには、`copy` や `slices.Clone` で**新しい配列**を作る。

**nil スライスと空スライス**: `var s []string`(nil)と `[]string{}`(空)は、どちらも `len(s) == 0` で `range` も同じように動く。
違いが出るのは JSON(`null` と `[]`)と `== nil` の比較。API の応答では `[]` にしたいので、空スライスを作る。

**マップ**: `v, ok := m[k]` で「キーが無い」と「ゼロ値が入っている」を区別する。**反復の順番は毎回変わる**(わざとランダムにしてある)。
nil マップは読めるが、**書き込むと panic** する(`make` で作る)。集合は `map[T]struct{}` で表すことが多い(値のメモリを使わない)。

**文字列**: Go の `string` は**バイト列**(中身は UTF-8 のことが多いが、保証はない)。`len(s)` は**バイト数**。
`for _, r := range s` は **rune(Unicode のコードポイント)ごと**に読む。文字数は `utf8.RuneCountInString(s)`。

```go
s := "あa"
len(s)                       // 4(「あ」は3バイト)
utf8.RuneCountInString(s)    // 2
s[0]                         // 0xE3(バイト)
```

**ジェネリクス**: 型パラメータで、型に依存しない関数・型を書ける。制約は**インターフェース**で書く(課題03)。

```go
func HasDuplicate[T comparable](items []T) bool { ... } // comparable: == で比べられる型
type Page[T any] struct { Items []T; Total int }        // any: 何でもよい
```

**イテレータ(Go 1.23〜)**: `func(yield func(T) bool)` という形の関数(`iter.Seq[T]`)を、`for v := range seq` で回せる。
`yield` が false を返したら、呼び出し側が `break` したという意味なので、**すぐにやめる**こと。

## 4. 実装する機能

### `domain/names.go`(正規表現を使わずに書く)

`ValidOwner`・`ValidRepositoryName`・`ValidTopic`・`ValidDescription`。規則はファイルのコメントと [API 仕様](../api-specification.md)。
`ValidDescription` は**文字数(rune)**で数えること。

### `domain/clone.go`

- `SortedTopics(topics) []string` — 並べ替えた**新しい**スライス。引数は変更しない。nil でも空スライスを返す
- `HasDuplicate[T comparable](items []T) bool`
- `(RepositoryRequest) Clone() RepositoryRequest` — **深いコピー**。スライスとポインタの先までコピーする。nil は nil のまま

### `page/page.go`

- `Map[T, U any](p Page[T], f func(T) U) Page[U]` — Items が空でも nil でない空スライス
- `Slice[T any](items []T, limit, offset int) Page[T]` — 配列を共有しない
- `Filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T]`

## 5. 実装対象ファイル

上の3ファイルの `panic(notimpl.Ex("02"))` の箇所。

## 6. 受け入れ条件

`exercises/ex02/` のテスト名。例: 「結果を書き換えても引数に影響しない(配列を共有しない)」「途中で break したら、それ以上は元のイテレータから取り出さない」

## 7. テスト方法

```bash
go run ./scripts/exercise 02
```

## 8. 段階的なヒント

<details><summary>ヒント1</summary>

ASCII だけを許す検査は、`for i := 0; i < len(s); i++ { c := s[i] ... }` とバイト単位で見てよい(ASCII 以外のバイトは 0x80 以上なので、どの条件にも当てはまらず弾かれる)。
説明文は rune 単位(`for _, r := range s`)で見る。
</details>

<details><summary>ヒント2</summary>

- 並べ替えた新しいスライス: `out := slices.Clone(in)` してから `slices.Sort(out)`。ただし `slices.Clone(nil)` は nil を返すので、`make([]string, len(in))` + `copy` の方が仕様に合う
- 深いコピー: 構造体の代入 `c := r` は浅いコピー。ポインタは `v := *p; return &v` で中身をコピーする。型パラメータを使うと `clonePtr[T any](p *T) *T` を1つ書けば済む
- `Slice` の範囲: `start := min(max(offset, 0), len(items))`
</details>

<details><summary>ヒント3</summary>

```go
func Filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}
```
</details>

## 9. 発展課題

- `ValidRepositoryName` を `regexp` で書き直し、ベンチマーク(課題10)で速さを比べる
- `Page` に `All() iter.Seq2[int, T]` メソッドを足す
- `append` の容量の増え方を、`cap` を表示して観察する

## 10. 完了後に理解しておくべきこと

1. 関数に渡したスライスを、関数の中で `append` したら、呼び出し側から見て何が起きる?(容量に余裕がある場合・無い場合)
2. nil スライスと空スライスは、どんなときに違いが出る?
3. マップの反復の順番に依存したコードを書くと、何が困る?
4. `len("日本語")` はいくつ? 文字数を数えるには?
5. ジェネリクスを使うべきでないのは、どんなとき?(ヒント: インターフェースで足りるとき)
