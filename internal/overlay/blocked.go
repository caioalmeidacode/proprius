package overlay

import (
	"errors"
	"path/filepath"
	"strings"
	"sync"

	"proprius/internal/frames"
	"proprius/internal/fullscreen"
)

const (
	FixOptimizations = "optimizations"
	FixDriver        = "driver"
	FixBorderless    = "borderless"
	FixNone          = "none"

	blockedTicks = 6
	clearTicks   = 10
)

type Blocked struct {
	Name string `json:"name"`
	Fix  string `json:"fix"`
	exe  string
}

type watcher struct {
	mu               sync.Mutex
	last             *Blocked
	exe              string
	hidden, visible  int
	optimizationsOff func(exe string) bool
}

func newWatcher() *watcher { return &watcher{optimizationsOff: fullscreen.OptimizationsOff} }

func appName(exe string) string {
	base := exe[strings.LastIndexAny(exe, `\/`)+1:]
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func (w *watcher) observe(exe string, stats *frames.Stats, covered bool) {
	if exe == "" {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if exe != w.exe {
		w.exe, w.hidden, w.visible = exe, 0, 0
	}
	exclusive := stats != nil && stats.Exclusive
	if !exclusive && !covered {
		w.hidden = 0
		w.visible++
		if w.last != nil && w.last.exe == exe && w.visible >= clearTicks {
			w.last = nil
		}
		return
	}
	w.visible = 0
	w.hidden++
	if w.hidden != blockedTicks {
		return
	}
	fix := FixNone
	switch {
	case !exclusive:
	case !stats.Direct3D:
		fix = FixDriver
	case w.optimizationsOff(exe):
		fix = FixOptimizations
	default:
		fix = FixBorderless
	}
	w.last = &Blocked{Name: appName(exe), Fix: fix, exe: exe}
}

func (w *watcher) blocked() *Blocked {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.last
}

func (w *watcher) fix() error {
	b := w.blocked()
	if b == nil || b.Fix != FixOptimizations {
		return errors.New("não há nada para corrigir")
	}
	if err := fullscreen.RestoreOptimizations(b.exe); err != nil {
		return errors.New("o Windows recusou a mudança: " + err.Error())
	}
	w.mu.Lock()
	w.last = nil
	w.mu.Unlock()
	return nil
}
