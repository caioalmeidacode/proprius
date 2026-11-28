//go:build !windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

func collectNative() nativeInventory {
	return nativeInventory{CPUID: readCPUID(), Topology: Topology{Threads: runtime.NumCPU()}}
}

func runInventoryScript() (rawInventory, error) {
	return rawInventory{}, errors.New("a coleta completa de hardware só existe no Windows")
}

func runSlowSensors(func(slowSensors)) {}

func runNvidia(func([]NvidiaGPU)) {}

func stopHelpers() {}

type sampler struct{}

func newSampler() *sampler { return &sampler{} }

func (s *sampler) sample() Live {
	return Live{T: time.Now().Unix(), GPUs: []GPULive{}, Disks: []DiskLive{}, Nets: []NetLive{}, CPU: CPULive{Cores: []float64{}}}
}

func openWindow(root, url string) {
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	exec.Command(opener, url).Start()
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}
