//go:build !windows

package fullscreen

import "errors"

func OptimizationsOff(string) bool { return false }

func RestoreOptimizations(string) error { return errors.New("only exists on Windows") }
