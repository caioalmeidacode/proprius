//go:build !windows

package legacy

func fanRunning() bool { return false }

func deleteTask() error { return nil }
