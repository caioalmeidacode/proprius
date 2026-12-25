//go:build windows

package overlay

import (
	"time"

	"proprius/internal/win32"
)

const (
	hwndTopmost    = ^uintptr(0)
	hwndNotTopmost = ^uintptr(1)
	gwHwndPrev     = 3
	swpKeep        = 0x0001 | 0x0002 | 0x0010
	swpAsync       = 0x4000 | 0x0200
	raiseEvery     = 2 * time.Second
	raiseLimit     = 5
	stackLimit     = 512
)

type rect struct{ left, top, right, bottom int32 }

type stacking struct {
	self       uintptr
	foreground uintptr
	tries      int
	tried      time.Time
}

func (s *stacking) changed() bool {
	hwnd, _, _ := win32.ProcGetForegroundWindow.Call()
	if hwnd == s.foreground {
		return false
	}
	s.foreground, s.tries, s.tried = hwnd, 0, time.Time{}
	return true
}

func place(hwnd, after uintptr, flags uintptr) {
	win32.ProcSetWindowPos.Call(hwnd, after, 0, 0, 0, 0, swpKeep|flags)
}

func (s *stacking) covered() bool {
	if s.foreground == 0 || s.foreground == s.self {
		return false
	}
	above := s.self
	for i := 0; i < stackLimit; i++ {
		above, _, _ = win32.ProcGetWindow.Call(above, gwHwndPrev)
		if above == 0 {
			return false
		}
		if above == s.foreground {
			var own, other rect
			win32.ProcGetWindowRect.Call(s.self, win32.PtrOf(&own))
			win32.ProcGetWindowRect.Call(above, win32.PtrOf(&other))
			return own.left < other.right && other.left < own.right && own.top < other.bottom && other.top < own.bottom
		}
	}
	return false
}

func (s *stacking) raise() bool {
	place(s.self, hwndTopmost, 0)
	if !s.covered() {
		return false
	}
	if s.tries >= raiseLimit || time.Since(s.tried) < raiseEvery {
		return true
	}
	s.tries++
	s.tried = time.Now()
	place(s.self, hwndNotTopmost, 0)
	place(s.self, hwndTopmost, 0)
	if s.covered() {
		place(s.foreground, s.self, swpAsync)
	}
	return s.covered()
}
