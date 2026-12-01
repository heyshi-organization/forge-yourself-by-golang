package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"time"

	"example.com/rps/internal/domain"
	"example.com/rps/internal/notimpl"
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

// TODO(ex12): docs/exercises/12-database.md の仕様に従って実装する。
// migrations/0001_create_provisioning_requests.sql も書くこと。storetest の契約テストを通す。

// Migrate は、migrations/ の SQL のうち未適用のものを、ファイル名の順に1つずつトランザクションで適用する。
// 適用済みかどうかは schema_migrations テーブルに記録する。今回適用したファイル名を返す。
func (s *SQLite) Migrate(ctx context.Context) ([]string, error) {
	panic(notimpl.Ex("12"))
}

// CreateOrGet は Store.CreateOrGet を参照。
func (s *SQLite) CreateOrGet(ctx context.Context, in NewRequest) (domain.RepositoryRequest, bool, error) {
	panic(notimpl.Ex("12"))
}

// FindByID は Store.FindByID を参照。
func (s *SQLite) FindByID(ctx context.Context, id string) (domain.RepositoryRequest, error) {
	panic(notimpl.Ex("12"))
}

// List は Store.List を参照。
func (s *SQLite) List(ctx context.Context, f ListFilter) (page.Page[domain.RepositoryRequest], error) {
	panic(notimpl.Ex("12"))
}

// Transition は Store.Transition を参照。
func (s *SQLite) Transition(ctx context.Context, id string, from domain.RequestStatus, t Transition) (domain.RepositoryRequest, bool, error) {
	panic(notimpl.Ex("12"))
}

// FindStale は Store.FindStale を参照。
func (s *SQLite) FindStale(ctx context.Context, statuses []domain.RequestStatus, olderThan time.Time) ([]domain.RepositoryRequest, error) {
	panic(notimpl.Ex("12"))
}
