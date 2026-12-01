//forge:target internal/page

package page_test

import (
	"slices"
	"strconv"
	"testing"

	"example.com/rps/internal/page"
)

func TestEx02_Map(t *testing.T) {
	p := page.Page[int]{Items: []int{1, 2, 3}, Total: 10, Limit: 3, Offset: 3}
	got := page.Map(p, strconv.Itoa)
	if !slices.Equal(got.Items, []string{"1", "2", "3"}) || got.Total != 10 || got.Limit != 3 || got.Offset != 3 {
		t.Fatalf("got %+v", got)
	}
	empty := page.Map(page.Page[int]{}, strconv.Itoa)
	if empty.Items == nil || len(empty.Items) != 0 {
		t.Fatalf("空のとき Items は nil でない空のスライス: %#v", empty.Items)
	}
}

func TestEx02_Slice(t *testing.T) {
	items := []string{"a", "b", "c", "d", "e"}
	cases := []struct {
		name          string
		limit, offset int
		want          []string
	}{
		{"先頭から2件", 2, 0, []string{"a", "b"}},
		{"途中から", 2, 3, []string{"d", "e"}},
		{"末尾をはみ出す", 10, 4, []string{"e"}},
		{"offset が件数以上", 2, 5, []string{}},
		{"offset がずっと大きい", 2, 100, []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := page.Slice(items, c.limit, c.offset)
			if !slices.Equal(p.Items, c.want) || p.Total != 5 || p.Limit != c.limit || p.Offset != c.offset {
				t.Fatalf("got %+v", p)
			}
		})
	}
	t.Run("結果を書き換えても元のスライスに影響しない", func(t *testing.T) {
		p := page.Slice(items, 2, 0)
		p.Items[0] = "changed"
		if items[0] != "a" {
			t.Fatal("元のスライスと配列を共有している")
		}
	})
}

func TestEx02_Filter(t *testing.T) {
	even := func(n int) bool { return n%2 == 0 }
	t.Run("条件に合う要素だけを、順番どおりに返す", func(t *testing.T) {
		got := slices.Collect(page.Filter(slices.Values([]int{1, 2, 3, 4, 5, 6}), even))
		if !slices.Equal(got, []int{2, 4, 6}) {
			t.Fatalf("got %v", got)
		}
	})
	t.Run("途中で break したら、それ以上は元のイテレータから取り出さない", func(t *testing.T) {
		pulled := 0
		source := func(yield func(int) bool) {
			for i := 1; i <= 100; i++ {
				pulled++
				if !yield(i) {
					return
				}
			}
		}
		for v := range page.Filter(source, even) {
			if v == 4 {
				break
			}
		}
		if pulled != 4 {
			t.Fatalf("break 後も取り出している: %d 個", pulled)
		}
	})
}
