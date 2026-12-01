package store

// SQLite のドライバ(cgo を使わない純 Go 実装)を database/sql に登録する。
// 名前を付けずに "_" で import すると、パッケージの init 関数だけが実行される。
import _ "modernc.org/sqlite"
