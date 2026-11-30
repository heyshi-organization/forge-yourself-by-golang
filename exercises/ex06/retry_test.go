//forge:target internal/retry

package retry_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"example.com/rps/internal/retry"
)

var policy = retry.Policy{MaxAttempts: 4, BaseDelay: 100 * time.Millisecond, MaxDelay: time.Second}

func constRandom(v float64) func() float64 { return func() float64 { return v } }

func TestEx06_Backoff(t *testing.T) {
	cases := []struct {
		attempt int
		random  float64
		want    time.Duration
	}{
		{1, 0.5, 50 * time.Millisecond},    // 上限 100ms × 0.5
		{2, 0.5, 100 * time.Millisecond},   // 上限 200ms × 0.5
		{3, 0.5, 200 * time.Millisecond},   // 上限 400ms × 0.5
		{4, 0.5, 400 * time.Millisecond},   // 上限 800ms × 0.5
		{5, 0.5, 500 * time.Millisecond},   // 上限 1600ms → MaxDelay 1s で頭打ち
		{100, 0.5, 500 * time.Millisecond}, // 大きな試行番号でもあふれない
		{3, 0, 0},
		{3, 0.999, 399600 * time.Microsecond},
	}
	for _, c := range cases {
		if got := retry.Backoff(c.attempt, policy, constRandom(c.random)); got != c.want {
			t.Errorf("Backoff(%d, random=%v) = %v, want %v", c.attempt, c.random, got, c.want)
		}
	}
}

var errTemporary = errors.New("一時的な失敗")
var errPermanent = errors.New("恒久的な失敗")

func isTemporary(err error) bool { return errors.Is(err, errTemporary) }

func TestEx06_Do(t *testing.T) {
	t.Run("1回目で成功したら、その値を返す", func(t *testing.T) {
		calls := 0
		v, err := retry.Do(context.Background(), retry.Options{Policy: policy, Retryable: isTemporary},
			func(_ context.Context, attempt int) (string, error) { calls++; return "ok", nil })
		if v != "ok" || err != nil || calls != 1 {
			t.Fatalf("v=%q err=%v calls=%d", v, err, calls)
		}
	})
	t.Run("再試行できる失敗なら、成功するまで再試行する(attempt は1始まり)", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var attempts []int
			v, err := retry.Do(context.Background(), retry.Options{Policy: policy, Retryable: isTemporary, Random: constRandom(1)},
				func(_ context.Context, attempt int) (int, error) {
					attempts = append(attempts, attempt)
					if attempt < 3 {
						return 0, errTemporary
					}
					return 42, nil
				})
			if v != 42 || err != nil || len(attempts) != 3 || attempts[0] != 1 || attempts[2] != 3 {
				t.Fatalf("v=%d err=%v attempts=%v", v, err, attempts)
			}
		})
	})
	t.Run("再試行の前に、Backoff の時間だけ待つ", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now() // synctest の中の時計
			_, _ = retry.Do(context.Background(), retry.Options{Policy: policy, Retryable: isTemporary, Random: constRandom(0.5)},
				func(_ context.Context, attempt int) (int, error) { return 0, errTemporary })
			// 待ち: 50ms + 100ms + 200ms(4回目の後は待たない)
			if elapsed := time.Since(start); elapsed != 350*time.Millisecond {
				t.Fatalf("待った時間の合計が %v", elapsed)
			}
		})
	})
	t.Run("再試行できない失敗は、1回で、ラップせずそのまま返す", func(t *testing.T) {
		calls := 0
		_, err := retry.Do(context.Background(), retry.Options{Policy: policy, Retryable: isTemporary},
			func(context.Context, int) (int, error) { calls++; return 0, errPermanent })
		if err != errPermanent || calls != 1 {
			t.Fatalf("err=%v calls=%d", err, calls)
		}
	})
	t.Run("回数を使い切ったら *ExhaustedError(Attempts と、最後のエラー)", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			calls := 0
			last := errors.New("4回目")
			_, err := retry.Do(context.Background(), retry.Options{Policy: policy, Retryable: func(error) bool { return true }},
				func(_ context.Context, attempt int) (int, error) {
					calls++
					if attempt == 4 {
						return 0, last
					}
					return 0, errTemporary
				})
			var ex *retry.ExhaustedError
			if !errors.As(err, &ex) || ex.Attempts != 4 || ex.Last != last || calls != 4 {
				t.Fatalf("err=%v calls=%d", err, calls)
			}
			if !errors.Is(err, last) {
				t.Fatal("errors.Is で最後のエラーにたどり着けない(Unwrap)")
			}
		})
	})
	t.Run("DelayHint があれば、Backoff ではなくその時間だけ待つ", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			_, _ = retry.Do(context.Background(), retry.Options{
				Policy: retry.Policy{MaxAttempts: 2, BaseDelay: time.Millisecond, MaxDelay: time.Second}, Retryable: isTemporary,
				DelayHint: func(error) (time.Duration, bool) { return 700 * time.Millisecond, true },
			}, func(context.Context, int) (int, error) { return 0, errTemporary })
			if elapsed := time.Since(start); elapsed != 700*time.Millisecond {
				t.Fatalf("待った時間が %v", elapsed)
			}
		})
	})
	t.Run("待つべき時間が MaxDelay を超えるなら、待たずに元のエラーを返す", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start, calls := time.Now(), 0
			_, err := retry.Do(context.Background(), retry.Options{
				Policy: policy, Retryable: isTemporary,
				DelayHint: func(error) (time.Duration, bool) { return time.Hour, true },
			}, func(context.Context, int) (int, error) { calls++; return 0, errTemporary })
			if err != errTemporary || calls != 1 || time.Since(start) != 0 {
				t.Fatalf("err=%v calls=%d elapsed=%v", err, calls, time.Since(start))
			}
		})
	})
	t.Run("待つ前に OnRetry が(失敗した試行番号・待ち時間・エラーつきで)呼ばれる", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			type call struct {
				attempt int
				delay   time.Duration
				err     error
			}
			var calls []call
			_, _ = retry.Do(context.Background(), retry.Options{
				Policy: retry.Policy{MaxAttempts: 3, BaseDelay: 100 * time.Millisecond, MaxDelay: time.Second}, Retryable: isTemporary, Random: constRandom(0.5),
				OnRetry: func(attempt int, delay time.Duration, err error) { calls = append(calls, call{attempt, delay, err}) },
			}, func(context.Context, int) (int, error) { return 0, errTemporary })
			if len(calls) != 2 || calls[0] != (call{1, 50 * time.Millisecond, errTemporary}) || calls[1] != (call{2, 100 * time.Millisecond, errTemporary}) {
				t.Fatalf("calls=%v", calls)
			}
		})
	})
	t.Run("待っている間に ctx が終わったら、すぐに ctx のエラーと最後のエラーを返す", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			time.AfterFunc(10*time.Millisecond, cancel)
			start, calls := time.Now(), 0
			_, err := retry.Do(ctx, retry.Options{Policy: retry.Policy{MaxAttempts: 5, BaseDelay: time.Second, MaxDelay: time.Second},
				Retryable: isTemporary, Random: constRandom(1)},
				func(context.Context, int) (int, error) { calls++; return 0, errTemporary })
			if !errors.Is(err, context.Canceled) || !errors.Is(err, errTemporary) {
				t.Fatalf("err=%v", err)
			}
			if calls != 1 || time.Since(start) != 10*time.Millisecond {
				t.Fatalf("キャンセル後も待っている: calls=%d elapsed=%v", calls, time.Since(start))
			}
		})
	})
	t.Run("fn には Do に渡した ctx が渡る", func(t *testing.T) {
		type key struct{}
		ctx := context.WithValue(context.Background(), key{}, "v")
		_, _ = retry.Do(ctx, retry.Options{Policy: policy, Retryable: isTemporary}, func(c context.Context, _ int) (int, error) {
			if c.Value(key{}) != "v" {
				t.Error("ctx が渡っていない")
			}
			return 0, nil
		})
	})
}
