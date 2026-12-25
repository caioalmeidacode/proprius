package hardware

import (
	"strings"
	"time"

	"proprius/internal/nvapi"
	"proprius/internal/nvml"
)

const (
	nvidiaTick  = time.Second
	nvidiaRetry = 15 * time.Second
)

type nvidiaCard struct {
	nvml.Reading
	Hotspot *float64
}

func sameCard(a, b string) bool {
	a, b = normalizeName(a), normalizeName(b)
	return a != "" && b != "" && (strings.Contains(a, b) || strings.Contains(b, a))
}

func withHotspots(cards []nvml.Reading, spots []nvapi.Reading) []nvidiaCard {
	out := make([]nvidiaCard, 0, len(cards))
	used := make([]bool, len(spots))
	for _, c := range cards {
		card := nvidiaCard{Reading: c}
		for i, s := range spots {
			if !used[i] && sameCard(c.Name, s.Name) {
				used[i] = true
				card.Hotspot = ptr(round1(s.Hotspot))
				break
			}
		}
		out = append(out, card)
	}
	return out
}

func runNvidia(set func([]nvidiaCard)) {
	for {
		if lib, err := nvml.Open(); err == nil {
			spots, spotErr := nvapi.Open()
			for {
				cards, err := lib.Read()
				var hot []nvapi.Reading
				if spotErr == nil {
					hot = spots.Read()
				}
				set(withHotspots(cards, hot))
				if err != nil {
					break
				}
				time.Sleep(nvidiaTick)
			}
			if spotErr == nil {
				spots.Close()
			}
			lib.Close()
		}
		time.Sleep(nvidiaRetry)
	}
}
