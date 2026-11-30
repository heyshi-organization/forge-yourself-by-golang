-- @starter-begin ex12
-- 作成要求のテーブル。一度適用したマイグレーションは書き換えず、変更は新しい番号のファイルで追加する。
--
-- 設計メモ:
--   STRICT                : 列の型を厳密に検査する(SQLite は通常、型に緩い)
--   CHECK 制約            : 不正な状態を DB でも防ぐ(アプリのバグに対する最後の砦)
--   idempotency_key UNIQUE: 冪等性の核。アプリ側の確認だけでは、同時に届いた要求に負ける
--   部分ユニークインデックス: 同じリポジトリの処理中の要求を1件に制限する
--   日時                   : UTC の固定長の文字列(辞書順 = 時刻順になる)
CREATE TABLE provisioning_requests (
  id                TEXT PRIMARY KEY,
  idempotency_key   TEXT NOT NULL UNIQUE,
  request_hash      TEXT NOT NULL,
  status            TEXT NOT NULL CHECK (status IN ('PENDING', 'PROCESSING', 'SUCCEEDED', 'FAILED')),
  owner             TEXT NOT NULL,
  owner_type        TEXT NOT NULL CHECK (owner_type IN ('user', 'organization')),
  repo_name         TEXT NOT NULL,
  description       TEXT,
  visibility        TEXT NOT NULL CHECK (visibility IN ('public', 'private')),
  auto_init         INTEGER NOT NULL CHECK (auto_init IN (0, 1)),
  topics_json       TEXT NOT NULL CHECK (json_valid(topics_json)),
  github_repo_id    INTEGER,
  github_full_name  TEXT,
  github_html_url   TEXT,
  github_created_at TEXT,
  warnings_json     TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(warnings_json)),
  error_code        TEXT,
  error_message     TEXT,
  created_at        TEXT NOT NULL,
  updated_at        TEXT NOT NULL,
  started_at        TEXT,
  finished_at       TEXT,
  CHECK ((status = 'SUCCEEDED') = (github_repo_id IS NOT NULL)),
  CHECK ((status = 'FAILED') = (error_code IS NOT NULL)),
  CHECK ((status = 'PENDING') = (started_at IS NULL)),
  CHECK ((status IN ('SUCCEEDED', 'FAILED')) = (finished_at IS NOT NULL))
) STRICT;

CREATE INDEX idx_requests_created ON provisioning_requests (created_at DESC, id DESC);
CREATE INDEX idx_requests_status_updated ON provisioning_requests (status, updated_at);
CREATE UNIQUE INDEX uq_requests_in_flight_repo
  ON provisioning_requests (owner COLLATE NOCASE, repo_name COLLATE NOCASE)
  WHERE status IN ('PENDING', 'PROCESSING');
-- @starter-else
--| -- TODO(ex12): provisioning_requests テーブルを作る(docs/exercises/12-database.md)。
--| -- 列の一覧と制約は課題文を参照。docs/database-design.md は、自分で設計してから読み比べること。
--| SELECT 1;
-- @starter-end
