// Package conc は、並行数を制限して処理する部品(goroutine と channel の練習)。
package conc

import (
	"context"
	"errors"
	"sync"
)

// ErrInvalidLimit は、limit が1未満であることを表す。
var ErrInvalidLimit = errors.New("conc: limit は1以上にしてください")

// @starter-begin ex05

// MapLimit は items の各要素に fn を適用し、結果を items と同じ順番で返す。
//   - 同時に動く fn は最大 limit 個(limit < 1 なら fn を呼ばずに ErrInvalidLimit)
//   - fn がエラーを返したら、まだ始まっていない要素は処理せず、最初のエラーを返す。
//     このとき、実行中の fn に渡した ctx はキャンセルされる
//   - ctx がキャンセルされたら、まだ始まっていない要素は処理せず、ctx のエラーを返す
//   - 戻る前に、起動したすべての goroutine の終了を待つ(goroutine を残さない)
//   - items が空なら、長さ0の結果と nil を返す
func MapLimit[T, R any](ctx context.Context, items []T, limit int, fn func(context.Context, T) (R, error)) ([]R, error) {
	if limit < 1 {
		return nil, ErrInvalidLimit
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	results := make([]R, len(items))
	stopped := false                  // 途中で打ち切ったか
	sem := make(chan struct{}, limit) // バッファ付き channel をセマフォとして使う
	var wg sync.WaitGroup
	var once sync.Once
	var firstErr error
	fail := func(err error) {
		once.Do(func() {
			firstErr = err
			cancel(err)
		})
	}

loop:
	for i, item := range items {
		select {
		case sem <- struct{}{}: // 空きができるまで待つ
		case <-ctx.Done():
			stopped = true
			break loop
		}
		if ctx.Err() != nil { // 空きを得た直後にキャンセルされていることもある
			<-sem
			stopped = true
			break
		}
		wg.Go(func() {
			defer func() { <-sem }()
			r, err := fn(ctx, item)
			if err != nil {
				fail(err)
				return
			}
			results[i] = r // 各 goroutine は別の添字にだけ書くので、競合しない
		})
	}
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}
	if stopped {
		return nil, context.Cause(ctx)
	}
	return results, nil
}

// @starter-else
//| // TODO(ex05): goroutine と channel を使って実装する(docs/exercises/05-goroutines-and-channels.md)
//|
//| // MapLimit は items の各要素に fn を適用し、結果を items と同じ順番で返す。
//| //   - 同時に動く fn は最大 limit 個(limit < 1 なら fn を呼ばずに ErrInvalidLimit)
//| //   - fn がエラーを返したら、まだ始まっていない要素は処理せず、最初のエラーを返す。
//| //     このとき、実行中の fn に渡した ctx はキャンセルされる
//| //   - ctx がキャンセルされたら、まだ始まっていない要素は処理せず、ctx のエラーを返す
//| //   - 戻る前に、起動したすべての goroutine の終了を待つ(goroutine を残さない)
//| //   - items が空なら、長さ0の結果と nil を返す
//| func MapLimit[T, R any](ctx context.Context, items []T, limit int, fn func(context.Context, T) (R, error)) ([]R, error) {
//| 	panic(notimpl.Ex("05"))
//| }
// @starter-end
