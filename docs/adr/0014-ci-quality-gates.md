# ADR-0014: CI の品質ゲート

- 状態: 採用
- 日付: 2026-11-30

## 決定

PR は次がすべて成功しないとマージできない(Ruleset で設定する)。

- フォーマット(`gofmt -l`)・`go mod tidy -diff`・`go mod verify`・`go vet`
- `go test -race`(reference)・教材の整合性(`genstarter -check`・`exercise -verify`・`-check-order`・`lab verify`)
- golangci-lint v2(errcheck・staticcheck・gosec・errorlint・bodyclose・noctx・rowserrcheck・sqlclosecheck など)
- govulncheck(呼ばれるコードの既知の脆弱性。`go.mod` の `tool` で版を固定)
- クロスコンパイル(4つの OS/CPU)
- CodeQL・Dependency Review(High 以上)・Exercise Guard

ワークフローは `permissions: {}` + job ごとの最小権限、Action の SHA 固定、`persist-credentials: false`、値は `env` 経由。`go run ./scripts/exercise 15 -reference` で検査する。

## 採らなかったもの

カバレッジの閾値: 数字を追うと、意味の無いテストが増えやすい。代わりに受け入れテストとミューテーション検査で質を見る。
