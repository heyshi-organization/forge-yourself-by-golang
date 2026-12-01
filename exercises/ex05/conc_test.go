//forge:target internal/conc

package conc_test

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"example.com/rps/internal/conc"
)

func double(_ context.Context, n int) (int, error) { return n * 2, nil }

func TestEx05_MapLimit(t *testing.T) {
	t.Run("結果を items と同じ順番で返す", func(t *testing.T) {
		got, err := conc.MapLimit(context.Background(), []int{1, 2, 3, 4, 5}, 2, double)
		if err != nil || !slices.Equal(got, []int{2, 4, 6, 8, 10}) {
			t.Fatalf("got %v, %v", got, err)
		}
	})
	t.Run("同時に動くのは最大 limit 個(処理時間がばらばらでも順番は保つ)", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var running, peak atomic.Int32
			items := []int{5, 1, 4, 2, 3, 1, 5, 2}
			got, err := conc.MapLimit(context.Background(), items, 3, func(_ context.Context, n int) (int, error) {
				now := running.Add(1)
				for {
					p := peak.Load()
					if now <= p || peak.CompareAndSwap(p, now) {
						break
					}
				}
				time.Sleep(time.Duration(n) * time.Second) // synctest の中では、時間は一瞬で進む
				running.Add(-1)
				return n, nil
			})
			if err != nil || !slices.Equal(got, items) {
				t.Fatalf("got %v, %v", got, err)
			}
			if peak.Load() != 3 {
				t.Fatalf("同時に動いた数の最大が %d(3 であるべき)", peak.Load())
			}
		})
	})
	t.Run("limit が1未満なら fn を呼ばずに ErrInvalidLimit", func(t *testing.T) {
		called := false
		_, err := conc.MapLimit(context.Background(), []int{1}, 0, func(context.Context, int) (int, error) {
			called = true
			return 0, nil
		})
		if !errors.Is(err, conc.ErrInvalidLimit) || called {
			t.Fatalf("err=%v called=%v", err, called)
		}
	})
	t.Run("items が空なら、長さ0の結果と nil", func(t *testing.T) {
		got, err := conc.MapLimit(context.Background(), []int{}, 2, double)
		if err != nil || got == nil || len(got) != 0 {
			t.Fatalf("got %#v, %v", got, err)
		}
	})
	t.Run("エラーが起きたら、最初のエラーを返し、まだ始まっていない要素は処理しない", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			boom := errors.New("boom")
			var started atomic.Int32
			items := make([]int, 20)
			for i := range items {
				items[i] = i
			}
			_, err := conc.MapLimit(context.Background(), items, 2, func(ctx context.Context, n int) (int, error) {
				started.Add(1)
				if n == 1 {
					return 0, boom
				}
				time.Sleep(time.Second)
				return n, nil
			})
			if !errors.Is(err, boom) {
				t.Fatalf("最初のエラーが返らない: %v", err)
			}
			if started.Load() > 3 {
				t.Fatalf("エラーの後も新しい要素を始めている: %d 個始まった", started.Load())
			}
		})
	})
	t.Run("エラーが起きたら、実行中の fn の ctx がキャンセルされる", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			boom := errors.New("boom")
			var canceled atomic.Bool
			_, err := conc.MapLimit(context.Background(), []int{0, 1}, 2, func(ctx context.Context, n int) (int, error) {
				if n == 1 {
					time.Sleep(time.Second)
					return 0, boom
				}
				select {
				case <-ctx.Done():
					canceled.Store(true)
					return 0, ctx.Err()
				case <-time.After(time.Hour):
					return 0, nil
				}
			})
			if !errors.Is(err, boom) || !canceled.Load() {
				t.Fatalf("err=%v canceled=%v", err, canceled.Load())
			}
		})
	})
	t.Run("ctx がキャンセルされたら ctx のエラーを返し、残りは処理しない", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			var started atomic.Int32
			_, err := conc.MapLimit(ctx, make([]int, 10), 1, func(context.Context, int) (int, error) {
				if started.Add(1) == 2 {
					cancel()
				}
				time.Sleep(time.Second)
				return 0, nil
			})
			if !errors.Is(err, context.Canceled) || started.Load() > 2 {
				t.Fatalf("err=%v started=%d", err, started.Load())
			}
		})
	})
	t.Run("戻るときに goroutine を残さない(synctest が、終わらない goroutine を検出する)", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			_, _ = conc.MapLimit(context.Background(), []int{1, 2, 3, 4}, 2, func(_ context.Context, n int) (int, error) {
				if n == 2 {
					return 0, errors.New("boom")
				}
				time.Sleep(time.Duration(n) * time.Second)
				return n, nil
			})
			// MapLimit が戻った時点で、すべての goroutine が終わっているはず
			synctest.Wait()
		})
	})
}
