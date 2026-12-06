package fan

import "errors"

type Status struct {
	Available bool       `json:"available"`
	Enabled   bool       `json:"enabled"`
	Running   bool       `json:"running"`
	Curve     []Point    `json:"curve"`
	GPUs      []GPUState `json:"gpus"`
	Error     string     `json:"error,omitempty"`
}

type Service struct {
	Root    string
	Startup func(enabled bool) error
	Spawn   func() error
}

func (s Service) Status() Status {
	cfg := LoadConfig(s.Root)
	st := Status{Available: available(), Enabled: cfg.Enabled, Curve: cfg.Curve, GPUs: []GPUState{}}
	if !cfg.Enabled {
		return st
	}
	if state, fresh := readState(s.Root); fresh {
		st.Running = state.Error == ""
		st.Error = state.Error
		if state.GPUs != nil {
			st.GPUs = state.GPUs
		}
	}
	return st
}

func (s Service) SetEnabled(on bool) (Status, error) {
	if on && !available() {
		return s.Status(), errors.New("driver da NVIDIA não encontrado neste computador")
	}
	cfg := LoadConfig(s.Root)
	cfg.Enabled = on
	if err := SaveConfig(s.Root, cfg); err != nil {
		return s.Status(), errors.New("não foi possível salvar a configuração: " + err.Error())
	}
	var err error
	if on {
		if e := s.Spawn(); e != nil {
			err = errors.New("não foi possível iniciar o controle: " + e.Error())
		}
	}
	if e := s.Startup(on); e != nil && err == nil {
		if on {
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
