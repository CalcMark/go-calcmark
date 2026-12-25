package components

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/config/theme"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/charmbracelet/x/ansi"
)

// ContextFooterHeight is the fixed height for the context footer / helper area.
// This must be consistent to avoid bubbletea rendering artifacts.
const ContextFooterHeight = 2

// VarReference represents a referenced variable and its value.
type VarReference struct {
	Name  string
	Value string
}

// ContextFooterState holds the data needed to render a context footer.
// This decouples the rendering from the editor model.
type ContextFooterState struct {
	// HasError indicates if the current line has an error
	HasError bool

	// Error information (when HasError is true)
	ErrorMessage string
	ErrorHint    string
	Diagnostic   *document.Diagnostic
	IsBlocked    bool // The line only fails because of another one

	// Variable references (when no error)
	References []VarReference

	// Note is an informational note on the current line's result (when
	// no error), e.g. "3 days = 72 hours (rate is per hour)". Shown in
	// full here because the preview pane truncates it.
	Note string

	// Whether this is a calc line (footer only shows for calc lines)
	IsCalcLine bool

	// Autocomplete hint (shown when autocomplete is active)
	AutocompleteActive bool
	AutocompleteName   string // Selected function/unit name
	AutocompleteSyntax string // Full signature like "avg(values...)"
	AutocompleteDesc   string // Description

	// Function argument context (shown when typing inside function call)
	InFunctionCall bool
	FunctionName   string   // Name of function being called
	ParamNames     []string // Every parameter, in order
	ParamName      string   // Current parameter name
	ParamExamples  string   // Example values for this parameter
	ArgIndex       int      // Which argument position (0-based)

	// Fix is what Ctrl+R puts in place of the error, "" when there is no one fix
	Fix string

	// Bar takes the panel over while a one-line tool, such as find, is open
	Bar *Bar
}

// Bar is a one-line tool: what it asks for, what was typed and what the keys do.
type Bar struct {
	Title  string // "Find:"
	Input  string // Text typed so far
	Typing bool   // Shows a cursor after Input
	Status string // "2 of 5"
	Keys   string // What the keys do
}

// RenderContextFooter renders the footer in exactly maxHeight rows (at least
// ContextFooterHeight), each as wide as the terminal.
func RenderContextFooter(state ContextFooterState, width int, bg color.Color, maxHeight int) string {
	return fitRows(contextRows(state, width, bg), width, bg, max(maxHeight, ContextFooterHeight))
}

// RenderContextPanel renders the footer in exactly height rows, leaving the
// first one blank unless the text needs it.
func RenderContextPanel(state ContextFooterState, width int, bg color.Color, height int) string {
	rows := contextRows(state, width, bg)
	if len(rows) < height {
		rows = append([]string{""}, rows...)
	}
	return fitRows(rows, width, bg, height)
}

// fitRows cuts or pads rows to height and width. Every cell gets the background,
// so nothing of the terminal's own shows through.
func fitRows(rows []string, width int, bg color.Color, height int) string {
	out := make([]string, height)
	for i := range out {
		row := ""
		if i < len(rows) {
			row = ansi.Truncate(rows[i], width, "…")
		}
		out[i] = row + StyledPadding(width-lipgloss.Width(row), bg)
	}
	return strings.Join(out, "\n")
}

// contextRows renders what there is to say, most important first.
func contextRows(state ContextFooterState, width int, bg color.Color) []string {
	switch {
	case state.Bar != nil:
		return barRows(*state.Bar, width, bg)
	case state.AutocompleteActive && state.AutocompleteName != "":
		return completionRows(state, bg)
	case state.InFunctionCall && state.ParamName != "":
		return callRows(state, bg)
	case state.HasError:
		return errorRows(state, width, bg)
	case state.IsCalcLine:
		return referenceRows(state, width, bg)
	}
	return nil
}

func barRows(b Bar, width int, bg color.Color) []string {
	text := lipgloss.NewStyle().Foreground(theme.TextBright).Background(bg)
	title := panelTitle(bg).Render(" "+b.Title) + text.Render(" ")
	status := panelText(bg).Render("  " + b.Status)
	caret := ""
	if b.Typing {
		caret = text.Reverse(true).Render(" ")
	}
	// A long input shows its end, where the typing is.
	room := max(width-lipgloss.Width(title)-lipgloss.Width(status)-lipgloss.Width(caret), 1)
	input := b.Input
	if over := ansi.StringWidth(input) - room; over > 0 {
		input = ansi.TruncateLeft(input, over+1, "…")
	}
	return []string{
		title + text.Render(input) + caret + status,
		panelText(bg).Render(" " + b.Keys),
	}
}

func completionRows(state ContextFooterState, bg color.Color) []string {
	title := state.AutocompleteSyntax // starts with the name, e.g. "capacity(demand, ...)"
	if title == "" {
		title = state.AutocompleteName
	}
	rows := []string{panelTitle(bg).Render(" " + title)}
	if state.AutocompleteDesc != "" {
		rows = append(rows, panelText(bg).Render(" "+state.AutocompleteDesc))
	}
	return rows
}

// callRows shows the call's signature with the argument being typed picked out,
// and examples for it.
func callRows(state ContextFooterState, bg color.Color) []string {
	name, text := panelTitle(bg), panelText(bg)
	current := lipgloss.NewStyle().Foreground(theme.FooterParamHighlight).Background(bg).Bold(true)

	names := state.ParamNames
	if len(names) == 0 {
		names = []string{state.ParamName}
	}
	args := make([]string, len(names))
	for i, n := range names {
		style := text
		if n == state.ParamName {
			style = current
		}
		args[i] = style.Render(n)
	}
	rows := []string{name.Render(" "+state.FunctionName) + text.Render("(") + strings.Join(args, text.Render(", ")) + text.Render(")")}
	if state.ParamExamples != "" {
		rows = append(rows, text.Render(" "+state.ParamExamples))
	}
	return rows
}

func panelTitle(bg color.Color) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(theme.FooterFuncName).Background(bg).Bold(true)
}

func panelText(bg color.Color) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(theme.TextMuted).Background(bg)
}

// ErrorRows is the text of an error, wrapped to the panel at that width.
func ErrorRows(state ContextFooterState, width int) []string {
	return errorRows(state, width, nil)
}

// errorRows shows the whole message, then how to fix it, beside a bar in the
// error's color.
func errorRows(state ContextFooterState, width int, bg color.Color) []string {
	message, hint := state.ErrorMessage, state.ErrorHint
	if state.Diagnostic != nil {
		message, hint = state.Diagnostic.Message, GetHintForDiagnostic(state.Diagnostic)
	}
	if message == "" {
		return nil
	}
	if state.Fix != "" {
		hint = "Ctrl+R changes it to " + state.Fix
	}

	accent := theme.CalcErrorFg
	if state.IsBlocked {
		accent = theme.CalcBlockedFg
	}
	const barWidth = 3 // margin, bar and gap
	room := max(width-barWidth-1, 10)
	title := lipgloss.NewStyle().Foreground(theme.TextBright).Background(bg).Bold(true).Width(room)
	text := title.Render(message)
	if hint != "" && hint != message {
		text += "\n" + panelText(bg).Width(room).Render(hint)
	}
	return strings.Split(lipgloss.NewStyle().
		Border(lipgloss.ThickBorder(), false, false, false, true).
		BorderForeground(accent).BorderBackground(bg).
		Background(bg).PaddingLeft(1).
		MarginLeft(1).MarginBackground(bg).
		Render(text), "\n")
}

// referenceRows shows the variables a calculation reads, then the note on its
// result, if any.
func referenceRows(state ContextFooterState, width int, bg color.Color) []string {
	var rows []string
	if len(state.References) > 0 {
		parts := make([]string, len(state.References))
		for i, ref := range state.References {
			parts[i] = fmt.Sprintf("%s = %s", ref.Name, ref.Value)
		}
		names := lipgloss.NewStyle().Foreground(theme.FooterVarRef).Background(bg)
		rows = append(rows, names.Render(TruncateWithEllipsis(" "+strings.Join(parts, " │ "), width)))
	}
	if state.Note != "" {
		note := lipgloss.NewStyle().Foreground(theme.ResultMuted).Background(bg).
			PaddingLeft(1).Width(width).Render("ⓘ " + state.Note)
		rows = append(rows, strings.Split(note, "\n")...)
	}
	return rows
}
