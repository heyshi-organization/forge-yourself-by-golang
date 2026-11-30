package domain

import (
	"strings"
	"unicode/utf8"
)

// 名前の長さなどの上限。
const (
	MaxOwnerLength       = 39
	MaxNameLength        = 100
	MaxDescriptionLength = 350
	MaxTopics            = 20
	MaxTopicLength       = 50
)

// @starter-begin ex02

// ValidOwner は、GitHub のユーザー名 / Organization 名として正しい形かを返す。
//   - 1〜39文字の英数字(ASCII)とハイフン
//   - 先頭・末尾がハイフンでない。ハイフンが連続しない
func ValidOwner(owner string) bool {
	if len(owner) == 0 || len(owner) > MaxOwnerLength {
		return false
	}
	if owner[0] == '-' || owner[len(owner)-1] == '-' || strings.Contains(owner, "--") {
		return false
	}
	for i := 0; i < len(owner); i++ { // ASCII だけを許すので、バイト単位で見てよい
		c := owner[i]
		if !isASCIIAlnum(c) && c != '-' {
			return false
		}
	}
	return true
}

// ValidRepositoryName は、リポジトリ名として正しい形かを返す。
//   - 1〜100文字。使えるのは英数字(ASCII)と . _ -
//   - "." と ".." は不可。".git" で終わる名前も不可(大文字・小文字を区別しない)
func ValidRepositoryName(name string) bool {
	if len(name) == 0 || len(name) > MaxNameLength {
		return false
	}
	if name == "." || name == ".." || strings.HasSuffix(strings.ToLower(name), ".git") {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if !isASCIIAlnum(c) && c != '.' && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

// ValidTopic は topic として正しい形かを返す。
//   - 1〜50文字。先頭は英小文字か数字。2文字目以降は英小文字・数字・ハイフン
func ValidTopic(topic string) bool {
	if len(topic) == 0 || len(topic) > MaxTopicLength {
		return false
	}
	for i := 0; i < len(topic); i++ {
		c := topic[i]
		lowerOrDigit := ('a' <= c && c <= 'z') || ('0' <= c && c <= '9')
		if !lowerOrDigit && (i == 0 || c != '-') {
			return false
		}
	}
	return true
}

// ValidDescription は説明文として正しい形かを返す。
//   - 正しい UTF-8 で、350文字(rune の数)以内
//   - 制御文字(改行やタブも含む)を含まない
func ValidDescription(description string) bool {
	if !utf8.ValidString(description) || utf8.RuneCountInString(description) > MaxDescriptionLength {
		return false
	}
	for _, r := range description { // range は string を rune ごとに読む
		if r < 0x20 || r == 0x7f || (0x80 <= r && r <= 0x9f) {
			return false
		}
	}
	return true
}

func isASCIIAlnum(c byte) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9')
}

// @starter-else
//| // TODO(ex02): 名前の検査を実装する(docs/exercises/02-slices-maps-generics.md)。
//| // 正規表現(regexp)は使わず、文字列を1文字ずつ調べて書くこと。
//|
//| // ValidOwner は、GitHub のユーザー名 / Organization 名として正しい形かを返す。
//| //   - 1〜39文字の英数字(ASCII)とハイフン
//| //   - 先頭・末尾がハイフンでない。ハイフンが連続しない
//| func ValidOwner(owner string) bool {
//| 	panic(notimpl.Ex("02"))
//| }
//|
//| // ValidRepositoryName は、リポジトリ名として正しい形かを返す。
//| //   - 1〜100文字。使えるのは英数字(ASCII)と . _ -
//| //   - "." と ".." は不可。".git" で終わる名前も不可(大文字・小文字を区別しない)
//| func ValidRepositoryName(name string) bool {
//| 	panic(notimpl.Ex("02"))
//| }
//|
//| // ValidTopic は topic として正しい形かを返す。
//| //   - 1〜50文字。先頭は英小文字か数字。2文字目以降は英小文字・数字・ハイフン
//| func ValidTopic(topic string) bool {
//| 	panic(notimpl.Ex("02"))
//| }
//|
//| // ValidDescription は説明文として正しい形かを返す。
//| //   - 正しい UTF-8 で、350文字(rune の数)以内
//| //   - 制御文字(改行やタブも含む)を含まない
//| func ValidDescription(description string) bool {
//| 	panic(notimpl.Ex("02"))
//| }
// @starter-end
