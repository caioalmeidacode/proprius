package frames

import (
	"math"
	"testing"
	"time"
)

func feed(t *tracker, s stream, start int64, frames int, interval int64) int64 {
	for i := 0; i < frames; i++ {
		start += interval
		t.add(s, start)
	}
	return start
}

func near(a, b, tolerance float64) bool { return math.Abs(a-b) <= tolerance }

func TestStatsSteadyThenSlow(t *testing.T) {
	tr := newTracker()
	s := stream{pid: 7, source: sourceDXGI}
	at := feed(tr, s, 0, 600, ticksPerSecond/60)
	at = feed(tr, s, at, 60, ticksPerSecond/30)
	feed(tr, s, at, 300, ticksPerSecond/60)
	st, ok := tr.stats(7)
	if !ok || !near(st.FPS, 60, 0.1) || !near(st.MS, 16.67, 0.05) {
		t.Fatalf("now %+v %v", st, ok)
	}
	if !near(st.Min, 30, 1) || !near(st.Max, 60, 0.1) || !near(st.Avg, 56.5, 0.5) || !near(st.Low1, 30, 0.1) {
		t.Fatalf("minute %+v", st)
	}
	if len(st.Recent) != recentFrames {
		t.Fatalf("recent %d", len(st.Recent))
	}
}

func TestStatsPreferAPIAndBusiestChain(t *testing.T) {
	tr := newTracker()
	feed(tr, stream{pid: 1, source: sourceKernel}, 0, 240, ticksPerSecond/120)
	feed(tr, stream{pid: 1, source: sourceDXGI, chain: 1}, 0, 20, ticksPerSecond/10)
	feed(tr, stream{pid: 1, source: sourceDXGI, chain: 2}, 0, 120, ticksPerSecond/60)
	if st, ok := tr.stats(1); !ok || !near(st.FPS, 60, 0.1) {
		t.Fatalf("%+v %v", st, ok)
	}
	feed(tr, stream{pid: 2, source: sourceKernel}, 0, 240, ticksPerSecond/120)
	if st, ok := tr.stats(2); !ok || !near(st.FPS, 120, 0.1) {
		t.Fatalf("kernel only %+v %v", st, ok)
	}
}

func TestStatsIgnoreStaleAndIdle(t *testing.T) {
	tr := newTracker()
	clock := time.Unix(0, 0)
	tr.now = func() time.Time { return clock }
	feed(tr, stream{pid: 1, source: sourceDXGI}, 0, 120, ticksPerSecond/60)
	feed(tr, stream{pid: 2, source: sourceDXGI}, 0, 4, ticksPerSecond)
	if _, ok := tr.stats(2); ok {
		t.Fatal("idle window counted as a game")
	}
	clock = clock.Add(3 * time.Second)
	if _, ok := tr.stats(1); ok {
		t.Fatal("stopped window still reported")
	}
	clock = clock.Add(2 * time.Minute)
	tr.stats(1)
	if len(tr.tracks) != 0 {
		t.Fatalf("%d tracks kept", len(tr.tracks))
	}
}

func TestPauseIsNotAFrame(t *testing.T) {
	tr := newTracker()
	s := stream{pid: 1, source: sourceDXGI}
	at := feed(tr, s, 0, 300, ticksPerSecond/60)
	feed(tr, s, at+20*ticksPerSecond, 300, ticksPerSecond/60)
	if st, _ := tr.stats(1); !near(st.Low1, 60, 0.1) || !near(st.Avg, 60, 0.1) || !near(st.Min, 60, 0.1) {
		t.Fatalf("%+v", st)
	}
}

func TestExclusiveNeedsDirectFlipsOnly(t *testing.T) {
	tr := newTracker()
	clock := time.Unix(100, 0)
	tr.now = func() time.Time { return clock }
	play := func(direct, composed bool) Stats {
		clock = clock.Add(5 * time.Second)
		feed(tr, stream{pid: 1, source: sourceKernel}, clock.Unix()*ticksPerSecond, 60, ticksPerSecond/60)
		if direct {
			tr.present(1, true)
		}
		if composed {
			tr.present(1, false)
		}
		st, ok := tr.stats(1)
		if !ok || st.Direct3D {
			t.Fatalf("%+v %v", st, ok)
		}
		return st
	}
	if play(false, true).Exclusive || play(true, true).Exclusive || play(false, false).Exclusive {
		t.Fatal("composed game reported as exclusive")
	}
	if !play(true, false).Exclusive {
		t.Fatal("exclusive game missed")
	}
}
