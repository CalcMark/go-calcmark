package cmd

import (
	"fmt"
	"os"

	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/docfile"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/filecheck"
	"github.com/CalcMark/go-calcmark/v2/spec/document"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui"
)

// runEdit starts the editor mode, optionally with a file
func runEdit(filepath string) {
	var doc *document.Document
	var content string
	err := needTerminal(filepath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if filepath != "" {
		doc, content, err = loadDocument(filepath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading file: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Start with empty document
		doc, _ = document.NewDocument("")
	}

	// Always use Editor app for edit command
	app := tui.NewEditorApp(doc, filepath, content)
	configureApp(app)
	runTUIApp(app)
}

// configureApp applies the settings every editor starts with.
func configureApp(app *tui.App) {
	app.SetFormatter(tuiFormatter())
	app.SetDebugKeys(debugKeysFlag)
	if dir, err := docfile.RecoveryDir(); err == nil {
		app.EnableRecovery(dir)
	}
}

// runTUIApp starts the TUI with the given app model
func runTUIApp(app *tui.App) {
	// CRITICAL: Flush any pending output before entering alternate screen
	// This prevents terminal history from bleeding through
	os.Stdout.Sync()
	os.Stderr.Sync()

	// Ensure terminal colors are reset when we exit
	defer func() {
		fmt.Fprint(os.Stderr, "\x1b[0m") // Reset all attributes
	}()

	// Configure TUI program. In Bubble Tea v2, terminal options like
	// alt screen and mouse mode are set declaratively in View() instead
	// of program options.
	p := tea.NewProgram(app,
		tea.WithInput(os.Stdin),
		tea.WithOutput(os.Stderr),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "TUI error: %v\n", err)
		os.Exit(1)
	}
}

// loadDocument loads and parses a file into a document, and returns the text too.
// Uses read-only path validation (allows absolute paths outside cwd) since
// opening a file for editing doesn't require it to be within the working directory.
// Only file-system and parse errors are fatal — evaluation errors are
// diagnostic and handled by the editor's preview pane.
func loadDocument(path string) (*document.Document, string, error) {
	markdown := filecheck.IsMarkdownExtension(path)
	validate := validateReadFilePath
	if markdown {
		validate = validateReadFilePathEmbedded
	}
	if err := validate(path); err != nil {
		return nil, "", err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("read file: %w", err)
	}

	// Security: Reject binary/non-text content before parsing
	if err := validateFileContent(content); err != nil {
		return nil, "", err
	}

	// A markdown file is always embedded: only its cm fences are calc.
	mode := document.Mode("")
	if markdown {
		mode = document.ModeEmbedded
	}
	doc, err := document.NewDocumentInMode(string(content), mode)
	if err != nil {
		return nil, "", fmt.Errorf("parse document: %w", err)
	}

	return doc, string(content), nil
}
