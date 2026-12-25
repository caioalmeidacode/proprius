package legacy

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"proprius/internal/nvml"
)

const (
	configFile = "fan.json"
	stateFile  = "fan-state.json"
	stopWait   = 15 * time.Second
	stopPoll   = 250 * time.Millisecond
)

type fanConfig struct {
	Enabled bool    `json:"enabled"`
	Target  float64 `json:"target"`
}

type system struct {
	running    func() bool
	deleteTask func() error
	restore    func(target bool) error
	sleep      func(time.Duration)
}

func RetireFanControl(root string) error {
	return retire(root, system{running: fanRunning, deleteTask: deleteTask, restore: restoreCooling, sleep: time.Sleep})
}

func retire(root string, sys system) error {
	taskErr := sys.deleteTask()
	path := filepath.Join(root, configFile)
	saved, err := os.ReadFile(path)
	if err != nil {
		return taskErr
	}
	var cfg fanConfig
	json.Unmarshal(saved, &cfg)
	if err := os.WriteFile(path, []byte(`{"enabled":false}`), 0o644); err != nil {
		return err
	}
	for waited := time.Duration(0); sys.running(); waited += stopPoll {
		if waited >= stopWait {
			os.WriteFile(path, saved, 0o644)
			return errors.New("o controle de ventoinhas antigo não encerrou")
		}
		sys.sleep(stopPoll)
	}
	if cfg.Enabled {
		if err := sys.restore(cfg.Target != 0); err != nil {
			os.WriteFile(path, saved, 0o644)
			return err
		}
	}
	os.Remove(filepath.Join(root, stateFile))
	return errors.Join(taskErr, os.Remove(path))
}

func restoreCooling(target bool) error {
	lib, err := nvml.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	return lib.RestoreCooling(target)
}
