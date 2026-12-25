// Package tui runs the CalcMark editor as a Bubble Tea program.
package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2/compat"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/config"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/editor"
	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// App is the root Bubble Tea model: the editor plus the terminal setup.
type App struct {
	editor editor.Model
}

// NewEditorApp creates the application, showing doc. filepath is empty for a
// document without a file; otherwise content is what the file held.
func NewEditorApp(doc *document.Document, filepath, content string) *App {
	if filepath != "" {
		return &App{editor: editor.NewFromFile(filepath, doc, content)}
	}
	return &App{editor: editor.New(doc)}
}

// EnableRecovery keeps a copy of unsaved text in dir, and offers one that an
// earlier editor left there.
func (a *App) EnableRecovery(dir string) { a.editor.EnableRecovery(dir) }

// SetFormatter sets the locale-aware display formatter. Call it before Init.
func (a *App) SetFormatter(f display.Formatter) { a.editor.SetFormatter(f) }

// SetDebugKeys enables logging of raw key events.
func (a *App) SetDebugKeys(enabled bool) { a.editor.SetDebugKeys(enabled) }

// Init implements tea.Model.
func (a *App) Init() tea.Cmd {
	// Adaptive colors pick their light or dark value from this. It is set here,
	// after the alternate screen is entered, so no terminal query leaks onto it.
	compat.HasDarkBackground = config.IsDarkMode()
	return tea.Batch(a.editor.Init(), a.editor.WatchDisk())
}

// Update implements tea.Model.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := a.editor.Update(msg)
	a.editor = next.(editor.Model)
	return a, cmd
}

// View implements tea.Model.
func (a *App) View() tea.View {
	if a.editor.Quitting() {
		return tea.NewView("")
	}
	v := a.editor.View()
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}
