package toplist

import (
	"testing"
)

func TestAddAndTopN(t *testing.T) {
	w := NewWindow()
	w.Add("iphone")
	w.Add("iphone")
	w.Add("iphone")
	w.Add("nike")
	w.Add("adidas")

	w.RebuildCache(nil)

	top := w.TopN(2)
	if len(top) != 2 {
		t.Fatalf("want 2 entries, got %d", len(top))
	}
	if top[0].Query != "iphone" || top[0].Count != 3 {
		t.Errorf("want iphone:3 at rank 0, got %s:%d", top[0].Query, top[0].Count)
	}
}

func TestStopListFiltering(t *testing.T) {
	w := NewWindow()
	w.Add("iphone")
	w.Add("banned")
	w.Add("banned")
	w.Add("banned")

	w.RebuildCache(map[string]struct{}{"banned": {}})

	for _, e := range w.TopN(10) {
		if e.Query == "banned" {
			t.Fatal("banned query appeared in top")
		}
	}
}

func TestNormalization(t *testing.T) {
	w := NewWindow()
	w.Add("  Nike  ")
	w.Add("NIKE")
	w.Add("nike")

	w.RebuildCache(nil)
	top := w.TopN(1)
	if len(top) != 1 || top[0].Query != "nike" || top[0].Count != 3 {
		t.Errorf("want nike:3, got %+v", top)
	}
}

func TestTopNLimitRespected(t *testing.T) {
	w := NewWindow()
	for _, q := range []string{"a", "b", "c", "d", "e"} {
		w.Add(q)
	}
	w.RebuildCache(nil)

	top := w.TopN(3)
	if len(top) > 3 {
		t.Errorf("want at most 3, got %d", len(top))
	}
}

func TestEmptyCacheReturnsNil(t *testing.T) {
	w := NewWindow()
	if w.TopN(10) != nil {
		t.Error("expected nil before first RebuildCache")
	}
}

func TestSortOrder(t *testing.T) {
	w := NewWindow()
	w.Add("редкий")
	w.Add("частый")
	w.Add("частый")
	w.Add("частый")
	w.Add("средний")
	w.Add("средний")

	w.RebuildCache(nil)
	top := w.TopN(3)

	if top[0].Query != "частый" || top[1].Query != "средний" || top[2].Query != "редкий" {
		t.Errorf("wrong sort order: %+v", top)
	}
}

func BenchmarkAdd(b *testing.B) {
	w := NewWindow()
	queries := []string{"iphone", "nike", "adidas", "samsung", "apple", "sony", "lg", "xiaomi"}
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			w.Add(queries[i%len(queries)])
			i++
		}
	})
}

func BenchmarkTopN(b *testing.B) {
	w := NewWindow()
	queries := []string{"iphone", "nike", "adidas", "samsung", "apple"}
	for i := 0; i < 10_000; i++ {
		w.Add(queries[i%len(queries)])
	}
	w.RebuildCache(nil)
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			w.TopN(10)
		}
	})
}
