//go:build !windows

package computer

import (
	"errors"
	"os"
)

var errUnsupported = errors.New("renaming the computer only works on Windows")

func Current() Name {
	h, _ := os.Hostname()
	return Name{Current: h}
}

func Rename(s string) (Name, error) {
	if _, err := Validate(s); err != nil {
		return Name{}, err
	}
	return Name{}, errUnsupported
}

func Restart() error { return errUnsupported }
