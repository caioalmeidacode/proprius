package fan

import "math"

const hysteresis = 4

func curveAt(c []Point, t float64) float64 {
	if t <= c[0].Temp {
		return c[0].Pct
	}
	for i := 1; i < len(c); i++ {
		if t <= c[i].Temp {
			a, b := c[i-1], c[i]
			return a.Pct + (b.Pct-a.Pct)*(t-a.Temp)/(b.Temp-a.Temp)
		}
	}
	return c[len(c)-1].Pct
}

type governor struct {
	pct float64
	set bool
}

func (g *governor) next(c []Point, t float64) float64 {
	up := math.Ceil(curveAt(c, t))
	if !g.set || up > g.pct {
		g.pct, g.set = up, true
		return g.pct
	}
	if down := math.Ceil(curveAt(c, t+hysteresis)); down < g.pct {
		g.pct = down
	}
	return g.pct
}

func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}
