# DB設計書

SQLite(ローカルファイル。既定 `./data/app.sqlite`、`.gitignore` 済み)。判断の理由は [ADR-0010](adr/0010-sqlite.md)。ドライバは cgo を使わない `modernc.org/sqlite`。
スキーマの実体: `reference/internal/store/migrations/0001_create_provisioning_requests.sql`(課題12で自分で書く。`//go:embed` でバイナリに埋め込む)。

## テーブル

### `provisioning_requests`

| 列                                                           | 型          | NULL | 説明                                                                         |
| ------------------------------------------------------------ | ----------- | ---- | ---------------------------------------------------------------------------- |
| `id`                                                         | TEXT PK     | NO   | 作成要求のID(UUID)                                                           |
| `idempotency_key`                                            | TEXT UNIQUE | NO   | クライアントが送った `Idempotency-Key`                                       |
| `request_hash`                                               | TEXT        | NO   | 要求内容の SHA-256(同じキーで内容が違う要求の検出)                           |
| `status`                                                     | TEXT        | NO   | `PENDING` / `PROCESSING` / `SUCCEEDED` / `FAILED`(CHECK)                     |
| `owner` / `owner_type` / `repo_name`                         | TEXT        | NO   | 作成するリポジトリ(`owner_type` は CHECK)                                    |
| `description`                                                | TEXT        | YES  |                                                                              |
| `visibility`                                                 | TEXT        | NO   | `public` / `private`(CHECK)                                                  |
| `auto_init`                                                  | INTEGER     | NO   | 0 / 1(CHECK)                                                                 |
| `topics_json`                                                | TEXT        | NO   | JSON配列(`json_valid` で検査)                                                |
| `github_repo_id`                                             | INTEGER     | YES  | `SUCCEEDED` のとき必須                                                       |
| `github_full_name` / `github_html_url` / `github_created_at` | TEXT        | YES  | 同上。`github_created_at` は復旧時の「今回の処理で作られたか」の判定にも使う |
| `warnings_json`                                              | TEXT        | NO   | JSON配列。既定 `[]`                                                          |
| `error_code` / `error_message`                               | TEXT        | YES  | `FAILED` のとき必須(**定型メッセージのみ**。内部の詳細は保存しない)          |
| `created_at` / `updated_at`                                  | TEXT        | NO   | UTC の固定長の文字列 `2006-01-02T15:04:05.000000000Z`(辞書順 = 時刻順)       |
| `started_at`                                                 | TEXT        | YES  | `PROCESSING` に入った時刻。`PENDING` のときだけ NULL                         |
| `finished_at`                                                | TEXT        | YES  | `SUCCEEDED`/`FAILED` のときだけ非NULL                                        |

テーブルは `STRICT`(列の型を厳密に検査)。

### 状態と列の整合(テーブルの `CHECK` 制約)

| status     | github_repo_id | error_code | started_at | finished_at |
| ---------- | -------------- | ---------- | ---------- | ----------- |
| PENDING    | NULL           | NULL       | NULL       | NULL        |
| PROCESSING | NULL           | NULL       | 必須       | NULL        |
| SUCCEEDED  | **必須**       | NULL       | 必須       | 必須        |
| FAILED     | NULL           | **必須**   | 必須       | 必須        |

(制約の式: `(status='SUCCEEDED') = (github_repo_id IS NOT NULL)` のように「条件 ⇔ 列の有無」で書く)

### インデックス

| 名前                           | 内容                                                                                               | 目的                                                                                |
| ------------------------------ | -------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| (自動)`idempotency_key` UNIQUE |                                                                                                    | 冪等性。重複した受付を DB が拒否                                                    |
| `idx_requests_created`         | `(created_at DESC, id DESC)`                                                                       | 一覧(新しい順 + ページング)                                                         |
| `idx_requests_status_updated`  | `(status, updated_at)`                                                                             | 復旧(`FindStale`: 状態と古さで検索)                                                 |
| `uq_requests_in_flight_repo`   | UNIQUE `(owner COLLATE NOCASE, repo_name COLLATE NOCASE) WHERE status IN ('PENDING','PROCESSING')` | **部分ユニーク**: 同じリポジトリへの処理中の要求を1件に制限。終了すれば再挑戦できる |

### `schema_migrations`

| 列                | 説明                 |
| ----------------- | -------------------- |
| `name` TEXT PK    | ファイル名(`0001_create_provisioning_requests.sql`)。ファイル名の順に適用する |
| `applied_at` TEXT | 適用日時             |

## 接続設定(`store.Open`)

| PRAGMA         | 値     | 理由                                       |
| -------------- | ------ | ------------------------------------------ |
| `journal_mode` | `WAL`  | 読み取りと書き込みが互いをブロックしにくい |
| `foreign_keys` | `ON`   | 将来の外部キーのため(SQLiteは既定で無効)   |
| `busy_timeout` | `5000` | ロック競合時に即エラーにせず5秒待つ        |

接続プールは `SetMaxOpenConns(1)`。SQLite は同時に1つしか書き込めないので、書き込みの競合(SQLITE_BUSY)を避ける。
読み込みも直列になるが、このサービスの規模では問題にならない(発展課題: 読み込み用のプールを分ける)。

## トランザクション

| 操作             | 範囲                     | 理由                                                                                 |
| ---------------- | ------------------------ | ------------------------------------------------------------------------------------ |
| `CreateOrGet`    | SELECT(既存確認)+ INSERT | 確認と挿入の間に別の処理が割り込まない。それでも競合した場合は UNIQUE 制約が拒否する |
| `Transition`     | UPDATE(compare-and-set)| `WHERE id = ? AND status = ?`。0行なら、他が先に状態を変えた                          |
| マイグレーション | 1件ごと                  | 途中で失敗したら、そのマイグレーションは丸ごと取り消され、履歴にも残らない           |

## クエリのルール

- SQL に値を埋め込まない。**必ず `?` のプレースホルダ**(SQL インジェクション対策。`List` の `LIMIT ? OFFSET ?`、`FindStale` の `IN (?, ?)` も同様)
- 一覧のソートは `created_at DESC, id DESC`(同時刻でも順序が一定)
- NULL になりうる列は `sql.Null[T]` で受ける。`rows.Close()` と `rows.Err()` を必ず確かめる
- DB の障害はそのまま返し、サービス層で INTERNAL_ERROR に包む(SQL の詳細はログにだけ出る。HTTP では 500 の定型エラー)

## ER図

```mermaid
erDiagram
  provisioning_requests {
    TEXT id PK
    TEXT idempotency_key UK
    TEXT request_hash
    TEXT status
    TEXT owner
    TEXT owner_type
    TEXT repo_name
    TEXT description
    TEXT visibility
    INTEGER auto_init
    TEXT topics_json
    INTEGER github_repo_id
    TEXT github_full_name
    TEXT github_html_url
    TEXT github_created_at
    TEXT warnings_json
    TEXT error_code
    TEXT error_message
    TEXT created_at
    TEXT updated_at
    TEXT started_at
    TEXT finished_at
  }
  schema_migrations {
    TEXT name PK
    TEXT applied_at
  }
```

(テーブルは1つだけ。リポジトリ情報・エラー情報は同じ行に持つ=1つの作成要求に1つの結果。履歴(試行ごとの記録)が必要になったら `attempts` テーブルを追加する — 発展課題)
