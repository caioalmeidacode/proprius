//go:build windows

package fan

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

const (
	nvmlSuccess         = 0
	nvmlTempGPU         = 0
	nvmlFanPolicyAuto   = 0
	nvmlAcousticMin     = 4
	nvmlAcousticCurrent = 5
	nvmlAcousticMax     = 6
	nvmlNameBufferBytes = 96
)

var nvmlErrors = map[uintptr]string{
	1:  "NVML não inicializada",
	2:  "argumento inválido",
	3:  "a placa não aceita controle de ventoinha pela NVML",
	4:  "o Proprius precisa estar aberto como administrador",
	6:  "placa não encontrada",
	9:  "driver da NVIDIA não carregado",
	12: "o driver da NVIDIA é antigo demais, atualize para a versão 520 ou mais nova",
	15: "a placa de vídeo parou de responder",
}

func nvmlPaths() []string {
	return []string{
		filepath.Join(os.Getenv("SystemRoot"), "System32", "nvml.dll"),
		filepath.Join(os.Getenv("ProgramFiles"), "NVIDIA Corporation", "NVSMI", "nvml.dll"),
	}
}

func nvmlPath() string {
	for _, p := range nvmlPaths() {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func available() bool { return nvmlPath() != "" }

type nvml struct {
	dll *syscall.LazyDLL
}

//go:uintptrescapes
func (n nvml) call(name string, args ...uintptr) error {
	p := n.dll.NewProc(name)
	if err := p.Find(); err != nil {
		return errors.New("o driver da NVIDIA é antigo demais, atualize para a versão 520 ou mais nova")
	}
	r, _, _ := p.Call(args...)
	if r == nvmlSuccess {
		return nil
	}
	if msg, ok := nvmlErrors[r]; ok {
		return errors.New(msg)
	}
	return fmt.Errorf("erro %d da NVML em %s", r, name)
}

type nvmlCard struct {
	lib    nvml
	handle uintptr
	name   string
	fans   int
	lo, hi float64
}

func openCards() ([]card, func(), error) {
	path := nvmlPath()
	if path == "" {
		return nil, nil, errors.New("driver da NVIDIA não encontrado")
	}
	lib := nvml{syscall.NewLazyDLL(path)}
	if err := lib.dll.Load(); err != nil {
		return nil, nil, errors.New("não foi possível carregar a NVML: " + err.Error())
	}
	if err := lib.call("nvmlInit_v2"); err != nil {
		return nil, nil, err
	}
	closeFn := func() { lib.call("nvmlShutdown") }
	var count uint32
	if err := lib.call("nvmlDeviceGetCount_v2", uintptr(unsafe.Pointer(&count))); err != nil {
		closeFn()
		return nil, nil, err
	}
	var cards []card
	for i := uint32(0); i < count; i++ {
		c := &nvmlCard{lib: lib, lo: 0, hi: 100}
		if lib.call("nvmlDeviceGetHandleByIndex_v2", uintptr(i), uintptr(unsafe.Pointer(&c.handle))) != nil {
			continue
		}
		var fans uint32
		if lib.call("nvmlDeviceGetNumFans", c.handle, uintptr(unsafe.Pointer(&fans))) != nil || fans == 0 {
			continue
		}
		c.fans = int(fans)
		var name [nvmlNameBufferBytes]byte
		if lib.call("nvmlDeviceGetName", c.handle, uintptr(unsafe.Pointer(&name[0])), nvmlNameBufferBytes) == nil {
			c.name = cString(name[:])
		}
		var lo, hi uint32
		if lib.call("nvmlDeviceGetMinMaxFanSpeed", c.handle, uintptr(unsafe.Pointer(&lo)), uintptr(unsafe.Pointer(&hi))) == nil && hi > lo {
			c.lo, c.hi = float64(lo), float64(hi)
		}
		cards = append(cards, c)
	}
	return cards, closeFn, nil
}

func cString(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

func (c *nvmlCard) Name() string              { return c.name }
func (c *nvmlCard) Fans() int                 { return c.fans }
func (c *nvmlCard) Range() (float64, float64) { return c.lo, c.hi }

func (c *nvmlCard) Temp() (float64, error) {
	var t uint32
	err := c.lib.call("nvmlDeviceGetTemperature", c.handle, nvmlTempGPU, uintptr(unsafe.Pointer(&t)))
	return float64(t), err
}

func (c *nvmlCard) Set(fan int, pct float64) error {
	return c.lib.call("nvmlDeviceSetFanSpeed_v2", c.handle, uintptr(fan), uintptr(pct))
}

func (c *nvmlCard) Speed(fan int) (float64, error) {
	var v uint32
	err := c.lib.call("nvmlDeviceGetFanSpeed_v2", c.handle, uintptr(fan), uintptr(unsafe.Pointer(&v)))
	return float64(v), err
}

func (c *nvmlCard) threshold(kind uintptr) (float64, error) {
	var t uint32
	err := c.lib.call("nvmlDeviceGetTemperatureThreshold", c.handle, kind, uintptr(unsafe.Pointer(&t)))
	return float64(t), err
}

func (c *nvmlCard) Thermal() (lo, hi, cur float64, err error) {
	if lo, err = c.threshold(nvmlAcousticMin); err != nil {
		return
	}
	if hi, err = c.threshold(nvmlAcousticMax); err != nil {
		return
	}
	if cur, err = c.threshold(nvmlAcousticCurrent); err == nil && hi <= lo {
		err = errors.New("faixa de temperatura alvo inválida")
	}
	return
}

func (c *nvmlCard) SetThermal(t float64) error {
	v := int32(t)
	return c.lib.call("nvmlDeviceSetTemperatureThreshold", c.handle, nvmlAcousticCurrent, uintptr(unsafe.Pointer(&v)))
}

func (c *nvmlCard) Release() {
	for f := 0; f < c.fans; f++ {
		if c.lib.call("nvmlDeviceSetFanControlPolicy", c.handle, uintptr(f), nvmlFanPolicyAuto) != nil {
			c.lib.call("nvmlDeviceSetDefaultFanSpeed_v2", c.handle, uintptr(f))
		}
	}
}
