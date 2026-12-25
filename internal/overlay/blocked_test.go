package overlay

import (
	"testing"

	"proprius/internal/frames"
)

func watch(w *watcher, ticks int, stats *frames.Stats, covered bool) *Blocked {
	for i := 0; i < ticks; i++ {
		w.observe(`C:\Games\Quake II\quake2.exe`, stats, covered)
	}
	return w.blocked()
}

func TestWatcherExplainsWhatHidThePanel(t *testing.T) {
	for name, tc := range map[string]struct {
		stats   *frames.Stats
		covered bool
		off     bool
		fix     string
	}{
		"windows setting": {&frames.Stats{Exclusive: true, Direct3D: true}, false, true, FixOptimizations},
		"game choice":     {&frames.Stats{Exclusive: true, Direct3D: true}, false, false, FixBorderless},
		"opengl driver":   {&frames.Stats{Exclusive: true}, false, true, FixDriver},
		"covered":         {nil, true, true, FixNone},
	} {
		w := newWatcher()
		w.optimizationsOff = func(string) bool { return tc.off }
		if watch(w, blockedTicks-1, tc.stats, tc.covered) != nil {
			t.Errorf("%s: reported while the game was still switching", name)
		}
		if b := watch(w, 1, tc.stats, tc.covered); b == nil || b.Name != "quake2" || b.Fix != tc.fix {
			t.Errorf("%s: %+v", name, b)
		}
		if watch(w, clearTicks-1, &frames.Stats{}, false) == nil || watch(w, 1, &frames.Stats{}, false) != nil {
			t.Errorf("%s: note not cleared once the panel was visible", name)
		}
	}
}

func TestWatcherFixesOnlyTheWindowsSetting(t *testing.T) {
	w := newWatcher()
	if w.fix() == nil {
		t.Fatal("nothing to fix")
	}
	watch(w, blockedTicks, &frames.Stats{Exclusive: true}, false)
	if w.fix() == nil {
		t.Fatal("driver setting is not ours to change")
	}
}
