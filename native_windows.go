//go:build windows

package main

import (
	"fmt"
	"math/bits"
	"sort"
	"strings"
	"sync"
	"unsafe"
)

const (
	kmtAdapterRegistryInfo = 8
	kmtSegmentSize         = 3
	kmtAdapterType         = 15
	kmtNodePerfData        = 61
	kmtAdapterPerfData     = 62
	kmtAdapterPerfDataCaps = 63
)

type kmtAdapter struct {
	handle     uint32
	luid       string
	integrated bool
}

var (
	adaptersOnce sync.Once
	openAdapters []kmtAdapter
)

func adapters() []kmtAdapter {
	adaptersOnce.Do(func() { openAdapters = enumAdapters() })
	return openAdapters
}

func kmtQuery(h uint32, typ uint32, buf []byte) bool {
	q := struct {
		adapter uint32
		typ     uint32
		data    uintptr
		size    uint32
		_       uint32
	}{h, typ, uintptr(unsafe.Pointer(&buf[0])), uint32(len(buf)), 0}
	r, _, _ := procD3DKMTQueryAdapterInfo.Call(ptrOf(&q))
	return r == 0
}

func enumAdapters() []kmtAdapter {
	var req struct {
		count    uint32
		_        uint32
		adapters uintptr
	}
	if r, _, _ := procD3DKMTEnumAdapters2.Call(ptrOf(&req)); r != 0 || req.count == 0 {
		return nil
	}
	buf := make([]byte, 20*int(req.count))
	req.adapters = uintptr(unsafe.Pointer(&buf[0]))
	if r, _, _ := procD3DKMTEnumAdapters2.Call(ptrOf(&req)); r != 0 {
		return nil
	}
	var out []kmtAdapter
	for i := 0; i < int(req.count); i++ {
		e := buf[i*20:]
		a := kmtAdapter{handle: le32(e, 0), luid: fmt.Sprintf("luid_0x%08X_0x%08X", le32(e, 8), le32(e, 4))}
		t := make([]byte, 8)
		if kmtQuery(a.handle, kmtAdapterType, t) {
			flags := le32(t, 0)
			if flags&4 != 0 || flags&1 == 0 {
				continue
			}
			a.integrated = flags&(1<<5) != 0
		}
		out = append(out, a)
	}
	return out
}

func adapterDetails(a kmtAdapter) Adapter {
	ad := Adapter{LUID: a.luid}
	reg := make([]byte, 2080)
	if kmtQuery(a.handle, kmtAdapterRegistryInfo, reg) {
		ad.Name = strings.TrimSpace(utf16At(reg, 0, 260))
	}
	seg := make([]byte, 24)
	if kmtQuery(a.handle, kmtSegmentSize, seg) {
		ad.Dedicated = le64(seg, 0)
		ad.Shared = le64(seg, 16)
	}
	caps := make([]byte, 40)
	if kmtQuery(a.handle, kmtAdapterPerfDataCaps, caps) {
		ad.MaxFanRPM = le32(caps, 24)
		ad.TempMax = float64(le32(caps, 28)) / 10
	}
	if a.integrated && ad.Dedicated > 512<<20 {
		ad.Dedicated = 0
	}
	return ad
}

type gpuPerf struct {
	temp, fan, power, memMHz, coreMHz float64
}

func adapterPerf(h uint32) gpuPerf {
	var p gpuPerf
	b := make([]byte, 64)
	if kmtQuery(h, kmtAdapterPerfData, b) {
		p.memMHz = float64(le64(b, 8)) / 1e6
		p.fan = float64(le32(b, 48))
		p.power = float64(le32(b, 52)) / 10
		p.temp = float64(le32(b, 56)) / 10
	}
	for node := uint32(0); node < 8; node++ {
		n := make([]byte, 56)
		n[0] = byte(node)
		if !kmtQuery(h, kmtNodePerfData, n) {
			break
		}
		if f := float64(le64(n, 8)) / 1e6; f > p.coreMHz {
			p.coreMHz = f
		}
	}
	return p
}

func topology() Topology {
	var size uint32
	procGetLogicalProcessorInformationEx.Call(0xFFFF, 0, ptrOf(&size))
	if size == 0 {
		return Topology{}
	}
	buf := make([]byte, size)
	if r, _, _ := procGetLogicalProcessorInformationEx.Call(0xFFFF, uintptr(unsafe.Pointer(&buf[0])), ptrOf(&size)); r == 0 {
		return Topology{}
	}
	var t Topology
	classes := map[byte]int{}
	type cacheKey struct {
		level int
		kind  string
		size  uint64
	}
	caches := map[cacheKey]*Cache{}
	for off := 0; off+8 <= int(size); {
		rel, n := le32(buf, off), int(le32(buf, off+4))
		if n == 0 {
			break
		}
		switch rel {
		case 0:
			t.Cores++
			classes[buf[off+9]]++
			if off+40 <= int(size) {
				t.Threads += bits.OnesCount64(le64(buf, off+32))
			}
		case 2:
			kind := [...]string{"Unificado", "Instruções", "Dados", "Trace"}[min(le32(buf, off+16), 3)]
			k := cacheKey{int(buf[off+8]), kind, uint64(le32(buf, off+12))}
			c := caches[k]
			if c == nil {
				c = &Cache{Level: k.level, Kind: kind, Size: k.size, Ways: int(buf[off+9]), Line: int(uint16(buf[off+10]) | uint16(buf[off+11])<<8)}
				caches[k] = c
			}
			c.Count++
		}
		off += n
	}
	if len(classes) > 1 {
		maxClass := byte(0)
		for c := range classes {
			if c > maxClass {
				maxClass = c
			}
		}
		t.PCores = classes[maxClass]
		t.ECores = t.Cores - t.PCores
	}
	for _, c := range caches {
		t.Caches = append(t.Caches, *c)
	}
	sort.Slice(t.Caches, func(i, j int) bool {
		a, b := t.Caches[i], t.Caches[j]
		if a.Level != b.Level {
			return a.Level < b.Level
		}
		if a.Kind != b.Kind {
			return a.Kind == "Dados"
		}
		return a.Size > b.Size
	})
	return t
}

func baseMHz() int {
	var v, size uint32 = 0, 4
	r, _, _ := procRegGetValueW.Call(hkeyLocalMachine, ptrOf(utf16Ptr(`HARDWARE\DESCRIPTION\System\CentralProcessor\0`)), ptrOf(utf16Ptr("~MHz")), rrfRtRegDword, 0, ptrOf(&v), ptrOf(&size))
	if r != 0 {
		return 0
	}
	return int(v)
}

func displays() []Display {
	var out []Display
	for i := uintptr(0); ; i++ {
		ad := make([]byte, 840)
		ad[0] = 0x48
		ad[1] = 0x03
		if r, _, _ := procEnumDisplayDevicesW.Call(0, i, uintptr(unsafe.Pointer(&ad[0])), 0); r == 0 {
			break
		}
		state := le32(ad, 324)
		if state&1 == 0 {
			continue
		}
		device := utf16At(ad, 4, 32)
		d := Display{Device: device, Adapter: utf16At(ad, 68, 128), Primary: state&4 != 0}
		dm := make([]byte, 220)
		dm[68] = 220
		if r, _, _ := procEnumDisplaySettingsW.Call(ptrOf(utf16Ptr(device)), 0xFFFFFFFF, uintptr(unsafe.Pointer(&dm[0]))); r != 0 {
			d.Bits, d.Width, d.Height, d.Refresh = int(le32(dm, 168)), int(le32(dm, 172)), int(le32(dm, 176)), int(le32(dm, 184))
		}
		mon := make([]byte, 840)
		mon[0] = 0x48
		mon[1] = 0x03
		if r, _, _ := procEnumDisplayDevicesW.Call(ptrOf(utf16Ptr(device)), 0, uintptr(unsafe.Pointer(&mon[0])), 0); r != 0 {
			d.HWID = hwidOf(utf16At(mon, 328, 128))
		}
		out = append(out, d)
	}
	return out
}

func totalMemory() uint64 {
	m := memoryStatus()
	return m.total
}

func collectNative() nativeInventory {
	procSetProcessDpiAwarenessContext.Call(^uintptr(3))
	n := nativeInventory{Admin: isAdmin(), CPUID: readCPUID(), Topology: topology(), BaseMHz: baseMHz(), TotalMemory: totalMemory(), Displays: displays()}
	for _, a := range adapters() {
		n.Adapters = append(n.Adapters, adapterDetails(a))
	}
	return n
}
