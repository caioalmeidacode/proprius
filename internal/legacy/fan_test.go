package legacy

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func setup(t *testing.T, config string) (string, string) {
	root := t.TempDir()
	path := filepath.Join(root, configFile)
	if config != "" {
		os.WriteFile(path, []byte(config), 0o644)
		os.WriteFile(filepath.Join(root, stateFile), []byte("{}"), 0o644)
	}
	return root, path
}

func TestRetireStopsInstanceAndRestoresCard(t *testing.T) {
	root, path := setup(t, `{"enabled":true,"target":75}`)
	polls, deleted, restored := 0, false, false
	err := retire(root, system{
		running: func() bool {
			b, _ := os.ReadFile(path)
			polls++
			return !strings.Contains(string(b), "false") || polls < 3
		},
		deleteTask: func() error { deleted = true; return nil },
		restore:    func(target bool) error { restored = target; return nil },
		sleep:      func(time.Duration) {},
	})
	left, _ := os.ReadDir(root)
	if err != nil || !deleted || !restored || len(left) != 0 {
		t.Fatalf("err %v deleted %v restored %v left %v", err, deleted, restored, left)
	}
}

func TestRetireKeepsConfigWhenItFails(t *testing.T) {
	const config = `{"enabled":true}`
	for name, sys := range map[string]system{
		"restore": {running: func() bool { return false }, restore: func(bool) error { return errors.New("no card") }},
		"running": {running: func() bool { return true }, restore: func(bool) error { return nil }},
	} {
		root, path := setup(t, config)
		sys.deleteTask, sys.sleep = func() error { return nil }, func(time.Duration) {}
		if err := retire(root, sys); err == nil {
			t.Fatalf("%s: no error", name)
		}
		if b, _ := os.ReadFile(path); string(b) != config {
			t.Fatalf("%s: config %q", name, b)
		}
	}
}

func TestRetireLeavesCardAloneWithoutActiveControl(t *testing.T) {
	for _, config := range []string{"", `{"enabled":false}`} {
		root, _ := setup(t, config)
		err := retire(root, system{
			running:    func() bool { return false },
			deleteTask: func() error { return nil },
			restore:    func(bool) error { t.Fatal("card touched"); return nil },
			sleep:      func(time.Duration) {},
		})
		if left, _ := os.ReadDir(root); err != nil || len(left) != 0 {
			t.Fatalf("%q: err %v left %v", config, err, left)
		}
	}
}
