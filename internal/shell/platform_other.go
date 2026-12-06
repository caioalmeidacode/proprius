//go:build !windows

package shell

import (
	"errors"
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

func Fatal(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}

func Claim(string) bool { return true }

func StartBackground(...string) error { return errors.New("só existe no Windows") }

func SetStartup(enabled bool, args ...string) error {
	if enabled {
		return errors.New("só existe no Windows")
	}
	return nil
}
