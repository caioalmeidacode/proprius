//go:build windows

package nvml

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

const (
	success         = 0
	tempGPU         = 0
	clockGraphics   = 0
	clockMemory     = 2
	fanPolicyAuto   = 0
	acousticCurrent = 5
	acousticMax     = 6
	nameBufferBytes = 96
)

type Library struct {
	dll   *syscall.LazyDLL
	cards []card
}

type card struct {
	handle uintptr
	name   string
}

func dllPath() string {
	for _, p := range []string{
		filepath.Join(os.Getenv("SystemRoot"), "System32", "nvml.dll"),
		filepath.Join(os.Getenv("ProgramFiles"), "NVIDIA Corporation", "NVSMI", "nvml.dll"),
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func Open() (*Library, error) {
	path := dllPath()
	if path == "" {
		return nil, errors.New("driver da NVIDIA não encontrado")
	}
	l := &Library{dll: syscall.NewLazyDLL(path)}
	if err := l.dll.Load(); err != nil {
		return nil, err
	}
	if err := l.call("nvmlInit_v2"); err != nil {
		return nil, err
	}
	var count uint32
	if err := l.call("nvmlDeviceGetCount_v2", uintptr(unsafe.Pointer(&count))); err != nil {
		l.Close()
		return nil, err
	}
	for i := uint32(0); i < count; i++ {
		var c card
		if l.call("nvmlDeviceGetHandleByIndex_v2", uintptr(i), uintptr(unsafe.Pointer(&c.handle))) != nil {
			continue
		}
		var name [nameBufferBytes]byte
		if l.call("nvmlDeviceGetName", c.handle, uintptr(unsafe.Pointer(&name[0])), nameBufferBytes) == nil {
			c.name = cString(name[:])
		}
		l.cards = append(l.cards, c)
	}
	return l, nil
}

func (l *Library) Close() { l.call("nvmlShutdown") }

//go:uintptrescapes
func (l *Library) call(name string, args ...uintptr) error {
	p := l.dll.NewProc(name)
	if err := p.Find(); err != nil {
		return err
	}
	if r, _, _ := p.Call(args...); r != success {
		return fmt.Errorf("erro %d da NVML em %s", r, name)
	}
	return nil
}

func (l *Library) value(name string, scale float64, handle uintptr, kind ...uintptr) *float64 {
	var v uint32
	var err error
	if len(kind) > 0 {
		err = l.call(name, handle, kind[0], uintptr(unsafe.Pointer(&v)))
	} else {
		err = l.call(name, handle, uintptr(unsafe.Pointer(&v)))
	}
	if err != nil {
		return nil
	}
	f := float64(v) / scale
	return &f
}

func (l *Library) Read() ([]Reading, error) {
	var out []Reading
	for _, c := range l.cards {
		var t uint32
		if err := l.call("nvmlDeviceGetTemperature", c.handle, tempGPU, uintptr(unsafe.Pointer(&t))); err != nil {
			return nil, err
		}
		temp := float64(t)
		r := Reading{
			Name:     c.name,
			Temp:     &temp,
			CoreMHz:  l.value("nvmlDeviceGetClockInfo", 1, c.handle, clockGraphics),
			MemMHz:   l.value("nvmlDeviceGetClockInfo", 1, c.handle, clockMemory),
			PowerW:   l.value("nvmlDeviceGetPowerUsage", 1000, c.handle),
			PowerMax: l.value("nvmlDeviceGetPowerManagementLimit", 1000, c.handle),
			FanPct:   l.value("nvmlDeviceGetFanSpeed", 1, c.handle),
		}
		var use struct{ gpu, memory uint32 }
		if l.call("nvmlDeviceGetUtilizationRates", c.handle, uintptr(unsafe.Pointer(&use))) == nil {
			u := float64(use.gpu)
			r.Usage = &u
		}
		var memory struct{ total, free, used uint64 }
		if l.call("nvmlDeviceGetMemoryInfo", c.handle, uintptr(unsafe.Pointer(&memory))) == nil {
			u := float64(memory.used)
			r.MemUsed = &u
		}
		gen := l.value("nvmlDeviceGetCurrPcieLinkGeneration", 1, c.handle)
		width := l.value("nvmlDeviceGetCurrPcieLinkWidth", 1, c.handle)
		if gen != nil && width != nil {
			r.PCIe = fmt.Sprintf("PCIe %.0f.0 x%.0f", *gen, *width)
		}
		out = append(out, r)
	}
	return out, nil
}

func (l *Library) RestoreCooling(target bool) error {
	var failed error
	for _, c := range l.cards {
		var fans uint32
		if l.call("nvmlDeviceGetNumFans", c.handle, uintptr(unsafe.Pointer(&fans))) != nil {
			fans = 0
		}
		for f := uintptr(0); f < uintptr(fans); f++ {
			if l.call("nvmlDeviceSetFanControlPolicy", c.handle, f, fanPolicyAuto) != nil {
				if err := l.call("nvmlDeviceSetDefaultFanSpeed_v2", c.handle, f); err != nil {
					failed = err
				}
			}
		}
		if !target {
			continue
		}
		var limit int32
		if l.call("nvmlDeviceGetTemperatureThreshold", c.handle, acousticMax, uintptr(unsafe.Pointer(&limit))) == nil {
			if err := l.call("nvmlDeviceSetTemperatureThreshold", c.handle, acousticCurrent, uintptr(unsafe.Pointer(&limit))); err != nil {
				failed = err
			}
		}
	}
	return failed
}

func cString(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}
