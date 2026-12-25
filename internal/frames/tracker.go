package frames

import (
	"math"
	"slices"
	"sync"
	"time"
)

type source uint8

const (
	sourceKernel source = iota
	sourceD3D9
	sourceDXGI
)

const (
	ticksPerSecond = 10_000_000
	history        = 60 * ticksPerSecond
	maxInterval    = ticksPerSecond
	staleAfter     = 2500 * time.Millisecond
	minFPS         = 5
	recentFrames   = 120
)

type stream struct {
	pid    uint32
	source source
	chain  uint64
}

type track struct {
	times []int64
	seen  time.Time
}

type route struct {
	direct   time.Time
	composed time.Time
}

type Stats struct {
	FPS    float64
	MS     float64
	Low1   float64
	Min    float64
	Avg    float64
	Max    float64
	Recent []float64

	Exclusive bool
	Direct3D  bool
}

type tracker struct {
	mu     sync.Mutex
	tracks map[stream]*track
	routes map[uint32]*route
	now    func() time.Time
}

func newTracker() *tracker {
	return &tracker{tracks: map[stream]*track{}, routes: map[uint32]*route{}, now: time.Now}
}

func (t *tracker) add(s stream, at int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	tr := t.tracks[s]
	if tr == nil {
		tr = &track{}
		t.tracks[s] = tr
	}
	tr.seen = t.now()
	if n := len(tr.times); n > 0 && at <= tr.times[n-1] {
		return
	}
	tr.times = append(tr.times, at)
}

func (t *tracker) present(pid uint32, direct bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	r := t.routes[pid]
	if r == nil {
		r = &route{}
		t.routes[pid] = r
	}
	if direct {
		r.direct = t.now()
	} else {
		r.composed = t.now()
	}
}

func (t *tracker) exclusive(pid uint32) bool {
	r := t.routes[pid]
	return r != nil && t.now().Sub(r.direct) < staleAfter && t.now().Sub(r.composed) > staleAfter
}

func (t *tracker) prune() {
	now := t.now()
	for pid, r := range t.routes {
		if now.Sub(r.direct) > staleAfter && now.Sub(r.composed) > staleAfter {
			delete(t.routes, pid)
		}
	}
	for s, tr := range t.tracks {
		if now.Sub(tr.seen) > history/ticksPerSecond*time.Second {
			delete(t.tracks, s)
			continue
		}
		last := tr.times[len(tr.times)-1]
		cut, _ := slices.BinarySearch(tr.times, last-history)
		if cut > len(tr.times)/4 {
			tr.times = append([]int64(nil), tr.times[cut:]...)
		}
	}
}

func (t *tracker) stats(pid uint32) (Stats, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.prune()
	var best *track
	var bestSource source
	var bestCount int
	for s, tr := range t.tracks {
		if s.pid != pid || t.now().Sub(tr.seen) > staleAfter {
			continue
		}
		count := len(lastSecond(tr.times))
		if count < minFPS {
			continue
		}
		if best == nil || s.source > bestSource || (s.source == bestSource && count > bestCount) {
			best, bestSource, bestCount = tr, s.source, count
		}
	}
	if best == nil {
		return Stats{}, false
	}
	s := summarize(best.times)
	s.Exclusive, s.Direct3D = t.exclusive(pid), bestSource != sourceKernel
	return s, true
}

func lastSecond(times []int64) []int64 {
	if len(times) == 0 {
		return nil
	}
	cut, _ := slices.BinarySearch(times, times[len(times)-1]-ticksPerSecond)
	return times[cut:]
}

func summarize(times []int64) Stats {
	last := times[len(times)-1]
	cut, _ := slices.BinarySearch(times, last-history)
	times = times[cut:]

	var intervals []float64
	var total float64
	second, frames := 0.0, 0
	s := Stats{Min: math.Inf(1)}
	for i := len(times) - 1; i > 0; i-- {
		d := times[i] - times[i-1]
		if d > maxInterval {
			second, frames = 0, 0
			continue
		}
		v := float64(d) / ticksPerSecond
		intervals = append(intervals, v)
		total += v
		second += v
		frames++
		if second >= 1 {
			fps := float64(frames) / second
			s.Min, s.Max = min(s.Min, fps), max(s.Max, fps)
			second, frames = 0, 0
		}
	}
	if len(intervals) == 0 {
		return Stats{}
	}

	s.Avg = float64(len(intervals)) / total
	recent := lastSecond(times)
	if n := len(recent) - 1; n > 0 {
		s.FPS = float64(n) * ticksPerSecond / float64(recent[n]-recent[0])
		s.MS = 1000 / s.FPS
	}
	if s.Max == 0 {
		s.Min, s.Max = s.FPS, s.FPS
	}
	for _, v := range intervals[:min(recentFrames, len(intervals))] {
		s.Recent = append(s.Recent, v*1000)
	}
	slices.Reverse(s.Recent)

	slices.Sort(intervals)
	worst := intervals[len(intervals)-max(1, len(intervals)/100):]
	sum := 0.0
	for _, v := range worst {
		sum += v
	}
	s.Low1 = float64(len(worst)) / sum
	return s
}
