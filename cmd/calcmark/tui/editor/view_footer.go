package editor

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/components"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

// renderContextFooter renders the context footer showing errors or referenced variables.
// maxHeight controls the footer height (2 normally, up to 4 on error lines).
func (m Model) renderContextFooter(width int, results []LineResult, maxHeight int) string {
	return components.RenderContextFooter(m.contextFooterState(results), width, m.contextFooterBg(), maxHeight)
}

// renderContextPanel renders the footer and the row above it, which stays blank
// unless the text needs it.
func (m Model) renderContextPanel(width int, results []LineResult, footerHeight int) string {
	return components.RenderContextPanel(m.contextFooterState(results), width, m.contextFooterBg(), footerHeight+1)
}

func (m Model) contextFooterBg() color.Color {
	bg := m.styles.ContextFooter.GetBackground()
	if _, ok := bg.(lipgloss.NoColor); ok {
		return m.sourcePaneBg()
	}
	return bg
}

// contextFooterState collects what there is to say about the cursor line.
func (m Model) contextFooterState(results []LineResult) components.ContextFooterState {

	// Build state for the pure render function
	state := components.ContextFooterState{}
	if m.barOpen() {
		state.Bar = m.bar()
		return state
	}

	// Check bounds
	if m.cursorLine < len(results) {
		currentResult := results[m.cursorLine]
		state.IsCalcLine = currentResult.IsCalc || currentResult.IsFrontmatter

		// Find the effective error for this line. For frontmatter lines the
		// error lives on the closing --- but applies to the whole block.
		// Uses the same helper as contextFooterHeight to keep height and
		// content in sync (pure-functional-layout-calculations pattern).
		if errResult := m.effectiveErrorForLine(results); errResult != nil {
			state = errorFooterState(*errResult, results)
			if fix, ok := fixFor(*errResult); ok {
				state.Fix = fix.text
			}
			state.IsCalcLine = currentResult.IsCalc || currentResult.IsFrontmatter
		}

		// Get variable references and the result's note if no error
		if !state.HasError && currentResult.IsCalc {
			state.References = m.getLineReferences(m.cursorLine, results)
			state.Note = currentResult.Note

			// When the current line is scaled, append @scale = N as a synthetic reference
			if currentResult.IsScaled {
				if fm := m.doc.GetFrontmatter(); fm != nil && fm.Scale != nil {
					state.References = append(state.References, components.VarReference{
						Name:  "@scale",
						Value: fm.Scale.Factor.String(),
					})
				}
			}
		}
	}

	// Add autocomplete details when popup is active
	if m.mode == StateAutocomplete && m.autocompleteState.Visible {
		if len(m.autocompleteState.Suggestions) > 0 {
			selected := m.autocompleteState.Suggestions[m.autocompleteState.Selected]
			state.AutocompleteActive = true
			state.AutocompleteName = selected.InsertText
			if state.AutocompleteName == "" {
				state.AutocompleteName = selected.Name
			}
			state.AutocompleteSyntax = selected.Syntax

			// For functions, show parameter examples instead of/in addition to description
			// This helps users understand what format to use for each parameter
			funcName := selected.InsertText
			if funcName == "" {
				funcName = selected.Name
			}
			paramHint := formatFunctionParamHint(funcName)
			if paramHint != "" {
				state.AutocompleteDesc = paramHint
			} else {
				state.AutocompleteDesc = selected.Description
			}
		}
	}

	// Check for function argument context (when typing inside function call)
	// A call still being typed has its errors held back (see holdsErrors), so an
	// error here is one to show rather than an unfinished call.
	if !state.AutocompleteActive && !state.HasError {
		m.loadCurrentLineIntoEditBuffer()
		cursorCtx := GetCursorContext(m.editBuf, m.cursorCol)
		if cursorCtx.InFunctionCall && cursorCtx.ParamSpec != nil {
			state.InFunctionCall = true
			state.FunctionName = cursorCtx.FunctionName
			state.ParamName = cursorCtx.ParamSpec.Name
			state.ParamExamples = formatParamExamples(cursorCtx.ParamSpec)
			for _, p := range cursorCtx.FunctionSpec.Params {
				state.ParamNames = append(state.ParamNames, p.Name)
			}
			state.ArgIndex = cursorCtx.ArgIndex
		}
	}

	return state
}

// errorFooterState is the panel's content for a line with an error.
func errorFooterState(r LineResult, results []LineResult) components.ContextFooterState {
	state := components.ContextFooterState{HasError: true}
	switch {
	case r.IsBlocked:
		// Point at the root cause instead of repeating its message.
		state.IsBlocked = true
		state.ErrorMessage, state.ErrorHint = blockedMessage(r, results)
	case r.Diagnostic != nil:
		state.Diagnostic = r.Diagnostic
	default:
		info := components.ParseErrorForDisplay(r.Error)
		state.ErrorMessage, state.ErrorHint = info.ShortMessage, info.Hint
	}
	return state
}

// blockedMessage says what a blocked line waits for and where to fix it.
func blockedMessage(r LineResult, results []LineResult) (message, hint string) {
	message = "Waiting for " + r.BlockedBy
	if r.BlockedBy == "" {
		message = "Waiting for another line"
	}
	if r.CauseLine == 0 {
		return message, "Fix the error above first"
	}
	cause := components.CleanErrorMessage(results[r.CauseLine-1].Error)
	return message, fmt.Sprintf("Fix line %d first: %s", r.CauseLine, cause)
}

// getLineReferences returns variables referenced in the given line.
// Uses AST-derived ReferencedVars from LineResult instead of text matching.
// Accepts pre-computed results to avoid redundant GetLineResults() calls.
// O(v) where v is the number of referenced variables in the statement.
func (m Model) getLineReferences(lineNum int, results []LineResult) []components.VarReference {
	if lineNum >= len(results) || len(results[lineNum].ReferencedVars) == 0 {
		return nil
	}

	env := m.eval.GetEnvironment()
	allVars := env.GetAllVariables()

	// Filter out self-references: if this line defines variable X, don't show
	// X in the footer. This prevents circular display for cases like
	// "hundred_gig = throughput(hundred_gig)" where the function argument
	// shares the variable name.
	definedVar := results[lineNum].VarName

	const maxRefs = 4
	refs := results[lineNum].ReferencedVars
	out := make([]components.VarReference, 0, min(len(refs), maxRefs))
	for _, varName := range refs {
		if varName == definedVar {
			continue
		}
		if val, ok := allVars[varName]; ok {
			out = append(out, components.VarReference{
				Name:  varName,
				Value: m.displayFormat(val),
			})
			if len(out) >= maxRefs {
				break
			}
		}
	}
	return out
}

// formatFunctionParamHint looks up a function's parameter specs and formats
// a helpful hint showing examples for each parameter type.
// Returns empty string if the function has no parameter specs.
func formatFunctionParamHint(funcName string) string {
	spec := types.GetFunctionSpec(funcName)
	if spec == nil || len(spec.Params) == 0 {
		return ""
	}

	// Format: "param1: example | param2: example"
	var parts []string
	for _, param := range spec.Params {
		example := ""
		if len(param.Examples) > 0 {
			// Show first example as it's usually most representative
			example = param.Examples[0]
		} else {
			// Fall back to type examples
			typeExamples := types.GetExamplesForType(param.Type)
			if len(typeExamples) > 0 {
				example = typeExamples[0]
			}
		}

		if example != "" {
			parts = append(parts, param.Name+": "+example)
		}
	}

	if len(parts) == 0 {
		return ""
	}

	return strings.Join(parts, " | ")
}
