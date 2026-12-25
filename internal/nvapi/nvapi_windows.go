//go:build windows

package nvapi

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

const (
	idInitialize     = 0x0150E828
	idUnload         = 0xD22BDD7E
	idEnumGPUs       = 0xE5AC921F
	idFullName       = 0xCEEE8E9F
	idThermalSensors = 0x65FE3AAD
	maxGPUs          = 64
	nameBytes        = 64
	sensorsVersion   = 2
	unavailable      = ^uintptr(0)
)

type Library struct {
	query *syscall.LazyProc
	entry map[uint32]uintptr
	cards []card
}

type card struct {
	handle uintptr
	name   string
	mask   uint32
}

func Open() (*Library, error) {
	dll := syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", "nvapi64.dll"))
	l := &Library{query: dll.NewProc("nvapi_QueryInterface"), entry: map[uint32]uintptr{}}
	if err := l.query.Find(); err != nil {
		return nil, err
	}
	if l.call(idInitialize) != 0 {
		return nil, errors.New("NVAPI did not start")
	}
	var handles [maxGPUs]uintptr
	var count int32
	if l.call(idEnumGPUs, uintptr(unsafe.Pointer(&handles[0])), uintptr(unsafe.Pointer(&count))) != 0 {
		l.Close()
		return nil, errors.New("NVAPI did not list the cards")
	}
	for _, h := range handles[:min(int(count), maxGPUs)] {
		var name [nameBytes]byte
		if l.call(idFullName, h, uintptr(unsafe.Pointer(&name[0]))) != 0 {
			continue
		}
		c := card{handle: h, name: cString(name[:])}
		if !reportsHotspot(c.name) {
			continue
		}
		c.mask = supportedMask(func(mask uint32) bool {
			_, ok := l.sensors(h, mask)
			return ok
		})
		if c.mask != 0 {
			l.cards = append(l.cards, c)
		}
	}
	return l, nil
}

//go:uintptrescapes
func (l *Library) call(id uint32, args ...uintptr) uintptr {
	entry, ok := l.entry[id]
	if !ok {
		entry, _, _ = l.query.Call(uintptr(id))
		l.entry[id] = entry
	}
	if entry == 0 {
		return unavailable
	}
	status, _, _ := syscall.SyscallN(entry, args...)
	return uintptr(uint32(status))
}

func (l *Library) sensors(handle uintptr, mask uint32) (sensors, bool) {
	s := sensors{mask: mask}
	s.version = uint32(unsafe.Sizeof(s)) | sensorsVersion<<16
	ok := l.call(idThermalSensors, handle, uintptr(unsafe.Pointer(&s))) == 0
	return s, ok
}

func (l *Library) Read() []Reading {
	var out []Reading
	for _, c := range l.cards {
		s, ok := l.sensors(c.handle, c.mask)
		if !ok {
			continue
		}
		if t, ok := s.hotspot(); ok {
			out = append(out, Reading{c.name, t})
		}
	}
	return out
}

func (l *Library) Close() { l.call(idUnload) }

func cString(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}
