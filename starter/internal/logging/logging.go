// Package logging は構造化ログ(log/slog)と、ログから秘密情報を取り除く処理。
package logging

import (
	"io"
	"log/slog"

	"example.com/rps/internal/notimpl"
)

// Redacted は、隠した値の代わりに出す文字列。
const Redacted = "[REDACTED]"

// New は JSON 形式で w に書く Logger を作る。すべての属性は ReplaceAttr を通る。
func New(w io.Writer, level slog.Leveler) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level, ReplaceAttr: ReplaceAttr}))
}

// Discard は何も出力しない Logger(テスト用)。
func Discard() *slog.Logger { return slog.New(slog.DiscardHandler) }

// TODO(ex11): 秘密情報をログに出さないための関数を実装する(docs/exercises/11-external-api-and-logging.md)

// RedactString は s の中の秘密情報の形をした部分を "[REDACTED]" に置き換える。
// URL の認証情報は "https://[REDACTED]@" のように、スキームを残して置き換える。
func RedactString(s string) string {
	panic(notimpl.Ex("11"))
}

// ReplaceAttr は slog.HandlerOptions.ReplaceAttr に渡す関数。ログに出る直前の属性を書き換える。
//   - キーの名前が秘密情報らしければ(token, password, authorization など)、値を "[REDACTED]" にする
//   - 文字列の値は RedactString を通す
//   - error の値は、Error() の文字列を RedactString に通した文字列にする
//   - グループ(slog.Group)の中の属性にも、slog が1つずつこの関数を呼ぶ
func ReplaceAttr(_ []string, a slog.Attr) slog.Attr {
	panic(notimpl.Ex("11"))
}
