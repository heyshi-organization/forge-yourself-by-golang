// Package page は、一覧APIのページング(ジェネリクスの練習)。
package page

import (
	"iter"

	"example.com/rps/internal/notimpl"
)

// Page は一覧の1ページ分。T は要素の型(型パラメータ)。
type Page[T any] struct {
	Items  []T
	Total  int
	Limit  int
	Offset int
}

// TODO(ex02): ジェネリクスとイテレータを使って実装する(docs/exercises/02-slices-maps-generics.md)

// Map は、各要素を f で変換した新しい Page を返す。Total・Limit・Offset はそのまま。
// Items が空でも、結果の Items は nil でない空のスライスにする(JSON で null ではなく [] にするため)。
func Map[T, U any](p Page[T], f func(T) U) Page[U] {
	panic(notimpl.Ex("02"))
}

// Slice は items(全件)から offset 件目以降の最大 limit 件を取り出した Page を返す。
//   - Total は全件数
//   - offset が全件数以上なら Items は空
//   - Items は items と配列を共有しない(コピーする)
func Slice[T any](items []T, limit, offset int) Page[T] {
	panic(notimpl.Ex("02"))
}

// Filter は、seq のうち keep が true を返す要素だけを返すイテレータを作る。
// 要素は必要になったときに1つずつ取り出される(全件のスライスを作らない)。
func Filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	panic(notimpl.Ex("02"))
}
