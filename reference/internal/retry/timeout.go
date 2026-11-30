package retry

import (
	"context"
	"errors"
	"fmt"
	"time"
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

// @starter-begin ex06

// WithTimeout は、最大 d だけ fn の終了を待つ。
//   - fn には、d が経つと終わる ctx(親の ctx も引き継ぐ)を渡す
//   - d 以内に fn が終われば、その結果をそのまま返す
//   - d が経ったら、fn が ctx を無視して動き続けていても、待たずに *TimeoutError を返す
//     (fn を動かしている goroutine は、fn が終わったら必ず終了できるようにする = リークさせない)
//   - 親の ctx が先に終わったら、親の ctx のエラー(context.Cause)を返す
func WithTimeout[T any](ctx context.Context, d time.Duration, op string, fn func(ctx context.Context) (T, error)) (T, error) {
	timeoutErr := &TimeoutError{Op: op, After: d}
	ctx, cancel := context.WithTimeoutCause(ctx, d, timeoutErr)
	defer cancel()

	type result struct {
		v   T
		err error
	}
	// バッファを1にしておくと、受け取る側が先に戻っても、送る側の goroutine は止まらずに終われる
	done := make(chan result, 1)
	go func() {
		v, err := fn(ctx)
		done <- result{v, err}
	}()

	var zero T
	select {
	case r := <-done:
		if r.err != nil && errors.Is(context.Cause(ctx), timeoutErr) {
			return zero, timeoutErr // fn が ctx の終了を受けて返したエラーは、タイムアウトとして扱う
		}
		return r.v, r.err
	case <-ctx.Done():
		return zero, context.Cause(ctx)
	}
}

// @starter-else
//| // TODO(ex06): docs/exercises/06-context-timeout-retry.md の仕様に従って実装する。
//|
//| // WithTimeout は、最大 d だけ fn の終了を待つ。
//| //   - fn には、d が経つと終わる ctx(親の ctx も引き継ぐ)を渡す
//| //   - d 以内に fn が終われば、その結果をそのまま返す
//| //   - d が経ったら、fn が ctx を無視して動き続けていても、待たずに *TimeoutError を返す
//| //     (fn を動かしている goroutine は、fn が終わったら必ず終了できるようにする = リークさせない)
//| //   - 親の ctx が先に終わったら、親の ctx のエラー(context.Cause)を返す
//| func WithTimeout[T any](ctx context.Context, d time.Duration, op string, fn func(ctx context.Context) (T, error)) (T, error) {
//| 	panic(notimpl.Ex("06"))
//| }
// @starter-end
