//go:build windows

package overlay

import (
	"unsafe"

	"proprius/internal/win32"
)

const (
	attributeAccent   = 19
	accentBlurBehind  = 3
	cornerPreference  = 33
	cornerSquare      = 1
	borderColor       = 34
	borderColorHidden = 0xFFFFFFFE
)

type accentPolicy struct {
	state, flags, tint, animation uint32
}

type compositionAttribute struct {
	attribute uint32
	data      unsafe.Pointer
	size      uintptr
}

func frost(hwnd uintptr) bool {
	for attribute, value := range map[uintptr]uint32{cornerPreference: cornerSquare, borderColor: borderColorHidden} {
		win32.ProcDwmSetWindowAttribute.Call(hwnd, attribute, win32.PtrOf(&value), unsafe.Sizeof(value))
	}
	if win32.ProcSetWindowCompositionAttribute.Find() != nil {
		return false
	}
	policy := &accentPolicy{state: accentBlurBehind}
	data := &compositionAttribute{attribute: attributeAccent, data: unsafe.Pointer(policy), size: unsafe.Sizeof(*policy)}
	r, _, _ := win32.ProcSetWindowCompositionAttribute.Call(hwnd, win32.PtrOf(data))
	return r != 0
}
