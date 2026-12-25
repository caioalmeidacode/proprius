package hardware

import (
	"errors"
	"math"
	"runtime"
	"strings"
	"time"

	"proprius/internal/pawnio"
)

const (
	SensorReady       = "ready"
	SensorMissing     = "missing"
	SensorRestart     = "restart"
	SensorFailed      = "failed"
	SensorUnsupported = "unsupported"

	smnTemperature   = 0x00059800
	msrEnergyUnit    = 0xC0010299
	msrPackageEnergy = 0xC001029B
	rangeSelect      = 1 << 19
	tjSelect         = 3 << 16
	rangeOffset      = 49
	ryzenTick        = time.Second
	ryzenRetry       = 3 * time.Second
	ryzenSource      = "processador"
)

type cpuSample struct {
	state string
	temp  *float64
	power *float64
}

var controlOffsets = []struct {
	model  string
	offset float64
}{
	{"1600X", 20}, {"1700X", 20}, {"1800X", 20}, {"2700X", 10}, {"Threadripper 19", 27}, {"Threadripper 29", 27},
}

func ryzenSupported(c CPUID) bool {
	return c.Vendor == "AMD" && c.Family >= 0x17 && c.Family <= 0x1A
}

func ryzenTemperature(raw uint32, model string) *float64 {
	t := float64(raw>>21) / 8
	if raw&rangeSelect != 0 || raw&tjSelect == tjSelect {
		t -= rangeOffset
	}
	for _, o := range controlOffsets {
		if strings.Contains(model, o.model) {
			t -= o.offset
			break
		}
	}
	if t <= 0 || t >= 125 {
		return nil
	}
	return ptr(round1(t))
}

type energyMeter struct {
	last uint32
	at   time.Time
}

func (e *energyMeter) watts(counter uint32, unit uint64, now time.Time) *float64 {
	delta, elapsed, first := counter-e.last, now.Sub(e.at).Seconds(), e.at.IsZero()
	e.last, e.at = counter, now
	if first || elapsed <= 0 {
		return nil
	}
	w := float64(delta) * math.Pow(0.5, float64(unit>>8&0x1F)) / elapsed
	if w <= 0 || w > 1000 {
		return nil
	}
	return ptr(round1(w))
}

type registers interface {
	Execute(function string, in, out []uint64) error
}

func readRyzen(r registers, model string, meter *energyMeter, now time.Time) (cpuSample, error) {
	s := cpuSample{state: SensorReady}
	var v, unit [1]uint64
	if err := r.Execute("ioctl_read_smn", []uint64{smnTemperature}, v[:]); err != nil {
		return s, err
	}
	s.temp = ryzenTemperature(uint32(v[0]), model)
	if r.Execute("ioctl_read_msr", []uint64{msrEnergyUnit}, unit[:]) == nil && r.Execute("ioctl_read_msr", []uint64{msrPackageEnergy}, v[:]) == nil {
		s.power = meter.watts(uint32(v[0]), unit[0], now)
	}
	return s, nil
}

func sensorState(err error) string {
	switch {
	case errors.Is(err, pawnio.ErrMissing):
		return SensorMissing
	case errors.Is(err, pawnio.ErrRestart):
		return SensorRestart
	}
	return SensorFailed
}

func runProcessorSensor(set func(cpuSample)) {
	cpu := readCPUID()
	if !ryzenSupported(cpu) {
		set(cpuSample{state: SensorUnsupported})
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	for {
		module, err := pawnio.Open(pawnio.AMDFamily17)
		var meter energyMeter
		for err == nil {
			release, ok := lockPCI()
			if ok {
				var s cpuSample
				s, err = readRyzen(module, cpu.Brand, &meter, time.Now())
				release()
				if err != nil {
					break
				}
				set(s)
			}
			time.Sleep(ryzenTick)
		}
		if module != nil {
			module.Close()
		}
		set(cpuSample{state: sensorState(err)})
		time.Sleep(ryzenRetry)
	}
}
