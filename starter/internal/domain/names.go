package domain

import (
	"example.com/rps/internal/notimpl"
)

// 名前の長さなどの上限。
const (
	MaxOwnerLength       = 39
	MaxNameLength        = 100
	MaxDescriptionLength = 350
	MaxTopics            = 20
	MaxTopicLength       = 50
)

// TODO(ex02): 名前の検査を実装する(docs/exercises/02-slices-maps-generics.md)。
// 正規表現(regexp)は使わず、文字列を1文字ずつ調べて書くこと。

// ValidOwner は、GitHub のユーザー名 / Organization 名として正しい形かを返す。
//   - 1〜39文字の英数字(ASCII)とハイフン
//   - 先頭・末尾がハイフンでない。ハイフンが連続しない
func ValidOwner(owner string) bool {
	panic(notimpl.Ex("02"))
}

// ValidRepositoryName は、リポジトリ名として正しい形かを返す。
//   - 1〜100文字。使えるのは英数字(ASCII)と . _ -
//   - "." と ".." は不可。".git" で終わる名前も不可(大文字・小文字を区別しない)
func ValidRepositoryName(name string) bool {
	panic(notimpl.Ex("02"))
}

// ValidTopic は topic として正しい形かを返す。
//   - 1〜50文字。先頭は英小文字か数字。2文字目以降は英小文字・数字・ハイフン
func ValidTopic(topic string) bool {
	panic(notimpl.Ex("02"))
}

// ValidDescription は説明文として正しい形かを返す。
//   - 正しい UTF-8 で、350文字(rune の数)以内
//   - 制御文字(改行やタブも含む)を含まない
func ValidDescription(description string) bool {
	panic(notimpl.Ex("02"))
}
