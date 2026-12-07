package fan

import (
	"fmt"
	"time"
)

const (
	guardMargin   = 5
	guardTicks    = 3
	shutdownDelay = 30 * time.Second
)

type Actions struct {
	Shutdown func(message string, delay time.Duration) error
	Abort    func() error
}

type guard struct {
	hot      int
	deadline time.Time
}

func (g *guard) pending() bool { return !g.deadline.IsZero() }

func (g *guard) cancel(act Actions) {
	if g.pending() {
		act.Abort()
	}
	g.deadline, g.hot = time.Time{}, 0
}

func (g *guard) update(limit, temp float64, now time.Time, act Actions) {
	if g.pending() {
		if limit == 0 || temp < limit-guardMargin {
			g.cancel(act)
		}
		return
	}
	if limit == 0 || temp < limit {
		g.hot = 0
		return
	}
	g.hot++
	if g.hot < guardTicks {
		return
	}
	g.hot = 0
	msg := fmt.Sprintf("A placa de vídeo chegou a %.0f °C, acima do limite de %.0f °C. O Proprius vai desligar o computador em %.0f segundos.", temp, limit, shutdownDelay.Seconds())
	if act.Shutdown(msg, shutdownDelay) == nil {
		g.deadline = now.Add(shutdownDelay)
	}
}
