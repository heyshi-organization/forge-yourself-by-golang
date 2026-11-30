//forge:target internal/clock

package clock_test

import (
	"sync"
	"testing"
	"time"

	"example.com/rps/internal/clock"
)

// *clock.Fake と clock.System が Clock インターフェースを満たすこと(コンパイル時に確かめる)
var (
	_ clock.Clock = (*clock.Fake)(nil)
	_ clock.Clock = clock.System{}
)

func TestEx03_Fake(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 9, 0, 0, 0, time.FixedZone("JST", 9*3600))
	f := clock.NewFake(t0)
	t.Run("Now は設定した時刻(UTC)", func(t *testing.T) {
		if !f.Now().Equal(t0) || f.Now().Location() != time.UTC {
			t.Fatalf("got %v", f.Now())
		}
	})
	t.Run("Advance で進み、Set で変わる(UTC になる)", func(t *testing.T) {
		f.Advance(90 * time.Second)
		if !f.Now().Equal(t0.Add(90 * time.Second)) {
			t.Fatalf("Advance: %v", f.Now())
		}
		t1 := time.Date(2030, 5, 5, 0, 0, 0, 0, time.FixedZone("X", 3600))
		f.Set(t1)
		if !f.Now().Equal(t1) || f.Now().Location() != time.UTC {
			t.Fatalf("Set: %v", f.Now())
		}
	})
	t.Run("インターフェースを通して使っても、同じ時計を共有する(ポインタレシーバ)", func(t *testing.T) {
		var c clock.Clock = f
		f.Advance(time.Hour)
		if !c.Now().Equal(f.Now()) {
			t.Fatal("別の時計になっている")
		}
	})
	t.Run("複数の goroutine から同時に使ってもデータ競合しない(-race で検査)", func(t *testing.T) {
		start := f.Now()
		var wg sync.WaitGroup
		for range 50 {
			wg.Go(func() {
				f.Advance(time.Second)
				_ = f.Now()
			})
		}
		wg.Wait()
		if !f.Now().Equal(start.Add(50 * time.Second)) {
			t.Fatalf("進んだ時間が合わない: %v", f.Now().Sub(start))
		}
	})
}
