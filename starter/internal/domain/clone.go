package domain

import (
	"example.com/rps/internal/notimpl"
)

// TODO(ex02): スライスとマップを使った関数を実装する(docs/exercises/02-slices-maps-generics.md)

// SortedTopics は topics を辞書順に並べた「新しい」スライスを返す。引数の topics は変更しない。
// 空(nil を含む)なら、長さ0の nil でないスライスを返す。
func SortedTopics(topics []string) []string {
	panic(notimpl.Ex("02"))
}

// HasDuplicate は、スライスに同じ値が2回以上現れるかを返す。
func HasDuplicate[T comparable](items []T) bool {
	panic(notimpl.Ex("02"))
}

// Clone は r の深いコピーを返す。
// スライスとポインタの先までコピーするので、コピーを書き換えても r には影響しない(逆も同じ)。
// nil のスライス・ポインタは nil のままにする。
func (r RepositoryRequest) Clone() RepositoryRequest {
	panic(notimpl.Ex("02"))
}
