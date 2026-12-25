//go:build windows

package hardware

import (
	"sync"

	"proprius/internal/win32"
)

const (
	pciMutex      = `Global\Access_PCI`
	pciWaitMS     = 200
	waitObject    = 0
	waitAbandoned = 0x80
)

var pciHandle = sync.OnceValue(func() uintptr {
	h, _, _ := win32.ProcCreateMutexW.Call(0, 0, win32.PtrOf(win32.Utf16Ptr(pciMutex)))
	return h
})

func lockPCI() (release func(), ok bool) {
	h := pciHandle()
	if h == 0 {
		return nil, false
	}
	if r, _, _ := win32.ProcWaitForSingleObject.Call(h, pciWaitMS); r != waitObject && r != waitAbandoned {
		return nil, false
	}
	return func() { win32.ProcReleaseMutex.Call(h) }, true
}
