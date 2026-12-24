package editor

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/components"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/geometry"
	"github.com/charmbracelet/x/ansi"
)

// lineWidth is the number of columns one line takes on screen. Plain ASCII with
// color sequences, which is most of what the editor draws, is counted directly;
// anything else goes through the full Unicode measurement.
func lineWidth(line string) int {
	width := 0
	for i := 0; i < len(line); i++ {
		switch c := line[i]; {
		case c >= ' ' && c < 0x7f:
			width++
		case c == '\x1b' && i+1 < len(line) && line[i+1] == '[':
			i += 2
			for i < len(line) && (line[i] >= '0' && line[i] <= '9' || line[i] == ';' || line[i] == ':') {
				i++
			}
			if i >= len(line) || line[i] != 'm' {
				return lipgloss.Width(line)
			}
		default:
			return lipgloss.Width(line)
		}
	}
	return width
}

// padToWidth pads a string to exactly width visual columns (no truncation).
// Uses lipgloss.Width for correct unicode handling.
// Pads with styled spaces using the given background color to prevent terminal bleed-through.
func padToWidth(s string, width int, bg color.Color) string {
	visualWidth := lineWidth(s)
	if visualWidth >= width {
		return s
	}
	padding := width - visualWidth
	// Use centralized StyledPadding utility
	return s + components.StyledPadding(padding, bg)
}

// ensureFullWidth ensures a complete line (with all components) is exactly the target width.
// This should be called on the FINAL assembled line, not on individual components.
func ensureFullWidth(line string, width int, bg color.Color) string {
	currentWidth := lineWidth(line)
	if currentWidth >= width {
		return line
	}
	padding := width - currentWidth
	// Use centralized StyledPadding utility
	return line + components.StyledPadding(padding, bg)
}

// colorToANSIBgParams returns the "48;2;R;G;B" parameter substring for a color.
// This matches both standalone sequences (\x1b[48;2;R;G;Bm) and combined sequences
// where bg params are embedded (\x1b[38;2;...;48;2;R;G;Bm).
func colorToANSIBgParams(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("48;2;%d;%d;%d", r>>8, g>>8, b>>8)
}

// maintainBackground keeps a background color through the resets inside a styled line.
// A reset between two spans clears every attribute, the background included, so the
// background is set again after each one. Resets come in two spellings.
func maintainBackground(line string, bg color.Color) string {
	return keepAfterResets(line, ansi.Style{}.BackgroundColor(bg).String())
}

// keepAfterResets writes seq at the start of line and again after every reset in it.
func keepAfterResets(line, seq string) string {
	var b strings.Builder
	b.Grow(len(line) + 8*len(seq))
	b.WriteString(seq)
	for {
		i := strings.Index(line, "\x1b[")
		if i < 0 {
			break
		}
		end := i + len("\x1b[")
		b.WriteString(line[:end])
		line = line[end:]
		for _, reset := range []string{"m", "0m"} {
			if strings.HasPrefix(line, reset) {
				b.WriteString(reset)
				b.WriteString(seq)
				line = line[len(reset):]
				break
			}
		}
	}
	b.WriteString(line)
	return b.String()
}

// replaceBackground swaps all occurrences of oldBg with newBg in glamour-rendered ANSI output,
// and also maintains newBg through resets. This is needed for cursor line highlighting where
// glamour has baked the preview pane background into every styled span.
//
// Glamour combines fg+bg into single SGR sequences like \x1b[38;2;R;G;B;48;2;R;G;Bm.
// We replace the "48;2;R;G;B" parameter substring within any SGR sequence, handling both
// standalone and combined forms.
func replaceBackground(line string, oldBg, newBg color.Color) string {
	oldParams := colorToANSIBgParams(oldBg)
	newParams := colorToANSIBgParams(newBg)
	// Replace old bg params with new bg params inside any SGR sequence.
	// This handles both standalone \x1b[48;2;R;G;Bm and combined \x1b[38;...;48;2;R;G;Bm.
	return maintainBackground(strings.ReplaceAll(line, oldParams, newParams), newBg)
}

// ensureLinesAreFullWidth ensures every line in a multi-line string is exactly the target width.
func ensureLinesAreFullWidth(content string, width int, bg color.Color) string {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		lines[i] = ensureFullWidth(line, width, bg)
	}
	return strings.Join(lines, "\n")
}

// overlayPadLine pads content to exactly targetWidth visual columns and applies
// a background style. Used by all modal overlays (help, export, command menu,
// file picker) to ensure consistent line widths inside bordered panels.
//
// Handles ANSI escape codes correctly:
//   - Uses lipgloss.Width() to measure visual width (ignores escape sequences)
//   - Sets the background again after each reset inside the content
//   - Wraps content + padding together so background covers the full width
func overlayPadLine(content string, targetWidth int, bg color.Color) string {
	visualWidth := lipgloss.Width(content)
	if visualWidth < targetWidth {
		content += strings.Repeat(" ", targetWidth-visualWidth)
	}

	return maintainBackground(content, bg) + "\x1b[0m"
}

// wrapStyledLine wraps a line containing ANSI escape codes using visual width.
// This is needed for styled content where len(string) != visual width.
//
// ANSI escape codes are preserved across wrap boundaries: each continuation
// line is prepended with the accumulated ANSI state (non-reset codes) from
// prior segments, matching the overlayStringAt pattern for state tracking.
func wrapStyledLine(line string, maxWidth int) []string {
	if maxWidth <= 0 {
		return []string{line}
	}

	visualWidth := lineWidth(line)
	if visualWidth <= maxWidth {
		return []string{line}
	}

	// Determine wrap points from plain text.
	plainText := stripANSI(line)
	wrappedPlain := geometry.WrapText(plainText, maxWidth)
	if len(wrappedPlain) <= 1 {
		return []string{line}
	}

	// Walk the styled string rune-by-rune, splitting at the same boundaries
	// that WrapText computed. Track ANSI state so each continuation line
	// inherits the active foreground/background codes.
	styledRunes := []rune(line)
	styledIdx := 0

	// ansiState accumulates non-reset ANSI codes; cleared on reset.
	var ansiState []rune

	result := make([]string, 0, len(wrappedPlain))

	for _, segment := range wrappedPlain {
		segmentRunes := []rune(segment)
		var buf strings.Builder

		// Replay accumulated ANSI state on continuation lines.
		if len(result) > 0 && len(ansiState) > 0 {
			buf.WriteString(string(ansiState))
		}

		// Consume styled runes matching this plain-text segment.
		plainIdx := 0
		for styledIdx < len(styledRunes) && plainIdx < len(segmentRunes) {
			r := styledRunes[styledIdx]

			if r == '\x1b' {
				// Collect the full ANSI escape sequence.
				esc := collectEscape(styledRunes, &styledIdx)
				buf.WriteString(string(esc))
				trackANSIState(&ansiState, esc)
			} else {
				buf.WriteRune(r)
				plainIdx++
				styledIdx++
			}
		}

		// Consume trailing ANSI codes between segments (e.g., reset after
		// the last visible char before the wrap boundary).
		for styledIdx < len(styledRunes) && styledRunes[styledIdx] == '\x1b' {
			esc := collectEscape(styledRunes, &styledIdx)
			buf.WriteString(string(esc))
			trackANSIState(&ansiState, esc)
		}

		result = append(result, buf.String())
	}

	return result
}

// collectEscape reads a complete ANSI escape sequence starting at runes[*idx]
// (which must be '\x1b') and advances *idx past the terminal 'm'.
func collectEscape(runes []rune, idx *int) []rune {
	var esc []rune
	esc = append(esc, runes[*idx])
	*idx++
	for *idx < len(runes) {
		esc = append(esc, runes[*idx])
		if runes[*idx] == 'm' {
			*idx++
			break
		}
		*idx++
	}
	return esc
}

// trackANSIState updates the accumulated ANSI state slice. Reset codes
// (\x1b[0m, \x1b[m) clear the state; all other SGR codes accumulate.
func trackANSIState(state *[]rune, esc []rune) {
	s := string(esc)
	if s == "\x1b[0m" || s == "\x1b[m" {
		*state = (*state)[:0]
	} else {
		*state = append(*state, esc...)
	}
}

// truncateStyledLine truncates a string containing ANSI escape codes to
// maxWidth visual columns. ANSI sequences are preserved (not counted) so
// colors remain correct up to the truncation point.
func truncateStyledLine(s string, maxWidth int) string {
	runes := []rune(s)
	var result []rune
	visWidth := 0
	i := 0
	for i < len(runes) && visWidth < maxWidth {
		if runes[i] == '\x1b' {
			// Copy the entire escape sequence without counting width.
			result = append(result, runes[i])
			i++
			for i < len(runes) {
				result = append(result, runes[i])
				if runes[i] == 'm' {
					i++
					break
				}
				i++
			}
		} else {
			result = append(result, runes[i])
			visWidth++
			i++
		}
	}
	return string(result)
}

// stripANSI removes ANSI escape codes from a string, returning plain text.
// This is needed to calculate actual text length for wrapping.
func stripANSI(s string) string {
	// Strip ANSI escape sequences matching pattern: \x1b\[[0-9;]*m
	var result strings.Builder
	result.Grow(len(s))
	inEscape := false
	for i := 0; i < len(s); i++ {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			inEscape = true
			i++ // skip '['
			continue
		}
		if inEscape {
			if s[i] == 'm' {
				inEscape = false
			}
			continue
		}
		result.WriteByte(s[i])
	}
	return result.String()
}

// overlayPopupOnLines overlays the popup at the given position on the UI lines.
// This is a pure function that composites the popup onto the rendered output.
func overlayPopupOnLines(lines []string, popup string, row, col int) []string {
	if popup == "" {
		return lines
	}

	popupLines := strings.Split(popup, "\n")
	result := make([]string, len(lines))
	copy(result, lines)

	for i, popupLine := range popupLines {
		targetRow := row + i
		if targetRow < 0 || targetRow >= len(result) {
			continue
		}

		// Get the base line and overlay the popup
		baseLine := result[targetRow]
		result[targetRow] = overlayStringAt(baseLine, popupLine, col)
	}

	return result
}

// overlayStringAt overlays overlay on base starting at column col.
// Columns are what the reader sees: escape sequences take none and wide
// characters take two. Text to the right of the overlay keeps its styling,
// because cutting from the left keeps the sequences that came before the cut.
func overlayStringAt(base, overlay string, col int) string {
	left := ansi.Truncate(base, col, "")
	left += strings.Repeat(" ", col-lipgloss.Width(left))
	right := ansi.TruncateLeft(base, col+lipgloss.Width(overlay), "")
	const reset = "\x1b[0m"
	if strings.Contains(left, "\x1b") {
		left += reset // the base's styling must not reach into the overlay
	}
	return left + overlay + reset + right
}
