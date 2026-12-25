package editor

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
)

var ctrlS = tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}

// openOnDisk writes content to a file and opens it.
func openOnDisk(t *testing.T, content string) (*terminal, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "budget.cm")
	writeDisk(t, path, content)
	s := openTerminal(t, "", 80, 24)
	m := s.m.(Model)
	m.openFile(path)
	s.m = m
	return s, path
}

func writeDisk(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func wantDisk(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("the file holds %q, want %q", got, want)
	}
}

func TestSaveDoesNotOverwriteAnOutsideChange(t *testing.T) {
	s, path := openOnDisk(t, "nights = 4\n")
	s.typeText("a")
	writeDisk(t, path, "nights = 7\n")
	s.send(ctrlS)
	wantDisk(t, path, "nights = 7\n")
}

func TestSaveAsDoesNotOverwriteAnotherDocument(t *testing.T) {
	s, path := openOnDisk(t, "nights = 4\n")
	other := filepath.Join(filepath.Dir(path), "other.cm")
	writeDisk(t, other, "rent = $900\n")
	m := s.m.(Model)
	m.saveFile(other)
	wantDisk(t, other, "rent = $900\n")
}
