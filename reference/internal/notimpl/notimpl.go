// Package notimpl は、starter の「まだ実装していない」箇所で使う目印。
package notimpl

import "fmt"

// Error は未実装の箇所で panic に渡される値。
type Error struct {
	// Exercise は課題番号("01" など)。
	Exercise string
}

func (e Error) Error() string {
	return fmt.Sprintf("未実装です: 課題%s(docs/exercises/ の課題文を読んで実装してください)", e.Exercise)
}

// Ex は課題 ex が未実装であることを表す値を返す。starter では panic(notimpl.Ex("01")) のように使う。
// (panic は「関数の終わり」とみなされるので、戻り値のある関数でも return を書かなくてよい)
func Ex(ex string) Error {
	return Error{Exercise: ex}
}
