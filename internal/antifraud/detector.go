package antifraud

import (
	"sync"
	"time"
)

type Detector struct {
	mu            sync.Mutex
	counts        map[string]int64 // мапа с айпи+запросом и количество вхождений
	threshold     int64            // порог, по факту максимальное количество до определения фрода
	resetInterval time.Duration    // таймер сброса счетчиков
}

func NewDetector(threshold int64, resetInterval time.Duration) *Detector {
	d := &Detector{
		counts:        make(map[string]int64),
		threshold:     threshold,
		resetInterval: resetInterval,
	}

	// запускаем фоновый процесс сброса
	go d.runReset()
	return d
}

func (d *Detector) Allow(ip, query string) bool {
	key := ip + "\x00" + query
	d.mu.Lock()
	d.counts[key]++
	ok := d.counts[key] <= d.threshold
	d.mu.Unlock()
	return ok
}

func (d *Detector) runReset() {
	ticker := time.NewTicker(d.resetInterval)
	defer ticker.Stop()
	for range ticker.C {
		d.mu.Lock()
		clear(d.counts)
		d.mu.Unlock()
	}
}
