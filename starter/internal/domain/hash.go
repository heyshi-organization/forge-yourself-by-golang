package domain

import (
	"example.com/rps/internal/notimpl"
)

// TODO(ex03): インターフェース(fmt.Stringer・io.Writer)を使って実装する(docs/exercises/03-interfaces.md)

// String は "owner/name" を返す(fmt.Stringer を実装する)。
func (s RepositorySpec) String() string {
	panic(notimpl.Ex("03"))
}

// HashSpec は spec の内容から、16進数64文字の SHA-256 ハッシュを作る。
//   - 同じ内容なら同じハッシュ。topics の順番は無視する(並べ替えてから書き込む)
//   - Description が nil と "" は区別する
//   - 区切りがあいまいにならないよう、各フィールドは長さ付きで書き込む
func HashSpec(s RepositorySpec) string {
	panic(notimpl.Ex("03"))
}
