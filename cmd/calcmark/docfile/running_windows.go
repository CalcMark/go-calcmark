package docfile

import "os"

// running reports whether a process with that id exists.
func running(pid int) bool {
	if pid <= 0 {
		return false
	}
	p, err := os.FindProcess(pid) // fails on Windows when there is no such process
	if err != nil {
		return false
	}
	p.Release()
	return true
}
