package toplist

import (
	"sort"
	"strings"
	"sync"
	"time"
)

// 30 бакетов по 10 секунд == 5 минут, это наше окно топа
const (
	BucketCount    = 30
	BucketDuration = 10 * time.Second
	MaxCacheSize   = 1000
)

type TopEntry struct {
	Query string `json:"query"`
	Count int64  `json:"count"`
}

type Window struct {
	mu         sync.Mutex
	buckets    [BucketCount]map[string]int64 // каждый бакет хранит количество запросов за 10 секунд
	currBucket int                           // активный бакет, на котором мы сейчас находимся
	counts     map[string]int64              // это живые бакеты

	// Отдельный лок для кэша, мы с его помощью не блокируем читателя
	cacheMu sync.RWMutex
	cached  []TopEntry
}

func NewWindow() *Window {
	w := &Window{
		counts: make(map[string]int64),
	}
	for i := range w.buckets {
		w.buckets[i] = make(map[string]int64)
	}
	go w.runRotation()
	return w
}

func (w *Window) Add(query string) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return
	}
	w.mu.Lock()
	w.buckets[w.currBucket][q]++
	w.counts[q]++
	w.mu.Unlock()
}

func (w *Window) runRotation() {
	ticker := time.NewTicker(BucketDuration)
	defer ticker.Stop()
	for range ticker.C {
		w.mu.Lock()
		next := (w.currBucket + 1) % BucketCount
		for q, c := range w.buckets[next] {
			w.counts[q] -= c
			if w.counts[q] <= 0 {
				delete(w.counts, q)
			}
		}
		clear(w.buckets[next])
		w.currBucket = next
		w.mu.Unlock()
	}
}

func (w *Window) RebuildCache(stopSet map[string]struct{}) {
	// Копируем данные пол локом
	w.mu.Lock()
	entries := make([]TopEntry, 0, len(w.counts))
	for q, c := range w.counts {
		if _, blocked := stopSet[q]; !blocked {
			entries = append(entries, TopEntry{Query: q, Count: c})
		}
	}
	w.mu.Unlock()

	// Сортируем
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Count > entries[j].Count
	})
	if len(entries) > MaxCacheSize {
		entries = entries[:MaxCacheSize]
	}

	// Подменяем кэш
	w.cacheMu.Lock()
	w.cached = entries
	w.cacheMu.Unlock()
}

func (w *Window) TopN(n int) []TopEntry {
	w.cacheMu.RLock()
	entries := w.cached
	w.cacheMu.RUnlock()

	if n >= len(entries) {
		return entries
	}
	return entries[:n]
}
