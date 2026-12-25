//go:build windows

package shell

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"proprius/internal/win32"
)

const (
	windowTitle  = "Proprius"
	browserClass = "Chrome_WidgetWin_1"
)

var (
	findWindowCB = syscall.NewCallback(findWindowProc)
	foundWindows []uintptr
	findMu       sync.Mutex
)

func windowText(proc *syscall.LazyProc, hwnd uintptr) string {
	buf := make([]uint16, 256)
	n, _, _ := proc.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), 256)
	return syscall.UTF16ToString(buf[:n])
}

func findWindowProc(hwnd, _ uintptr) uintptr {
	if v, _, _ := win32.ProcIsWindowVisible.Call(hwnd); v == 0 {
		return 1
	}
	if windowText(win32.ProcGetClassNameW, hwnd) == browserClass && windowText(win32.ProcGetWindowTextW, hwnd) == windowTitle {
		foundWindows = append(foundWindows, hwnd)
	}
	return 1
}

func appWindows() []uintptr {
	findMu.Lock()
	defer findMu.Unlock()
	foundWindows = nil
	win32.ProcEnumWindows.Call(findWindowCB, 0)
	return append([]uintptr(nil), foundWindows...)
}

func WindowOpen() bool { return len(appWindows()) > 0 }

func focusExisting() bool {
	ws := appWindows()
	if len(ws) == 0 {
		return false
	}
	if iconic, _, _ := win32.ProcIsIconic.Call(ws[0]); iconic != 0 {
		win32.ProcShowWindow.Call(ws[0], win32.SwRestore)
	}
	win32.ProcSetForegroundWindow.Call(ws[0])
	return true
}

func findAppBrowser() string {
	var cands []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
		if base := os.Getenv(env); base != "" {
			cands = append(cands, filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"))
		}
	}
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
		if base := os.Getenv(env); base != "" {
			cands = append(cands,
				filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(base, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"))
		}
	}
	for _, c := range cands {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

func quoteArg(s string) string {
	if !strings.ContainsAny(s, " \t\"") {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}

func OpenWindow(root, url string) {
	if focusExisting() {
		return
	}
	browser := findAppBrowser()
	if browser == "" {
		runUnelevated(`rundll32.exe url.dll,FileProtocolHandler ` + url)
		return
	}
	args := []string{
		browser,
		"--app=" + url,
		"--user-data-dir=" + filepath.Join(root, "webview"),
		"--window-size=1320,880",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-features=Translate,msEdgeSidebarV2,msHubApps,msUndersideButton",
		"--disable-sync",
		"--disable-extensions",
	}
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = quoteArg(a)
	}
	if !runUnelevated(strings.Join(quoted, " ")) {
		exec.Command(browser, args[1:]...).Start()
	}
	startWindowWatch()
}

func runUnelevated(cmdline string) bool {
	shell, _, _ := win32.ProcGetShellWindow.Call()
	if shell == 0 {
		return false
	}
	var pid uint32
	win32.ProcGetWindowThreadProcessId.Call(shell, win32.PtrOf(&pid))
	proc, _, _ := win32.ProcOpenProcess.Call(win32.ProcessQueryLimitedInfo, 0, uintptr(pid))
	if proc == 0 {
		return false
	}
	defer win32.ProcCloseHandle.Call(proc)
	var tok uintptr
	if r, _, _ := win32.ProcOpenProcessToken.Call(proc, win32.TokenDuplicate, win32.PtrOf(&tok)); r == 0 {
		return false
	}
	defer win32.ProcCloseHandle.Call(tok)
	var primary uintptr
	access := uintptr(win32.TokenQuery | win32.TokenAssignPrimary | win32.TokenDuplicate | win32.TokenAdjustDefault | win32.TokenAdjustSessionID)
	if r, _, _ := win32.ProcDuplicateTokenEx.Call(tok, access, 0, win32.SecurityImpersonation, win32.TokenPrimary, win32.PtrOf(&primary)); r == 0 {
		return false
	}
	defer win32.ProcCloseHandle.Call(primary)
	si := startupInfoW{}
	si.cb = uint32(unsafe.Sizeof(si))
	var pi processInformation
	cl, _ := syscall.UTF16FromString(cmdline)
	r, _, _ := win32.ProcCreateProcessWithTokenW.Call(primary, 0, 0, win32.PtrOf(&cl[0]), win32.CreateUnicodeEnvironment, 0, 0, win32.PtrOf(&si), win32.PtrOf(&pi))
	if r == 0 {
		return false
	}
	win32.ProcCloseHandle.Call(pi.thread)
	win32.ProcCloseHandle.Call(pi.process)
	return true
}

func appIcon(w, h int32) uintptr {
	ic, _, _ := win32.ProcLoadImageW.Call(win32.ModuleHandle(), 1, win32.ImageIcon, uintptr(w), uintptr(h), win32.LrShared)
	return ic
}

var windowWatch sync.Once

func startWindowWatch() {
	windowWatch.Do(func() {
		adoptAppID()
		go fixWindowIcons()
	})
}

func fixWindowIcons() {
	big := appIcon(win32.Metric(win32.SmCxIcon), win32.Metric(win32.SmCyIcon))
	small := appIcon(win32.Metric(win32.SmCxSmIcon), win32.Metric(win32.SmCySmIcon))
	for i := 0; ; i++ {
		for _, hwnd := range appWindows() {
			tagWindow(hwnd)
			if big == 0 {
				continue
			}
			if cur, _, _ := win32.ProcSendMessageW.Call(hwnd, win32.WmGetIcon, win32.IconBig, 0); cur != big {
				win32.ProcSendMessageW.Call(hwnd, win32.WmSetIcon, win32.IconBig, big)
				win32.ProcSendMessageW.Call(hwnd, win32.WmSetIcon, win32.IconSmall, small)
			}
		}
		if i < 100 {
			time.Sleep(50 * time.Millisecond)
		} else {
			time.Sleep(time.Second)
		}
	}
}

func Fatal(msg string) {
	win32.ProcMessageBoxW.Call(0, win32.PtrOf(win32.Utf16Ptr(msg)), win32.PtrOf(win32.Utf16Ptr("Proprius")), 0x10)
	os.Exit(1)
}
