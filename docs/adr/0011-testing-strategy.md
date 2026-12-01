# ADR-0011: テスト戦略

- 状態: 採用
- 日付: 2026-11-30

## 決定

- テストは標準の `testing` だけで書く(testify・gomock を使わない)。Go の標準の書き方(テーブル駆動・`t.Run`・`if got != want`)を身につけるため
- 外部の依存は手書きの Fake。呼ばれ方より結果を検証する
- 時間は `testing/synctest`(Go 1.25 で正式採用)。goroutine リークの検出にもなる
- Property-based testing の代わりに、標準の Fuzzing(`go test -fuzz`)
- データ競合は `-race`(CI では常に付ける)
- 学習者のテストの強さは、手作りのミュータント(`exercises/mutants/retry.json`)で測る。既存のツールではなく、検出させたいバグを教材として選べるように
- Memory と SQLite に同じ契約テスト(`storetest`)を当てる

詳細: [テスト戦略](../testing-strategy.md)
