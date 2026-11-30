# ADR-0009: エラー処理の方針

- 状態: 採用
- 日付: 2026-11-30

## 決定

- 想定しているエラーは `*apperr.Error`(コード・RequestID・Issues・RetryAfter・内部の Detail・原因 Err)。コードごとの HTTP ステータスと定型文は `apperr` のカタログに1か所で持つ
- エラーは `%w` でラップし、判定は `errors.Is` / `errors.As` / `errors.AsType`。`==` と型アサーションは使わない(golangci-lint の errorlint で検査)
- 入力エラーは `*apperr.FieldError` を `errors.Join` でまとめ、`apperr.Validation` で VALIDATION_ERROR にする(すべての問題を返す)
- 利用者には定型文と相関 ID だけを返し、原因はログにだけ出す。500 以上はエラーログ
- `panic` はバグだけ。HTTP ハンドラの panic はミドルウェアで回復し、プロビジョナーの panic はサービスで回復して要求を FAILED にする
- 戻り値の型は `error`(具体的な型のポインタにしない。nil インターフェースの罠)

## 採らなかった案

Result 型(`Result[T, E]`): Go の慣用ではなく、標準ライブラリや他のライブラリと噛み合わない。TS版との違いとして課題02・04で説明する。
