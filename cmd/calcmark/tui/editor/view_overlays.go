package editor

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	"github.com/charmbracelet/x/ansi"

	"charm.land/lipgloss/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/config/theme"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/components"
)

// renderAutocompletePopup renders the autocomplete popup box using manual borders
// with explicit backgrounds on every cell, matching the OverlayStyle pattern used
// by command menu, help, file picker, and export overlays. This prevents terminal
// colors from bleeding through the popup.
func (m Model) renderAutocompletePopup() string {
	if !m.autocompleteState.Visible || len(m.autocompleteState.Suggestions) == 0 {
		return ""
	}

	state := m.autocompleteState

	// Inner width = popup width minus 2 border characters (left + right)
	innerWidth := max(state.PopupWidth-2, 15)
	o := NewOverlayStyle(innerWidth)

	maxVisible := state.PopupHeight
	if maxVisible <= 0 {
		maxVisible = min(len(state.Suggestions), 8)
	}

	// Ensure scroll keeps selected item visible
	scrollTop := min(state.ScrollTop, state.Selected)
	if state.Selected >= scrollTop+maxVisible {
		scrollTop = state.Selected - maxVisible + 1
	}

	var lines []string
	lines = append(lines, o.TopBorder)

	for i := scrollTop; i < min(scrollTop+maxVisible, len(state.Suggestions)); i++ {
		lines = append(lines, o.WrapRow(o.suggestionRow(state.Suggestions[i], i == state.Selected)))
	}

	// Scroll indicator if needed
	if len(state.Suggestions) > maxVisible {
		indicator := fmt.Sprintf(" (%d/%d)", state.Selected+1, len(state.Suggestions))
		lines = append(lines, o.HintRow(indicator))
	}

	// Keyboard hints
	lines = append(lines, o.WrapRow(o.PadStyled(o.keyHints(completionKeys), o.ItemBg)))

	lines = append(lines, o.BottomBorder)
	return strings.Join(lines, "\n")
}

// calculatePopupScreenPosition computes where to place the popup on screen.
// Returns (row, col) as screen coordinates.
func (m Model) calculatePopupScreenPosition(contentHeight int, aligned alignedPanes) (row, col int) {
	// The cursor line's first row in the content area, counting wrapped lines.
	first := resolveVisualLine(aligned.sourceToVisual, m.cursorLine)
	visualCursorRow := first - m.visualScroll.offset

	// The line being typed may wrap; the popup goes below its last row.
	extraRows := 0
	for _, sl := range aligned.sourceLines[min(first+1, len(aligned.sourceLines)):] {
		if !sl.isWrapped || sl.sourceLineIdx != m.cursorLine {
			break
		}
		extraRows++
	}

	// Account for source header row (1 line: "Source")
	headerRows := 1

	// Screen row for popup (below cursor)
	row = headerRows + visualCursorRow + extraRows + 1

	// Ensure popup fits on screen
	// Height = top border (1) + items + hint (1) + bottom border (1) + optional scroll indicator (1)
	hasScroll := len(m.autocompleteState.Suggestions) > m.autocompleteState.PopupHeight
	popupHeight := m.autocompleteState.PopupHeight + 3 // borders (2) + hint (1)
	if hasScroll {
		popupHeight++ // scroll indicator line
	}
	if row+popupHeight > contentHeight {
		// Place above cursor instead
		row = max(headerRows+visualCursorRow-popupHeight, headerRows)
	}

	// Column: align with cursor, adjusted for line number gutter
	gutterWidth := 5 // "  N→" format
	col = gutterWidth + m.cursorCol

	// Ensure popup doesn't go off right edge
	leftWidth, _ := m.GetPaneWidths(m.width)
	if col+m.autocompleteState.PopupWidth > leftWidth {
		col = leftWidth - m.autocompleteState.PopupWidth
	}
	if col < gutterWidth {
		col = gutterWidth
	}

	return row, col
}

// completionKeys are the keys that work while the completion box is open.
var completionKeys = []key.Binding{
	key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "accept")),
	key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑/↓", "choose")),
	key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "close")),
}

// The kinds of suggestion, as the completion box names them.
const (
	kindFunction  = "function"
	kindPhrase    = "phrase" // a calculation in words, like "average of 1, 2, 3"
	kindVariable  = "variable"
	kindDirective = "directive"
	kindUnit      = "unit"
)

// suggestionKind says what a suggestion of that category is.
func suggestionKind(category string) string {
	switch category {
	case "example":
		return kindPhrase
	case "variable":
		return kindVariable
	case "directive":
		return kindDirective
	case "Math", "Conversion", "Network", "Storage", "Capacity", "Growth":
		return kindFunction
	default:
		return kindUnit // units have the quantity they measure as category
	}
}

// suggestionLabel is what the completion box shows for a suggestion: a
// function's signature with its other name, or a name with its description.
func suggestionLabel(s components.Suggestion) string {
	switch {
	case s.Syntax != "":
		if _, synonym, ok := strings.Cut(s.Name, " ("); ok {
			return s.Syntax + " (" + synonym
		}
		return s.Syntax // starts with the name
	case s.Description != "":
		return s.Name + "  " + s.Description
	default:
		return s.Name
	}
}

// suggestionRow puts the suggestion on the left and its kind on the right.
func (o OverlayStyle) suggestionRow(s components.Suggestion, selected bool) string {
	name := lipgloss.NewStyle().Foreground(theme.Text).Background(o.ItemBg)
	if selected {
		name = name.Foreground(theme.PopupSelectedFg).Background(o.SelectedBg).Bold(true)
	}
	kind := name.Bold(false)
	if !selected {
		kind = kind.Foreground(theme.TextMuted)
	}

	right := " " + suggestionKind(s.Category) + " "
	room := max(o.InnerWidth-lipgloss.Width(right), 1)
	label := " " + suggestionLabel(s)
	if s.Syntax != "" && lipgloss.Width(label) > room {
		label = " " + s.Syntax // the other name goes first
	}
	left := ansi.Truncate(label, room, "…")
	left += strings.Repeat(" ", room-lipgloss.Width(left))
	return name.Render(left) + kind.Render(right)
}

// renderCommandMenuPopup renders the command menu as a popup overlay.
func (m Model) renderCommandMenuPopup() string {
	commands := EditorCommands
	selected := m.commandMenuState.Selected

	o := NewOverlayStyle(44)

	var lines []string
	lines = append(lines, o.TopBorder)

	// Title row
	lines = append(lines, o.WrapRow(o.PadLine(" Commands", theme.TextBright, o.ItemBg, true)))

	// Separator
	lines = append(lines, o.SepRow())

	// Command items — show accelerator and name
	var items []string
	for i, cmd := range commands {
		content := fmt.Sprintf(" %-12s %s", cmd.Accelerator, cmd.Name)

		if i == selected {
			items = append(items, o.WrapRow(o.PadLine(content, theme.PopupSelectedFg, o.SelectedBg, true)))
		} else {
			items = append(items, o.WrapRow(o.PadLine(content, theme.Text, o.ItemBg, false)))
		}
	}

	// Title, separator, hint and the two borders take 5 rows.
	shown, _ := visibleRows(items, 0, selected, m.height-5)
	lines = append(lines, shown...)

	// Hint row
	lines = append(lines, o.HintRow(" ↑↓ navigate  Enter select  Esc close"))

	lines = append(lines, o.BottomBorder)
	return strings.Join(lines, "\n")
}

// renderFilePickerOverlay renders the file picker as a modal overlay
// with fixed-width manual borders matching other overlays.
func (m Model) renderFilePickerOverlay() string {
	o := NewOverlayStyle(70)

	// truncatePath shortens a directory path to fit within maxLen,
	// keeping the end (most relevant part) with leading "..."
	truncatePath := func(path string, maxLen int) string {
		if len(path) <= maxLen {
			return path
		}
		return "..." + path[len(path)-(maxLen-3):]
	}

	var lines []string
	lines = append(lines, o.TopBorder)

	// Purpose-aware title with truncated directory path
	var titlePrefix string
	switch m.filePickerPurpose {
	case PickerForOpen:
		titlePrefix = " Open: "
	case PickerForExport:
		titlePrefix = " Export to: "
	default:
		titlePrefix = " Save to: "
	}
	maxPathLen := o.InnerWidth - len(titlePrefix) - 1
	dirPath := truncatePath(m.filePicker.CurrentDirectory, maxPathLen)
	lines = append(lines, o.WrapRow(o.PadLine(titlePrefix+dirPath, theme.TextBright, o.ItemBg, true)))

	// Format subheading for export mode
	if m.filePickerPurpose == PickerForExport {
		format := m.exportFormatOpts[m.exportState.FormatIdx]
		ext := formatToExtension(format)
		content := fmt.Sprintf(" Format: %s (%s)", format, ext)
		lines = append(lines, o.WrapRow(o.PadLine(content, theme.TextMuted, o.ItemBg, false)))
	}

	// Separator
	lines = append(lines, o.SepRow())

	// File picker view — split into lines, pad each with ANSI-aware padding.
	// The filepicker View() output contains ANSI escape codes for directory
	// coloring and cursor highlighting, so we use overlayPadLine, which
	// keeps the background through every reset.
	pickerView := m.filePicker.View()

	for pl := range strings.SplitSeq(pickerView, "\n") {
		content := " " + pl
		// Truncate lines that exceed the overlay width (e.g., long symlink targets).
		if visW := lipgloss.Width(content); visW > o.InnerWidth {
			content = truncateStyledLine(content, o.InnerWidth)
		}
		if m.filePickerFocus == FocusFilename {
			// Dim the browser when filename has focus
			dimStyle := lipgloss.NewStyle().Foreground(theme.Hint).Background(o.ItemBg)
			stripped := stripResetCodes(content)
			visualWidth := lipgloss.Width(stripped)
			if visualWidth < o.InnerWidth {
				stripped += strings.Repeat(" ", o.InnerWidth-visualWidth)
			}
			lines = append(lines, o.WrapRow(dimStyle.Render(stripped)))
		} else {
			// Active browser — use overlayPadLine for ANSI-safe background
			lines = append(lines, o.WrapRow(overlayPadLine(content, o.InnerWidth, o.ItemBg)))
		}
	}

	// Separator before filename
	lines = append(lines, o.SepRow())

	// Filename input field
	if m.filePickerFocus == FocusFilename {
		cursor := "█"
		display := m.newFileName + cursor
		lines = append(lines, o.WrapRow(o.PadLine(" Filename: "+display, theme.InputFg, theme.InputBg, false)))
	} else {
		display := m.newFileName
		if display == "" {
			display = "(type filename)"
		}
		lines = append(lines, o.WrapRow(o.PadLine(" Filename: "+display, theme.Hint, o.ItemBg, false)))
	}

	// Empty line
	lines = append(lines, o.WrapRow(o.PadLine("", theme.Hint, o.ItemBg, false)))

	// Purpose-aware hints
	var hint string
	switch m.filePickerPurpose {
	case PickerForOpen:
		hint = " Tab switch  ← up dir  Enter open  Esc cancel"
	case PickerForExport:
		hint = " Tab switch  ← up dir  Enter export  Esc cancel"
	default:
		hint = " Tab switch  ← up dir  Enter save  Esc cancel"
	}
	lines = append(lines, o.HintRow(hint))

	lines = append(lines, o.BottomBorder)
	return strings.Join(lines, "\n")
}
