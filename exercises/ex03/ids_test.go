//forge:target internal/ids

package ids_test

import (
	"sync"
	"testing"

	"example.com/rps/internal/ids"
)

var (
	_ ids.Generator = (*ids.Sequence)(nil)
	_ ids.Generator = ids.UUID{}
)

func TestEx03_Sequence(t *testing.T) {
	t.Run("Prefix-1, Prefix-2, ... を順に返す", func(t *testing.T) {
		s := &ids.Sequence{Prefix: "req"}
		for _, want := range []string{"req-1", "req-2", "req-3"} {
			if got := s.NewID(); got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		}
	})
	t.Run("ゼロ値でも使え、Prefix が空なら id", func(t *testing.T) {
		var s ids.Sequence
		if got := s.NewID(); got != "id-1" {
			t.Fatalf("got %q", got)
		}
	})
	t.Run("インターフェースに入れて呼んでも、番号が進む", func(t *testing.T) {
		s := &ids.Sequence{Prefix: "x"}
		var g ids.Generator = s
		g.NewID()
		g.NewID()
		if got := s.NewID(); got != "x-3" {
			t.Fatalf("got %q", got)
		}
	})
	t.Run("複数の goroutine から呼んでも、重複しない", func(t *testing.T) {
		s := &ids.Sequence{}
		var mu sync.Mutex
		seen := map[string]bool{}
		var wg sync.WaitGroup
		for range 100 {
			wg.Go(func() {
				id := s.NewID()
				mu.Lock()
				defer mu.Unlock()
				seen[id] = true
			})
		}
		wg.Wait()
		if len(seen) != 100 {
			t.Fatalf("重複した: %d 種類", len(seen))
		}
	})
}
