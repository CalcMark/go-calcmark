package docfile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func write(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestWriteReplacesTheWholeFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "budget.cm")
	write(t, path, "a much longer document than the new one\n", 0o640)

	// Someone still reading the old file sees all of it: it is replaced, not
	// emptied and refilled.
	old, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()

	if err := Write(path, []byte("x = 1\n")); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "x = 1\n" {
		t.Errorf("file holds %q", got)
	}
	if runtime.GOOS != "windows" {
		buf := make([]byte, 100)
		n, _ := old.Read(buf)
		if got := string(buf[:n]); got != "a much longer document than the new one\n" {
			t.Errorf("a reader of the old file saw %q", got)
		}
		info, _ := os.Stat(path)
		if info.Mode().Perm() != 0o640 {
			t.Errorf("permissions became %v", info.Mode().Perm())
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("left files behind: %v", entries)
	}
}

func TestWriteFollowsALink(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "real.cm"), filepath.Join(dir, "link.cm")
	write(t, target, "old\n", 0o644)
	if err := os.Symlink(target, link); err != nil {
		t.Skip("no symlinks here:", err)
	}
	if err := Write(link, []byte("new\n")); err != nil {
		t.Fatal(err)
	}
	if got := read(t, target); got != "new\n" {
		t.Errorf("the linked file holds %q", got)
	}
	if info, _ := os.Lstat(link); info.Mode()&os.ModeSymlink == 0 {
		t.Error("the link was replaced by a file")
	}
}

func TestWriteRefusesAReadOnlyFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may write to anything")
	}
	path := filepath.Join(t.TempDir(), "locked.cm")
	write(t, path, "old\n", 0o444)
	if err := Write(path, []byte("new\n")); err == nil {
		t.Error("wrote to a read-only file")
	}
}

// leftBehind puts a copy in dir as an editor that is gone would.
func leftBehind(t *testing.T, dir, path, content string) {
	t.Helper()
	data, err := json.Marshal(Copy{Path: path, Content: content, SavedAt: time.Now(), PID: 0})
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, pathKey(path)+"-0.json"), string(data), 0o600)
}

func TestFindReturnsWhatAnEditorLeftBehind(t *testing.T) {
	dir := t.TempDir()
	r := NewRecovery(dir)
	if _, ok := r.Find("/w/budget.cm"); ok {
		t.Fatal("found a copy in an empty directory")
	}

	leftBehind(t, dir, "/w/budget.cm", "x = 2\n")
	c, ok := r.Find("/w/budget.cm")
	if !ok || c.Content != "x = 2\n" {
		t.Fatalf("Find = %+v, %v", c, ok)
	}
	if _, ok := r.Find("/w/other.cm"); ok {
		t.Error("found another document's copy")
	}
	if err := c.Remove(); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.Find("/w/budget.cm"); ok {
		t.Error("still there after Remove")
	}
}

func TestFindLeavesARunningEditorsCopy(t *testing.T) {
	dir := t.TempDir()
	if err := NewRecovery(dir).Keep("/w/budget.cm", "x = 2\n"); err != nil {
		t.Fatal(err)
	}
	if _, ok := NewRecovery(dir).Find("/w/budget.cm"); ok {
		t.Error("offered the copy of an editor that is still running")
	}
}

func TestRecoveryKeepsOnePrivateCopy(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "recovery")
	r := NewRecovery(dir)
	for _, k := range [][2]string{{"", "a"}, {"/w/a.cm", "ab"}, {"/w/a.cm", "abc"}} {
		if err := r.Keep(k[0], k[1]); err != nil {
			t.Fatal(err)
		}
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("%d copies, want the latest only", len(entries))
	}
	if info, _ := entries[0].Info(); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("others can read the copy: %v", info.Mode().Perm())
	}

	r.Close()
	if err := r.Keep("/w/a.cm", "late"); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Error("a copy is left after Close")
	}
}
