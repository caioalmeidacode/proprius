package nvapi

import (
	"testing"
	"unsafe"
)

func TestSensorLayout(t *testing.T) {
	if size := unsafe.Sizeof(sensors{}); size != 168 {
		t.Fatalf("size %d", size)
	}
}

func TestHotspot(t *testing.T) {
	var s sensors
	if _, ok := s.hotspot(); ok {
		t.Fatal("empty sensor accepted")
	}
	s.temperatures[hotspotIndex] = 85*sensorDivisor + 128
	if v, ok := s.hotspot(); !ok || v != 85.5 {
		t.Fatalf("%v %v", v, ok)
	}
	if !reportsHotspot("NVIDIA GeForce RTX 2060") || reportsHotspot("NVIDIA GeForce RTX 5070") {
		t.Fatal("cards")
	}
}

func TestSupportedMask(t *testing.T) {
	if m := supportedMask(func(m uint32) bool { return m < 1<<10 }); m != 1<<10-1 {
		t.Fatalf("%x", m)
	}
	if m := supportedMask(func(uint32) bool { return false }); m != 0 {
		t.Fatalf("%x", m)
	}
}
