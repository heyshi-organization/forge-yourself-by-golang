# 課題04: エラー処理

**週4** / 実装場所: `starter/internal/apperr/apperr.go`

## 1. 課題の目的

Go のエラーは**ただの値**(`error` インターフェース)。例外は無く、関数は `(結果, error)` を返し、呼び出し側が毎回確かめる。
この課題では、アプリ全体で使う**エラーの型とカタログ**を作り、**ラップ・判定・取り出し**の作法を身につける。

## 2. 学習する概念

`error` インターフェース / `errors.New` / `fmt.Errorf` の `%w`(ラップ)/ `errors.Is`・`errors.As`・`errors.AsType`(Go 1.26)/ `Unwrap` / `Is` メソッド /
番兵エラー(sentinel)とカスタムエラー型 / `errors.Join`(Go 1.20)/ nil インターフェースの罠 / `panic`・`recover` を使う場面

## 3. 背景知識

**エラーはインターフェース**:

```go
type error interface { Error() string }
```

`Error()` を持つ型なら何でもエラーになる。情報を持たせたいときは構造体にする(`*apperr.Error`・`*github.APIError`)。

**ラップ**: 原因を残しつつ、文脈を足す。

```go
if err := db.Ping(); err != nil {
	return fmt.Errorf("DB に接続できません: %w", err) // %w で「包む」。%v だと文字列になり、原因が失われる
}
```

**判定と取り出し**: ラップされていても、連鎖をたどって調べる。

```go
errors.Is(err, store.ErrNotFound)               // 連鎖の中に、この値(番兵エラー)があるか
var e *apperr.Error; errors.As(err, &e)          // 連鎖の中に、この型があれば取り出す
e, ok := errors.AsType[*apperr.Error](err)       // Go 1.26〜。型パラメータで書ける
```

`==` や型アサーション(`err.(*apperr.Error)`)は、**ラップされていると失敗する**ので使わない。

**`Is` メソッド**: 型が `Is(target error) bool` を持つと、`errors.Is` がそれを使う。「コードが同じなら同じエラー」のような比べ方ができる。

**`errors.Join`**: 複数のエラーを1つにまとめる。`Unwrap() []error` を持つ。入力検証で「すべての問題」を返すのに使う。

**nil インターフェースの罠**:

```go
func validate() *apperr.Error { return nil }
var err error = validate() // err != nil になる!(型 *apperr.Error が入っている)
```

エラーを返す関数の戻り値の型は、`*MyError` ではなく **`error`** にして、問題が無いときは素の `nil` を返す。

**panic を使う場面**: 「プログラムのバグ」(起こりえないはずの状態)だけ。入力の誤りや外部の障害は error で返す。
HTTP サーバーでは、ハンドラの panic を `recover` で拾って 500 にする(課題08)。

## 4. 実装する機能(`apperr.go`)

- `New(code)`・`Wrap(code, err)`
- `(*Error) Error()` — `"CODE: Detail: 原因"`(空の部分は省く)
- `(*Error) Unwrap()` — 原因(`Err`)
- `(*Error) Is(target)` — target が `*Error` で Code が同じなら true
- `Status(code)`・`Message(code)`・`Known(code)` — カタログ(`catalog`)を引く。未知のコードは INTERNAL_ERROR 扱い
- `CodeOf(err)` — nil なら ""、連鎖に `*Error` があればそのコード、それ以外は INTERNAL_ERROR
- `Issues(err)` — `errors.Join` や `%w` の中の `*FieldError` を**すべて**、見つかった順に集める(`errors.As` は最初の1つしか取れない)
- `Validation(err) error` — nil なら **素の nil**。そうでなければ VALIDATION_ERROR の `*Error`

## 5. 実装対象ファイル

`starter/internal/apperr/apperr.go`

## 6. 受け入れ条件

`exercises/ex04/apperr_test.go` のテスト名。例: 「nil なら、本当に nil(nil インターフェースの罠を避ける)」

## 7. テスト方法

```bash
go run ./scripts/exercise 04
```

## 8. 段階的なヒント

<details><summary>ヒント1</summary>

`Issues` は、エラーの連鎖を**自分でたどる**再帰関数で書く。連鎖には「1つを包む(`Unwrap() error`)」と「複数を包む(`Unwrap() []error`)」の2種類がある。
</details>

<details><summary>ヒント2</summary>

型スイッチで、インターフェースの形でも分岐できる。

```go
switch e := err.(type) {
case *FieldError:
case interface{ Unwrap() []error }:
case interface{ Unwrap() error }:
}
```
</details>

<details><summary>ヒント3</summary>

```go
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.Code == e.Code
}
```

(`Is` の中では、target はラップされていない値として渡ってくるので、型アサーションでよい)
</details>

## 9. 発展課題

- `errors.As` に渡す変数を `var e apperr.Error`(ポインタでない)にすると何が起きる?
- スタックトレースを持つエラー型を作る(`runtime.Callers`)。標準ライブラリが持たせない理由を考える
- `panic` と `recover` で「例外のような」制御をするコードを書き、なぜ Go では推奨されないかを説明する

## 10. 完了後に理解しておくべきこと

1. `%w` と `%v` の違いは?
2. `==` でエラーを比べてはいけないのはなぜ?
3. 番兵エラー(`var ErrNotFound = errors.New(...)`)とカスタムエラー型は、どう使い分ける?
4. 戻り値の型を `*Error` でなく `error` にする理由は?
5. 利用者に返すエラーと、ログに残すエラーを分けるのはなぜ?
