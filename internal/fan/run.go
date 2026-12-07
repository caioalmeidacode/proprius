package fan

import (
	"errors"
	"time"
)

const (
	tick  = 2 * time.Second
	retry = 10 * time.Second
)

var errNoCards = errors.New("nenhuma placa NVIDIA encontrada")

type card interface {
	Name() string
	Temp() (float64, error)
	Fans() int
	Range() (lo, hi float64)
	Set(fan int, pct float64) error
	Speed(fan int) (float64, error)
	Thermal() (lo, hi, cur float64, err error)
	SetThermal(t float64) error
	Release()
}

type session struct {
	cards   []card
	govs    []governor
	applied []bool
	close   func()
}

func newSession(cards []card, closeFn func()) *session {
	return &session{cards: cards, govs: make([]governor, len(cards)), applied: make([]bool, len(cards)), close: closeFn}
}

func (s *session) shut(release bool) {
	if release {
		for i, c := range s.cards {
			s.thermal(i, 0)
			c.Release()
		}
	}
	s.close()
}

func Run(root string) {
	var s *session
	defer removeState(root)
	for {
		cfg := LoadConfig(root)
		if !cfg.Enabled {
			if s != nil {
				s.shut(true)
			}
			return
		}
		if s == nil {
			cards, closeFn, err := openCards()
			if err == nil && len(cards) == 0 {
				closeFn()
				err = errNoCards
			}
			if err != nil {
				writeState(root, State{Error: err.Error()})
				time.Sleep(retry)
				continue
			}
			s = newSession(cards, closeFn)
		}
		st, err := s.step(cfg.active(), cfg.Target)
		if err != nil {
			s.shut(false)
			s = nil
			st.Error = err.Error()
		}
		writeState(root, st)
		time.Sleep(tick)
	}
}

func (s *session) step(curve []Point, target float64) (State, error) {
	var st State
	for i, c := range s.cards {
		t, err := c.Temp()
		if err != nil {
			return st, err
		}
		lo, hi := c.Range()
		pct := clamp(s.govs[i].next(curve, t), lo, hi)
		g := GPUState{Name: c.Name(), Temp: t, Target: pct, Fans: []float64{}}
		g.Thermal, g.ThermalMin, g.ThermalMax, g.ThermalNote = s.thermal(i, target)
		for f := 0; f < c.Fans(); f++ {
			if err := c.Set(f, pct); err != nil {
				return st, err
			}
			if v, err := c.Speed(f); err == nil {
				g.Fans = append(g.Fans, v)
			}
		}
		st.GPUs = append(st.GPUs, g)
	}
	return st, nil
}

func (s *session) thermal(i int, target float64) (cur, lo, hi float64, note string) {
	c := s.cards[i]
	lo, hi, cur, err := c.Thermal()
	if err != nil {
		return 0, 0, 0, "a placa não informa a temperatura alvo"
	}
	want := clamp(target, lo, hi)
	if target == 0 {
		if !s.applied[i] {
			return cur, lo, hi, ""
		}
		want = hi
	}
	if cur != want {
		if err := c.SetThermal(want); err != nil {
			return cur, lo, hi, "a placa não aceita mudar a temperatura alvo: " + err.Error()
		}
		cur = want
	}
	s.applied[i] = target != 0
	return cur, lo, hi, ""
}
