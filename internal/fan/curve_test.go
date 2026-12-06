package fan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCurveAt(t *testing.T) {
	c := defaultCurve()
	for _, tc := range []struct{ temp, want float64 }{
		{-5, 35}, {40, 35}, {50, 35}, {55, 40}, {65, 52.5}, {85, 100}, {110, 100},
	} {
		if got := curveAt(c, tc.temp); got != tc.want {
			t.Errorf("curveAt(%v) = %v, want %v", tc.temp, got, tc.want)
		}
	}
}

func TestGovernorHysteresis(t *testing.T) {
	c := defaultCurve()
	var g governor
	steps := []struct{ temp, want float64 }{
		{40, 35}, {70, 60}, {68, 60}, {67, 60}, {60, 51}, {50, 39}, {40, 35},
	}
	for _, s := range steps {
		if got := g.next(c, s.temp); got != s.want {
			t.Errorf("next(%v) = %v, want %v", s.temp, got, s.want)
		}
	}
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	if c := LoadConfig(dir); c.Enabled || len(c.Curve) != len(defaultCurve()) {
		t.Fatalf("missing file: %+v", c)
	}
	os.WriteFile(filepath.Join(dir, configFile), []byte(`{"enabled":true,"curve":[{"temp":70,"pct":20},{"temp":40,"pct":50}]}`), 0o644)
	if c := LoadConfig(dir); !c.Enabled || c.Curve[0].Pct != 35 {
		t.Fatalf("falling curve kept: %+v", c)
	}
	if err := SaveConfig(dir, Config{Enabled: true, Curve: []Point{{30, 40}, {80, 100}}}); err != nil {
		t.Fatal(err)
	}
	if c := LoadConfig(dir); !c.Enabled || len(c.Curve) != 2 || c.Curve[1].Pct != 100 {
		t.Fatalf("saved curve lost: %+v", c)
	}
}
