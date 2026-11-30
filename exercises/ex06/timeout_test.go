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

func TestEx06_WithTimeout(t *testing.T) {
	t.Run("時間内に終われば、結果をそのまま返す", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			v, err := retry.WithTimeout(context.Background(), time.Second, "op", func(context.Context) (string, error) {
				time.Sleep(500 * time.Millisecond)
				return "ok", nil
			})
			if v != "ok" || err != nil {
				t.Fatalf("v=%q err=%v", v, err)
			}
			boom := errors.New("boom")
			_, err = retry.WithTimeout(context.Background(), time.Second, "op", func(context.Context) (string, error) { return "", boom })
			if err != boom {
				t.Fatalf("fn のエラーがそのまま返らない: %v", err)
			}
		})
	})
	t.Run("ctx を守る fn: 時間が来たら *TimeoutError(errors.Is で ErrTimeout)", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			_, err := retry.WithTimeout(context.Background(), 2*time.Second, "GitHub create", func(ctx context.Context) (int, error) {
				<-ctx.Done()
				return 0, ctx.Err()
			})
			var te *retry.TimeoutError
			if !errors.As(err, &te) || te.Op != "GitHub create" || te.After != 2*time.Second || !errors.Is(err, retry.ErrTimeout) {
				t.Fatalf("err=%#v", err)
			}
			if time.Since(start) != 2*time.Second {
				t.Fatalf("経過時間 %v", time.Since(start))
			}
		})
	})
	t.Run("ctx を無視する fn でも、時間が来たら待たずに戻る(fn の goroutine はリークさせない)", func(t *testing.T) {
		// synctest.Test は、終わらずに止まったままの goroutine が残っていると失敗する
		synctest.Test(t, func(t *testing.T) {
			release := make(chan struct{})
			start := time.Now()
			_, err := retry.WithTimeout(context.Background(), time.Second, "op", func(context.Context) (int, error) {
				<-release // ctx を見ない、行儀の悪い処理
				return 1, nil
			})
			if !errors.Is(err, retry.ErrTimeout) || time.Since(start) != time.Second {
				t.Fatalf("err=%v elapsed=%v", err, time.Since(start))
			}
			// WithTimeout が戻った後で fn が終わったとき、fn を動かしていた goroutine が終われること
			close(release)
			synctest.Wait()
		})
	})
	t.Run("親の ctx が先に終わったら、親の ctx のエラー", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			time.AfterFunc(100*time.Millisecond, cancel)
			_, err := retry.WithTimeout(ctx, time.Hour, "op", func(ctx context.Context) (int, error) {
				<-ctx.Done()
				return 0, ctx.Err()
			})
			if !errors.Is(err, context.Canceled) || errors.Is(err, retry.ErrTimeout) {
				t.Fatalf("err=%v", err)
			}
		})
	})
	t.Run("fn には、期限つきの ctx(親の値も引き継ぐ)が渡る", func(t *testing.T) {
		type key struct{}
		ctx := context.WithValue(context.Background(), key{}, "v")
		_, _ = retry.WithTimeout(ctx, time.Second, "op", func(c context.Context) (int, error) {
			if _, ok := c.Deadline(); !ok || c.Value(key{}) != "v" {
				t.Error("期限か親の値が無い")
			}
			return 0, nil
		})
	})
}
