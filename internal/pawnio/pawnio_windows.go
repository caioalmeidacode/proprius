//go:build windows

package pawnio

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"proprius/internal/win32"
)

const (
	devicePath     = `\\?\GLOBALROOT\Device\PawnIO`
	deviceType     = 41394 << 16
	ioctlLoad      = deviceType | 0x821<<2
	ioctlExecute   = deviceType | 0x841<<2
	uninstallKey   = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\PawnIO`
	packageID      = "namazso.PawnIO"
	installTimeout = 5 * time.Minute
	loadTimeout    = 10 * time.Second
	loadPoll       = 500 * time.Millisecond
)

type Module struct {
	device syscall.Handle
}

func openDevice() (syscall.Handle, error) {
	h, err := syscall.CreateFile(win32.Utf16Ptr(devicePath), syscall.GENERIC_READ|syscall.GENERIC_WRITE,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
	if err == nil {
		return h, nil
	}
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) || errors.Is(err, syscall.ERROR_PATH_NOT_FOUND) {
		if installed() {
			return 0, ErrRestart
		}
		return 0, ErrMissing
	}
	return 0, err
}

func installed() bool {
	var key syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, win32.Utf16Ptr(uninstallKey), 0, syscall.KEY_READ, &key) != nil {
		return false
	}
	syscall.RegCloseKey(key)
	return true
}

func Open(module []byte) (*Module, error) {
	h, err := openDevice()
	if err != nil {
		return nil, err
	}
	var written uint32
	if err := syscall.DeviceIoControl(h, ioctlLoad, &module[0], uint32(len(module)), nil, 0, &written, nil); err != nil {
		syscall.CloseHandle(h)
		return nil, err
	}
	return &Module{h}, nil
}

func (m *Module) Execute(function string, in, out []uint64) error {
	req := request(function, in)
	var written uint32
	err := syscall.DeviceIoControl(m.device, ioctlExecute, &req[0], uint32(len(req)), (*byte)(unsafe.Pointer(&out[0])), uint32(8*len(out)), &written, nil)
	if err == nil && int(written) < 8*len(out) {
		return errors.New("resposta incompleta do PawnIO")
	}
	return err
}

func (m *Module) Close() { syscall.CloseHandle(m.device) }

func Install() error {
	h, err := openDevice()
	if err == nil {
		syscall.CloseHandle(h)
		return nil
	}
	if !errors.Is(err, ErrMissing) {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), installTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WindowsApps", "winget.exe"),
		"install", "--id", packageID, "--exact", "--source", "winget", "--silent", "--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: win32.CreateNoWindow}
	runErr := cmd.Run()
	for waited := time.Duration(0); waited < loadTimeout; waited += loadPoll {
		if h, err = openDevice(); err == nil {
			syscall.CloseHandle(h)
			return nil
		}
		if runErr != nil && errors.Is(err, ErrMissing) {
			var exit *exec.ExitError
			if errors.As(runErr, &exit) {
				return fmt.Errorf("O winget não conseguiu instalar o PawnIO (código %#x). Instale pelo site pawnio.eu.", uint32(exit.ExitCode()))
			}
			return errors.New("O winget não está disponível neste Windows. Instale o PawnIO pelo site pawnio.eu.")
		}
		time.Sleep(loadPoll)
	}
	return err
}
