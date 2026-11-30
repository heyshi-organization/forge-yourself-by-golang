package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
)

// @starter-begin ex03

// String は "owner/name" を返す(fmt.Stringer を実装する)。
// fmt.Println(spec) や fmt.Sprintf("%v", spec) で、この形で表示される。
func (s RepositorySpec) String() string {
	return s.Owner + "/" + s.Name
}

// HashSpec は spec の内容から、16進数64文字の SHA-256 ハッシュを作る。
//   - 同じ内容なら同じハッシュ。topics の順番は無視する(並べ替えてから書き込む)
//   - Description が nil と "" は区別する
//   - 区切りがあいまいにならないよう、各フィールドは長さ付きで書き込む
func HashSpec(s RepositorySpec) string {
	h := sha256.New() // hash.Hash は io.Writer でもある
	writeField(h, "owner", s.Owner)
	writeField(h, "ownerType", string(s.OwnerType))
	writeField(h, "name", s.Name)
	if s.Description == nil {
		writeField(h, "description", "<nil>")
	} else {
		writeField(h, "description", "="+*s.Description)
	}
	writeField(h, "visibility", string(s.Visibility))
	writeField(h, "autoInit", strconv.FormatBool(s.AutoInit))
	for _, t := range SortedTopics(s.Topics) {
		writeField(h, "topic", t)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// writeField は w に「名前:長さ:値;」の形で書き込む。io.Writer なら何にでも書ける。
func writeField(w io.Writer, name, value string) {
	// hash.Hash の Write はエラーを返さないと決まっている(ドキュメントに明記)ので、戻り値を無視してよい
	_, _ = fmt.Fprintf(w, "%s:%d:%s;", name, len(value), value)
}

// @starter-else
//| // TODO(ex03): インターフェース(fmt.Stringer・io.Writer)を使って実装する(docs/exercises/03-interfaces.md)
//|
//| // String は "owner/name" を返す(fmt.Stringer を実装する)。
//| func (s RepositorySpec) String() string {
//| 	panic(notimpl.Ex("03"))
//| }
//|
//| // HashSpec は spec の内容から、16進数64文字の SHA-256 ハッシュを作る。
//| //   - 同じ内容なら同じハッシュ。topics の順番は無視する(並べ替えてから書き込む)
//| //   - Description が nil と "" は区別する
//| //   - 区切りがあいまいにならないよう、各フィールドは長さ付きで書き込む
//| func HashSpec(s RepositorySpec) string {
//| 	panic(notimpl.Ex("03"))
//| }
// @starter-end
