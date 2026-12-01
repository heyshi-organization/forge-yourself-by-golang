# 課題07: 入力値検証と設定

**週7** / 実装場所: `starter/internal/input/input.go`、`starter/internal/config/config.go`

## 1. 課題の目的

外から入ってくる値(HTTP のボディ・ヘッダ・クエリ、環境変数)を、**信用せずに検証してから**、アプリの値に変換する。

## 2. 学習する概念

`encoding/json/v2`(Go 1.27 で正式採用)/ 構造体タグ / 未知の項目・重複した項目・不正な UTF-8 の拒否 / JSON Pointer / 「値が無い」と「ゼロ値」の区別(ポインタのフィールド)/
`net/url` のクエリ / `strconv` / 環境変数 / `time.ParseDuration` / 秘密情報の扱い(`secret.String`)/ Mass Assignment

## 3. 背景知識

**静的型付けでも検証は要る**: TS版では「型は実行時に消えるから、Zod で検証する」と学んだ。Go の型は実行時にも残るが、
`json.Unmarshal` が保証するのは「**型が合っていること**」だけ。名前の形式・長さ・必須かどうか・組み合わせは、自分で検証する。

**構造体タグ**: `json:"owner"` のような文字列。`encoding/json` は**リフレクション**でタグを読み、JSON のキーとフィールドを対応づける。

**`encoding/json` と `encoding/json/v2`**: Go 1.27 で `encoding/json/v2` が正式に入り、`encoding/json` も v2 の実装で動くようになった。
ただし `encoding/json`(v1 の API)は**互換性のために v1 の振る舞い**を保っている。実際に試すと、次のような違いがある。

| 入力 | `encoding/json`(v1 の API) | `encoding/json/v2` |
|---|---|---|
| 未知の項目 | 既定では無視(`DisallowUnknownFields` で拒否) | 既定では無視(`json.RejectUnknownMembers(true)` で拒否) |
| 同じ項目が2回(`{"a":1,"a":2}`) | 受け付ける(後の値が勝つ) | **拒否** |
| 項目名の大文字・小文字 | 区別しない(`"Name"` が `name` に入る) | **区別する** |
| 不正な UTF-8 | 受け付ける | **拒否** |
| エラーの位置 | 文字列のみ | `JSONPointer`(`/topics/0`)で分かる |

重複した項目や大文字・小文字の揺れは、「検証した値と、実際に使われる値が違う」攻撃につながる。このプロジェクトは v2 を使う([ADR-0006](../adr/0006-json-v2.md))。

**「無い」と「ゼロ値」**: `Owner string` だと、`"owner"` が無いのか `""` なのか区別できない。ポインタ(`*string`)にすれば、無いときは nil になる。

**Mass Assignment**: リクエストを、保存用の構造体(権限などのフィールドを持つ)にそのまま読み込むと、利用者が送ってはいけない項目まで設定できてしまう。
**入力専用の型**に読み込み、**未知の項目を拒否**する(セキュリティ演習04)。

**エラーメッセージに入力値を含めない**: 入力値には秘密(誤って貼られたトークン)や攻撃文字列が入りうる。「どの項目が・なぜ」だけを返す。

**環境変数**: `os.LookupEnv` は「設定されていない」と「空」を区別できる。テストしやすいように、`Load` は `lookup` 関数を引数で受け取る。

## 4. 実装する機能

### `input.go`

- `DecodeCreateRequest(r io.Reader) (domain.RepositorySpec, error)` — 規則はコメントと [API 仕様](../api-specification.md)。
  問題は**すべて**集めて `apperr.Validation(errors.Join(...))`。JSON として読めない場合のパスは `"(body)"`。上限超過は PAYLOAD_TOO_LARGE
- `ValidateIdempotencyKey(key)` — 空なら REQUIRED、形が違えば INVALID
- `ValidCorrelationID(id)` — 8〜64文字の `[A-Za-z0-9._-]`
- `ParseListQuery(q url.Values)` — limit(1〜100・既定20)、offset(0〜1000000)、status。未知のキー・重複は VALIDATION_ERROR

### `config.go`

- `Load(lookup) (Config, error)` — 表はコメント。問題は `*config.Error` を `errors.Join` で**すべて**返す。**値をメッセージに含めない**
- トークンは `secret.String`(用意済み)に入れる。`fmt` や `slog` で表示しても `[REDACTED]` になる

## 5. 実装対象ファイル

`starter/internal/input/input.go`・`starter/internal/config/config.go`

## 6. 受け入れ条件

`exercises/ex07/` のテスト名。例: 「同じ項目が重複」「未知の項目(Mass Assignment を防ぐ)」「エラーメッセージに値を含めない」

## 7. テスト方法

```bash
go run ./scripts/exercise 07
```

## 8. 段階的なヒント

<details><summary>ヒント1</summary>

```go
var body createBody
err := json.UnmarshalRead(r, &body, json.RejectUnknownMembers(true))
```

(`import json "encoding/json/v2"`)。`UnmarshalRead` は、JSON の後ろに余分なデータがあれば失敗する。
</details>

<details><summary>ヒント2</summary>

エラーの種類で分ける。

```go
if _, ok := errors.AsType[*http.MaxBytesError](err); ok { ... PAYLOAD_TOO_LARGE }
if e, ok := errors.AsType[*json.SemanticError](err); ok && e.JSONPointer != "" {
	errors.Is(err, json.ErrUnknownName) // 未知の項目か
}
if e, ok := errors.AsType[*jsontext.SyntacticError](err); ok && errors.Is(err, jsontext.ErrDuplicateName) { ... }
```

`JSONPointer` の `"/topics/0"` を `"topics.0"` にする。
</details>

<details><summary>ヒント3</summary>

項目ごとの検証は `switch { case body.Owner == nil: ... case !domain.ValidOwner(*body.Owner): ... default: spec.Owner = *body.Owner }` の形を繰り返す。
問題は `[]error` に `&apperr.FieldError{Path: ..., Message: ...}` を足していき、最後に `errors.Join`。
</details>

## 9. 発展課題

- `go-playground/validator` のような構造体タグで検証するライブラリで書き直し、何が見えにくくなるかを考える
- エラーの形式を RFC 9457(Problem Details for HTTP APIs)にする
- `encoding/json`(v1 の API)で同じことをするには、何が足りない?

## 10. 完了後に理解しておくべきこと

1. 型があるのに、なぜ入力を検証する必要がある?
2. 重複した項目を受け付けると、どんな問題が起きうる?
3. エラーメッセージに入力値を含めない理由は?
4. `HOST=0.0.0.0` をそのまま受け付けない理由は?
5. 設定のエラーを1つずつではなく、すべて返すと何が嬉しい?
