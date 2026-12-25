package overlay

import (
	"errors"
	"sync"
	"time"

	"proprius/internal/frames"
	"proprius/internal/hardware"
)

const tick = 500 * time.Millisecond

type Source interface {
	Inventory() hardware.Inventory
	Live() hardware.Live
}

type Status struct {
	Active  bool   `json:"active"`
	Warning string `json:"warning,omitempty"`
}

type Service struct {
	source  Source
	mu      sync.Mutex
	quit    chan struct{}
	done    chan struct{}
	warning string
}

func New(source Source) *Service { return &Service{source: source} }

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status()
}

func (s *Service) status() Status {
	return Status{Active: s.quit != nil, Warning: s.warning}
}

func (s *Service) Set(active bool) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if active == (s.quit != nil) {
		return s.status(), nil
	}
	if !active {
		close(s.quit)
		<-s.done
		s.quit, s.done, s.warning = nil, nil, ""
		return s.status(), nil
	}
	meter, meterErr := frames.Start()
	quit, done, ready := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		defer close(done)
		if meter != nil {
			defer meter.Stop()
		}
		show(ready, quit, func() Panel { return s.panel(meter) })
	}()
	if err := <-ready; err != nil {
		<-done
		return s.status(), errors.New("não foi possível mostrar o monitor na tela: " + err.Error())
	}
	s.quit, s.done = quit, done
	if meterErr != nil {
		s.warning = "Ativo, mas sem FPS: " + meterErr.Error()
	}
	return s.status(), nil
}

func (s *Service) panel(meter *frames.Meter) Panel {
	var stats *frames.Stats
	if meter != nil {
		if st, ok := meter.Stats(foregroundProcess()); ok {
			stats = &st
		}
	}
	return Build(s.source.Inventory(), s.source.Live(), stats)
}
