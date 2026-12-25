//go:build !windows

package docfile

import (
	"errors"
	"syscall"
)

// running reports whether a process with that id exists.
func running(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
