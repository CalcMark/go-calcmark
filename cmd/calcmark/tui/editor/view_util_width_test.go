package editor

import (
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/components"
)

// The shortcuts for measuring, padding and coloring a line must give the same
// bytes as the libraries they stand in for.
func TestLineShortcutsMatchLibraries(t *testing.T) {
	bg := color.RGBA{R: 30, G: 40, B: 50, A: 255}
	styled := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#ff8800")).Background(bg)
	for _, line := range []string{
		"", " ", "plain text", "tab\there", "日本語 = 5", "naïve café", "👩‍👩‍👧 family", "a → b", "bell\a",
		styled.Render("price"), styled.Render("price → 日本"), "\x1b[m\x1b[0m", "\x1b[38:2:1:2:3mx\x1b[m",
		"\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\", "\x1b[2Jcleared", "cut \x1b[38;2", "cut \x1b", "del\x7f",
	} {
		if got, want := lineWidth(line), lipgloss.Width(line); got != want {
			t.Errorf("lineWidth(%q) = %d, lipgloss says %d", line, got, want)
		}
		seq := "<bg>"
		want := seq + strings.NewReplacer("\x1b[0m", "\x1b[0m"+seq, "\x1b[m", "\x1b[m"+seq).Replace(line)
		if got := keepAfterResets(line, seq); got != want {
			t.Errorf("keepAfterResets(%q) = %q, want %q", line, got, want)
		}
	}
	for _, c := range []color.Color{bg, lipgloss.Color("4"), lipgloss.Color("200"), lipgloss.Color("#123456"), lipgloss.NoColor{}} {
		want := lipgloss.NewStyle().Background(c).Render("   ")
		if _, ok := c.(lipgloss.NoColor); ok {
			want = "   "
		}
		if got := components.StyledPadding(3, c); got != want {
			t.Errorf("StyledPadding(3, %#v) = %q, want %q", c, got, want)
		}
	}
}
