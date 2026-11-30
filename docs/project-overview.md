# プロジェクト概要

## 目的

Go を中心としたバックエンドの開発を通じて、実践的なソフトウェアエンジニアリングの力を身につける。最終的に、次を**自分の力で**できる状態を目指す。

- 要件を整理し、パッケージの構成と責務を設計できる
- Go の型・インターフェース・エラー・並行処理の考え方を理解し、Go らしいコードを書ける
- 外部 API との連携・タイムアウト・リトライ・冪等性を設計できる
- テストを設計し、実装の品質を自分で検証できる
- セキュリティ上のリスクを理解し、コードと開発プロセスに対策を組み込める
- CI で品質を担保し、Go のアプリを配る形にできる
- 自分の設計の意図とトレードオフを説明できる

期間は約15週間、平日1日1時間(週5時間)を想定する。

## 作るもの

`Repository Provisioning Service`: HTTP API でリポジトリ作成の要求を受け付け、入力を検証し、GitHub API でリポジトリを作り、結果を SQLite に保存する。
後から API で処理の状態と結果を参照できる。題材と API 仕様は [TS版](https://github.com/heyshi-organization/forge-yourself-by-typescript) と同じ。

## 学習の進め方

完成形(`reference/`)を用意しておき、学習者は同じ要件を読んで、**自分で** `starter/` に実装する。
課題ごとに受け入れテスト(`exercises/`)があり、`go run ./scripts/exercise NN` で合否が分かる。

AI は「自分の案のレビュー」「エラーの原因調査」「設計の選択肢の比較」に使う。実装を任せることは目的にしない。

## Go 特有のトピックと、扱う課題

| トピック | 課題 |
|---|---|
| モジュール・パッケージ・公開/非公開・`go` コマンド(`run`・`test`・`vet`・`doc`)・`gofmt` | 01 |
| 定義型・定数・構造体・メソッド・ポインタ・ゼロ値・`switch`・ループ変数(Go 1.22) | 01 |
| スライス(`len`/`cap`・`append` で配列を共有する問題)・マップ・`string`/`rune`/UTF-8・`min`/`max` | 02 |
| ジェネリクス・イテレータ(`range` over func・`iter`)・`slices`/`maps` | 02 |
| インターフェース(暗黙の実装・`io.Writer`・`fmt.Stringer`・`hash.Hash`)・値/ポインタレシーバ・埋め込み | 03・08・09 |
| エラー(`%w`・`errors.Is`/`As`/`AsType`・番兵エラー・`errors.Join`・nil インターフェースの罠)・`panic`/`recover` | 04・08・09 |
| goroutine・channel・`select`・`sync`(Mutex・Once・WaitGroup)・`sync/atomic` | 05 |
| 並行処理のパターン(セマフォ・ワーカープール・errgroup)・データ競合と `-race`・goroutine リーク | 05・06 |
| `context`(キャンセル・期限・原因・`WithoutCancel`・値) | 06・08・09 |
| `encoding/json/v2`・構造体タグ・リフレクションの基礎 | 07 |
| `net/http`(ServeMux のパターン・ミドルウェア・サーバーのタイムアウト・graceful shutdown)・`httptest` | 08 |
| パッケージ設計・`internal/`・Functional Options・Composition Root | 09 |
| テーブル駆動テスト・サブテスト・Fuzzing・ベンチマーク(`b.Loop`)・`testing/synctest`・カバレッジ | 10 |
| `log/slog`(構造化ログ・`ReplaceAttr`・`LogValuer`)・`regexp`(RE2)・`iota` | 11 |
| `database/sql`・`sql.Null[T]`・トランザクション・`embed`・cgo を使わないドライバ | 12 |
| `os.Root`・`html/template` と `text/template`・`unsafe`(紹介のみ) | 14 |
| `go.mod` の `tool` ディレクティブ・クロスコンパイル・`-trimpath`・`-ldflags`・`pprof` | 15 |
| `go generate`(`stringer`)・build タグ・`sync.Pool`・エスケープ解析 | 発展課題 |

## リポジトリの構成

```
.
├── README.md
├── go.mod                 # ルートのモジュール(scripts/ のツール。govulncheck を tool で固定)
├── docs/                  # 設計書・ADR・課題・ロードマップ
├── reference/             # 完成形(モジュール example.com/rps)
│   ├── cmd/server/        # main
│   └── internal/          # domain・page・clock・ids・apperr・conc・retry・input・config・secret・
│                          # httpapi・service・store・github・provision・logging・app・notimpl
├── starter/               # 学習者が書く場所(reference から scripts/genstarter で生成。同じモジュール名)
│   └── ci/ci.yml          # 課題15の雛形
├── exercises/             # 受け入れテスト(exNN/)とミュータント(mutants/)
├── security-labs/         # セキュリティ演習(脆弱なコードは .txt)
├── scripts/
│   ├── exercise/          # 課題の実行・ミューテーション検査・ワークフローの検査
│   ├── genstarter/        # reference から starter を生成
│   ├── lab/               # セキュリティ演習
│   └── checksecrets/      # 秘密情報・個人情報の簡易検査
└── .github/               # CI・CodeQL・Dependency Review・Exercise Guard・Dependabot
```

## 範囲外

Docker・Kubernetes・クラウドの実行環境・認証・複数インスタンスでの運用・Backstage との連携は、必須の範囲に含めない([発展課題](advanced-topics.md))。
