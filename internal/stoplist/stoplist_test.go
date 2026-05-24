package stoplist

import "testing"

func TestAddRemoveContains(t *testing.T) {
	sl := NewStopList()
	sl.Add("spam")
	sl.Add("scam")

	if !sl.Contains("spam") {
		t.Error("expected spam in stop list")
	}
	sl.Remove("spam")
	if sl.Contains("spam") {
		t.Error("expected spam removed")
	}
	if !sl.Contains("scam") {
		t.Error("expected scam still in stop list")
	}
}

func TestSnapshot(t *testing.T) {
	sl := NewStopList()
	sl.Add("a")
	sl.Add("b")

	snap := sl.Snapshot()
	if len(snap) != 2 {
		t.Fatalf("want 2 entries in snapshot, got %d", len(snap))
	}

	delete(snap, "a")
	if !sl.Contains("a") {
		t.Error("snapshot mutation affected original stop list")
	}
}

func TestNormalization(t *testing.T) {
	sl := NewStopList()
	sl.Add("  Nike  ")

	if !sl.Contains("nike") {
		t.Error("Contains should match lowercased form")
	}
	if !sl.Contains("NIKE") {
		t.Error("Contains should be case-insensitive")
	}

	sl.Remove("NIKE")
	if sl.Contains("nike") {
		t.Error("Remove should work case-insensitively")
	}
}

func TestEmptyWordIgnored(t *testing.T) {
	sl := NewStopList()
	sl.Add("   ")
	snap := sl.Snapshot()
	if len(snap) != 0 {
		t.Error("blank word should not be stored")
	}
}

func TestConcurrentAddRemove(t *testing.T) {
	sl := NewStopList()
	done := make(chan struct{})
	go func() {
		for range 1000 {
			sl.Add("x")
		}
		close(done)
	}()
	for range 1000 {
		sl.Remove("x")
	}
	<-done
}
