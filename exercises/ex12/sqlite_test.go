//forge:target internal/store

package store_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"example.com/rps/internal/domain"
	"example.com/rps/internal/store"
	"example.com/rps/internal/store/storetest"
)

func openTemp(t *testing.T) *store.SQLite {
	t.Helper()
	s, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// 契約テスト(課題05と同じもの)を、SQLite の Store に当てる。
func TestEx12_SQLiteStoreContract(t *testing.T) {
	storetest.Run(t, func(t *testing.T) store.Store { return openTemp(t) })
}

func TestEx12_Migrate(t *testing.T) {
	ctx := context.Background()
	t.Run("Open でマイグレーションが適用され、2回目は何も適用しない", func(t *testing.T) {
		s := openTemp(t)
		applied, err := s.Migrate(ctx)
		if err != nil || len(applied) != 0 {
			t.Fatalf("applied=%v err=%v", applied, err)
		}
		var n int
		if err := s.DB().QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&n); err != nil || n < 1 {
			t.Fatalf("schema_migrations: n=%d err=%v", n, err)
		}
	})
	t.Run("同じファイルを開き直しても、データが残っている", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "x.sqlite")
		s1, err := store.Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := s1.CreateOrGet(ctx, storetest.NewReq("r1", "key-0001", storetest.Spec("acme", "x"), storetest.T0)); err != nil {
			t.Fatal(err)
		}
		_ = s1.Close()
		s2, err := store.Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		defer s2.Close()
		if _, err := s2.FindByID(ctx, "r1"); err != nil {
			t.Fatal(err)
		}
	})
}

// TestEx12_Constraints は、アプリを通さずに SQL で不正なデータを入れようとして、DB の制約が拒否することを確かめる。
func TestEx12_Constraints(t *testing.T) {
	ctx := context.Background()
	const insert = `INSERT INTO provisioning_requests
		(id, idempotency_key, request_hash, status, owner, owner_type, repo_name, visibility, auto_init, topics_json,
		 created_at, updated_at, started_at, finished_at, github_repo_id, error_code)
		VALUES (?, ?, 'h', ?, 'acme', ?, ?, ?, ?, ?, 't', 't', ?, ?, ?, ?)`
	type row struct {
		id, key, status, ownerType, name, visibility string
		autoInit                                     int
		topics                                       string
		startedAt, finishedAt                        any
		ghID                                         any
		errCode                                      any
	}
	ok := row{"ok", "key-ok", "PENDING", "organization", "repo-ok", "private", 0, "[]", nil, nil, nil, nil}
	cases := map[string]func(r *row){
		"未知の status":                       func(r *row) { r.status = "DONE" },
		"未知の owner_type":                   func(r *row) { r.ownerType = "org" },
		"未知の visibility":                   func(r *row) { r.visibility = "internal" },
		"auto_init が 0/1 以外":               func(r *row) { r.autoInit = 2 },
		"topics_json が JSON でない":           func(r *row) { r.topics = "[oops" },
		"PENDING なのに started_at がある":       func(r *row) { r.startedAt = "t" },
		"SUCCEEDED なのに github_repo_id が無い": func(r *row) { r.status, r.startedAt, r.finishedAt = "SUCCEEDED", "t", "t" },
		"FAILED なのに error_code が無い":        func(r *row) { r.status, r.startedAt, r.finishedAt = "FAILED", "t", "t" },
		"PROCESSING なのに finished_at がある":   func(r *row) { r.status, r.startedAt, r.finishedAt = "PROCESSING", "t", "t" },
		"PENDING なのに error_code がある":       func(r *row) { r.errCode = "X" },
		"STRICT: auto_init に文字列":           func(r *row) { r.autoInit = -1 },
	}
	s := openTemp(t)
	exec := func(r row) error {
		var autoInit any = r.autoInit
		if r.autoInit == -1 {
			autoInit = "yes"
		}
		_, err := s.DB().ExecContext(ctx, insert, r.id, r.key, r.status, r.ownerType, r.name, r.visibility, autoInit, r.topics,
			r.startedAt, r.finishedAt, r.ghID, r.errCode)
		return err
	}
	if err := exec(ok); err != nil {
		t.Fatalf("正しい行が入らない(テストの前提): %v", err)
	}
	i := 0
	for name, mod := range cases {
		t.Run(name+" は拒否される", func(t *testing.T) {
			i++
			r := ok
			r.id, r.key, r.name = "bad"+string(rune('a'+i)), "key-bad-"+string(rune('a'+i)), "repo-"+string(rune('a'+i))
			mod(&r)
			if err := exec(r); err == nil {
				t.Fatal("入ってしまった")
			}
		})
	}
	t.Run("idempotency_key の重複は拒否される", func(t *testing.T) {
		r := ok
		r.id, r.name = "dup", "repo-dup"
		if err := exec(r); err == nil {
			t.Fatal("入ってしまった")
		}
	})
	t.Run("同じ owner/name(大文字・小文字違い)の処理中の行は2つ入らない", func(t *testing.T) {
		r := ok
		r.id, r.key, r.name = "dup2", "key-dup2", "REPO-OK"
		if err := exec(r); err == nil {
			t.Fatal("入ってしまった")
		}
	})
}

func TestEx12_SQLInjection(t *testing.T) {
	ctx := context.Background()
	s := openTemp(t)
	if _, _, err := s.CreateOrGet(ctx, storetest.NewReq("r1", "key-0001", storetest.Spec("acme", "x"), storetest.T0)); err != nil {
		t.Fatal(err)
	}
	t.Run("ID に SQL を混ぜても、別の行は返らない(プレースホルダを使う)", func(t *testing.T) {
		for _, id := range []string{"' OR '1'='1", "r1' --", "x'; DROP TABLE provisioning_requests; --"} {
			if _, err := s.FindByID(ctx, id); !errors.Is(err, store.ErrNotFound) {
				t.Fatalf("%q: %v", id, err)
			}
		}
		if _, err := s.FindByID(ctx, "r1"); err != nil {
			t.Fatal("テーブルが壊れた")
		}
	})
	t.Run("Idempotency-Key や名前に引用符があっても、そのまま保存して読める", func(t *testing.T) {
		spec := storetest.Spec("acme", "it's")
		desc := `"quoted" and 'single' -- comment`
		spec.Description = &desc
		r, _, err := s.CreateOrGet(ctx, storetest.NewReq("r2", "key-'quote'", spec, storetest.T0))
		if err != nil || r.Spec.Name != "it's" || *r.Spec.Description != desc {
			t.Fatalf("%+v %v", r, err)
		}
	})
	t.Run("FindStale の状態の一覧も、値をプレースホルダで渡す", func(t *testing.T) {
		got, err := s.FindStale(ctx, []domain.RequestStatus{"PENDING') OR ('1'='1"}, storetest.T0.Add(time.Hour))
		if err != nil || len(got) != 0 {
			t.Fatalf("got %d rows, err=%v", len(got), err)
		}
		got, err = s.FindStale(ctx, []domain.RequestStatus{domain.StatusPending}, storetest.T0.Add(time.Hour))
		if err != nil || len(got) != 2 {
			t.Fatalf("got %d rows, err=%v", len(got), err)
		}
	})
}
