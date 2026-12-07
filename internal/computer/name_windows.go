//go:build windows

package computer

import (
	"os/exec"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

const (
	hkeyLocalMachine       = 0x80000002
	rrfRtRegSz             = 0x00000002
	computerNamePhysicalDN = 5
	createNoWindow         = 0x08000000
	nameKey                = `SYSTEM\CurrentControlSet\Control\ComputerName\`
)

var (
	advapi32              = syscall.NewLazyDLL("advapi32.dll")
	kernel32              = syscall.NewLazyDLL("kernel32.dll")
	procRegGetValueW      = advapi32.NewProc("RegGetValueW")
	procSetComputerNameEx = kernel32.NewProc("SetComputerNameExW")
)

func regString(key, value string) string {
	k, _ := syscall.UTF16PtrFromString(key)
	v, _ := syscall.UTF16PtrFromString(value)
	buf := make([]uint16, 256)
	size := uint32(len(buf) * 2)
	r, _, _ := procRegGetValueW.Call(hkeyLocalMachine, uintptr(unsafe.Pointer(k)), uintptr(unsafe.Pointer(v)), rrfRtRegSz, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func Current() Name {
	return pending(regString(nameKey+"ActiveComputerName", "ComputerName"), regString(nameKey+"ComputerName", "ComputerName"))
}

func Rename(s string) (Name, error) {
	name, err := Validate(s)
	if err != nil {
		return Name{}, err
	}
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return Name{}, err
	}
	if r, _, err := procSetComputerNameEx.Call(computerNamePhysicalDN, uintptr(unsafe.Pointer(p))); r == 0 {
		if err == syscall.ERROR_ACCESS_DENIED {
			return Name{}, errAdmin
		}
		return Name{}, err
	}
	return Current(), nil
}

func Restart() error {
	return shutdownExe("/r", "/t", "5", "/d", "p:2:4")
}

func shutdownExe(args ...string) error {
	cmd := exec.Command("shutdown", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	return cmd.Run()
}

func Shutdown(message string, delay time.Duration) error {
	return shutdownExe("/s", "/f", "/t", strconv.Itoa(int(delay.Seconds())), "/c", message)
}

func AbortShutdown() error {
	return shutdownExe("/a")
}
