// Package conc は、並行数を制限して処理する部品(goroutine と channel の練習)。
package conc

import (
	"context"
	"errors"

	"example.com/rps/internal/notimpl"
)

// ErrInvalidLimit は、limit が1未満であることを表す。
var ErrInvalidLimit = errors.New("conc: limit は1以上にしてください")

// TODO(ex05): goroutine と channel を使って実装する(docs/exercises/05-goroutines-and-channels.md)

// MapLimit は items の各要素に fn を適用し、結果を items と同じ順番で返す。
//   - 同時に動く fn は最大 limit 個(limit < 1 なら fn を呼ばずに ErrInvalidLimit)
//   - fn がエラーを返したら、まだ始まっていない要素は処理せず、最初のエラーを返す。
//     このとき、実行中の fn に渡した ctx はキャンセルされる
//   - ctx がキャンセルされたら、まだ始まっていない要素は処理せず、ctx のエラーを返す
//   - 戻る前に、起動したすべての goroutine の終了を待つ(goroutine を残さない)
//   - items が空なら、長さ0の結果と nil を返す
func MapLimit[T, R any](ctx context.Context, items []T, limit int, fn func(context.Context, T) (R, error)) ([]R, error) {
	panic(notimpl.Ex("05"))
}
