//go:build !windows

package overlay

import "errors"

func foregroundProcess() uint32 { return 0 }

func processPath(uint32) string { return "" }

func show(ready chan<- error, _ <-chan struct{}, _ func(covered bool) Panel) {
	ready <- errors.New("only exists on Windows")
}
