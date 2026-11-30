// Package secret は、ログやエラーに出してはいけない値(トークンなど)を包む型。
package secret

import "log/slog"

// String は秘密の文字列。fmt や slog で表示しても中身は出ない。
// 中身が必要なときだけ Reveal を呼ぶ(呼んでいる場所を grep で探せる)。
type String struct {
	value string
}

// New は v を包んだ String を作る。
func New(v string) String { return String{value: v} }

// Reveal は中身を返す。
func (s String) Reveal() string { return s.value }

// Empty は中身が空かを返す。
func (s String) Empty() bool { return s.value == "" }

// String は fmt.Stringer の実装。%v や %s で表示しても "[REDACTED]" になる。
func (s String) String() string { return "[REDACTED]" }

// GoString は %#v で表示されたときの文字列。
func (s String) GoString() string { return "secret.String([REDACTED])" }

// LogValue は slog.LogValuer の実装。slog に渡しても "[REDACTED]" になる。
func (s String) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }

// MarshalText は JSON などに変換されたときの値。
func (s String) MarshalText() ([]byte, error) { return []byte("[REDACTED]"), nil }
