//go:build windows

package overlay

import (
	"image"
	"reflect"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"proprius/internal/win32"
)

const (
	className   = "PropriusOverlay"
	margin      = 16
	pump        = 50 * time.Millisecond
	smCyScreen  = 1
	wsPopup     = 0x80000000
	exTopmost   = 0x00000008
	exClickThru = 0x00000020
	exToolWin   = 0x00000080
	exLayered   = 0x00080000
	exNoFocus   = 0x08000000
	swShowNA    = 8
	ulwAlpha    = 2
	acSrcAlpha  = 1
	pmRemove    = 1
)

type windowClass struct {
	size       uint32
	style      uint32
	proc       uintptr
	classExtra int32
	winExtra   int32
	instance   uintptr
	icon       uintptr
	cursor     uintptr
	background uintptr
	menu       *uint16
	name       *uint16
	iconSmall  uintptr
}

type bitmapInfo struct {
	size          uint32
	width, height int32
	planes, bits  uint16
	compression   uint32
	imageSize     uint32
	xPPM, yPPM    int32
	used, needed  uint32
	colors        uint32
}

type point struct{ x, y int32 }

type message struct {
	hwnd           uintptr
	message        uint32
	wParam, lParam uintptr
	time           uint32
	at             point
	private        uint32
}

var registerClass = sync.OnceValue(func() error {
	c := windowClass{proc: win32.ProcDefWindowProcW.Addr(), instance: win32.ModuleHandle(), name: win32.Utf16Ptr(className)}
	c.size = uint32(unsafe.Sizeof(c))
	if r, _, err := win32.ProcRegisterClassExW.Call(win32.PtrOf(&c)); r == 0 {
		return err
	}
	return nil
})

func foregroundProcess() uint32 {
	hwnd, _, _ := win32.ProcGetForegroundWindow.Call()
	if hwnd == 0 {
		return 0
	}
	var pid uint32
	win32.ProcGetWindowThreadProcessId.Call(hwnd, win32.PtrOf(&pid))
	return pid
}

func processPath(pid uint32) string { return win32.ProcessPath(pid) }

func show(ready chan<- error, quit <-chan struct{}, panel func(covered bool) Panel) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd, err := createWindow()
	if err != nil {
		ready <- err
		return
	}
	defer win32.ProcDestroyWindow.Call(hwnd)

	glyphs, err := loadAtlas(int(win32.Metric(smCyScreen)))
	if err != nil {
		ready <- err
		return
	}
	frosted := frost(hwnd)
	last := panel(false)
	if err := paint(hwnd, glyphs, Draw(glyphs, last, frosted)); err != nil {
		ready <- err
		return
	}
	win32.ProcShowWindow.Call(hwnd, swShowNA)
	ready <- nil

	stack := stacking{self: hwnd}
	redraw, messages := time.NewTicker(tick), time.NewTicker(pump)
	defer redraw.Stop()
	defer messages.Stop()
	for {
		select {
		case <-quit:
			return
		case <-messages.C:
			var m message
			for {
				if r, _, _ := win32.ProcPeekMessageW.Call(win32.PtrOf(&m), 0, 0, 0, pmRemove); r == 0 {
					break
				}
				win32.ProcDispatchMessageW.Call(win32.PtrOf(&m))
			}
			if stack.changed() {
				stack.raise()
			}
		case <-redraw.C:
			covered := stack.raise()
			if next := panel(covered); !reflect.DeepEqual(next, last) && paint(hwnd, glyphs, Draw(glyphs, next, frosted)) == nil {
				last = next
			}
		}
	}
}

func createWindow() (uintptr, error) {
	if err := registerClass(); err != nil {
		return 0, err
	}
	hwnd, _, err := win32.ProcCreateWindowExW.Call(
		exTopmost|exClickThru|exToolWin|exLayered|exNoFocus,
		win32.PtrOf(win32.Utf16Ptr(className)), 0, wsPopup, margin, margin, 1, 1, 0, 0, win32.ModuleHandle(), 0)
	if hwnd == 0 {
		return 0, err
	}
	return hwnd, nil
}

func paint(hwnd uintptr, a *atlas, img *image.RGBA) error {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	screen, _, _ := win32.ProcGetDC.Call(0)
	defer win32.ProcReleaseDC.Call(0, screen)
	dc, _, err := win32.ProcCreateCompatibleDC.Call(screen)
	if dc == 0 {
		return err
	}
	defer win32.ProcDeleteDC.Call(dc)

	info := bitmapInfo{width: int32(w), height: int32(-h), planes: 1, bits: 32}
	info.size = uint32(unsafe.Offsetof(info.colors))
	var bits unsafe.Pointer
	bitmap, _, err := win32.ProcCreateDIBSection.Call(dc, win32.PtrOf(&info), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 || bits == nil {
		return err
	}
	defer win32.ProcDeleteObject.Call(bitmap)
	dst := unsafe.Slice((*byte)(bits), w*h*4)
	for i := 0; i < len(dst); i += 4 {
		dst[i], dst[i+1], dst[i+2], dst[i+3] = img.Pix[i+2], img.Pix[i+1], img.Pix[i], img.Pix[i+3]
	}
	old, _, _ := win32.ProcSelectObject.Call(dc, bitmap)
	defer win32.ProcSelectObject.Call(dc, old)

	at := point{int32(a.px(margin)), int32(a.px(margin))}
	size, origin := point{int32(w), int32(h)}, point{}
	blend := [4]byte{0, 0, 255, acSrcAlpha}
	r, _, err := win32.ProcUpdateLayeredWindow.Call(hwnd, screen, win32.PtrOf(&at), win32.PtrOf(&size), dc, win32.PtrOf(&origin), 0, uintptr(unsafe.Pointer(&blend)), ulwAlpha)
	if r == 0 {
		return err
	}
	return nil
}
