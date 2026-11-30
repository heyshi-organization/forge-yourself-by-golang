// 課題10の模範解答(学習者が書くテストの一例)。ミューテーション検査の健全性の確認(CI)に使う。
// 自分のテストを書き終えるまでは読まないこと。
package retry_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"example.com/rps/internal/retry"
)

var refPolicy = retry.Policy{MaxAttempts: 3, BaseDelay: 100 * time.Millisecond, MaxDelay: time.Second}

func fixed(v float64) func() float64 { return func() float64 { return v } }

var errTemp = errors.New("temp")

func always(error) bool { return true }

func TestBackoff(t *testing.T) {
	for _, c := range []struct {
		attempt int
		rnd     float64
		want    time.Duration
	}{
		{1, 1, 100 * time.Millisecond}, {2, 1, 200 * time.Millisecond}, {3, 1, 400 * time.Millisecond},
		{10, 1, time.Second}, {3, 0, 0}, {3, 0.5, 200 * time.Millisecond},
	} {
		if got := retry.Backoff(c.attempt, refPolicy, fixed(c.rnd)); got != c.want {
			t.Errorf("Backoff(%d,%v)=%v want %v", c.attempt, c.rnd, got, c.want)
		}
	}
}

func TestDoAttempts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var seen []int
		last := errors.New("last")
		_, err := retry.Do(context.Background(), retry.Options{Policy: refPolicy, Retryable: always, Random: fixed(0)},
			func(_ context.Context, a int) (int, error) {
				seen = append(seen, a)
				if a == 3 {
					return 0, last
				}
				return 0, errTemp
			})
		if len(seen) != 3 || seen[0] != 1 || seen[2] != 3 {
			t.Fatalf("attempts=%v", seen)
		}
		var ex *retry.ExhaustedError
		if !errors.As(err, &ex) || ex.Attempts != 3 || !errors.Is(err, last) {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestDoNonRetryable(t *testing.T) {
	perm := errors.New("perm")
	calls := 0
	_, err := retry.Do(context.Background(), retry.Options{Policy: refPolicy, Retryable: func(e error) bool { return e == errTemp }},
		func(context.Context, int) (int, error) { calls++; return 0, perm })
	if err != perm || calls != 1 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}

func TestDoWaitsAndHints(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var delays []time.Duration
		_, _ = retry.Do(context.Background(), retry.Options{Policy: refPolicy, Retryable: always, Random: fixed(1),
			OnRetry: func(a int, d time.Duration, err error) {
				if err != errTemp {
					t.Errorf("OnRetry のエラー: %v", err)
				}
				delays = append(delays, d)
			}},
			func(context.Context, int) (int, error) { return 0, errTemp })
		if time.Since(start) != 300*time.Millisecond || len(delays) != 2 || delays[1] != 200*time.Millisecond {
			t.Fatalf("elapsed=%v delays=%v", time.Since(start), delays)
		}
		start = time.Now()
		_, _ = retry.Do(context.Background(), retry.Options{Policy: retry.Policy{MaxAttempts: 2, BaseDelay: time.Millisecond, MaxDelay: time.Second},
			Retryable: always, DelayHint: func(error) (time.Duration, bool) { return 700 * time.Millisecond, true }},
			func(context.Context, int) (int, error) { return 0, errTemp })
		if time.Since(start) != 700*time.Millisecond {
			t.Fatalf("hint elapsed=%v", time.Since(start))
		}
		calls := 0
		_, err := retry.Do(context.Background(), retry.Options{Policy: refPolicy, Retryable: always,
			DelayHint: func(error) (time.Duration, bool) { return 2 * time.Second, true }},
			func(context.Context, int) (int, error) { calls++; return 0, errTemp })
		if err != errTemp || calls != 1 {
			t.Fatalf("長すぎるヒント: err=%v calls=%d", err, calls)
		}
	})
}

func TestDoContextCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(10*time.Millisecond, cancel)
		start := time.Now()
		_, err := retry.Do(ctx, retry.Options{Policy: retry.Policy{MaxAttempts: 3, BaseDelay: time.Second, MaxDelay: time.Second}, Retryable: always, Random: fixed(1)},
			func(context.Context, int) (int, error) { return 0, errTemp })
		if !errors.Is(err, context.Canceled) || time.Since(start) != 10*time.Millisecond {
			t.Fatalf("err=%v elapsed=%v", err, time.Since(start))
		}
	})
}
