package hardware

import (
	"time"

	"proprius/internal/nvml"
)

const (
	nvidiaTick  = time.Second
	nvidiaRetry = 15 * time.Second
)

func runNvidia(set func([]nvml.Reading)) {
	for {
		if lib, err := nvml.Open(); err == nil {
			for {
				r, err := lib.Read()
				set(r)
				if err != nil {
					break
				}
				time.Sleep(nvidiaTick)
			}
			lib.Close()
		}
		time.Sleep(nvidiaRetry)
	}
}
