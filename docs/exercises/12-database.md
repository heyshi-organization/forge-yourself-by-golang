# 課題12: データベース(database/sql + SQLite)

**週12** / 実装場所: `starter/internal/store/sqlite.go`、`starter/internal/store/migrations/0001_create_provisioning_requests.sql`

## 1. 課題の目的

`database/sql` で SQLite に保存する Store を作る。**制約とトランザクション**で、アプリにバグがあってもデータが壊れない設計にする。
課題05と**同じ契約テスト**を通すことで、インメモリ版と同じ振る舞いになっていることを確かめる。

## 2. 学習する概念

`database/sql`(`DB`・`Tx`・`QueryContext`・`QueryRowContext`・`ExecContext`・`Rows`)/ プレースホルダ(`?`)/ `sql.ErrNoRows` / `rows.Close`・`rows.Err` /
`sql.Null[T]`(Go 1.22)/ トランザクションと `defer tx.Rollback()` / 接続プール / SQLite(STRICT・CHECK・UNIQUE・部分インデックス・WAL)/
マイグレーション / `embed`(`//go:embed`)/ cgo を使わないドライバ(`modernc.org/sqlite`)

## 3. 背景知識

**`database/sql`**: どの DB でも同じ API で使える、標準ライブラリの抽象。DB ごとの部分はドライバ(ここでは `modernc.org/sqlite`)が担う。
ドライバは `import _ "modernc.org/sqlite"` で登録する(`internal/store/driver.go`。`_` で import すると `init` だけが動く)。

```go
row := db.QueryRowContext(ctx, `SELECT name FROM t WHERE id = ?`, id) // 値は必ずプレースホルダで渡す
if err := row.Scan(&name); errors.Is(err, sql.ErrNoRows) { ... }      // 0行なら ErrNoRows

rows, err := db.QueryContext(ctx, `SELECT ...`)
defer rows.Close()        // 閉じないと接続が返らない(リーク)
for rows.Next() { ... }
if err := rows.Err(); err != nil { ... } // 反復の途中のエラーは、ここで初めて分かる
```

**NULL**: Go の `string` は NULL を表せない。`sql.Null[string]`(`Valid` と `V`)で受ける。

**トランザクション**: 「確認して保存」をまとめて行う。失敗したら必ず戻す。

```go
tx, err := db.BeginTx(ctx, nil)
defer func() { if err != nil { _ = tx.Rollback() } }() // 名前付きの戻り値 err を見る
...
return tx.Commit()
```

**接続プールと SQLite**: `sql.DB` は接続のプール。SQLite は**同時に1つしか書き込めない**ので、このプロジェクトは `SetMaxOpenConns(1)` にした(書き込みの競合による SQLITE_BUSY を避ける。読み込みも直列になるが、この規模なら問題ない)。

**`modernc.org/sqlite`**: SQLite の C のコードを Go に変換したドライバ。**cgo が不要**なので、C コンパイラが無くてもビルドでき、クロスコンパイルもしやすい(`mattn/go-sqlite3` は cgo が必要)。[ADR-0010](../adr/0010-sqlite.md)

**制約は最後の砦**: アプリで検証していても、DB にも制約を置く。アプリのバグや、別の経路(手作業の SQL)から不正なデータが入るのを防ぐ。

- `STRICT`: 列の型を厳密にする(SQLite は普通、型に緩い)
- `CHECK`: 状態とフィールドの組み合わせ(課題01の `Validate` と同じ規則)
- `idempotency_key UNIQUE`: 冪等性の核
- 部分ユニークインデックス: 同じ owner/name の**処理中**の要求は1件だけ

**compare-and-set**: `UPDATE ... WHERE id = ? AND status = ?`。他の処理が先に状態を変えていたら0行の更新になる(二重実行を防ぐ。課題13)。

**マイグレーション**: スキーマの変更の履歴。一度適用したファイルは書き換えず、変更は新しい番号のファイルで足す。`//go:embed migrations/*.sql` でバイナリに埋め込むので、実行時にファイルは要らない。

## 4. 実装する機能

### `migrations/0001_create_provisioning_requests.sql`

テーブル `provisioning_requests` を作る。列は `sqlite.go` の `selectColumns` を見て、上の制約をすべて付ける。
[DB 設計](../database-design.md)は、**自分で設計してから**読み比べること。日時は `timeLayout`(固定長の文字列)で保存する(辞書順 = 時刻順)。

### `sqlite.go`

`Migrate`・`CreateOrGet`・`FindByID`・`List`・`Transition`・`FindStale`。仕様は `store.Store` のコメントと、課題05で作った Memory と同じ。
`Open`・`timeLayout`・`selectColumns` は用意済み。

## 5. 実装対象ファイル

上の2ファイル。

## 6. 受け入れ条件

`exercises/ex12/sqlite_test.go` のテスト名と、契約テスト。例: 「SUCCEEDED なのに github_repo_id が無い は拒否される」「ID に SQL を混ぜても、別の行は返らない(プレースホルダを使う)」

## 7. テスト方法

```bash
go run ./scripts/exercise 12
cd starter && GITHUB_CLIENT=fake DB_PATH=./data/app.sqlite go run ./cmd/server   # ファイルに保存して起動(課題13の後)
sqlite3 data/app.sqlite '.schema'                                                # (sqlite3 があれば)
```

## 8. 段階的なヒント

<details><summary>ヒント1</summary>

行を `domain.RepositoryRequest` にする関数(`scanRequest`)を1つ作り、`*sql.Row` と `*sql.Rows` の両方で使う(どちらも `Scan(dest ...any) error` を持つので、小さなインターフェースで受けられる)。
</details>

<details><summary>ヒント2</summary>

`CreateOrGet` はトランザクションの中で: `SELECT ... WHERE idempotency_key = ?` → あれば返す → 無ければ `INSERT`。
INSERT が部分ユニークインデックスに違反したら、`errors.AsType[*sqlite.Error](err)` で `Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE` を見て `ErrInFlightConflict` にする。
</details>

<details><summary>ヒント3</summary>

`Transition` で0行の更新のときは、「要求が無い(ErrNotFound)」のか「状態が from でなかった(false)」のかを、`FindByID` で見分ける。
`FindStale` の `IN (?, ?, ?)` は、値の数だけ `?` を並べて組み立てる(値そのものを連結しない)。
</details>

## 9. 発展課題

- 試行の履歴(`attempts` テーブル)を足すマイグレーションを書く
- `EXPLAIN QUERY PLAN` で、一覧の SQL がインデックスを使っているか確かめる
- キーセットページネーション(`WHERE (created_at, id) < (?, ?)`)にする。offset との違いは?
- `SetMaxOpenConns` を増やし、WAL で読み込みを並行にする。どんな問題が起きうる?

## 10. 完了後に理解しておくべきこと

1. `UPDATE ... WHERE status = ?` が二重実行を防ぐのはなぜ?
2. アプリで検証しているのに、CHECK 制約を置く意味は?
3. 部分ユニークインデックスは何を守っている?
4. プレースホルダと文字列の連結の違いは?
5. `rows.Close` と `rows.Err` を忘れると、何が起きる?
