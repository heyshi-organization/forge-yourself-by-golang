// Package retry は、タイムアウトとリトライ(context の練習)。
package retry

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"
)

// Policy はリトライの方針。
type Policy struct {
	// MaxAttempts は初回を含む最大試行回数(1なら再試行しない)。
	MaxAttempts int
	// BaseDelay は1回目の再試行の前に待つ時間の上限。
	BaseDelay time.Duration
	// MaxDelay は1回の待ち時間の上限。待つべき時間(ヒントを含む)がこれを超えるなら、待たずに諦める。
	MaxDelay time.Duration
}

// Options は Do の動作を決める。Retryable 以外は省略できる。
type Options struct {
	Policy Policy
	// Retryable は、このエラーなら再試行してよいかを返す。
	Retryable func(err error) bool
	// DelayHint は、サーバーが待ち時間を指示している場合(Retry-After など)に、その時間と true を返す。
	DelayHint func(err error) (time.Duration, bool)
	// Random は [0, 1) の乱数を返す。nil なら math/rand/v2 の Float64。テストで固定するために差し替える。
	Random func() float64
	// OnRetry は、再試行のために待つ直前に呼ばれる(ログ用)。attempt は失敗した試行の番号。
	OnRetry func(attempt int, delay time.Duration, err error)
}

// ExhaustedError は、再試行できるエラーのまま、試行回数を使い切ったことを表す。
type ExhaustedError struct {
	Attempts int
	Last     error
}

func (e *ExhaustedError) Error() string {
	return fmt.Sprintf("%d回試行しましたが成功しませんでした: %v", e.Attempts, e.Last)
}

// Unwrap は最後のエラーを返す。errors.Is / errors.As で最後のエラーを調べられる。
func (e *ExhaustedError) Unwrap() error { return e.Last }

// @starter-begin ex06

// Backoff は「指数バックオフ + Full Jitter」の待ち時間を返す。
// failedAttempt は失敗した試行の番号(1始まり)。
//
//	上限 = min(MaxDelay, BaseDelay × 2^(failedAttempt-1))
//	待ち時間 = 上限 × random()   (0 以上、上限未満)
func Backoff(failedAttempt int, p Policy, random func() float64) time.Duration {
	ceiling := p.BaseDelay
	for i := 1; i < failedAttempt && ceiling < p.MaxDelay; i++ {
		ceiling *= 2 // ループで2倍にする(2の累乗を浮動小数点で計算すると、大きな値であふれる)
	}
	ceiling = min(ceiling, p.MaxDelay)
	return time.Duration(float64(ceiling) * random())
}

// Do は fn を最大 Policy.MaxAttempts 回まで実行する。attempt は1始まりの試行番号。
//   - fn が成功したら、その値を返す
//   - Retryable が false のエラーは、ラップせずそのまま返す
//   - 試行回数を使い切ったら *ExhaustedError を返す(Last に最後のエラー)
//   - 待ち時間は DelayHint があればそれ、無ければ Backoff。待ち時間が MaxDelay を超えるなら、
//     待たずに元のエラーをそのまま返す
//   - 待っている間に ctx が終わったら、ctx.Err() と最後のエラーを errors.Join でまとめて返す
//   - 待つ前に OnRetry を呼ぶ
func Do[T any](ctx context.Context, opts Options, fn func(ctx context.Context, attempt int) (T, error)) (T, error) {
	random := opts.Random
	if random == nil {
		random = rand.Float64
	}
	var zero T
	for attempt := 1; ; attempt++ {
		v, err := fn(ctx, attempt)
		if err == nil {
			return v, nil
		}
		if !opts.Retryable(err) {
			return zero, err
		}
		if attempt >= opts.Policy.MaxAttempts {
			return zero, &ExhaustedError{Attempts: attempt, Last: err}
		}

		delay := Backoff(attempt, opts.Policy, random)
		if opts.DelayHint != nil {
			if hint, ok := opts.DelayHint(err); ok {
				delay = hint
			}
		}
		if delay > opts.Policy.MaxDelay {
			return zero, err
		}
		if opts.OnRetry != nil {
			opts.OnRetry(attempt, delay, err)
		}
		if werr := sleep(ctx, delay); werr != nil {
			return zero, errors.Join(werr, err)
		}
	}
}

// sleep は d だけ待つ。待っている間に ctx が終わったら、すぐに ctx.Err() を返す。
// time.Sleep は ctx を見ないので使わない。
func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop() // 途中で戻るときもタイマーを止める
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// @starter-else
//| // TODO(ex06): docs/exercises/06-context-timeout-retry.md の仕様に従って実装する。
//|
//| // Backoff は「指数バックオフ + Full Jitter」の待ち時間を返す。
//| // failedAttempt は失敗した試行の番号(1始まり)。
//| //
//| //	上限 = min(MaxDelay, BaseDelay × 2^(failedAttempt-1))
//| //	待ち時間 = 上限 × random()   (0 以上、上限未満)
//| func Backoff(failedAttempt int, p Policy, random func() float64) time.Duration {
//| 	panic(notimpl.Ex("06"))
//| }
//|
//| // Do は fn を最大 Policy.MaxAttempts 回まで実行する。attempt は1始まりの試行番号。
//| //   - fn が成功したら、その値を返す
//| //   - Retryable が false のエラーは、ラップせずそのまま返す
//| //   - 試行回数を使い切ったら *ExhaustedError を返す(Last に最後のエラー)
//| //   - 待ち時間は DelayHint があればそれ、無ければ Backoff。待ち時間が MaxDelay を超えるなら、
//| //     待たずに元のエラーをそのまま返す
//| //   - 待っている間に ctx が終わったら、ctx.Err() と最後のエラーを errors.Join でまとめて返す
//| //   - 待つ前に OnRetry を呼ぶ
//| func Do[T any](ctx context.Context, opts Options, fn func(ctx context.Context, attempt int) (T, error)) (T, error) {
//| 	panic(notimpl.Ex("06"))
//| }
// @starter-end
