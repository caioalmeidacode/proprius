package fan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

const (
	configFile = "fan.json"
	stateFile  = "fan-state.json"
)

type Point struct {
	Temp float64 `json:"temp"`
	Pct  float64 `json:"pct"`
}

const (
	ModeNormal = "normal"
	ModeGaming = "gaming"
	MinTarget  = 60
	MaxTarget  = 95
)

type Config struct {
	Enabled bool    `json:"enabled"`
	Mode    string  `json:"mode"`
	Target  float64 `json:"target"`
	Curve   []Point `json:"curve"`
	Gaming  []Point `json:"gaming"`
}

func defaultCurve() []Point {
	return []Point{{0, 35}, {50, 35}, {60, 45}, {70, 60}, {78, 80}, {85, 100}}
}

func defaultGaming() []Point {
	return []Point{{0, 50}, {45, 55}, {55, 70}, {65, 85}, {72, 100}}
}

func ValidTarget(v float64) bool {
	return v == 0 || (v >= MinTarget && v <= MaxTarget)
}

func ValidMode(m string) bool {
	return m == ModeNormal || m == ModeGaming
}

func (c Config) active() []Point {
	if c.Mode == ModeGaming {
		return c.Gaming
	}
	return c.Curve
}

func sortCurve(c []Point) []Point {
	sort.SliceStable(c, func(i, j int) bool { return c[i].Temp < c[j].Temp })
	return c
}

func validCurve(c []Point) bool {
	if len(c) == 0 {
		return false
	}
	for i, p := range c {
		if p.Pct < 0 || p.Pct > 100 || p.Temp < 0 || p.Temp > 120 {
			return false
		}
		if i > 0 && (p.Temp <= c[i-1].Temp || p.Pct < c[i-1].Pct) {
			return false
		}
	}
	return true
}

func LoadConfig(root string) Config {
	var c Config
	if b, err := os.ReadFile(filepath.Join(root, configFile)); err == nil {
		json.Unmarshal(b, &c)
	}
	if !validCurve(sortCurve(c.Curve)) {
		c.Curve = defaultCurve()
	}
	if !validCurve(sortCurve(c.Gaming)) {
		c.Gaming = defaultGaming()
	}
	if !ValidMode(c.Mode) {
		c.Mode = ModeNormal
	}
	if !ValidTarget(c.Target) {
		c.Target = 0
	}
	return c
}

func SaveConfig(root string, c Config) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(root, configFile), b)
}

func writeAtomic(path string, b []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
