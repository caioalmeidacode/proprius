package fan

import (
	"testing"
	"time"
)

func TestGuard(t *testing.T) {
	var shut, abort int
	act := Actions{
		Shutdown: func(string, time.Duration) error { shut++; return nil },
		Abort:    func() error { abort++; return nil },
	}
	var g guard
	now := time.Unix(1000, 0)
	for _, temp := range []float64{91, 92, 80, 91, 91} {
		g.update(90, temp, now, act)
	}
	if shut != 0 || g.pending() {
		t.Fatalf("shut too early: %d", shut)
	}
	g.update(90, 93, now, act)
	if shut != 1 || !g.pending() {
		t.Fatalf("no shutdown after three hot reads: %d", shut)
	}
	g.update(90, 87, now, act)
	if abort != 0 {
		t.Fatal("aborted inside the margin")
	}
	g.update(90, 84, now, act)
	if abort != 1 || g.pending() {
		t.Fatal("not aborted after cooling down")
	}
	for range 5 {
		g.update(0, 120, now, act)
	}
	if shut != 1 {
		t.Fatal("shutdown without a limit")
	}
}
