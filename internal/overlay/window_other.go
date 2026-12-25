//go:build !windows

package overlay

import "errors"

func foregroundProcess() uint32 { return 0 }

func show(ready chan<- error, _ <-chan struct{}, _ func() Panel) {
	ready <- errors.New("só existe no Windows")
}
