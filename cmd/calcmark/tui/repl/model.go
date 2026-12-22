package repl

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/config"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/shared"
	"github.com/CalcMark/go-calcmark/v2/format/display"
	implDoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/features"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

const (
	maxCommandHistory = 100
	maxOutputHistory  = 1000
)

// Model represents the Simple REPL mode state.
// The Simple REPL is a minimal, scrolling history view.
// No split panes, no pinned panel - just input → output in a list.
// Implements tea.Model for bubbletea.
type Model struct {
	// Document and evaluation
	doc      *document.Document
	eval     *implDoc.Evaluator
	registry *features.Registry

	// UI components
	input textinput.Model

	// State
	history       []string              // Command history for ↑↓
	outputHistory []shared.HistoryEntry // Display history (input/output pairs)
	pinnedVars    map[string]bool       // Pinned variables for display
	changedVars   map[string]bool       // Variables changed in last update
	historyIdx    int                   // Current position in history (-1 = not browsing)
	lastSuggest   []features.Feature    // Cached suggestions
	commands      []shared.Command      // Available REPL commands

	// Modes
	inputMode shared.InputMode
	quitting  bool

	// Dimensions
	width  int
	height int

	// Error state
	err error

	// Display formatting (locale-aware)
	formatter display.Formatter

	// Styles (from config)
	styles config.Styles
}

// New creates a new Simple REPL model with an optional initial document.
func New(doc *document.Document) Model {
	if doc == nil {
		doc, _ = document.NewDocument("")
	}

	// Initialize text input
	ti := textinput.New()
	ti.Prompt = "> "
	ti.Placeholder = "Enter expression (e.g., salary = $85000)"
	ti.Focus()
	ti.CharLimit = 200
	ti.SetWidth(70)

	// Initialize evaluator
	eval := implDoc.NewEvaluator()
	_ = eval.Evaluate(doc)

	m := Model{
		doc:           doc,
		eval:          eval,
		registry:      features.DefaultRegistry(),
		input:         ti,
		pinnedVars:    make(map[string]bool),
		changedVars:   make(map[string]bool),
		history:       []string{},
		outputHistory: []shared.HistoryEntry{},
		historyIdx:    -1,
		commands:      shared.DefaultCommands(),
		inputMode:     shared.InputNormal,
		width:         80,
		height:        24,
		styles:        config.GetStyles(),
	}

	// Track variables from the loaded document
	m.populateFromDocument()

	return m
}

// SetFormatter sets the locale-aware display formatter.
// If not called, the zero-value Formatter falls back to en-US defaults.
func (m *Model) SetFormatter(f display.Formatter) {
	m.formatter = f
}

// displayFormat formats a value using the model's locale-aware formatter.
// Falls back to DefaultFormatter if no formatter was set.
func (m Model) displayFormat(t types.Type) string {
	if m.formatter.Config().DecimalSep == "" {
		return display.Format(t)
	}
	return m.formatter.Format(t)
}

// populateFromDocument initializes UI state from the document.
func (m *Model) populateFromDocument() {
	m.pinnedVars = make(map[string]bool)
	m.changedVars = make(map[string]bool)
	m.outputHistory = []shared.HistoryEntry{}
	m.history = []string{}
	m.historyIdx = -1

	for _, node := range m.doc.GetBlocks() {
		calcBlock, ok := node.Block.(*document.CalcBlock)
		if !ok {
			continue
		}

		// Auto-pin all variables
		for _, varName := range calcBlock.Variables() {
			m.pinnedVars[varName] = true
		}

		// Add to output history
		for _, line := range calcBlock.Source() {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}

			var output string
			if calcBlock.LastValue() != nil {
				output = fmt.Sprintf("= %s", m.displayFormat(calcBlock.LastValue()))
			}
			m.appendOutputHistory(shared.HistoryEntry{
				Input:   trimmed,
				Output:  output,
				IsError: calcBlock.Error() != nil,
			})
			m.appendCommandHistory(trimmed)
		}
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return m.handleKey(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.input.SetWidth(m.width - 6)
	}

	// Forward to text input
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// handleKey processes keyboard input.
func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		// Ctrl+C is a standard interrupt signal - quit immediately
		m.quitting = true
		return m, tea.Quit

	case "ctrl+q":
		// Ctrl+Q also quits
		m.quitting = true
		return m, tea.Quit

	case "esc":
		return m.handleEscape()

	case "up":
		return m.handleHistoryUp()

	case "down":
		return m.handleHistoryDown()

	case "pgup", "pgdown":
		// No action needed in Simple REPL - history scrolls automatically
		return m, nil

	case "enter":
		return m.handleEnter()

	case "tab":
		if m.tryCompleteVariable() {
			return m, nil
		}
	}

	// Check for ':' to enter command mode
	if m.inputMode == shared.InputNormal &&
		msg.Text == ":" &&
		m.input.Value() == "" {
		m.inputMode = shared.InputCommand
		m.input.SetValue("")
		m.input.Prompt = ": "
		return m, nil
	}

	// Default: forward to text input
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// handleEscape processes the escape key.
func (m Model) handleEscape() (tea.Model, tea.Cmd) {
	// Exit command mode
	if m.inputMode == shared.InputCommand {
		m.inputMode = shared.InputNormal
		m.input.SetValue("")
		m.input.Prompt = "> "
		return m, nil
	}

	// Clear input
	m.input.SetValue("")
	m.lastSuggest = nil
	return m, nil
}

// handleHistoryUp navigates history backward.
func (m Model) handleHistoryUp() (tea.Model, tea.Cmd) {
	if len(m.history) == 0 {
		return m, nil
	}

	if m.historyIdx == -1 {
		m.historyIdx = len(m.history) - 1
	} else if m.historyIdx > 0 {
		m.historyIdx--
	}

	if m.historyIdx >= 0 && m.historyIdx < len(m.history) {
		m.input.SetValue(m.history[m.historyIdx])
	}
	return m, nil
}

// handleHistoryDown navigates history forward.
func (m Model) handleHistoryDown() (tea.Model, tea.Cmd) {
	if m.historyIdx == -1 {
		return m, nil
	}

	m.historyIdx++
	if m.historyIdx >= len(m.history) {
		m.historyIdx = -1
		m.input.SetValue("")
	} else {
		m.input.SetValue(m.history[m.historyIdx])
	}
	return m, nil
}

// handleEnter processes input submission.
func (m Model) handleEnter() (tea.Model, tea.Cmd) {
	input := strings.TrimSpace(m.input.Value())
	m.err = nil

	if input == "" {
		return m, nil
	}

	// Command mode: treat as command
	if m.inputMode == shared.InputCommand {
		m, cmd := m.handleCommand(input)
		m.inputMode = shared.InputNormal
		m.input.Prompt = "> "
		m.input.SetValue("")
		m.historyIdx = -1

		if m.quitting {
			return m, tea.Quit
		}
		return m, cmd
	}

	// Normal mode: evaluate expression
	m.changedVars = make(map[string]bool)
	m.lastSuggest = nil

	// Add to history
	if len(m.history) == 0 || m.history[len(m.history)-1] != input {
		m.appendCommandHistory(input)
	}

	// Evaluate
	m = m.evaluateExpression(input)

	m.input.SetValue("")
	m.historyIdx = -1
	return m, nil
}

func (m *Model) appendCommandHistory(input string) {
	m.history = append(m.history, input)
	if len(m.history) > maxCommandHistory {
		excess := len(m.history) - maxCommandHistory
		copy(m.history, m.history[excess:])
		clear(m.history[maxCommandHistory:])
		m.history = m.history[:maxCommandHistory]
	}
}

func (m *Model) appendOutputHistory(entry shared.HistoryEntry) {
	m.outputHistory = append(m.outputHistory, entry)
	if len(m.outputHistory) > maxOutputHistory {
		excess := len(m.outputHistory) - maxOutputHistory
		copy(m.outputHistory, m.outputHistory[excess:])
		clear(m.outputHistory[maxOutputHistory:])
		m.outputHistory = m.outputHistory[:maxOutputHistory]
	}
}

// handleCommand processes REPL commands.
func (m Model) handleCommand(cmd string) (Model, tea.Cmd) {
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return m, nil
	}

	switch parts[0] {
	case "vars", "v":
		// List all defined variables
		varsOutput := m.formatVariables()
		m.appendOutputHistory(shared.HistoryEntry{
			Input:   ":vars",
			Output:  varsOutput,
			IsError: false,
		})

	case "clear", "c":
		// Clear screen (keep variables)
		m.outputHistory = []shared.HistoryEntry{}

	case "reset":
		// Clear everything
		m.outputHistory = []shared.HistoryEntry{}
		m.history = []string{}
		m.pinnedVars = make(map[string]bool)
		m.changedVars = make(map[string]bool)
		m.doc, _ = document.NewDocument("")
		m.eval = implDoc.NewEvaluator()
		m.eval.SetDisplayFormatter(m.formatter)
		_ = m.eval.Evaluate(m.doc)

	case "pin":
		if len(parts) == 1 {
			// Pin all
			for _, node := range m.doc.GetBlocks() {
				if calcBlock, ok := node.Block.(*document.CalcBlock); ok {
					for _, varName := range calcBlock.Variables() {
						m.pinnedVars[varName] = true
					}
				}
			}
		} else {
			m.pinnedVars[parts[1]] = true
		}

	case "unpin":
		if len(parts) == 1 {
			m.pinnedVars = make(map[string]bool)
		} else {
			delete(m.pinnedVars, parts[1])
		}

	case "edit", "e":
		// Switch to editor mode
		var filepath string
		if len(parts) > 1 {
			filepath = parts[1]
		}
		return m, func() tea.Msg {
			return shared.SwitchModeMsg{
				Mode:     shared.ModeEditor,
				Filepath: filepath,
			}
		}

	case "quit", "q":
		m.quitting = true

	case "help", "h", "?":
		helpText := RenderHelpText(m.width)
		m.appendOutputHistory(shared.HistoryEntry{
			Input:   ":help",
			Output:  helpText,
			IsError: false,
		})

	default:
		m.err = fmt.Errorf("unknown command: %s (type :help)", parts[0])
	}

	return m, nil
}

// formatVariables formats all variables for the :vars command.
func (m Model) formatVariables() string {
	env := m.eval.GetEnvironment()
	allVars := env.GetAllVariables()

	if len(allVars) == 0 {
		return "(no variables defined)"
	}

	var b strings.Builder
	b.WriteString("Defined variables:\n")
	for name, val := range allVars {
		b.WriteString(fmt.Sprintf("  %s = %s\n", name, m.displayFormat(val)))
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// evaluateExpression evaluates a CalcMark expression.
func (m Model) evaluateExpression(expr string) Model {
	blocks := m.doc.GetBlocks()

	var afterID string
	if len(blocks) > 0 {
		afterID = blocks[len(blocks)-1].ID
		result, err := m.doc.InsertBlock(afterID, document.BlockCalculation, []string{expr})
		if err != nil {
			m.err = fmt.Errorf("insert block: %w", err)
			return m
		}

		err = m.eval.EvaluateBlock(m.doc, result.ModifiedBlockID)
		if err != nil {
			m.addErrorToHistory(expr, err)
			return m
		}

		// Track changed variables
		for _, id := range result.AffectedBlockIDs {
			node, ok := m.doc.GetBlock(id)
			if !ok {
				continue
			}
			if calcBlock, ok := node.Block.(*document.CalcBlock); ok {
				for _, varName := range calcBlock.Variables() {
					m.changedVars[varName] = true
					m.pinnedVars[varName] = true
				}
			}
		}
	} else {
		// First block
		doc, err := document.NewDocument(expr + "\n")
		if err != nil {
			m.err = fmt.Errorf("parse: %w", err)
			return m
		}

		m.eval = implDoc.NewEvaluator()
		m.eval.SetDisplayFormatter(m.formatter)
		if err := m.eval.Evaluate(doc); err != nil {
			m.addErrorToHistory(expr, err)
			return m
		}

		m.doc = doc

		// Auto-pin variables
		for _, node := range doc.GetBlocks() {
			if calcBlock, ok := node.Block.(*document.CalcBlock); ok {
				for _, varName := range calcBlock.Variables() {
					m.changedVars[varName] = true
					m.pinnedVars[varName] = true
				}
			}
		}
	}

	// Add result to history
	m.addResultToHistory(expr)
	return m
}

// addResultToHistory adds the evaluation result to output history.
func (m *Model) addResultToHistory(expr string) {
	blocks := m.doc.GetBlocks()
	if len(blocks) == 0 {
		return
	}

	lastBlock := blocks[len(blocks)-1]
	calcBlock, ok := lastBlock.Block.(*document.CalcBlock)
	if !ok {
		return
	}

	if calcBlock.Error() != nil {
		m.appendOutputHistory(shared.HistoryEntry{
			Input:   expr,
			Output:  calcBlock.Error().Error(),
			IsError: true,
		})
		return
	}

	if calcBlock.LastValue() != nil {
		m.appendOutputHistory(shared.HistoryEntry{
			Input:   expr,
			Output:  fmt.Sprintf("= %s", m.displayFormat(calcBlock.LastValue())),
			IsError: false,
		})
	}
}

// addErrorToHistory adds an error to output history.
func (m *Model) addErrorToHistory(expr string, err error) {
	m.appendOutputHistory(shared.HistoryEntry{
		Input:   expr,
		Output:  err.Error(),
		IsError: true,
	})
}

// tryCompleteVariable attempts tab completion.
func (m *Model) tryCompleteVariable() bool {
	input := m.input.Value()
	if input == "" {
		return false
	}

	// Extract last token
	lastToken := extractLastToken(input)
	if len(lastToken) < 2 {
		return false
	}

	// Find matching variables
	env := m.eval.GetEnvironment()
	allVars := env.GetAllVariables()

	var matches []string
	prefix := strings.ToLower(lastToken)
	for varName := range allVars {
		if strings.HasPrefix(strings.ToLower(varName), prefix) && varName != lastToken {
			matches = append(matches, varName)
		}
	}

	if len(matches) == 0 {
		return false
	}

	// Complete with first match
	completion := matches[0]
	newInput := input[:len(input)-len(lastToken)] + completion
	m.input.SetValue(newInput)
	m.input.SetCursor(len(newInput))
	return true
}

// extractLastToken gets the last identifier from input.
func extractLastToken(input string) string {
	end := len(input)
	start := end

	for i := len(input) - 1; i >= 0; i-- {
		ch := input[i]
		if isIdentChar(ch) {
			start = i
		} else {
			break
		}
	}

	if start >= end {
		return ""
	}
	return input[start:end]
}

func isIdentChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') ||
		ch == '_'
}

// Quitting returns whether the REPL should quit.
func (m Model) Quitting() bool {
	return m.quitting
}

// Document returns the current document.
func (m Model) Document() *document.Document {
	return m.doc
}

// SetDocument sets a new document.
func (m *Model) SetDocument(doc *document.Document) {
	m.doc = doc
	m.eval = implDoc.NewEvaluator()
	m.eval.SetDisplayFormatter(m.formatter)
	_ = m.eval.Evaluate(doc)
	m.populateFromDocument()
}
