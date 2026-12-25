//go:build !windows

package nvapi

import "errors"

type Library struct{}

func Open() (*Library, error) { return nil, errors.New("NVAPI only exists on Windows") }

func (l *Library) Read() []Reading { return nil }

func (l *Library) Close() {}
