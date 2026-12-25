// Package docfile reads and writes documents so that no version of them is lost.
package docfile

import (
	"os"
	"path/filepath"
)

// Write puts data in the file at path. Whatever stops it half way, the file
// holds either all of the old data or all of the new.
//
// The data goes to a new file in the same directory, which then takes the old
// one's place. Where that isn't possible (a directory that can't be written to,
// a device) the file is written directly.
func Write(path string, data []byte) error {
	// Replace the file a link points at, not the link.
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}

	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		if !info.Mode().IsRegular() {
			return os.WriteFile(path, data, mode)
		}
		// Refuse what a direct write would refuse: replacing a read-only file
		// only needs permission on its directory.
		f, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			return err
		}
		f.Close()
		mode = info.Mode().Perm()
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return os.WriteFile(path, data, mode)
	}
	if err := fill(tmp, data, mode); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

// fill writes data to f, makes sure it reached the disk, and closes f.
func fill(f *os.File, data []byte, mode os.FileMode) error {
	_, err := f.Write(data)
	if err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}
