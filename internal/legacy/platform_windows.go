//go:build windows

package legacy

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"proprius/internal/win32"
)

const (
	taskName    = "Proprius"
	fanMutex    = `Local\Proprius.fan`
	synchronize = 0x00100000
)

func fanRunning() bool {
	h, _, _ := win32.ProcOpenMutexW.Call(synchronize, 0, win32.PtrOf(win32.Utf16Ptr(fanMutex)))
	if h == 0 {
		return false
	}
	win32.ProcCloseHandle.Call(h)
	return true
}

func deleteTask() error {
	system := filepath.Join(os.Getenv("SystemRoot"), "System32")
	if _, err := os.Stat(filepath.Join(system, "Tasks", taskName)); err != nil {
		return nil
	}
	cmd := exec.Command(filepath.Join(system, "schtasks.exe"), "/Delete", "/TN", taskName, "/F")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: win32.CreateNoWindow}
	if out, err := cmd.CombinedOutput(); err != nil {
		return errors.New("não foi possível remover a tarefa agendada: " + strings.TrimSpace(string(out)))
	}
	return nil
}
