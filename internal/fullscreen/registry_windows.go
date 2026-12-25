//go:build windows

package fullscreen

import (
	"errors"
	"syscall"
	"unsafe"

	"proprius/internal/win32"
)

const (
	layersKey = `Software\Microsoft\Windows NT\CurrentVersion\AppCompatFlags\Layers`
	storeKey  = `System\GameConfigStore`
)

var layerRoots = []syscall.Handle{syscall.HKEY_CURRENT_USER, syscall.HKEY_LOCAL_MACHINE}

func openKey(root syscall.Handle, path string, access uint32) (syscall.Handle, error) {
	var k syscall.Handle
	err := syscall.RegOpenKeyEx(root, win32.Utf16Ptr(path), 0, access|syscall.KEY_WOW64_64KEY, &k)
	return k, err
}

func readString(root syscall.Handle, path, name string) string {
	k, err := openKey(root, path, syscall.KEY_READ)
	if err != nil {
		return ""
	}
	defer syscall.RegCloseKey(k)
	var typ uint32
	buf := make([]uint16, 2048)
	size := uint32(len(buf) * 2)
	if syscall.RegQueryValueEx(k, win32.Utf16Ptr(name), nil, &typ, (*byte)(unsafe.Pointer(&buf[0])), &size) != nil || typ != syscall.REG_SZ {
		return ""
	}
	return syscall.UTF16ToString(buf[:size/2])
}

func storeValue(name string) (uint32, bool) {
	k, err := openKey(syscall.HKEY_CURRENT_USER, storeKey, syscall.KEY_READ)
	if err != nil {
		return 0, false
	}
	defer syscall.RegCloseKey(k)
	var typ, v uint32
	size := uint32(4)
	if syscall.RegQueryValueEx(k, win32.Utf16Ptr(name), nil, &typ, (*byte)(unsafe.Pointer(&v)), &size) != nil || typ != syscall.REG_DWORD {
		return 0, false
	}
	return v, true
}

func setValue(root syscall.Handle, path, name string, typ uint32, data []byte) error {
	k, err := openKey(root, path, syscall.KEY_SET_VALUE)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(k)
	if r, _, _ := win32.ProcRegSetValueExW.Call(uintptr(k), win32.PtrOf(win32.Utf16Ptr(name)), 0, uintptr(typ), win32.PtrOf(&data[0]), uintptr(len(data))); r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

func deleteValue(root syscall.Handle, path, name string) error {
	k, err := openKey(root, path, syscall.KEY_SET_VALUE)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(k)
	if r, _, _ := win32.ProcRegDeleteValueW.Call(uintptr(k), win32.PtrOf(win32.Utf16Ptr(name))); r != 0 && syscall.Errno(r) != syscall.ERROR_FILE_NOT_FOUND {
		return syscall.Errno(r)
	}
	return nil
}

func OptimizationsOff(exe string) bool {
	for _, root := range layerRoots {
		if layerDisables(readString(root, layersKey, exe)) {
			return true
		}
	}
	return storeDisables(storeValue)
}

func RestoreOptimizations(exe string) error {
	var failed error
	for _, root := range layerRoots {
		layers := readString(root, layersKey, exe)
		if !layerDisables(layers) {
			continue
		}
		left := withoutFlag(layers)
		if left == "" {
			failed = errors.Join(failed, deleteValue(root, layersKey, exe))
			continue
		}
		text, err := syscall.UTF16FromString(left)
		if err != nil {
			return err
		}
		failed = errors.Join(failed, setValue(root, layersKey, exe, syscall.REG_SZ, unsafe.Slice((*byte)(unsafe.Pointer(&text[0])), len(text)*2)))
	}
	if storeDisables(storeValue) {
		zero := make([]byte, 4)
		failed = errors.Join(failed,
			setValue(syscall.HKEY_CURRENT_USER, storeKey, "GameDVR_FSEBehaviorMode", syscall.REG_DWORD, zero),
			setValue(syscall.HKEY_CURRENT_USER, storeKey, "GameDVR_HonorUserFSEBehaviorMode", syscall.REG_DWORD, zero),
			setValue(syscall.HKEY_CURRENT_USER, storeKey, "GameDVR_DXGIHonorFSEWindowsCompatible", syscall.REG_DWORD, zero),
			deleteValue(syscall.HKEY_CURRENT_USER, storeKey, "GameDVR_FSEBehavior"))
	}
	return failed
}
