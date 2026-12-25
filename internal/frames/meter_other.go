//go:build !windows

package frames

import "errors"

type Meter struct{}

func Start() (*Meter, error) { return nil, errors.New("FPS can only be measured on Windows") }

func (m *Meter) Stats(uint32) (Stats, bool) { return Stats{}, false }

func (m *Meter) Stop() {}
