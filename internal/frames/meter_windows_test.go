//go:build windows

package frames

import (
	"testing"
	"unsafe"
)

func TestPresentFieldsFollowPointerSize(t *testing.T) {
	wide := []byte{1, 2, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0}
	narrow := []byte{1, 2, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0}
	for _, narrowData := range []bool{false, true} {
		data := wide
		if narrowData {
			data = narrow
		}
		if chain, flags := presentFields(data, narrowData); chain != 0x201 || flags != presentTest {
			t.Fatalf("narrow %v: chain %x flags %x", narrowData, chain, flags)
		}
	}
	if _, flags := presentFields(wide[:4], false); flags != 0 {
		t.Fatal("short payload read")
	}
}

func TestLayoutsMatchWindows(t *testing.T) {
	var p traceProperties
	var e eventRecord
	var l traceLogFile
	var f enableParameters
	for name, v := range map[string][2]uintptr{
		"properties name":   {unsafe.Offsetof(p.name), 120},
		"event timestamp":   {unsafe.Offsetof(e.timeStamp), 16},
		"event id":          {unsafe.Offsetof(e.id), 40},
		"event user data":   {unsafe.Offsetof(e.userData), 96},
		"event size":        {unsafe.Sizeof(e), 112},
		"log header":        {unsafe.Offsetof(l.header), 120},
		"log callback":      {unsafe.Offsetof(l.recordCallback), 424},
		"log size":          {unsafe.Sizeof(l), 448},
		"parameters filter": {unsafe.Offsetof(f.filter), 32},
		"parameters size":   {unsafe.Sizeof(f), 48},
	} {
		if v[0] != v[1] {
			t.Errorf("%s: %d, want %d", name, v[0], v[1])
		}
	}
}
