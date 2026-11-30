# ADR-0013: セキュリティ演習の隔離

- 状態: 採用
- 日付: 2026-11-30

## 決定

- 脆弱なコードは `security-labs/<演習>/vulnerable/app.go.txt` に `.txt` で保管する。main ではビルド・テスト・CodeQL の解析の対象にならない
- `go run ./scripts/lab start NN` で `exercise/sec-*` ブランチを作り、`lab-workspace/`(独自の go.mod を持つモジュール)に展開する
- CodeQL のワークフローは、`lab-workspace/go.mod` があればそれもビルドする(exercise/* ブランチの PR で検出結果を見られる)
- Exercise Guard が、exercise/* ブランチと `lab-workspace/` を main にマージさせない
- 演習のテストは `httptest` と偽の `RoundTripper` だけで動き、ネットワークに出ない。秘密はダミーで、実在の形式(`ghp_` など)を避ける
- CI の `lab verify` で、脆弱版のテストが失敗し、修正版が通ることを確かめる(コンパイルできることも確かめる)

## 未検証

CodeQL(Go)が各演習の脆弱版で何を検出するかは、まだ実際の PR で測っていない([security-labs/README.md](../../security-labs/README.md))。
