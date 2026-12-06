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

type Config struct {
	Enabled bool    `json:"enabled"`
	Curve   []Point `json:"curve"`
}

func defaultCurve() []Point {
	return []Point{{0, 35}, {50, 35}, {60, 45}, {70, 60}, {78, 80}, {85, 100}}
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
	sort.SliceStable(c.Curve, func(i, j int) bool { return c.Curve[i].Temp < c.Curve[j].Temp })
	if !validCurve(c.Curve) {
		c.Curve = defaultCurve()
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
