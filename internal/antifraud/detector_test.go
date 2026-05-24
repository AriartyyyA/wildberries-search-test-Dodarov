package antifraud

import (
	"testing"
	"time"
)

func TestAllowUnderThreshold(t *testing.T) {
	d := NewDetector(5, time.Minute)
	for range 5 {
		if !d.Allow("1.2.3.4", "nike") {
			t.Fatal("expected Allow=true under threshold")
		}
	}
}

func TestBlockOverThreshold(t *testing.T) {
	d := NewDetector(5, time.Minute)
	for range 5 {
		d.Allow("1.2.3.4", "nike")
	}
	if d.Allow("1.2.3.4", "nike") {
		t.Fatal("expected Allow=false over threshold")
	}
}

func TestDifferentQueriesSameIPAreIndependent(t *testing.T) {
	d := NewDetector(2, time.Minute)
	d.Allow("1.2.3.4", "nike")
	d.Allow("1.2.3.4", "nike")

	if d.Allow("1.2.3.4", "nike") {
		t.Error("expected nike to be blocked")
	}

	if !d.Allow("1.2.3.4", "adidas") {
		t.Error("expected adidas to be allowed (different query)")
	}
}

func TestDifferentIPsSameQuery(t *testing.T) {
	d := NewDetector(1, time.Minute)
	d.Allow("1.1.1.1", "nike")

	if !d.Allow("2.2.2.2", "nike") {
		t.Error("different IP should not be rate-limited")
	}
}
