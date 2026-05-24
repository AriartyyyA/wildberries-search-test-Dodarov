package stoplist

import (
	"strings"
	"sync"
)

// функция ждя приведения параметра в единый вид
func normalize(w string) string {
	return strings.ToLower(strings.TrimSpace(w))
}

type StopList struct {
	mu    sync.RWMutex // много чтения поэтому рвм
	words map[string]struct{}
}

func NewStopList() *StopList {
	return &StopList{words: make(map[string]struct{})}
}

func (s *StopList) Add(word string) {
	w := normalize(word)
	if w == "" {
		return
	}
	s.mu.Lock()
	s.words[w] = struct{}{}
	s.mu.Unlock()
}

func (s *StopList) Remove(word string) {
	s.mu.Lock()
	delete(s.words, normalize(word))
	s.mu.Unlock()
}

func (s *StopList) Contains(word string) bool {
	s.mu.RLock()
	_, ok := s.words[normalize(word)]
	s.mu.RUnlock()
	return ok
}

// Возвращаем копию мапы с банами
func (s *StopList) Snapshot() map[string]struct{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := make(map[string]struct{}, len(s.words))
	for w := range s.words {
		cp[w] = struct{}{}
	}
	return cp
}
