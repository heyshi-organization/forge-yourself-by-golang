# 要件定義

## 機能要件

| # | 要件 | 実装 |
|---|---|---|
| F1 | リポジトリ作成の要求を受け付ける(owner・ownerType・name・description・visibility・autoInit・topics) | `POST /v1/repository-requests` |
| F2 | 要求の一覧を取得する(状態で絞り込み・ページング) | `GET /v1/repository-requests` |
| F3 | 要求の詳細(処理状態・作成結果)を取得する | `GET /v1/repository-requests/{id}` |
| F4 | 状態を PENDING → PROCESSING → SUCCEEDED / FAILED で管理し、不正な遷移をさせない | `domain`・`store`(compare-and-set・CHECK 制約) |
| F5 | 入力を検証する(必須・長さ・形式・列挙値・未知の項目・重複した項目) | `input` |
| F6 | エラーを分類し、利用者に返す情報と内部のログを分ける | `apperr`・`github.Classify`・`httpapi` |
| F7 | 構造化ログ(要求 ID・結果・外部 API の呼び出し・エラー・処理時間)。秘密を出さない | `logging`・`log/slog` |
| F8 | 冪等性(Idempotency-Key)。外部 API の途中の障害でも重複作成しない | `service.Submit`・`Recover` |
| F9 | 外部 API のタイムアウトとリトライ(指数バックオフ・回数の上限・レート制限・再試行してはいけないエラー) | `retry`・`provision` |
| F10 | 起動時に、中断されたまま残っている要求を復旧する | `service.RecoverStale` |

## 非機能要件

| # | 要件 |
|---|---|
| N1 | ローカルの Go のツールチェーンだけで、起動・テスト・Lint・カバレッジが完結する(Docker・クラウド不要) |
| N2 | 既定でループバック(127.0.0.1)にだけバインドする。認証は無い(ローカル専用) |
| N3 | 通常のテストはネットワークに接続しない(GitHub は Fake)。実 API のテストは手動で明示的に行う |
| N4 | すべての外部呼び出しにタイムアウトがある。HTTP サーバーにもタイムアウトがある |
| N5 | 複数の goroutine から同時に呼ばれても、データ競合しない(`go test -race`) |
| N6 | SIGINT / SIGTERM で、処理中のリクエストを返してから止まる(graceful shutdown) |
| N7 | cgo を使わない(単一バイナリ・クロスコンパイル) |

## セキュリティ要件

[セキュリティ設計](security-design.md) を参照。入力検証・SQL インジェクション対策・エラー情報の秘匿・秘密情報の管理・ログの秘匿・
CI の最小権限・SHA 固定・SAST(CodeQL・gosec)・SCA(govulncheck・Dependency Review・Dependabot)・Secret Scanning。

## 学習要件

- 15週間のロードマップと、課題ごとの受け入れテスト・段階的ヒント・発展課題がある
- 完成形を見ずに学習を始められる。AI が使えなくても、`docs/` で続けられる
- 課題は番号順に進められ、課題 N は課題 N までの実装だけで合格できる(CI で検査)

## 完了条件

[Issue #1](https://github.com/heyshi-organization/forge-yourself-by-golang/issues/1) と、TS版の指示書(`PROJECT_INSTRUCTIONS.md`)の完了条件を、Go に読み替えたもの。
検証の結果は、PR の説明に記録する。
