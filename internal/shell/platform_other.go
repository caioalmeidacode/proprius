//go:build !windows

package shell

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

func OpenWindow(root, url string) {
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	exec.Command(opener, url).Start()
}

func WindowOpen() bool { return false }

func Fatal(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}
