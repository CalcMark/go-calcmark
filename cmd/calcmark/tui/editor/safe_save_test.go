package editor

import (
	"encoding/json"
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

// look runs one look at the disk, as the timer does every second.
func (s *terminal) look() {
	s.t.Helper()
	next, cmd := s.m.Update(diskTickMsg{})
	s.m = next
	s.send(cmd())
}

func (s *terminal) source() string {
	m := s.m.(Model)
	return m.getDocumentContent()
}

func (s *terminal) letters(keys ...string) {
	for _, k := range keys {
		s.send(tea.KeyPressMsg{Code: []rune(k)[0], Text: k})
	}
}

func TestSavingAConflictAsksWhichVersionToKeep(t *testing.T) {
	conflict := func(t *testing.T) (*terminal, string) {
		s, path := openOnDisk(t, "nights = 4\n")
		s.typeText("a")
		writeDisk(t, path, "nights = 7\n")
		s.send(ctrlS)
		s.wants("two versions", "budget.cm changed on disk", "keep mine", "take theirs")
		return s, path
	}

	t.Run("mine", func(t *testing.T) {
		s, path := conflict(t)
		s.letters("m")
		wantDisk(t, path, "anights = 4\n")
		s.wants("saved", "Saved: budget.cm")
	})
	t.Run("theirs, and undo brings mine back", func(t *testing.T) {
		s, path := conflict(t)
		s.letters("t")
		wantDisk(t, path, "nights = 7\n")
		if got := s.source(); got != "nights = 7\n" {
			t.Errorf("the editor shows %q", got)
		}
		s.hides("nothing to save", "[+]")
		s.send(tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl})
		if got := s.source(); got != "anights = 4\n" {
			t.Errorf("undo gave %q", got)
		}
	})
	t.Run("later", func(t *testing.T) {
		s, path := conflict(t)
		s.key(tea.KeyEscape)
		wantDisk(t, path, "nights = 7\n")
		if got := s.source(); got != "anights = 4\n" {
			t.Errorf("the editor shows %q", got)
		}
	})
	t.Run("while quitting", func(t *testing.T) {
		s, path := openOnDisk(t, "nights = 4\n")
		s.typeText("a")
		writeDisk(t, path, "nights = 7\n")
		s.send(tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl})
		s.letters("y")
		if s.m.(Model).Quitting() {
			t.Fatal("quit before the question was answered")
		}
		s.letters("m")
		wantDisk(t, path, "anights = 4\n")
		if !s.m.(Model).Quitting() {
			t.Error("didn't go on to quit")
		}
	})
}

func TestSaveAsAsksBeforeReplacingAFile(t *testing.T) {
	s, path := openOnDisk(t, "nights = 4\n")
	other := filepath.Join(filepath.Dir(path), "other.cm")
	writeDisk(t, other, "rent = $900\n")
	m := s.m.(Model)
	m.saveFile(other)
	s.m = m
	s.wants("a file is in the way", "other.cm already exists")
	s.letters("r")
	wantDisk(t, other, "nights = 4\n")
	if got := s.m.(Model).filepath; got != other {
		t.Errorf("now editing %q", got)
	}
}

func TestOutsideChangeShowsWithoutUnsavedEdits(t *testing.T) {
	s, path := openOnDisk(t, "nights = 4\nrate = $100\ntotal = nights * rate\n")
	s.key(tea.KeyDown, tea.KeyDown, tea.KeyRight)
	writeDisk(t, path, "nights = 7\nrate = $100\ntotal = nights * rate\n")
	s.look()
	s.wants("the new results", "$700.00", "Reloaded: budget.cm")
	if m := s.m.(Model); m.cursorLine != 2 || m.cursorCol != 1 {
		t.Errorf("the cursor moved to %d:%d", m.cursorLine, m.cursorCol)
	}

	// The next edit goes to the new text, and saves without a question.
	s.typeText("x")
	s.send(ctrlS)
	wantDisk(t, path, "nights = 7\nrate = $100\ntxotal = nights * rate\n")
}

func TestOutsideChangeLeavesUnsavedEditsAlone(t *testing.T) {
	s, path := openOnDisk(t, "nights = 4\n")
	s.typeText("a")
	writeDisk(t, path, "nights = 7\n")
	s.look()
	if got := s.source(); got != "anights = 4\n" {
		t.Errorf("the editor shows %q", got)
	}
	s.wants("a notice", "budget.cm changed on disk")
	s.key(tea.KeyRight)
	s.look()
	s.hides("told only once", "Saving asks")
	s.wants("the status bar keeps it", "[+] changed on disk")
}

func TestOutsideChangeWaitsForAnOpenDialog(t *testing.T) {
	s, path := openOnDisk(t, "nights = 4\n")
	s.key(tea.KeyF1)
	writeDisk(t, path, "nights = 7\n")
	s.look()
	if got := s.source(); got != "nights = 4\n" {
		t.Errorf("changed under the dialog: %q", got)
	}
	s.key(tea.KeyEscape)
	s.look()
	if got := s.source(); got != "nights = 7\n" {
		t.Errorf("never reloaded: %q", got)
	}
}

func TestOutsideChangeThatIsNotTextIsIgnored(t *testing.T) {
	s, path := openOnDisk(t, "nights = 4\n")
	writeDisk(t, path, "\x89PNG\x00\x00")
	s.look()
	s.wants("why", "can't be read")
	if got := s.source(); got != "nights = 4\n" {
		t.Errorf("the editor shows %q", got)
	}
}

// crash leaves an editor as a lost connection does: its copy stays, marked as
// written by a process that is gone.
func crash(t *testing.T, dir string) {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	if len(files) != 1 {
		t.Fatalf("%d recovery copies, want 1", len(files))
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	var c map[string]any
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	c["pid"] = 0
	data, _ = json.Marshal(c)
	writeDisk(t, files[0], string(data))
}

func reopen(t *testing.T, path, dir string) *terminal {
	t.Helper()
	s := openTerminal(t, "", 80, 24)
	m := s.m.(Model)
	if path != "" {
		m.openFile(path)
	}
	m.statusMsg = ""
	m.EnableRecovery(dir)
	s.m = m
	return s
}

func TestUnsavedTextSurvivesACrash(t *testing.T) {
	dir := t.TempDir()
	_, path := openOnDisk(t, "nights = 4\n")
	s := reopen(t, path, dir)
	s.letters("a", "b") // not evaluated yet
	s.look()
	crash(t, dir)

	s = reopen(t, path, dir)
	s.wants("an offer", "Unsaved text found", "budget.cm", "restore it")
	s.letters("r")
	if got := s.source(); got != "abnights = 4\n" {
		t.Errorf("restored %q", got)
	}
	s.wants("still to be saved", "Restored")
	wantDisk(t, path, "nights = 4\n")
	s.send(ctrlS)
	wantDisk(t, path, "abnights = 4\n")
	if files, _ := filepath.Glob(filepath.Join(dir, "*")); len(files) != 0 {
		t.Errorf("copies left after saving: %v", files)
	}
}

func TestUnsavedTextOfANewDocumentSurvivesACrash(t *testing.T) {
	dir := t.TempDir()
	s := reopen(t, "", dir)
	s.typeText("x = 1")
	s.look()
	crash(t, dir)

	s = reopen(t, "", dir)
	s.wants("an offer", "Unsaved text found", "a new document")
	s.letters("d")
	s.hides("gone", "Unsaved text found")
	if files, _ := filepath.Glob(filepath.Join(dir, "*")); len(files) != 0 {
		t.Errorf("kept what was thrown away: %v", files)
	}
}

func TestNoCopyIsLeftAfterQuitting(t *testing.T) {
	dir := t.TempDir()
	s := reopen(t, "", dir)
	s.typeText("x = 1")
	s.look()
	s.send(tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl})
	s.letters("n")
	if !s.m.(Model).Quitting() {
		t.Fatal("still running")
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "*")); len(files) != 0 {
		t.Errorf("left %v", files)
	}
}

func TestAQuestionFitsANarrowTerminal(t *testing.T) {
	s, path := openOnDisk(t, "nights = 4\n")
	s.send(tea.WindowSizeMsg{Width: 40, Height: 16})
	s.typeText("a")
	writeDisk(t, path, "nights = 7\n")
	s.send(ctrlS)
	for _, l := range s.lines() {
		if w := len([]rune(l)); w > 40 {
			t.Errorf("%d columns: %q", w, l)
		}
	}
}
