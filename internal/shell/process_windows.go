//go:build windows

package shell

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
