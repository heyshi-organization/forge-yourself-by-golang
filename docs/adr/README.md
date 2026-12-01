# ADR(設計判断の記録)

重要な設計判断と、その理由・採らなかった案を記録する。番号は TS版と揃えていない(Go 版で独自)。

| # | 判断 |
|---|---|
| [0001](0001-technology-selection.md) | 技術選定 |
| [0002](0002-architecture.md) | アーキテクチャ(パッケージ構成と同期処理) |
| [0003](0003-starter-generation.md) | starter の生成と受け入れテストの仕組み |
| [0004](0004-domain-model-without-unions.md) | Union 型の無い言語でのドメインモデル |
| [0005](0005-github-client.md) | GitHub クライアントと認証 |
| [0006](0006-json-v2.md) | encoding/json/v2 で入力を読む |
| [0007](0007-idempotency.md) | 冪等性の実現方法 |
| [0008](0008-timeout-and-retry.md) | タイムアウトとリトライ |
| [0009](0009-error-handling.md) | エラー処理の方針 |
| [0010](0010-sqlite.md) | SQLite とスキーマ |
| [0011](0011-testing-strategy.md) | テスト戦略 |
| [0012](0012-logging.md) | ログ |
| [0013](0013-security-labs-isolation.md) | セキュリティ演習の隔離 |
| [0014](0014-ci-quality-gates.md) | CI の品質ゲート |
| [0015](0015-di-without-container.md) | DI コンテナを使わず、Functional Options と手書きの組み立てにする |
