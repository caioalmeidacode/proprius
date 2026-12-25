package hardware

import (
	"errors"
	"testing"
	"time"

	"proprius/internal/pawnio"
)

func TestRyzenTemperature(t *testing.T) {
	for _, tc := range []struct {
		raw   uint32
		model string
		want  float64
	}{
		{54 * 8 << 21, "AMD Ryzen 5 5600G with Radeon Graphics", 54},
		{(54+49)*8<<21 | rangeSelect, "AMD Ryzen 5 5600G with Radeon Graphics", 54},
		{(60+49)*8<<21 | tjSelect, "AMD Ryzen 7 7800X3D 8-Core Processor", 60},
		{45 * 8 << 21, "AMD Ryzen 5 1600 Six-Core Processor", 45},
		{65 * 8 << 21, "AMD Ryzen 5 1600X Six-Core Processor", 45},
	} {
		if got := ryzenTemperature(tc.raw, tc.model); got == nil || *got != tc.want {
			t.Errorf("%s %x: %v, want %v", tc.model, tc.raw, got, tc.want)
		}
	}
	if got := ryzenTemperature(0, ""); got != nil {
		t.Errorf("empty register read as %v", *got)
	}
}

func TestEnergyMeter(t *testing.T) {
	const unit = 16 << 8
	start := time.Unix(100, 0)
	var e energyMeter
	if e.watts(0xFFFFFFFF-65535, unit, start) != nil {
		t.Fatal("power from a single sample")
	}
	if w := e.watts(65536, unit, start.Add(2*time.Second)); w == nil || *w != 1 {
		t.Fatalf("across the counter wrap: %v", w)
	}
	if w := e.watts(65536+65536*30, unit, start.Add(3*time.Second)); w == nil || *w != 30 {
		t.Fatalf("%v", w)
	}
}

type fakeRegisters map[uint64]uint64

func (f fakeRegisters) Execute(_ string, in, out []uint64) error {
	v, ok := f[in[0]]
	if !ok {
		return errors.New("denied")
	}
	out[0] = v
	return nil
}

func TestReadRyzen(t *testing.T) {
	var meter energyMeter
	regs := fakeRegisters{smnTemperature: 54 * 8 << 21, msrEnergyUnit: 16 << 8, msrPackageEnergy: 0}
	readRyzen(regs, "", &meter, time.Unix(1, 0))
	regs[msrPackageEnergy] = 65536 * 45
	s, err := readRyzen(regs, "", &meter, time.Unix(2, 0))
	if err != nil || s.state != SensorReady || *s.temp != 54 || *s.power != 45 {
		t.Fatalf("%+v %v", s, err)
	}
	if _, err := readRyzen(fakeRegisters{}, "", &meter, time.Unix(3, 0)); err == nil {
		t.Fatal("failed read accepted")
	}
}

func TestProcessorSensorWins(t *testing.T) {
	m := &Monitor{slowDisks: map[int]slowDisk{}}
	m.setProcessor(cpuSample{state: SensorReady, temp: ptr(54), power: ptr(7.5)})
	var l Live
	m.enrich(&l)
	if l.CPU.Sensor != SensorReady || *l.CPU.Temp != 54 || *l.CPU.Power != 7.5 || l.CPU.TempSource != ryzenSource {
		t.Fatalf("%+v", l.CPU)
	}
	if sensorState(pawnio.ErrMissing) != SensorMissing || sensorState(pawnio.ErrRestart) != SensorRestart || sensorState(errors.New("x")) != SensorFailed {
		t.Fatal("states")
	}
}
