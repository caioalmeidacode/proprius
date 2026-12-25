//go:build windows

package win32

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
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	pdh      = syscall.NewLazyDLL("pdh.dll")

	ProcEnumWindows                      = user32.NewProc("EnumWindows")
	ProcGetWindowTextW                   = user32.NewProc("GetWindowTextW")
	ProcGetClassNameW                    = user32.NewProc("GetClassNameW")
	ProcSendMessageW                     = user32.NewProc("SendMessageW")
	ProcIsWindowVisible                  = user32.NewProc("IsWindowVisible")
	ProcIsIconic                         = user32.NewProc("IsIconic")
	ProcShowWindow                       = user32.NewProc("ShowWindow")
	ProcSetForegroundWindow              = user32.NewProc("SetForegroundWindow")
	ProcLoadImageW                       = user32.NewProc("LoadImageW")
	procGetSystemMetrics                 = user32.NewProc("GetSystemMetrics")
	ProcMessageBoxW                      = user32.NewProc("MessageBoxW")
	ProcGetShellWindow                   = user32.NewProc("GetShellWindow")
	ProcGetWindowThreadProcessId         = user32.NewProc("GetWindowThreadProcessId")
	ProcEnumDisplayDevicesW              = user32.NewProc("EnumDisplayDevicesW")
	ProcEnumDisplaySettingsW             = user32.NewProc("EnumDisplaySettingsW")
	ProcSetProcessDpiAwarenessContext    = user32.NewProc("SetProcessDpiAwarenessContext")
	ProcRegisterClassExW                 = user32.NewProc("RegisterClassExW")
	ProcCreateWindowExW                  = user32.NewProc("CreateWindowExW")
	ProcDefWindowProcW                   = user32.NewProc("DefWindowProcW")
	ProcDestroyWindow                    = user32.NewProc("DestroyWindow")
	ProcUpdateLayeredWindow              = user32.NewProc("UpdateLayeredWindow")
	ProcSetWindowPos                     = user32.NewProc("SetWindowPos")
	ProcGetWindow                        = user32.NewProc("GetWindow")
	ProcGetWindowRect                    = user32.NewProc("GetWindowRect")
	ProcQueryFullProcessImageNameW       = kernel32.NewProc("QueryFullProcessImageNameW")
	ProcRegSetValueExW                   = advapi32.NewProc("RegSetValueExW")
	ProcRegDeleteValueW                  = advapi32.NewProc("RegDeleteValueW")
	ProcSetWindowCompositionAttribute    = user32.NewProc("SetWindowCompositionAttribute")
	ProcDwmSetWindowAttribute            = dwmapi.NewProc("DwmSetWindowAttribute")
	ProcPeekMessageW                     = user32.NewProc("PeekMessageW")
	ProcDispatchMessageW                 = user32.NewProc("DispatchMessageW")
	ProcGetForegroundWindow              = user32.NewProc("GetForegroundWindow")
	ProcGetDC                            = user32.NewProc("GetDC")
	ProcReleaseDC                        = user32.NewProc("ReleaseDC")
	ProcCreateCompatibleDC               = gdi32.NewProc("CreateCompatibleDC")
	ProcDeleteDC                         = gdi32.NewProc("DeleteDC")
	ProcCreateDIBSection                 = gdi32.NewProc("CreateDIBSection")
	ProcSelectObject                     = gdi32.NewProc("SelectObject")
	ProcDeleteObject                     = gdi32.NewProc("DeleteObject")
	ProcStartTraceW                      = advapi32.NewProc("StartTraceW")
	ProcControlTraceW                    = advapi32.NewProc("ControlTraceW")
	ProcEnableTraceEx2                   = advapi32.NewProc("EnableTraceEx2")
	ProcOpenTraceW                       = advapi32.NewProc("OpenTraceW")
	ProcProcessTrace                     = advapi32.NewProc("ProcessTrace")
	ProcCloseTrace                       = advapi32.NewProc("CloseTrace")
	procGetModuleHandleW                 = kernel32.NewProc("GetModuleHandleW")
	ProcOpenProcess                      = kernel32.NewProc("OpenProcess")
	ProcCreateMutexW                     = kernel32.NewProc("CreateMutexW")
	ProcReleaseMutex                     = kernel32.NewProc("ReleaseMutex")
	ProcWaitForSingleObject              = kernel32.NewProc("WaitForSingleObject")
	ProcOpenMutexW                       = kernel32.NewProc("OpenMutexW")
	ProcCloseHandle                      = kernel32.NewProc("CloseHandle")
	ProcGlobalMemoryStatusEx             = kernel32.NewProc("GlobalMemoryStatusEx")
	ProcK32GetPerformanceInfo            = kernel32.NewProc("K32GetPerformanceInfo")
	ProcGetSystemPowerStatus             = kernel32.NewProc("GetSystemPowerStatus")
	ProcGetTickCount64                   = kernel32.NewProc("GetTickCount64")
	ProcGetLogicalProcessorInformationEx = kernel32.NewProc("GetLogicalProcessorInformationEx")
	procIsUserAnAdmin                    = shell32.NewProc("IsUserAnAdmin")
	ProcOpenProcessToken                 = advapi32.NewProc("OpenProcessToken")
	ProcDuplicateTokenEx                 = advapi32.NewProc("DuplicateTokenEx")
	ProcCreateProcessWithTokenW          = advapi32.NewProc("CreateProcessWithTokenW")
	ProcRegGetValueW                     = advapi32.NewProc("RegGetValueW")
	ProcD3DKMTEnumAdapters2              = gdi32.NewProc("D3DKMTEnumAdapters2")
	ProcD3DKMTQueryAdapterInfo           = gdi32.NewProc("D3DKMTQueryAdapterInfo")
	ProcPdhOpenQueryW                    = pdh.NewProc("PdhOpenQueryW")
	ProcPdhAddEnglishCounterW            = pdh.NewProc("PdhAddEnglishCounterW")
	ProcPdhCollectQueryData              = pdh.NewProc("PdhCollectQueryData")
	ProcPdhGetFormattedCounterArrayW     = pdh.NewProc("PdhGetFormattedCounterArrayW")
)

const (
	CreateNoWindow           = 0x08000000
	ProcessQueryLimitedInfo  = 0x1000
	TokenDuplicate           = 0x0002
	TokenQuery               = 0x0008
	TokenAssignPrimary       = 0x0001
	TokenAdjustDefault       = 0x0080
	TokenAdjustSessionID     = 0x0100
	SecurityImpersonation    = 2
	TokenPrimary             = 1
	CreateUnicodeEnvironment = 0x00000400
	HkeyLocalMachine         = 0x80000002
	RrfRtRegDword            = 0x00000010
	SmCxIcon                 = 11
	SmCyIcon                 = 12
	SmCxSmIcon               = 49
	SmCySmIcon               = 50
	ImageIcon                = 1
	LrShared                 = 0x8000
	WmSetIcon                = 0x0080
	WmGetIcon                = 0x007F
	IconSmall                = 0
	IconBig                  = 1
	SwRestore                = 9
)

func PtrOf[T any](v *T) uintptr { return uintptr(unsafe.Pointer(v)) }

func Utf16Ptr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func ModuleHandle() uintptr {
	h, _, _ := procGetModuleHandleW.Call(0)
	return h
}

func Metric(i uintptr) int32 {
	v, _, _ := procGetSystemMetrics.Call(i)
	return int32(v)
}

func IsAdmin() bool {
	r, _, _ := procIsUserAnAdmin.Call()
	return r != 0
}

func Le32(b []byte, off int) uint32 {
	return uint32(b[off]) | uint32(b[off+1])<<8 | uint32(b[off+2])<<16 | uint32(b[off+3])<<24
}

func Le64(b []byte, off int) uint64 {
	return uint64(Le32(b, off)) | uint64(Le32(b, off+4))<<32
}

func Utf16At(b []byte, off, chars int) string {
	u := make([]uint16, chars)
	for i := range u {
		u[i] = uint16(b[off+2*i]) | uint16(b[off+2*i+1])<<8
	}
	return syscall.UTF16ToString(u)
}

func ProcessPath(pid uint32) string {
	h, _, _ := ProcOpenProcess.Call(ProcessQueryLimitedInfo, 0, uintptr(pid))
	if h == 0 {
		return ""
	}
	defer ProcCloseHandle.Call(h)
	buf := make([]uint16, 1024)
	size := uint32(len(buf))
	if r, _, _ := ProcQueryFullProcessImageNameW.Call(h, 0, PtrOf(&buf[0]), PtrOf(&size)); r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:size])
}
