# ADR-0012: ログ

- 状態: 採用
- 日付: 2026-11-30

## 決定

- `log/slog` の JSON ハンドラ。アクセスログ(method・path・status・bytes・duration・correlationId)と、要求の処理のログ(requestId・operation・attempt・kind・status・duration)
- 秘密を3段で守る: 型(`secret.String` の `LogValue`)・キーの名前(`ReplaceAttr`)・値の形(`ReplaceAttr` + 正規表現)
- パスにクエリ文字列を含めない(トークンなどが入りうる)
- 要求ごとの属性は `logger.With("requestId", id)` で付ける。context に Logger を入れることはしない(依存を引数で明示する)
