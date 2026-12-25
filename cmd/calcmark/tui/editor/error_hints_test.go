package editor

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/charmbracelet/x/ansi"
)

// terminal drives the editor the way a terminal does and reads what it shows.
type terminal struct {
	t *testing.T
	m tea.Model
}

func openTerminal(t *testing.T, source string, width, height int) *terminal {
	t.Helper()
	doc, err := document.NewDocument(source)
	if err != nil {
		t.Fatal(err)
	}
	s := &terminal{t: t, m: New(doc)}
	s.send(tea.WindowSizeMsg{Width: width, Height: height})
	return s
}

func (s *terminal) send(msgs ...tea.Msg) {
	for _, msg := range msgs {
		s.m, _ = s.m.Update(msg)
	}
}

func (s *terminal) key(codes ...rune) {
	for _, c := range codes {
		s.send(tea.KeyPressMsg{Code: c})
	}
}

// typeText types and lets the evaluation that follows a short pause run.
func (s *terminal) typeText(text string) {
	for _, r := range text {
		s.send(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	s.send(evalDebounceMsg{editBufSnapshot: s.m.(Model).editBuf})
}

// pause is the longer stop that ends a burst of typing.
func (s *terminal) pause() {
	s.send(undoGroupMsg{batchID: s.m.(Model).undoGroupID})
}

func (s *terminal) lines() []string {
	return strings.Split(ansi.Strip(s.m.(Model).View().Content), "\n")
}

func (s *terminal) text() string { return strings.Join(s.lines(), "\n") }

// lineOf returns the first row that contains want, or "".
func (s *terminal) lineOf(want string) string {
	for _, l := range s.lines() {
		if strings.Contains(l, want) {
			return l
		}
	}
	return ""
}

func (s *terminal) wants(why string, want ...string) {
	s.t.Helper()
	for _, w := range want {
		if !strings.Contains(s.text(), w) {
			s.t.Errorf("%s: %q isn't on screen:\n%s", why, w, s.text())
		}
	}
}

func (s *terminal) hides(why string, hidden ...string) {
	s.t.Helper()
	for _, h := range hidden {
		if strings.Contains(s.text(), h) {
			s.t.Errorf("%s: %q is on screen:\n%s", why, h, s.text())
		}
	}
}

const tripBudget = `flights = $640
nights = 4
food = $60 * night
total = flights + food
ratio = flights / 0
hotel = $135 * nights
`

// A name half typed is not a mistake yet.
func TestTypingIsNotFlaggedUntilItPauses(t *testing.T) {
	s := openTerminal(t, "price = $1200\n\n", 80, 24)
	s.key(tea.KeyDown)
	s.typeText("tax = pri")
	s.hides("while the completion is open", "undefined variable", "error")
	s.key(tea.KeyEscape)
	s.pause()
	s.wants("once typing pauses", `undefined variable "pri"`, "1 error")

	s.typeText("ce")
	s.hides("typing again", "undefined variable", "error")
	s.wants("the finished line", "tax", "$1,200.00")
}

func TestLeavingALineShowsItsError(t *testing.T) {
	s := openTerminal(t, "price = $1200\n\n", 80, 24)
	s.key(tea.KeyDown)
	s.typeText("tax = zzz")
	s.hides("still typing", "undefined variable")
	s.key(tea.KeyUp)
	s.wants("after moving away", `undefined variable "zzz"`, "1 error")
}

// An open call is explained, not reported as an error, however long it takes.
func TestUnfinishedCallShowsItsArgumentsOnly(t *testing.T) {
	s := openTerminal(t, "\n", 80, 24)
	s.typeText("a = compound(")
	s.pause()
	s.wants("signature", "compound(principal, rate, ")
	s.hides("no error yet", "isn't calculated", "error", "►")
}

func TestResultsShowAShortLabelAndThePanelTheWholeMessage(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	row := s.lineOf("food = ")
	if !strings.Contains(row, `undefined variable "night"`) || strings.Contains(row, "...") {
		t.Errorf("the label is cut off: %q", row)
	}
	s.key(tea.KeyDown, tea.KeyDown)
	s.wants("panel", `undefined variable "night" — did you mean "nights"?`)
}

// A line that only fails because of another one says which.
func TestBlockedLineNamesWhatItWaitsFor(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	if row := s.lineOf("total = "); !strings.Contains(row, "needs food") {
		t.Errorf("results row: %q", row)
	}
	s.key(tea.KeyDown, tea.KeyDown, tea.KeyDown)
	s.wants("panel", "food", "Fix line 3 first")
	s.hides("panel", "depends on errored variable")
}

// The status bar keeps the file name and position, and counts the root causes.
func TestStatusBarStaysWhenThereAreErrors(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.wants("on opening", "[New]", "L1:1", "2 errors", "F8")
	s.hides("on opening", "Document has errors")
}

func TestF8StepsThroughRootErrors(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	var visited []int
	for range 3 {
		s.key(tea.KeyF8)
		visited = append(visited, s.m.(Model).cursorLine+1)
	}
	if want := []int{3, 5, 3}; visited[0] != want[0] || visited[1] != want[1] || visited[2] != want[2] {
		t.Errorf("F8 went to lines %v, want %v", visited, want)
	}
	s.send(tea.KeyPressMsg{Code: tea.KeyF8, Mod: tea.ModShift})
	if got := s.m.(Model).cursorLine + 1; got != 5 {
		t.Errorf("Shift+F8 went to line %d, want 5", got)
	}
}

// Moving through a document must not make the panes jump, and nothing may
// spill over the edge, at any size.
func TestErrorsNeverChangeTheLayout(t *testing.T) {
	for _, size := range [][2]int{{60, 16}, {80, 24}, {120, 40}} {
		s := openTerminal(t, tripBudget, size[0], size[1])
		lastPaneRow := -1
		for line := range 6 {
			lines := s.lines()
			if len(lines) != size[1] {
				t.Errorf("%v line %d: %d rows", size, line+1, len(lines))
			}
			for _, l := range lines {
				if lipgloss.Width(l) > size[0] {
					t.Errorf("%v line %d: a row is %d wide: %q", size, line+1, lipgloss.Width(l), l)
				}
			}
			at := 0
			for i, l := range lines {
				if strings.Contains(l, "│") { // the divider ends where the panel starts
					at = i
				}
			}
			if lastPaneRow >= 0 && at != lastPaneRow {
				t.Errorf("%v line %d: the panel moved from row %d to %d", size, line+1, lastPaneRow, at)
			}
			lastPaneRow = at
			s.key(tea.KeyDown)
		}
	}
}

// Each completion says what it is in words, and the box lists its keys.
func TestCompletionBoxReadsClearly(t *testing.T) {
	s := openTerminal(t, "\n", 80, 24)
	s.typeText("a = av")
	s.wants("kinds and keys", "function", "phrase", "variable", "tab accept", "esc close")
	box := s.lineOf("avg(value1")
	if !strings.Contains(box, "function") || strings.Contains(box, " fn ") {
		t.Errorf("function row: %q", box)
	}
}

// underlined matches text styled with SGR 4.
var underlined = regexp.MustCompile("\x1b\\[(?:1;)?4;[0-9;]*m([^\x1b]*)")

// The part of a line an error is about is underlined in the source.
func TestErrorIsUnderlinedInTheSource(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	for l := range strings.SplitSeq(s.m.(Model).View().Content, "\n") {
		if strings.Contains(ansi.Strip(l), "food = ") {
			marked := ""
			for _, m := range underlined.FindAllStringSubmatch(l, -1) {
				marked += m[1]
			}
			if marked != "night" {
				t.Errorf("underlined %q, want night: %q", marked, l)
			}
			return
		}
	}
	t.Error("no food line")
}

// Every edit that holds an error back also starts the timer that shows it, so an
// error can't stay hidden once the edit is over.
func TestNoErrorStaysHidden(t *testing.T) {
	edits := map[string]func(*terminal) tea.Cmd{
		"typing":            func(s *terminal) tea.Cmd { return s.press(tea.KeyPressMsg{Code: 'x', Text: "x"}) },
		"backspace":         func(s *terminal) tea.Cmd { return s.press(tea.KeyPressMsg{Code: tea.KeyBackspace}) },
		"delete":            func(s *terminal) tea.Cmd { return s.press(tea.KeyPressMsg{Code: tea.KeyDelete}) },
		"delete a word":     func(s *terminal) tea.Cmd { return s.press(tea.KeyPressMsg{Code: 'w', Mod: tea.ModCtrl}) },
		"nothing to delete": func(s *terminal) tea.Cmd { s.key(tea.KeyHome); return s.press(tea.KeyPressMsg{Code: tea.KeyBackspace}) },
		"delete a selection": func(s *terminal) tea.Cmd {
			s.send(tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModShift})
			return s.press(tea.KeyPressMsg{Code: tea.KeyBackspace})
		},
		"type over selection": func(s *terminal) tea.Cmd {
			s.send(tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModShift})
			return s.press(tea.KeyPressMsg{Code: 'x', Text: "x"})
		},
		"accept a completion": func(s *terminal) tea.Cmd {
			s.key(tea.KeyEnd)
			s.typeText(" + unknown + qu")
			return s.press(tea.KeyPressMsg{Code: tea.KeyTab})
		},
	}
	for name, edit := range edits {
		t.Run(name, func(t *testing.T) {
			s := openTerminal(t, "quantity = 2\nabcd = missing + quantity\n", 100, 24)
			s.key(tea.KeyDown, tea.KeyRight, tea.KeyRight)
			s.finish(edit(s))
			if !strings.Contains(s.text(), "1 error") {
				t.Errorf("the error stays hidden:\n%s", s.text())
			}
		})
	}
}

// press sends a key and returns the command it starts.
func (s *terminal) press(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	s.m, cmd = s.m.Update(msg)
	return cmd
}

// finish waits for the timers in cmd and delivers what they send.
func (s *terminal) finish(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			s.finish(c)
		}
		return
	}
	s.send(msg)
}

// A note on a result is there to be read, so the panel shows all of it.
func TestNoteIsShownInFull(t *testing.T) {
	s := openTerminal(t, "pay = 3 days * $20/hour\n", 80, 24)
	text := strings.Join(strings.Fields(s.text()), " ")
	if !strings.Contains(text, "3 days = 72 hours") || !strings.Contains(text, "write the hours explicitly") {
		t.Errorf("the note is cut off:\n%s", s.text())
	}
}

// A line that reads many variables lists them on one row and leaves the rows
// below in place.
func TestManyReferencesKeepTheLayout(t *testing.T) {
	var source strings.Builder
	sum := "0"
	for _, n := range []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel"} {
		source.WriteString(n + "_amount = 1234567\n")
		sum += " + " + n + "_amount"
	}
	source.WriteString("all = " + sum + "\n")
	s := openTerminal(t, source.String(), 80, 24)
	s.key(slices.Repeat([]rune{tea.KeyDown}, 8)...)
	s.wants("status bar", "L9:1", "Ctrl+H help")
	if got := len(s.lines()); got != 24 {
		t.Errorf("view is %d rows, want 24", got)
	}
}

// Key hints in the status bar are whole or left out, never cut in the middle.
func TestStatusHintsAreNeverCut(t *testing.T) {
	for width := 40; width <= 100; width++ {
		s := openTerminal(t, tripBudget, width, 24)
		bar := strings.TrimRight(s.lineOf("errors (F8)"), " ")
		if bar == "" || lipgloss.Width(bar) > width {
			t.Fatalf("at %d columns: %q", width, bar)
		}
		for _, end := range []string{"(F8)", "Ctrl+Q quit", "Ctrl+H help"} {
			if strings.HasSuffix(bar, end) {
				bar = ""
			}
		}
		if bar != "" {
			t.Errorf("at %d columns the bar ends in the middle of a hint: %q", width, bar)
		}
	}
}

// The completion box is one surface: its key hints have no gaps in the background.
func TestCompletionHintsHaveOneBackground(t *testing.T) {
	s := openTerminal(t, "\n", 80, 24)
	s.typeText("a = av")
	for l := range strings.SplitSeq(s.m.(Model).View().Content, "\n") {
		if strings.Contains(ansi.Strip(l), "tab accept") && strings.Contains(l, "\x1b[m ") {
			t.Errorf("a space without a background: %q", l)
		}
	}
}
