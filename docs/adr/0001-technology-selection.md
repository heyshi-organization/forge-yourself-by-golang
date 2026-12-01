# ADR-0001: 技術選定

- 状態: 採用
- 日付: 2026-11-30

## 背景

TS版と同じ題材を Go で作る。学習の焦点は「Go の言語・標準ライブラリ・並行処理」と「障害・冪等性・セキュリティ・テスト」。学習対象でない技術に時間を使わない。

## 決定

| 領域 | 採用 | 主な理由 | 採らなかった案 |
|---|---|---|---|
| Go | 1.27(`toolchain go1.27.4`) | `encoding/json/v2`・`testing/synctest`・`errors.AsType`・`new(式)` などを使える。2026-11-30 時点の最新 | 1.26(json v2 が実験的) |
| HTTP | 標準の `net/http`(ServeMux) | Go 1.22 からメソッドとパスの変数が使え、外部のルーターが要らない。標準を学ぶことが目的に合う | Gin・Echo・chi |
| JSON | `encoding/json/v2` | 重複した項目・大文字小文字の揺れ・不正な UTF-8 を既定で拒否([ADR-0006](0006-json-v2.md)) | `encoding/json`(v1 の API) |
| 入力検証 | 自分で書く関数 | 何を検証しているかが見える。構造体タグの検証は発展課題で比べる | go-playground/validator |
| ログ | 標準の `log/slog` | 構造化ログ・`ReplaceAttr`・`LogValuer` が標準にある | zap・zerolog |
| DB | SQLite + `database/sql` + `modernc.org/sqlite` | サーバー不要。cgo 不要でクロスコンパイルしやすい([ADR-0010](0010-sqlite.md)) | mattn/go-sqlite3(cgo)・PostgreSQL |
| GitHub | `google/go-github` v93 | TS版の Octokit に相当。エラー型を `errors.As` で判定する練習になる([ADR-0005](0005-github-client.md)) | net/http で自分で書く(発展課題) |
| 並行処理の補助 | `golang.org/x/sync`(errgroup は発展課題で比較) | 準標準 | — |
| テスト | 標準の `testing`(synctest・Fuzzing)のみ | 依存を増やさない([ADR-0011](0011-testing-strategy.md)) | testify・gomock |
| Lint | golangci-lint v2 | errcheck・staticcheck・gosec などをまとめて実行 | 個別のツール |
| SCA | govulncheck(`go.mod` の `tool` で固定)・Dependency Review・Dependabot | 呼ばれるコードの脆弱性だけを報告する | — |
| SAST | CodeQL(Go)・gosec | public リポジトリで無料 | — |

## 結果

外部の依存は go-github・modernc.org/sqlite(と、その依存)・x/sync だけ。それ以外は標準ライブラリで書く。
