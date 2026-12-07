package fan

import (
	"errors"
	"testing"
)

type fakeCard struct {
	temp     float64
	tempErr  error
	set      []float64
	released bool
	thermal  float64
}

func (c *fakeCard) Name() string                 { return "Fake" }
func (c *fakeCard) Temp() (float64, error)       { return c.temp, c.tempErr }
func (c *fakeCard) Fans() int                    { return 2 }
func (c *fakeCard) Range() (float64, float64)    { return 40, 100 }
func (c *fakeCard) Set(_ int, pct float64) error { c.set = append(c.set, pct); return nil }
func (c *fakeCard) Speed(int) (float64, error)   { return c.set[len(c.set)-1], nil }
func (c *fakeCard) Release()                     { c.released = true }
func (c *fakeCard) Thermal() (float64, float64, float64, error) {
	return 65, 90, c.thermal, nil
}
func (c *fakeCard) SetThermal(t float64) error { c.thermal = t; return nil }

func TestStepClampsAndSetsEveryFan(t *testing.T) {
	c := &fakeCard{temp: 30}
	s := newSession([]card{c}, func() {})
	st, err := s.step(defaultCurve(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.set) != 2 || c.set[0] != 40 || st.GPUs[0].Target != 40 || len(st.GPUs[0].Fans) != 2 {
		t.Fatalf("set %v, state %+v", c.set, st)
	}
	c.temp = 85
	if st, _ = s.step(defaultCurve(), 0); st.GPUs[0].Target != 100 {
		t.Fatalf("hot target %v", st.GPUs[0].Target)
	}
}

func TestStepStopsOnReadError(t *testing.T) {
	c := &fakeCard{tempErr: errors.New("lost")}
	s := newSession([]card{c}, func() {})
	if _, err := s.step(defaultCurve(), 0); err == nil || len(c.set) != 0 {
		t.Fatalf("err %v, set %v", err, c.set)
	}
	s.shut(true)
	if !c.released {
		t.Fatal("not released")
	}
}

func TestThermalTarget(t *testing.T) {
	c := &fakeCard{temp: 50, thermal: 83}
	s := newSession([]card{c}, func() {})
	if st, _ := s.step(defaultCurve(), 0); c.thermal != 83 || st.GPUs[0].Thermal != 83 {
		t.Fatalf("untouched target changed: %v", c.thermal)
	}
	if st, _ := s.step(defaultCurve(), 75); c.thermal != 75 || st.GPUs[0].Thermal != 75 {
		t.Fatalf("target not set: %v", c.thermal)
	}
	s.step(defaultCurve(), 95)
	if c.thermal != 90 {
		t.Fatalf("target not clamped: %v", c.thermal)
	}
	s.step(defaultCurve(), 0)
	if c.thermal != 90 {
		t.Fatalf("target not restored: %v", c.thermal)
	}
	s.step(defaultCurve(), 70)
	s.shut(true)
	if c.thermal != 90 || !c.released {
		t.Fatalf("release left target at %v", c.thermal)
	}
}
