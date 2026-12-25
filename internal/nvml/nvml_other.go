//go:build !windows

package nvml

import "errors"

type Library struct{}

func Open() (*Library, error) { return nil, errors.New("a NVML só existe no Windows") }

func (l *Library) Read() ([]Reading, error) { return nil, nil }

func (l *Library) RestoreCooling(bool) error { return nil }

func (l *Library) Close() {}
