package editor

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// The status bar and the whole cursor line must stay on screen when that line
// wraps at the bottom of the window.
func TestView_KeepsStatusBarWhenCursorLineWraps(t *testing.T) {
	source := strings.Repeat("x = 1\n", 40) + strings.Repeat("some long prose ", 8) + "the end"
	for _, mode := range []PreviewMode{PreviewMinimal, PreviewFull, PreviewRendered} {
		m := openEditor(t, source, 80, 24)
		m.previewMode = mode
		for range 45 {
			m = send(m, press(tea.KeyDown))
		}
		view := ansi.Strip(m.View().Content)
		if got := lipgloss.Height(view); got != 24 {
			t.Errorf("mode %v: view is %d rows, want 24", mode, got)
		}
		for _, want := range []string{"the end", "Ctrl+Q quit"} {
			if !strings.Contains(view, want) {
				t.Errorf("mode %v: %q is off screen", mode, want)
			}
		}
	}
}

// A style ends where its span ends: text after a link is not underlined.
func TestSideBySide_StylesDoNotLeak(t *testing.T) {
	for _, reset := range []string{"\x1b[0m", "\x1b[m"} {
		bg := lipgloss.Color("#101010")
		row := NewSideBySide(2, 20, bg, bg).Render("", "\x1b[4mlink"+reset+" plain")
		span := row[strings.Index(row, "link"):strings.Index(row, " plain")]
		if !strings.Contains(span, reset) {
			t.Errorf("underline runs on after %q: %q", "link", row)
		}
		if !strings.HasSuffix(span, "48;2;16;16;16m") {
			t.Errorf("the pane background is lost after %q: %q", "link", row)
		}
	}
}

// A popup over a clickable link covers only its own columns.
func TestOverlay_OverALink(t *testing.T) {
	base := "see " + ansi.SetHyperlink("https://example.com/matrix") + "the docs" + ansi.ResetHyperlink() + " for more"
	if got := ansi.Strip(overlayStringAt(base, "[pop]", 6)); got != "see th[pop]s for more" {
		t.Errorf("overlay shows %q", got)
	}
}

// Both spellings of the reset code keep the background.
func TestMaintainBackground_ShortReset(t *testing.T) {
	bg := lipgloss.Color("#101010")
	for _, got := range []string{
		maintainBackground("a\x1b[mb", bg),
		replaceBackground("a\x1b[mb", bg, bg),
	} {
		if !strings.Contains(got, "\x1b[m\x1b[48;2;16;16;16mb") {
			t.Errorf("background is lost after the reset: %q", got)
		}
	}
}
