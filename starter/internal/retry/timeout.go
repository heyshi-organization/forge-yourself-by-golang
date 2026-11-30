package retry

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/rps/internal/notimpl"
)

// ErrTimeout は、タイムアウトしたことを表す。errors.Is(err, ErrTimeout) で判定できる。
var ErrTimeout = errors.New("タイムアウトしました")

// TimeoutError は、どの操作が何秒でタイムアウトしたかを持つ。
type TimeoutError struct {
	Op    string
	After time.Duration
}

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("%s が %v でタイムアウトしました", e.Op, e.After)
}

// Is は errors.Is(err, ErrTimeout) を true にする。
func (e *TimeoutError) Is(target error) bool { return target == ErrTimeout }

// TODO(ex06): docs/exercises/06-context-timeout-retry.md の仕様に従って実装する。

// WithTimeout は、最大 d だけ fn の終了を待つ。
//   - fn には、d が経つと終わる ctx(親の ctx も引き継ぐ)を渡す
//   - d 以内に fn が終われば、その結果をそのまま返す
//   - d が経ったら、fn が ctx を無視して動き続けていても、待たずに *TimeoutError を返す
//     (fn を動かしている goroutine は、fn が終わったら必ず終了できるようにする = リークさせない)
//   - 親の ctx が先に終わったら、親の ctx のエラー(context.Cause)を返す
func WithTimeout[T any](ctx context.Context, d time.Duration, op string, fn func(ctx context.Context) (T, error)) (T, error) {
	panic(notimpl.Ex("06"))
}
