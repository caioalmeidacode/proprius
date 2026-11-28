//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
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
	if v, _, _ := procIsWindowVisible.Call(hwnd); v == 0 {
		return 1
	}
	if windowText(procGetClassNameW, hwnd) == browserClass && windowText(procGetWindowTextW, hwnd) == windowTitle {
		foundWindows = append(foundWindows, hwnd)
	}
	return 1
}

func appWindows() []uintptr {
	findMu.Lock()
	defer findMu.Unlock()
	foundWindows = nil
	procEnumWindows.Call(findWindowCB, 0)
	return append([]uintptr(nil), foundWindows...)
}

func focusExisting() bool {
	ws := appWindows()
	if len(ws) == 0 {
		return false
	}
	if iconic, _, _ := procIsIconic.Call(ws[0]); iconic != 0 {
		procShowWindow.Call(ws[0], swRestore)
	}
	procSetForegroundWindow.Call(ws[0])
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

func openWindow(root, url string) {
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
	go fixWindowIcons()
}

func runUnelevated(cmdline string) bool {
	shell, _, _ := procGetShellWindow.Call()
	if shell == 0 {
		return false
	}
	var pid uint32
	procGetWindowThreadProcessId.Call(shell, ptrOf(&pid))
	proc, _, _ := procOpenProcess.Call(processQueryLimitedInfo, 0, uintptr(pid))
	if proc == 0 {
		return false
	}
	defer procCloseHandle.Call(proc)
	var tok uintptr
	if r, _, _ := procOpenProcessToken.Call(proc, tokenDuplicate, ptrOf(&tok)); r == 0 {
		return false
	}
	defer procCloseHandle.Call(tok)
	var primary uintptr
	access := uintptr(tokenQuery | tokenAssignPrimary | tokenDuplicate | tokenAdjustDefault | tokenAdjustSessionID)
	if r, _, _ := procDuplicateTokenEx.Call(tok, access, 0, securityImpersonation, tokenPrimary, ptrOf(&primary)); r == 0 {
		return false
	}
	defer procCloseHandle.Call(primary)
	si := startupInfoW{}
	si.cb = uint32(unsafe.Sizeof(si))
	var pi processInformation
	cl, _ := syscall.UTF16FromString(cmdline)
	r, _, _ := procCreateProcessWithTokenW.Call(primary, 0, 0, ptrOf(&cl[0]), createUnicodeEnvironment, 0, 0, ptrOf(&si), ptrOf(&pi))
	if r == 0 {
		return false
	}
	procCloseHandle.Call(pi.thread)
	procCloseHandle.Call(pi.process)
	return true
}

func appIcon(w, h int32) uintptr {
	ic, _, _ := procLoadImageW.Call(moduleHandle(), 1, imageIcon, uintptr(w), uintptr(h), lrShared)
	return ic
}

func fixWindowIcons() {
	big := appIcon(metric(smCxIcon), metric(smCyIcon))
	small := appIcon(metric(smCxSmIcon), metric(smCySmIcon))
	if big == 0 {
		return
	}
	for i := 0; i < 60; i++ {
		for _, hwnd := range appWindows() {
			if cur, _, _ := procSendMessageW.Call(hwnd, wmGetIcon, iconBig, 0); cur != big {
				procSendMessageW.Call(hwnd, wmSetIcon, iconBig, big)
				procSendMessageW.Call(hwnd, wmSetIcon, iconSmall, small)
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func fatal(msg string) {
	procMessageBoxW.Call(0, ptrOf(utf16Ptr(msg)), ptrOf(utf16Ptr("Proprius")), 0x10)
	os.Exit(1)
}
