//go:build !windows

package hardware

import (
	"errors"
	"runtime"
	"time"
)

func collectNative() nativeInventory {
	return nativeInventory{CPUID: readCPUID(), Topology: Topology{Threads: runtime.NumCPU()}}
}

func runInventoryScript() (rawInventory, error) {
	return rawInventory{}, errors.New("the full hardware reading only exists on Windows")
}

func runSlowSensors(func(slowSensors)) {}

func lockPCI() (release func(), ok bool) { return func() {}, true }

func StopHelpers() {}

type sampler struct{}

func newSampler() *sampler { return &sampler{} }

func (s *sampler) sample(nets []NetInfo) Live {
	return Live{T: time.Now().Unix(), GPUs: []GPULive{}, Disks: []DiskLive{}, Nets: []NetLive{}, CPU: CPULive{Cores: []float64{}}}
}
