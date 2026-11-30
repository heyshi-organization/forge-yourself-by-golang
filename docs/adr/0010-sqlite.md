# ADR-0010: SQLite とスキーマ

- 状態: 採用
- 日付: 2026-11-30

## 決定

- ドライバは `modernc.org/sqlite`(cgo 不要)。C コンパイラが無くてもビルドでき、`CGO_ENABLED=0` でクロスコンパイルできる。cgo 版(mattn/go-sqlite3)より遅い場面はあるが、この規模では問題にならない
- テーブルは1つ(`provisioning_requests`)。STRICT・CHECK(状態とフィールドの組み合わせ)・`idempotency_key` UNIQUE・同じ owner/name の処理中の要求を1件にする部分ユニークインデックス([DB 設計](../database-design.md))
- 日時は UTC の固定長の文字列(辞書順 = 時刻順)
- マイグレーションは `migrations/*.sql` を `//go:embed` で埋め込み、ファイル名の順に1つずつトランザクションで適用する(`schema_migrations` に記録)。外部のツールは使わない
- 接続プールは `SetMaxOpenConns(1)`。WAL・`busy_timeout=5000`

## 結果

ローカルのファイル1つで動く。複数プロセス・高い並行性が必要になったら PostgreSQL に移す(発展課題)。
