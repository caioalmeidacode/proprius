package fan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const staleAfter = 8 * time.Second

type GPUState struct {
	Name   string    `json:"name"`
	Temp   float64   `json:"temp"`
	Target float64   `json:"target"`
	Fans   []float64 `json:"fans"`
}

type State struct {
	Updated  int64      `json:"updated"`
	GPUs     []GPUState `json:"gpus"`
	Shutdown int64      `json:"shutdown,omitempty"`
	Error    string     `json:"error,omitempty"`
}

func (s State) hottest() float64 {
	var t float64
	for _, g := range s.GPUs {
		t = max(t, g.Temp)
	}
	return t
}

func readState(root string) (State, bool) {
	var s State
	b, err := os.ReadFile(filepath.Join(root, stateFile))
	if err != nil || json.Unmarshal(b, &s) != nil {
		return s, false
	}
	return s, time.Since(time.Unix(s.Updated, 0)) < staleAfter
}

func writeState(root string, s State) {
	s.Updated = time.Now().Unix()
	if b, err := json.Marshal(s); err == nil {
		writeAtomic(filepath.Join(root, stateFile), b)
	}
}

func removeState(root string) {
	os.Remove(filepath.Join(root, stateFile))
}
