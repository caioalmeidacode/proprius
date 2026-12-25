//go:build !windows

package frames

import "errors"

type Meter struct{}

func Start() (*Meter, error) { return nil, errors.New("a medição de FPS só existe no Windows") }

func (m *Meter) Stats(uint32) (Stats, bool) { return Stats{}, false }

func (m *Meter) Stop() {}
