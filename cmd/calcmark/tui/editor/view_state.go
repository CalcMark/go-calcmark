package editor

// view_state.go — View state computation methods.
// These methods compute state that the View() method consumes.

import (
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/components"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/geometry"
)

// GetStatusBarState returns state for the status bar.
func (m *Model) GetStatusBarState() components.StatusBarState {
	// Note: mode is an internal implementation detail and not shown to users
	// Status bar shows minimal hints - full command list discoverable via Ctrl+H

	hints := ""
	switch m.mode {
	case StateDefault:
		// Minimal hints - other commands discoverable via Ctrl+H
		hints = "Ctrl+Q quit | Ctrl+H help"
	case StateCommandMenu:
		hints = "Enter select | Esc close"
	case StateHelp:
		hints = "↑↓ navigate | Enter execute | Esc close"
	case StateFilePicker:
		if m.filePickerPurpose == PickerForOpen {
			if m.filePickerFocus == FocusFilename {
				hints = "Enter open | Esc cancel"
			} else {
				hints = "up/down navigate | Tab filename | Esc cancel"
			}
		} else {
			if m.filePickerFocus == FocusFilename {
				hints = "Enter save | Esc cancel"
			} else {
				hints = "up/down navigate | Tab filename | Esc cancel"
			}
		}
	case StateExport:
		hints = "Tab switch | Enter export | Esc cancel"
	case StateSavePrompt:
		hints = "y/n/c"
	case StateFind, StateGoToLine, StateAdjust:
		hints = "" // The panel says what the keys do
	}

	// Count selected characters for status bar display
	selectionCount := 0
	if m.HasSelection() {
		selectionCount = m.selectionRuneCount()
	}

	return components.StatusBarState{
		Filename:       m.filepath,
		Line:           m.cursorLine + 1,
		Column:         m.cursorCol + 1, // 1-indexed for user display
		TotalLines:     m.TotalLines(),
		CalcCount:      m.CalcBlockCount(),
		Modified:       m.modified,
		DiskChanged:    m.disk.pending != "",
		Mode:           "", // Mode is internal - not shown to users
		Hints:          hints,
		StatusMsg:      m.statusMsg,
		StatusIsErr:    m.statusIsErr,
		EvalInProgress: m.userIsTyping, // userIsTyping tracks debounce state
		SelectionCount: selectionCount,
	}
}

// GetAlignedModel computes the aligned model for the given pane widths.
// Used by tests and non-View() callers to inspect visual alignment.
func (m *Model) GetAlignedModel(sourceWidth, previewWidth int) *AlignedModel {
	lineNumWidth := 4
	sourceContentWidth := max(sourceWidth-lineNumWidth-2, 10)

	input := AlignedModelInput{
		Lines:              m.GetLines(),
		Results:            m.GetLineResults(),
		SourceContentWidth: sourceContentWidth,
		PreviewWidth:       previewWidth,
		CursorLine:         m.cursorLine,
		PreviewMode:        m.previewMode,
		EditBuf:            m.editBuf,
		EditBufLine:        m.cursorLine,
	}

	if (m.previewMode == PreviewRendered || m.previewMode == PreviewReading) && m.renderCache != nil && m.doc != nil {
		input.RenderedTextBlocks = m.renderTextBlocks(previewWidth)
	}

	aligned := ComputeAlignedModel(input, m.renderCalcLines, func(line string, width int) []string {
		mdRenderer, _ := NewMarkdownRenderer(width)
		if mdRenderer != nil {
			return mdRenderer.RenderLine(line)
		}
		return geometry.WrapText(line, width)
	})

	return &aligned
}

// GetAutocompleteState returns the current autocomplete state for rendering.
func (m Model) GetAutocompleteState() components.AutosuggestState {
	return m.autocompleteState
}
