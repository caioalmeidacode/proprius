//go:build !windows

package pawnio

type Module struct{}

func Open([]byte) (*Module, error) { return nil, ErrMissing }

func (m *Module) Execute(string, []uint64, []uint64) error { return ErrMissing }

func (m *Module) Close() {}

func Install() error { return ErrMissing }
