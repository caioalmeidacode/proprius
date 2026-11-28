//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	pdh      = syscall.NewLazyDLL("pdh.dll")

	procEnumWindows                      = user32.NewProc("EnumWindows")
	procGetWindowTextW                   = user32.NewProc("GetWindowTextW")
	procGetClassNameW                    = user32.NewProc("GetClassNameW")
	procSendMessageW                     = user32.NewProc("SendMessageW")
	procIsWindowVisible                  = user32.NewProc("IsWindowVisible")
	procIsIconic                         = user32.NewProc("IsIconic")
	procShowWindow                       = user32.NewProc("ShowWindow")
	procSetForegroundWindow              = user32.NewProc("SetForegroundWindow")
	procLoadImageW                       = user32.NewProc("LoadImageW")
	procGetSystemMetrics                 = user32.NewProc("GetSystemMetrics")
	procMessageBoxW                      = user32.NewProc("MessageBoxW")
	procGetShellWindow                   = user32.NewProc("GetShellWindow")
	procGetWindowThreadProcessId         = user32.NewProc("GetWindowThreadProcessId")
	procEnumDisplayDevicesW              = user32.NewProc("EnumDisplayDevicesW")
	procEnumDisplaySettingsW             = user32.NewProc("EnumDisplaySettingsW")
	procSetProcessDpiAwarenessContext    = user32.NewProc("SetProcessDpiAwarenessContext")
	procGetModuleHandleW                 = kernel32.NewProc("GetModuleHandleW")
	procOpenProcess                      = kernel32.NewProc("OpenProcess")
	procCloseHandle                      = kernel32.NewProc("CloseHandle")
	procGlobalMemoryStatusEx             = kernel32.NewProc("GlobalMemoryStatusEx")
	procK32GetPerformanceInfo            = kernel32.NewProc("K32GetPerformanceInfo")
	procGetSystemPowerStatus             = kernel32.NewProc("GetSystemPowerStatus")
	procGetTickCount64                   = kernel32.NewProc("GetTickCount64")
	procGetLogicalProcessorInformationEx = kernel32.NewProc("GetLogicalProcessorInformationEx")
	procIsUserAnAdmin                    = shell32.NewProc("IsUserAnAdmin")
	procOpenProcessToken                 = advapi32.NewProc("OpenProcessToken")
	procDuplicateTokenEx                 = advapi32.NewProc("DuplicateTokenEx")
	procCreateProcessWithTokenW          = advapi32.NewProc("CreateProcessWithTokenW")
	procRegGetValueW                     = advapi32.NewProc("RegGetValueW")
	procD3DKMTEnumAdapters2              = gdi32.NewProc("D3DKMTEnumAdapters2")
	procD3DKMTQueryAdapterInfo           = gdi32.NewProc("D3DKMTQueryAdapterInfo")
	procPdhOpenQueryW                    = pdh.NewProc("PdhOpenQueryW")
	procPdhAddEnglishCounterW            = pdh.NewProc("PdhAddEnglishCounterW")
	procPdhCollectQueryData              = pdh.NewProc("PdhCollectQueryData")
	procPdhGetFormattedCounterArrayW     = pdh.NewProc("PdhGetFormattedCounterArrayW")
)

const (
	createNoWindow           = 0x08000000
	processQueryLimitedInfo  = 0x1000
	tokenDuplicate           = 0x0002
	tokenQuery               = 0x0008
	tokenAssignPrimary       = 0x0001
	tokenAdjustDefault       = 0x0080
	tokenAdjustSessionID     = 0x0100
	securityImpersonation    = 2
	tokenPrimary             = 1
	createUnicodeEnvironment = 0x00000400
	hkeyLocalMachine         = 0x80000002
	rrfRtRegDword            = 0x00000010
	smCxIcon                 = 11
	smCyIcon                 = 12
	smCxSmIcon               = 49
	smCySmIcon               = 50
	imageIcon                = 1
	lrShared                 = 0x8000
	wmSetIcon                = 0x0080
	wmGetIcon                = 0x007F
	iconSmall                = 0
	iconBig                  = 1
	swRestore                = 9
)

type startupInfoW struct {
	cb            uint32
	reserved      *uint16
	desktop       *uint16
	title         *uint16
	x, y          uint32
	xSize, ySize  uint32
	xCount, yCnt  uint32
	fillAttribute uint32
	flags         uint32
	showWindow    uint16
	cbReserved2   uint16
	lpReserved2   *byte
	stdInput      uintptr
	stdOutput     uintptr
	stdError      uintptr
}

type processInformation struct {
	process   uintptr
	thread    uintptr
	processID uint32
	threadID  uint32
}

func ptrOf[T any](v *T) uintptr { return uintptr(unsafe.Pointer(v)) }

func utf16Ptr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func moduleHandle() uintptr {
	h, _, _ := procGetModuleHandleW.Call(0)
	return h
}

func metric(i uintptr) int32 {
	v, _, _ := procGetSystemMetrics.Call(i)
	return int32(v)
}

func isAdmin() bool {
	r, _, _ := procIsUserAnAdmin.Call()
	return r != 0
}

func le32(b []byte, off int) uint32 {
	return uint32(b[off]) | uint32(b[off+1])<<8 | uint32(b[off+2])<<16 | uint32(b[off+3])<<24
}

func le64(b []byte, off int) uint64 {
	return uint64(le32(b, off)) | uint64(le32(b, off+4))<<32
}

func utf16At(b []byte, off, chars int) string {
	u := make([]uint16, chars)
	for i := range u {
		u[i] = uint16(b[off+2*i]) | uint16(b[off+2*i+1])<<8
	}
	return syscall.UTF16ToString(u)
}
