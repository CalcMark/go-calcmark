package docfile

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Copy is a recovery copy: a document's unsaved text.
type Copy struct {
	Path    string    `json:"path"` // Absolute path of the document, empty for one never saved
	Content string    `json:"content"`
	SavedAt time.Time `json:"saved_at"`
	PID     int       `json:"pid"` // The editor that wrote it
	file    string
}

// File is where the copy is.
func (c Copy) File() string { return c.file }

// Remove deletes the copy.
func (c Copy) Remove() error { return os.Remove(c.file) }

// Recovery keeps a copy of one editor's unsaved text in a private directory.
// It is safe for concurrent use.
type Recovery struct {
	dir string

	mu     sync.Mutex
	last   Copy // What the copy on disk holds, file "" if there is none
	closed bool
}

// RecoveryDir is where recovery copies live: $XDG_STATE_HOME/calcmark/recovery,
// by default ~/.local/state/calcmark/recovery.
func RecoveryDir() (string, error) {
	base := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(base, "calcmark", "recovery"), nil
}

// NewRecovery keeps its copy in dir, which is created when first needed.
func NewRecovery(dir string) *Recovery { return &Recovery{dir: dir} }

// Keep replaces the copy with content, the unsaved text of the document at path.
func (r *Recovery) Keep(path, content string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.last.file != "" && r.last.Path == path && r.last.Content == content {
		return nil
	}
	c := Copy{Path: path, Content: content, SavedAt: time.Now(), PID: os.Getpid()}
	c.file = filepath.Join(r.dir, fmt.Sprintf("%s-%d.json", pathKey(path), c.PID))
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(r.dir, 0o700); err != nil {
		return err
	}
	// The copy may hold private figures: create it readable by its owner only.
	f, err := os.OpenFile(c.file, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	f.Close()
	if err := Write(c.file, data); err != nil {
		return err
	}
	if r.last.file != "" && r.last.file != c.file {
		os.Remove(r.last.file)
	}
	r.last = c
	return nil
}

// Clear removes the copy, once the document is saved.
func (r *Recovery) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.last.file != "" {
		os.Remove(r.last.file)
		r.last = Copy{}
	}
}

// Close removes the copy and keeps no more of them.
func (r *Recovery) Close() {
	r.Clear()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
}

// Find returns the newest copy for the document at path that an editor left
// behind. Copies of editors still running are theirs to keep.
func (r *Recovery) Find(path string) (Copy, bool) {
	files, _ := filepath.Glob(filepath.Join(r.dir, pathKey(path)+"-*.json"))
	var newest Copy
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var c Copy
		if json.Unmarshal(data, &c) != nil || c.Path != path || running(c.PID) {
			continue
		}
		if c.SavedAt.After(newest.SavedAt) {
			newest = c
			newest.file = file
		}
	}
	return newest, newest.file != ""
}

// pathKey names the copies of the document at path.
func pathKey(path string) string {
	if path == "" {
		return "untitled"
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(path)))[:16]
}
