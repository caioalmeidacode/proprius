package fan

import (
	"errors"
	"fmt"
)

type Status struct {
	Available bool       `json:"available"`
	Enabled   bool       `json:"enabled"`
	Running   bool       `json:"running"`
	Mode      string     `json:"mode"`
	Limit     float64    `json:"limit"`
	Curve     []Point    `json:"curve"`
	Gaming    []Point    `json:"gaming"`
	GPUs      []GPUState `json:"gpus"`
	Shutdown  int64      `json:"shutdown,omitempty"`
	Error     string     `json:"error,omitempty"`
}

type Change struct {
	Enabled *bool    `json:"enabled"`
	Mode    *string  `json:"mode"`
	Limit   *float64 `json:"limit"`
}

func (c Change) Validate() error {
	if c.Mode != nil && !ValidMode(*c.Mode) {
		return errors.New("modo inválido")
	}
	if c.Limit != nil && !ValidLimit(*c.Limit) {
		return fmt.Errorf("use um limite entre %d e %d °C, ou nenhum", MinLimit, MaxLimit)
	}
	return nil
}

type Service struct {
	Root    string
	Startup func(enabled bool) error
	Spawn   func() error
}

func (s Service) Status() Status {
	cfg := LoadConfig(s.Root)
	st := Status{Available: available(), Enabled: cfg.Enabled, Mode: cfg.Mode, Limit: cfg.Limit, Curve: cfg.Curve, Gaming: cfg.Gaming, GPUs: []GPUState{}}
	if !cfg.Enabled {
		return st
	}
	if state, fresh := readState(s.Root); fresh {
		st.Running = state.Error == ""
		st.Error = state.Error
		st.Shutdown = state.Shutdown
		if state.GPUs != nil {
			st.GPUs = state.GPUs
		}
	}
	return st
}

func (s Service) Apply(c Change) (Status, error) {
	if err := c.Validate(); err != nil {
		return s.Status(), err
	}
	cfg := LoadConfig(s.Root)
	was := cfg.Enabled
	if c.Enabled != nil {
		if *c.Enabled && !available() {
			return s.Status(), errors.New("driver da NVIDIA não encontrado neste computador")
		}
		cfg.Enabled = *c.Enabled
	}
	if c.Mode != nil {
		cfg.Mode = *c.Mode
	}
	if c.Limit != nil {
		cfg.Limit = *c.Limit
	}
	if err := SaveConfig(s.Root, cfg); err != nil {
		return s.Status(), errors.New("não foi possível salvar a configuração: " + err.Error())
	}
	if cfg.Enabled == was {
		return s.Status(), nil
	}
	var err error
	if cfg.Enabled {
		if e := s.Spawn(); e != nil {
			err = errors.New("não foi possível iniciar o controle: " + e.Error())
		}
	}
	if e := s.Startup(cfg.Enabled); e != nil && err == nil {
		if cfg.Enabled {
			err = errors.New("ativado, mas não foi possível registrar no início do Windows: " + e.Error())
		} else {
			err = errors.New("desativado, mas não foi possível remover do início do Windows: " + e.Error())
		}
	}
	return s.Status(), err
}

func (s Service) Resume() {
	if !LoadConfig(s.Root).Enabled {
		return
	}
	s.Startup(true)
	s.Spawn()
}
