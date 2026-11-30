# forge-yourself-by-golang

**Go でバックエンドを作れるようになるための、15週間の学習プロジェクト。**
題材は、GitHub リポジトリの作成を受け付ける小さなバックエンド `Repository Provisioning Service`。
[forge-yourself-by-typescript](https://github.com/heyshi-organization/forge-yourself-by-typescript)(TS版)と同じ題材・同じ考え方で作った Go 版。

> net/http + encoding/json/v2 + log/slog + database/sql(SQLite)+ go-github / goroutine・channel・context / 冪等性・障害からの復旧・タイムアウトとリトライ /
> テーブル駆動テスト・Fuzzing・synctest・ミューテーション検査 / セキュリティ(CodeQL・gosec・govulncheck)/ CI

目的は、完成したコードを手に入れることではない。**あなた自身**が、要件を理解し、設計し、実装し、テストし、品質を担保できるようになること。

---

## ⚠️ 最初に: 完成形(`reference/`)は見ない

このリポジトリには**完成形の実装**がある(`reference/`)。しかしそれは**答え合わせ・詰まったときの最後の手段**。
`docs/` と `starter/` だけで学習を進められるように作ってある。

| 場所 | 役割 | 学習中の扱い |
|---|---|---|
| [`docs/`](docs/) | 設計書・ADR・ロードマップ・課題 | **読む**(ここから始める) |
| [`starter/`](starter/) | 未完成のアプリ | **ここにコードを書く** |
| [`exercises/`](exercises/) | 課題の受け入れテスト | 実行して合否を確認(中身は仕様書として読んでよい) |
| [`security-labs/`](security-labs/) | 脆弱性の演習(課題14) | 課題14で使う |
| [`scripts/`](scripts/) | 課題の実行・starter の生成・演習のツール | 使う |
| `reference/` | 完成形 | **最後の手段**。見たら、閉じて自分で書き直す |

## 学習を始める(5分)

このリポジトリはテンプレート。**払い出した自分のリポジトリ**で進める。手順: [テンプレートから払い出して学習を始める](docs/using-this-template.md)

```bash
# 1. テンプレートから自分のコピーを作る(public がおすすめ)
gh repo create <owner>/<repo> --public --template heyshi-organization/forge-yourself-by-golang
git clone https://github.com/<owner>/<repo>.git && cd <repo>

# 2. 環境(Go 1.27 以上。古い Go でも、go.mod の toolchain 行で 1.27.4 が自動で入る)。詳細: docs/development-environment.md
go version

# 3. 完成形で、すべての課題の受け入れテストが通ることを確かめる(教材が壊れていないことの確認)
go run ./scripts/exercise -verify

# 4. 進捗を見る → 課題01から始める
go run ./scripts/exercise
```

**読む順番**

1. [プロジェクト概要](docs/project-overview.md) → [学習ロードマップ](docs/learning-roadmap.md)(15週間の計画)
2. [課題01](docs/exercises/01-basics-and-types.md) を読み、`starter/internal/domain/` に自分で実装 → `go run ./scripts/exercise 01`
3. 通ったら次の課題へ。詰まったら、課題文の**ヒント1 → 2 → 3**

AI(Claude など)を使うときは、**自分の案を先に書いて**レビューしてもらう/エラーの原因を調べる/選択肢を比べる。「全部書いて」は頼まない。
(AI が使えなくなっても、`docs/` を読めば続けられる)

## 課題(15個 + 最終課題)

| 週 | 課題 | 主題 |
|---|---|---|
| 1 | [01 基本と型](docs/exercises/01-basics-and-types.md) | モジュール・定義型・構造体・メソッド・ゼロ値 |
| 2 | [02 スライス・マップ・ジェネリクス](docs/exercises/02-slices-maps-generics.md) | スライスの共有・rune・ジェネリクス・イテレータ |
| 3 | [03 インターフェース](docs/exercises/03-interfaces.md) | 暗黙の実装・io.Writer・値/ポインタレシーバ |
| 4 | [04 エラー処理](docs/exercises/04-errors.md) | ラップ・errors.Is/As/AsType・errors.Join |
| 5 | [05 goroutine と channel](docs/exercises/05-goroutines-and-channels.md) | goroutine・channel・select・sync・-race |
| 6 | [06 context とタイムアウト・リトライ](docs/exercises/06-context-timeout-retry.md) | context・指数バックオフ・synctest |
| 7 | [07 入力値検証と設定](docs/exercises/07-validation-and-config.md) | encoding/json/v2・環境変数 |
| 8 | [08 HTTP API](docs/exercises/08-http-api.md) | net/http・ミドルウェア・graceful shutdown |
| 9 | [09 パッケージ設計と DI](docs/exercises/09-packages-and-di.md) | 依存の向き・Functional Options |
| 10 | [10 テストとベンチマーク](docs/exercises/10-testing.md) | テーブル駆動・Fuzzing・ミューテーション検査 |
| 11 | [11 外部API連携とエラー分類・ログ](docs/exercises/11-external-api-and-logging.md) | go-github・エラー分類・slog |
| 12 | [12 データベース](docs/exercises/12-database.md) | database/sql・SQLite・制約・embed |
| 13 | [13 冪等性と障害からの復旧](docs/exercises/13-idempotency-and-recovery.md) | Idempotency-Key・reconcile |
| 14 | [14 セキュリティ](docs/exercises/14-security.md) | 脆弱性・CodeQL・gosec・govulncheck |
| 15 | [15 CI/CD とリリース](docs/exercises/15-ci-cd-and-release.md)・[16 最終](docs/exercises/16-final-project.md) | GitHub Actions・クロスコンパイル・pprof・レビュー |

各課題: 目的 / 概念 / 背景知識 / 機能 / 対象ファイル / 受け入れ条件 / テスト方法 / **段階的ヒント** / 発展課題 / 理解すべきこと。
Go 特有のトピック(goroutine・defer・インターフェース・ゼロ値など)がどの課題に入っているかは [プロジェクト概要](docs/project-overview.md#go-特有のトピックと扱う課題) を参照。

## よく使うコマンド

```bash
go run ./scripts/exercise                 # 課題の進捗一覧
go run ./scripts/exercise 03              # 課題03の受け入れテスト(詳細)
go run ./scripts/lab status               # セキュリティ演習(課題14)
cd reference && GITHUB_CLIENT=fake DB_PATH=:memory: go run ./cmd/server   # 完成形を起動(GitHub に接続しない)
```

全コマンド: [開発環境](docs/development-environment.md#よく使うコマンド)

## 作るもの(Repository Provisioning Service)

```
クライアント ──HTTP──▶ サービス ──HTTPS──▶ GitHub API
                         └──▶ SQLite(要求と結果)
POST /v1/repository-requests   Idempotency-Key 必須。リポジトリ作成を依頼(冪等)
GET  /v1/repository-requests   一覧            GET /v1/repository-requests/{id}  詳細・処理状態
```

- 入力検証・状態管理(PENDING→PROCESSING→SUCCEEDED/FAILED)・冪等性・タイムアウト/リトライ・構造化ログ・エラーの出し分け
- **Go のツールチェーンだけで完結**(Docker・クラウド・C コンパイラは不要。`-race` を使うときだけ C コンパイラが要る)。**認証はない(ローカル専用)**。既定で `127.0.0.1` のみ
- API 仕様: [docs/api-specification.md](docs/api-specification.md)

## ドキュメント

| | |
|---|---|
| 設計 | [アーキテクチャ](docs/architecture.md) · [シーケンス図](docs/sequence-diagrams.md) · [API 仕様](docs/api-specification.md) · [DB 設計](docs/database-design.md) · [ADR(設計判断)](docs/adr/README.md) |
| 品質 | [テスト戦略](docs/testing-strategy.md) · [CI/CD](docs/ci-cd.md) · [セキュリティ設計](docs/security-design.md) |
| 学習 | [ロードマップ](docs/learning-roadmap.md) · [課題一覧](docs/exercises/README.md) · [用語集](docs/glossary.md) · [発展課題](docs/advanced-topics.md) |
| 運用 | [開発環境](docs/development-environment.md) · [GitHub 側の設定](docs/github-settings.md) · [要件定義](docs/requirements.md) · [テンプレートの使い方](docs/using-this-template.md) |

## 公開リポジトリとしての注意

このリポジトリは **public**。**秘密情報・個人情報をコミットしない**(`go run ./scripts/checksecrets`)。
トークンは環境変数だけで扱い、`.env` はコミットされない。詳細: [セキュリティ設計](docs/security-design.md)。脆弱性の報告: [SECURITY.md](SECURITY.md)。

## 技術スタック

Go 1.27 · net/http · encoding/json/v2 · log/slog · database/sql + modernc.org/sqlite · google/go-github v93 · golang.org/x/sync ·
testing(synctest・Fuzzing)· golangci-lint v2 · govulncheck · GitHub Actions · CodeQL · Dependabot。選定理由: [ADR-0001](docs/adr/0001-technology-selection.md)。
