package store

import (
	"context"
	"database/sql"
	"embed"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"example.com/rps/internal/domain"
	"example.com/rps/internal/page"
)

// migrationFiles は migrations/ 以下の SQL。go:embed でバイナリに埋め込むので、実行時にファイルは要らない。
//
//go:embed migrations/*.sql
var migrationFiles embed.FS

// timeLayout は DB に保存する日時の書式。固定長なので、文字列の辞書順が時刻の順になる。
const timeLayout = "2006-01-02T15:04:05.000000000Z"

// SQLite は SQLite に保存する Store。Open で作る。
type SQLite struct {
	db *sql.DB
}

var _ Store = (*SQLite)(nil)

// Open は path の SQLite を開き、未適用のマイグレーションを適用する。path が ":memory:" ならメモリ上の DB。
//
// SQLite は同時に1つしか書き込めないので、接続を1本に絞る(書き込みの競合による SQLITE_BUSY を避ける)。
// 読み込みも直列になるが、このサービスの規模では問題にならない。
func Open(ctx context.Context, dbPath string) (*SQLite, error) {
	dsn := "file:" + dbPath + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	if dbPath != ":memory:" {
		dsn += "&_pragma=journal_mode(WAL)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("DB を開けません: %w", err)
	}
	db.SetMaxOpenConns(1)
	s := &SQLite{db: db}
	if _, err := s.Migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close は DB を閉じる。
func (s *SQLite) Close() error { return s.db.Close() }

// DB は内部の *sql.DB を返す(テストで制約を確かめるため)。
func (s *SQLite) DB() *sql.DB { return s.db }

// @starter-begin ex12

// Migrate は、migrations/ の SQL のうち未適用のものを、ファイル名の順に1つずつトランザクションで適用する。
// 適用済みかどうかは schema_migrations テーブルに記録する。今回適用したファイル名を返す。
func (s *SQLite) Migrate(ctx context.Context) ([]string, error) {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		name TEXT PRIMARY KEY,
		applied_at TEXT NOT NULL
	) STRICT`); err != nil {
		return nil, fmt.Errorf("schema_migrations を作れません: %w", err)
	}
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		return nil, err
	}
	slices.Sort(names)

	var applied []string
	for _, name := range names {
		done, err := s.migrateOne(ctx, name)
		if err != nil {
			return applied, fmt.Errorf("マイグレーション %s に失敗: %w", path.Base(name), err)
		}
		if done {
			applied = append(applied, path.Base(name))
		}
	}
	return applied, nil
}

func (s *SQLite) migrateOne(ctx context.Context, name string) (done bool, err error) {
	sqlText, err := migrationFiles.ReadFile(name)
	if err != nil {
		return false, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback() // 失敗したら元に戻す(成功時は Commit 済みなので何もしない)
		}
	}()
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations WHERE name = ?`, path.Base(name)).Scan(&count); err != nil {
		return false, err
	}
	if count > 0 {
		return false, tx.Commit()
	}
	if _, err := tx.ExecContext(ctx, string(sqlText)); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (name, applied_at) VALUES (?, ?)`,
		path.Base(name), formatTime(time.Now())); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

const selectColumns = `id, idempotency_key, request_hash, status, owner, owner_type, repo_name, description,
	visibility, auto_init, topics_json, github_repo_id, github_full_name, github_html_url, github_created_at,
	warnings_json, error_code, error_message, created_at, updated_at, started_at, finished_at`

// CreateOrGet は Store.CreateOrGet を参照。
func (s *SQLite) CreateOrGet(ctx context.Context, in NewRequest) (r domain.RepositoryRequest, created bool, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return r, false, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	existing, err := scanRequest(tx.QueryRowContext(ctx, `SELECT `+selectColumns+` FROM provisioning_requests WHERE idempotency_key = ?`, in.IdempotencyKey))
	switch {
	case err == nil:
		return existing, false, tx.Commit()
	case !errors.Is(err, sql.ErrNoRows):
		return r, false, err
	}

	topics, err := json.Marshal(in.Spec.Topics)
	if err != nil {
		return r, false, err
	}
	now := formatTime(in.Now)
	_, err = tx.ExecContext(ctx, `INSERT INTO provisioning_requests
		(id, idempotency_key, request_hash, status, owner, owner_type, repo_name, description, visibility, auto_init,
		 topics_json, created_at, updated_at)
		VALUES (?, ?, ?, 'PENDING', ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.ID, in.IdempotencyKey, in.RequestHash, in.Spec.Owner, string(in.Spec.OwnerType), in.Spec.Name,
		in.Spec.Description, string(in.Spec.Visibility), in.Spec.AutoInit, string(topics), now, now)
	if err != nil {
		if e, ok := errors.AsType[*sqlite.Error](err); ok && e.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE &&
			strings.Contains(e.Error(), "owner") {
			return r, false, ErrInFlightConflict
		}
		return r, false, err
	}
	r, err = scanRequest(tx.QueryRowContext(ctx, `SELECT `+selectColumns+` FROM provisioning_requests WHERE id = ?`, in.ID))
	if err != nil {
		return r, false, err
	}
	return r, true, tx.Commit()
}

// FindByID は Store.FindByID を参照。
func (s *SQLite) FindByID(ctx context.Context, id string) (domain.RepositoryRequest, error) {
	r, err := scanRequest(s.db.QueryRowContext(ctx, `SELECT `+selectColumns+` FROM provisioning_requests WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

// List は Store.List を参照。
func (s *SQLite) List(ctx context.Context, f ListFilter) (page.Page[domain.RepositoryRequest], error) {
	// 条件の有無で SQL を組み立てるが、値は必ずプレースホルダ(?)で渡す。文字列連結で値を埋め込まない
	where, args := "", []any{}
	if f.Status != "" {
		where, args = ` WHERE status = ?`, append(args, string(f.Status))
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM provisioning_requests`+where, args...).Scan(&total); err != nil {
		return page.Page[domain.RepositoryRequest]{}, err
	}
	//nolint:gosec // 連結しているのは定数と条件の形だけ。値はすべてプレースホルダ(?)で渡している
	rows, err := s.db.QueryContext(ctx, `SELECT `+selectColumns+` FROM provisioning_requests`+where+
		` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`, append(args, f.Limit, f.Offset)...)
	if err != nil {
		return page.Page[domain.RepositoryRequest]{}, err
	}
	items, err := collect(rows)
	if err != nil {
		return page.Page[domain.RepositoryRequest]{}, err
	}
	return page.Page[domain.RepositoryRequest]{Items: items, Total: total, Limit: f.Limit, Offset: f.Offset}, nil
}

// Transition は Store.Transition を参照。
func (s *SQLite) Transition(ctx context.Context, id string, from domain.RequestStatus, t Transition) (domain.RepositoryRequest, bool, error) {
	if err := domain.CheckTransition(from, t.To); err != nil {
		return domain.RepositoryRequest{}, false, err
	}
	now := formatTime(t.Now)
	var (
		query string
		args  []any
	)
	switch t.To {
	case domain.StatusProcessing:
		query = `UPDATE provisioning_requests SET status = ?, updated_at = ?, started_at = ? WHERE id = ? AND status = ?`
		args = []any{string(t.To), now, now, id, string(from)}
	case domain.StatusSucceeded:
		warnings, err := json.Marshal(append([]string{}, t.Warnings...))
		if err != nil {
			return domain.RepositoryRequest{}, false, err
		}
		query = `UPDATE provisioning_requests SET status = ?, updated_at = ?, finished_at = ?, github_repo_id = ?,
			github_full_name = ?, github_html_url = ?, github_created_at = ?, warnings_json = ? WHERE id = ? AND status = ?`
		args = []any{string(t.To), now, now, t.Repository.ID, t.Repository.FullName, t.Repository.HTMLURL,
			formatTime(t.Repository.CreatedAt), string(warnings), id, string(from)}
	case domain.StatusFailed:
		query = `UPDATE provisioning_requests SET status = ?, updated_at = ?, finished_at = ?, error_code = ?,
			error_message = ? WHERE id = ? AND status = ?`
		args = []any{string(t.To), now, now, t.Error.Code, t.Error.Message, id, string(from)}
	}

	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return domain.RepositoryRequest{}, false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.RepositoryRequest{}, false, err
	}
	if n == 0 { // 要求が無いのか、状態が from でなかったのかを見分ける
		if _, err := s.FindByID(ctx, id); err != nil {
			return domain.RepositoryRequest{}, false, err
		}
		return domain.RepositoryRequest{}, false, nil
	}
	r, err := s.FindByID(ctx, id)
	return r, err == nil, err
}

// FindStale は Store.FindStale を参照。
func (s *SQLite) FindStale(ctx context.Context, statuses []domain.RequestStatus, olderThan time.Time) ([]domain.RepositoryRequest, error) {
	if len(statuses) == 0 {
		return nil, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(statuses)), ", ") // 値の数だけ ? を並べる
	args := make([]any, 0, len(statuses)+1)
	for _, st := range statuses {
		args = append(args, string(st))
	}
	args = append(args, formatTime(olderThan))
	//nolint:gosec // 連結しているのは定数と "?" の並びだけ。値はすべてプレースホルダで渡している
	rows, err := s.db.QueryContext(ctx, `SELECT `+selectColumns+` FROM provisioning_requests
		WHERE status IN (`+placeholders+`) AND updated_at < ? ORDER BY updated_at, id`, args...)
	if err != nil {
		return nil, err
	}
	return collect(rows)
}

// rowScanner は *sql.Row と *sql.Rows の共通部分。
type rowScanner interface {
	Scan(dest ...any) error
}

// scanRequest は1行を RepositoryRequest にする。NULL になりうる列は sql.Null 型で受ける。
func scanRequest(row rowScanner) (domain.RepositoryRequest, error) {
	var (
		r                                         domain.RepositoryRequest
		status, ownerType, visibility             string
		description, ghFullName, ghURL, ghCreated sql.Null[string]
		errCode, errMessage, startedAt, finished  sql.Null[string]
		ghID                                      sql.Null[int64]
		topicsJSON, warningsJSON                  string
		createdAt, updatedAt                      string
	)
	err := row.Scan(&r.ID, &r.IdempotencyKey, &r.RequestHash, &status, &r.Spec.Owner, &ownerType, &r.Spec.Name,
		&description, &visibility, &r.Spec.AutoInit, &topicsJSON, &ghID, &ghFullName, &ghURL, &ghCreated,
		&warningsJSON, &errCode, &errMessage, &createdAt, &updatedAt, &startedAt, &finished)
	if err != nil {
		return domain.RepositoryRequest{}, err
	}
	r.Status, r.Spec.OwnerType, r.Spec.Visibility = domain.RequestStatus(status), domain.OwnerType(ownerType), domain.Visibility(visibility)
	if description.Valid {
		r.Spec.Description = &description.V
	}
	var errs []error
	errs = append(errs, json.Unmarshal([]byte(topicsJSON), &r.Spec.Topics))
	if r.Spec.Topics == nil {
		r.Spec.Topics = []string{}
	}
	if status == string(domain.StatusSucceeded) {
		errs = append(errs, json.Unmarshal([]byte(warningsJSON), &r.Warnings))
		r.Repository = &domain.GitHubRepository{ID: ghID.V, FullName: ghFullName.V, HTMLURL: ghURL.V}
		r.Repository.CreatedAt, err = parseTime(ghCreated.V)
		errs = append(errs, err)
	}
	if errCode.Valid {
		r.Error = &domain.RequestError{Code: errCode.V, Message: errMessage.V}
	}
	r.CreatedAt, err = parseTime(createdAt)
	errs = append(errs, err)
	r.UpdatedAt, err = parseTime(updatedAt)
	errs = append(errs, err)
	r.StartedAt, err = parseTimePtr(startedAt)
	errs = append(errs, err)
	r.FinishedAt, err = parseTimePtr(finished)
	errs = append(errs, err)
	if err := errors.Join(errs...); err != nil {
		return domain.RepositoryRequest{}, fmt.Errorf("行を読めません(id=%s): %w", r.ID, err)
	}
	return r, nil
}

// collect は rows をすべて読む。rows は必ず閉じ、反復中のエラー(rows.Err)も確かめる。
func collect(rows *sql.Rows) ([]domain.RepositoryRequest, error) {
	defer func() { _ = rows.Close() }()
	items := []domain.RepositoryRequest{}
	for rows.Next() {
		r, err := scanRequest(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, r)
	}
	return items, rows.Err()
}

func formatTime(t time.Time) string { return t.UTC().Format(timeLayout) }

func parseTime(s string) (time.Time, error) { return time.Parse(timeLayout, s) }

func parseTimePtr(s sql.Null[string]) (*time.Time, error) {
	if !s.Valid {
		return nil, nil
	}
	t, err := parseTime(s.V)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// @starter-else
//| // TODO(ex12): docs/exercises/12-database.md の仕様に従って実装する。
//| // migrations/0001_create_provisioning_requests.sql も書くこと。storetest の契約テストを通す。
//|
//| // Migrate は、migrations/ の SQL のうち未適用のものを、ファイル名の順に1つずつトランザクションで適用する。
//| // 適用済みかどうかは schema_migrations テーブルに記録する。今回適用したファイル名を返す。
//| func (s *SQLite) Migrate(ctx context.Context) ([]string, error) {
//| 	panic(notimpl.Ex("12"))
//| }
//|
//| // CreateOrGet は Store.CreateOrGet を参照。
//| func (s *SQLite) CreateOrGet(ctx context.Context, in NewRequest) (domain.RepositoryRequest, bool, error) {
//| 	panic(notimpl.Ex("12"))
//| }
//|
//| // FindByID は Store.FindByID を参照。
//| func (s *SQLite) FindByID(ctx context.Context, id string) (domain.RepositoryRequest, error) {
//| 	panic(notimpl.Ex("12"))
//| }
//|
//| // List は Store.List を参照。
//| func (s *SQLite) List(ctx context.Context, f ListFilter) (page.Page[domain.RepositoryRequest], error) {
//| 	panic(notimpl.Ex("12"))
//| }
//|
//| // Transition は Store.Transition を参照。
//| func (s *SQLite) Transition(ctx context.Context, id string, from domain.RequestStatus, t Transition) (domain.RepositoryRequest, bool, error) {
//| 	panic(notimpl.Ex("12"))
//| }
//|
//| // FindStale は Store.FindStale を参照。
//| func (s *SQLite) FindStale(ctx context.Context, statuses []domain.RequestStatus, olderThan time.Time) ([]domain.RepositoryRequest, error) {
//| 	panic(notimpl.Ex("12"))
//| }
// @starter-end
