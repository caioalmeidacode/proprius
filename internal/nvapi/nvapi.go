package nvapi

import "strings"

const (
	sensorCount   = 32
	hotspotIndex  = 1
	sensorDivisor = 256
	maxCelsius    = 150
)

type Reading struct {
	Name    string
	Hotspot float64
}

type sensors struct {
	version      uint32
	mask         uint32
	reserved     [8]int32
	temperatures [sensorCount]int32
}

func reportsHotspot(name string) bool {
	return !strings.Contains(name, "RTX 50")
}

func (s sensors) hotspot() (float64, bool) {
	t := float64(s.temperatures[hotspotIndex]) / sensorDivisor
	return t, t > 0 && t < maxCelsius
}

func supportedMask(accepted func(mask uint32) bool) uint32 {
	var mask uint32
	for bit := 0; bit < sensorCount; bit++ {
		if !accepted(1 << bit) {
			break
		}
		mask |= 1 << bit
	}
	return mask
}
