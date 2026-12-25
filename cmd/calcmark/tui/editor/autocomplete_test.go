package editor

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/components"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/features"
	"github.com/shopspring/decimal"
)

func TestFunctionSuggestionSource_GetSuggestions(t *testing.T) {
	implNames := implementedFunctionNames()

	tests := []struct {
		name         string
		prefix       string
		wantMatch    string // Expected InsertText in results
		wantMinCount int    // Minimum number of results
		wantNotMatch string // Should NOT be in results
	}{
		{
			name:         "av prefix matches avg",
			prefix:       "av",
			wantMatch:    "avg",
			wantMinCount: 1,
		},
		{
			name:         "mean prefix matches avg via synonym",
			prefix:       "mean",
			wantMatch:    "avg", // synonym should still insert primary name
			wantMinCount: 1,
		},
		{
			name:         "average prefix matches avg via synonym",
			prefix:       "average",
			wantMatch:    "avg",
			wantMinCount: 1,
		},
		{
			name:         "sq prefix matches sqrt",
			prefix:       "sq",
			wantMatch:    "sqrt",
			wantMinCount: 1,
		},
		{
			name:         "case insensitive matching",
			prefix:       "AV",
			wantMatch:    "avg",
			wantMinCount: 1,
		},
		{
			name:         "empty prefix returns all functions plus NL rows",
			prefix:       "",
			wantMinCount: 24, // 15 builtin functions + NL example rows (parseable aliases + NLExample fallbacks)
		},
		{
			name:         "xyz prefix matches nothing",
			prefix:       "xyz",
			wantMinCount: 0,
			wantNotMatch: "avg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			suggestions := features.FunctionSuggestions(tt.prefix, implNames)

			if len(suggestions) < tt.wantMinCount {
				t.Errorf("got %d suggestions, want at least %d", len(suggestions), tt.wantMinCount)
			}

			if tt.wantMatch != "" {
				found := false
				for _, s := range suggestions {
					if s.InsertText == tt.wantMatch {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected to find InsertText=%q in suggestions", tt.wantMatch)
				}
			}

			if tt.wantNotMatch != "" {
				for _, s := range suggestions {
					if s.InsertText == tt.wantNotMatch {
						t.Errorf("did not expect to find InsertText=%q in suggestions", tt.wantNotMatch)
					}
				}
			}
		})
	}
}

func TestUnitSuggestionSource_GetSuggestions(t *testing.T) {
	tests := []struct {
		name         string
		prefix       string
		wantMatch    string // Expected InsertText in results
		wantMinCount int
	}{
		{
			name:         "met prefix matches meter",
			prefix:       "met",
			wantMatch:    "meter",
			wantMinCount: 1,
		},
		{
			name:         "m prefix matches multiple units",
			prefix:       "m",
			wantMinCount: 3, // meter, millimeter, mile, milligram, milliliter, etc.
		},
		{
			name:         "kg prefix matches kilogram",
			prefix:       "kg",
			wantMatch:    "kilogram",
			wantMinCount: 1,
		},
		{
			name:         "case insensitive",
			prefix:       "MET",
			wantMatch:    "meter",
			wantMinCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			suggestions := features.UnitSuggestions(tt.prefix)

			if len(suggestions) < tt.wantMinCount {
				t.Errorf("got %d suggestions, want at least %d", len(suggestions), tt.wantMinCount)
			}

			if tt.wantMatch != "" {
				found := false
				for _, s := range suggestions {
					if s.InsertText == tt.wantMatch {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected to find InsertText=%q in suggestions", tt.wantMatch)
				}
			}
		})
	}
}

func TestVariableSuggestionSource_GetSuggestions(t *testing.T) {
	vars := map[string]string{
		"price":    "100",
		"quantity": "5",
		"total":    "500",
	}

	tests := []struct {
		name         string
		prefix       string
		wantMatch    string
		wantMinCount int
	}{
		{
			name:         "pr prefix matches price",
			prefix:       "pr",
			wantMatch:    "price",
			wantMinCount: 1,
		},
		{
			name:         "empty prefix returns all variables",
			prefix:       "",
			wantMinCount: 3,
		},
		{
			name:         "case insensitive",
			prefix:       "PR",
			wantMatch:    "price",
			wantMinCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			suggestions := features.VariableSuggestions(vars, tt.prefix, 100, nil)

			if len(suggestions) < tt.wantMinCount {
				t.Errorf("got %d suggestions, want at least %d", len(suggestions), tt.wantMinCount)
			}

			if tt.wantMatch != "" {
				found := false
				for _, s := range suggestions {
					if s.InsertText == tt.wantMatch {
						found = true
						// Verify description shows the value
						if s.Description != vars[tt.wantMatch] {
							t.Errorf("expected description=%q, got %q", vars[tt.wantMatch], s.Description)
						}
						break
					}
				}
				if !found {
					t.Errorf("expected to find InsertText=%q in suggestions", tt.wantMatch)
				}
			}
		})
	}
}

func TestCombinedSuggestionSource_GetSuggestions(t *testing.T) {
	combined := NewCombinedSuggestionSource(
		func() map[string]string { return map[string]string{"avgPrice": "100"} },
		nil,
		nil,
	)

	// "av" should match both avg function and avgPrice variable
	suggestions := combined.GetSuggestions("av")

	if len(suggestions) < 2 {
		t.Errorf("expected at least 2 suggestions for 'av', got %d", len(suggestions))
	}

	// Verify ordering: functions should come before variables
	foundFunc := -1
	foundVar := -1
	for i, s := range suggestions {
		if s.InsertText == "avg" {
			foundFunc = i
		}
		if s.InsertText == "avgPrice" {
			foundVar = i
		}
	}

	if foundFunc == -1 {
		t.Error("expected to find avg function")
	}
	if foundVar == -1 {
		t.Error("expected to find avgPrice variable")
	}
	if foundFunc != -1 && foundVar != -1 && foundFunc > foundVar {
		t.Error("expected functions to appear before variables in suggestions")
	}
}

// TestBackspaceLastCharAfterDebounce reproduces the bug where pressing backspace
// in autocomplete mode to delete the last prefix character leaves the character
// visible. The root cause: after the debounce fires, the typed character is saved
// to the document. When backspace clears editBuf to "", the view falls back to
// document content (which still has the character) instead of showing empty.
func TestBackspaceLastCharAfterDebounce(t *testing.T) {
	content := "x = 10\n"
	doc, err := document.NewDocument(content)
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}

	m := New(doc)
	m.width = 80
	m.height = 24

	// Move to line 0, col 0
	m.cursorLine = 0
	m.cursorCol = 0
	m.editBuf = ""

	// 1. Type "av" -- triggers autocomplete (2-char minimum prefix)
	for _, ch := range "av" {
		keyMsg := tea.KeyPressMsg{Code: ch, Text: string(ch)}
		result, _ := m.Update(keyMsg)
		m = result.(Model)
	}

	if m.editBuf != "avx = 10" {
		t.Fatalf("After typing 'av': editBuf=%q, want %q", m.editBuf, "avx = 10")
	}
	if m.mode != StateAutocomplete {
		t.Fatalf("After typing 'av': mode=%v, want StateAutocomplete", m.mode)
	}

	// 2. Simulate debounce firing (as happens in real app between key presses)
	m.transitionToProcessing() // This is what the debounce does

	// Document should now have "avx = 10" saved
	lines := m.GetLines()
	if lines[0] != "avx = 10" {
		t.Fatalf("After debounce: line 0=%q, want %q", lines[0], "avx = 10")
	}

	// editBuf should still have the content
	if m.editBuf != "avx = 10" {
		t.Fatalf("After debounce: editBuf=%q, want %q", m.editBuf, "avx = 10")
	}

	// 3. Re-trigger autocomplete mode (debounce transitions to Ready, which
	// clears autocomplete mode; simulate user state where popup is still showing)
	m.mode = StateAutocomplete
	m.autocompleteState.Visible = true
	m.autocompleteState.Prefix = "av"

	// 4. Press backspace to delete "v" -- prefix becomes "a" (below 2-char minimum)
	bsMsg := tea.KeyPressMsg{Code: tea.KeyBackspace}
	result, _ := m.Update(bsMsg)
	m = result.(Model)

	// editBuf MUST be "ax = 10" (the "v" deleted)
	if m.editBuf != "ax = 10" {
		t.Errorf("After backspace: editBuf=%q, want %q", m.editBuf, "ax = 10")
	}

	// Cursor must be at col 1
	if m.cursorCol != 1 {
		t.Errorf("After backspace: cursorCol=%d, want 1", m.cursorCol)
	}

	// Mode must be StateDefault (autocomplete dismissed, prefix "a" is below 2-char minimum)
	if m.mode != StateDefault {
		t.Errorf("After backspace: mode=%v, want StateDefault", m.mode)
	}

	// THE CRITICAL CHECK: The view must NOT show the deleted "a".
	// In the buggy code, the view falls back to GetLines() when editBuf=="",
	// but here editBuf="x = 10" (not empty), so this particular case works.
	// The REAL problem is when the typed char is the ONLY content on the line.
}

// TestBackspaceLastCharOnEmptyLine reproduces the bug on an initially empty line.
// This is the critical case: editBuf becomes "" after backspace, and the view
// falls back to document content which has the stale character.
func TestBackspaceLastCharOnEmptyLine(t *testing.T) {
	// Start with a two-line doc, second line is just a calc
	content := "x = 10\n\n" // line 0: "x = 10", line 1: ""
	doc, err := document.NewDocument(content)
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}

	m := New(doc)
	m.width = 80
	m.height = 24

	// Move to the empty line
	m.cursorLine = 1
	m.cursorCol = 0
	m.editBuf = ""

	// 1. Type "a" -- inserts on empty line, triggers autocomplete
	keyMsg := tea.KeyPressMsg{Code: 'a', Text: "a"}
	result, _ := m.Update(keyMsg)
	m = result.(Model)

	if m.editBuf != "a" {
		t.Fatalf("After typing 'a' on empty line: editBuf=%q, want %q", m.editBuf, "a")
	}

	// 2. Simulate debounce firing -- saves "a" to document
	m.transitionToProcessing()

	// Document line 1 should now be "a"
	lines := m.GetLines()
	if lines[1] != "a" {
		t.Fatalf("After debounce: line 1=%q, want %q", lines[1], "a")
	}

	// 3. Re-trigger autocomplete mode
	m.mode = StateAutocomplete
	m.autocompleteState.Visible = true
	m.autocompleteState.Prefix = "a"
	m.state = StateReady // debounce transitions through Processing -> Ready

	// 4. Press backspace -- deletes "a", editBuf becomes ""
	bsMsg := tea.KeyPressMsg{Code: tea.KeyBackspace}
	result, _ = m.Update(bsMsg)
	m = result.(Model)

	// editBuf MUST be "" (the "a" was deleted)
	if m.editBuf != "" {
		t.Errorf("After backspace on empty line: editBuf=%q, want empty", m.editBuf)
	}

	// Cursor at col 0
	if m.cursorCol != 0 {
		t.Errorf("After backspace: cursorCol=%d, want 0", m.cursorCol)
	}

	// The document still has "a" because debounce hasn't fired yet -- that's expected.
	// The critical fix is that editBufLoaded=true so the view renders editBuf=""
	// instead of falling back to the stale GetLines() content.
	docLines := m.GetLines()
	if docLines[m.cursorLine] != "a" {
		t.Errorf("Expected document to still have 'a' (debounce not fired), got %q", docLines[m.cursorLine])
	}

	// editBufLoaded MUST be true so the view uses editBuf="" instead of stale doc
	if !m.editBufLoaded {
		t.Error("editBufLoaded must be true so view renders editBuf instead of stale document content")
	}
}

func TestFunctionSuggestionSource_NLRows(t *testing.T) {
	implNames := implementedFunctionNames()

	t.Run("avg prefix returns fn and nl rows", func(t *testing.T) {
		suggestions := features.FunctionSuggestions("av", implNames)
		var fnRow, nlRow *components.Suggestion
		for i := range suggestions {
			if suggestions[i].InsertText == "avg" {
				fnRow = &suggestions[i]
			}
			if suggestions[i].Category == "example" && suggestions[i].InsertText == "average of 1, 2, 3" {
				nlRow = &suggestions[i]
			}
		}
		if fnRow == nil {
			t.Error("expected fn row for avg")
		}
		if nlRow == nil {
			t.Fatal("expected nl row for avg")
		}
		if nlRow.SortCategory != "Math" {
			t.Errorf("NL row SortCategory = %q, want %q", nlRow.SortCategory, "Math")
		}
		if nlRow.Name != "average of" {
			t.Errorf("NL row Name = %q, want %q", nlRow.Name, "average of")
		}
	})

	t.Run("NL keyword prefix matches NL row", func(t *testing.T) {
		suggestions := features.FunctionSuggestions("aver", implNames)
		found := false
		for _, s := range suggestions {
			if s.Category == "example" && s.InsertText == "average of 1, 2, 3" {
				found = true
				break
			}
		}
		if !found {
			t.Error("expected NL row when typing NL keyword prefix 'aver'")
		}
	})

	t.Run("compound prefix returns fn row + the canonical NL row only", func(t *testing.T) {
		// The `compound...by...monthly...over` alias was removed from the
		// registry: monthly is an optional `period` argument with a
		// default, not a placeholder users should be expected to skip.
		// The parser still accepts the form; completion just doesn't
		// surface it as a separate row.
		suggestions := features.FunctionSuggestions("comp", implNames)
		var fnRow, basicNL *components.Suggestion
		var freqNLSeen bool
		for i := range suggestions {
			if suggestions[i].InsertText == "compound" {
				fnRow = &suggestions[i]
			}
			if suggestions[i].Category == "example" && suggestions[i].InsertText == "compound $1000 by 5% over 10" {
				basicNL = &suggestions[i]
			}
			if suggestions[i].Category == "example" && suggestions[i].InsertText == "compound $1000 by 5% monthly over 10 years" {
				freqNLSeen = true
			}
		}
		if fnRow == nil {
			t.Error("expected fn row for compound")
		}
		if basicNL == nil {
			t.Fatal("expected basic NL row for compound (without modifier)")
		}
		if freqNLSeen {
			t.Error("did not expect frequency NL row for compound (the `monthly` form alias was dropped)")
		}
	})

	t.Run("NL keyword only matches when fn name does not", func(t *testing.T) {
		// "squa" matches "square root of" but not "sqrt"
		suggestions := features.FunctionSuggestions("squa", implNames)
		var hasFn, hasNL bool
		for _, s := range suggestions {
			if s.InsertText == "sqrt" {
				hasFn = true
			}
			if s.Category == "example" && s.InsertText == "square root of 16" {
				hasNL = true
			}
		}
		if hasFn {
			t.Error("fn row for sqrt should NOT match prefix 'squa'")
		}
		if !hasNL {
			t.Error("expected NL row for 'square root of' with prefix 'squa'")
		}
	})

	t.Run("template alias cleaned for display", func(t *testing.T) {
		suggestions := features.FunctionSuggestions("transfer", implNames)
		for _, s := range suggestions {
			if s.Category == "example" {
				if s.Name != "transfer across" {
					t.Errorf("expected cleaned alias name %q, got %q", "transfer across", s.Name)
				}
				if s.InsertText != "transfer 1 GB across regional gigabit" {
					t.Errorf("expected example InsertText, got %q", s.InsertText)
				}
				break
			}
		}
	})

	t.Run("NL row syntax has no parentheses", func(t *testing.T) {
		suggestions := features.FunctionSuggestions("av", implNames)
		for _, s := range suggestions {
			if s.Category == "example" {
				if strings.Contains(s.Syntax, "(") {
					t.Errorf("NL row Syntax should not contain '(', got %q", s.Syntax)
				}
			}
		}
	})

	t.Run("functions with NLExample but no parseable alias", func(t *testing.T) {
		suggestions := features.FunctionSuggestions("accum", implNames)
		var nlRow *components.Suggestion
		for i := range suggestions {
			if suggestions[i].Category == "example" {
				nlRow = &suggestions[i]
				break
			}
		}
		if nlRow == nil {
			t.Fatal("expected NL row for accumulate via NLExample")
		}
		if nlRow.InsertText != "100 MB/s over 1 day" {
			t.Errorf("NL InsertText = %q, want %q", nlRow.InsertText, "100 MB/s over 1 day")
		}
	})
}

func TestCombinedSuggestionSource_NLRowOrdering(t *testing.T) {
	combined := NewCombinedSuggestionSource(
		func() map[string]string { return nil },
		nil,
		nil,
	)

	// "av" should produce fn row for avg, then nl row for avg, grouped together
	suggestions := combined.GetSuggestions("av")

	fnIdx := -1
	nlIdx := -1
	for i, s := range suggestions {
		if s.InsertText == "avg" && s.Category != "example" {
			fnIdx = i
		}
		if s.Category == "example" && s.InsertText == "average of 1, 2, 3" {
			nlIdx = i
		}
	}

	if fnIdx == -1 {
		t.Fatal("expected fn row for avg")
	}
	if nlIdx == -1 {
		t.Fatal("expected nl row for avg")
	}
	if nlIdx != fnIdx+1 {
		t.Errorf("NL row at index %d should immediately follow fn row at index %d", nlIdx, fnIdx)
	}
}

// Note: cleanAliasName and firstWord are now internal to spec/features
// and tested in spec/features/completion_test.go.

func TestFunctionSuggestionSource_SynonymDisplay(t *testing.T) {
	implNames := implementedFunctionNames()

	// When typing "mean", should show avg with synonyms
	suggestions := features.FunctionSuggestions("mean", implNames)

	if len(suggestions) == 0 {
		t.Fatal("expected at least one suggestion for 'mean'")
	}

	s := suggestions[0]
	if s.InsertText != "avg" {
		t.Errorf("expected InsertText=avg, got %q", s.InsertText)
	}

	// Display name should mention the matched synonym
	if s.Name != "avg (mean)" {
		t.Errorf("expected Name to show matched synonym, got %q", s.Name)
	}
}

// TestPositionAwareVariableSuggestions verifies that the autocomplete popup
// only shows variables defined above the cursor line, not below it.
func TestPositionAwareVariableSuggestions(t *testing.T) {
	content := `price = 100
quantity = 5
total = price * quantity
result = total + 10`

	doc, err := document.NewDocument(content)
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}

	m := New(doc)
	m.width = 80
	m.height = 24

	// Move cursor to line 2 ("total = price * quantity")
	m.cursorLine = 2
	m.cursorCol = 0

	// Set cursor position for variable filtering
	m.combinedSource.CursorLine = m.cursorLine

	// Get variable suggestions directly from the combined source
	suggestions := m.suggestionSource.GetSuggestions("pr")

	foundPrice := false
	for _, s := range suggestions {
		if s.Category == "variable" && s.InsertText == "price" {
			foundPrice = true
		}
		if s.Category == "variable" && s.InsertText == "result" {
			t.Error("should NOT suggest 'result' -- it's defined below cursor")
		}
	}
	if !foundPrice {
		t.Error("should suggest 'price' -- it's defined above cursor")
	}

	// Move cursor to line 0 -- no user variables visible above
	m.cursorLine = 0
	m.combinedSource.CursorLine = m.cursorLine
	suggestions = m.suggestionSource.GetSuggestions("pr")
	for _, s := range suggestions {
		if s.Category == "variable" && s.InsertText == "price" {
			t.Error("should NOT suggest 'price' when cursor is on its definition line")
		}
	}

	// PI and E should always be available regardless of cursor position
	m.cursorLine = 0
	m.combinedSource.CursorLine = m.cursorLine
	suggestions = m.suggestionSource.GetSuggestions("PI")
	foundPI := false
	for _, s := range suggestions {
		if s.Category == "variable" && s.InsertText == "PI" {
			foundPI = true
		}
	}
	if !foundPI {
		t.Error("should always suggest built-in constant 'PI'")
	}
}

// TestAutocompleteSuppressesFunctionsInsideFunctionCall verifies that function
// suggestions are suppressed when typing inside a function call's arguments,
// but variable/unit suggestions still appear.
// Bug: typing "comp" inside compound($10K, 5%, 10, comp) triggers the popup
// for the "compound" function, but the user is already inside that call.
func TestAutocompleteSuppressesFunctionsInsideFunctionCall(t *testing.T) {
	content := `a = 1`

	doc, err := document.NewDocument(content)
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}

	m := New(doc)
	m.width = 80
	m.height = 24

	// Simulate typing "compound($10K, 5%, 10, comp" -- no closing paren yet
	// Cursor is at col 27, right after 'p' of the 4th arg "comp"
	m.cursorLine = 0
	m.cursorCol = 27
	m.editBuf = "compound($10K, 5%, 10, comp"
	m.editBufLoaded = true // prevent loadCurrentLineIntoEditBuffer from overwriting

	// Call updateAutocompleteState which is what triggers after each keystroke
	m.updateAutocompleteState()

	// "comp" only matches function suggestions (compound), so with function
	// filtering the popup should not appear at all
	if m.mode == StateAutocomplete {
		// Check that no function suggestions leaked through
		for _, s := range m.autocompleteState.Suggestions {
			kind := suggestionKind(s.Category)
			if kind == kindFunction || kind == kindPhrase {
				t.Errorf("function suggestion %q should be suppressed inside function call", s.InsertText)
			}
		}
	}
}

// TestAutocompleteVariablesStillShowInsideFunctionCall verifies that variable
// suggestions still appear when typing inside a function call's arguments.
func TestAutocompleteVariablesStillShowInsideFunctionCall(t *testing.T) {
	content := `price = 100
total = avg(pr`

	doc, err := document.NewDocument(content)
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}

	m := New(doc)
	m.width = 80
	m.height = 24

	// Simulate typing "avg(pr" -- cursor inside avg() call, typing "pr"
	m.cursorLine = 1
	m.cursorCol = 14
	m.editBuf = "total = avg(pr"
	m.editBufLoaded = true

	m.updateAutocompleteState()

	if m.mode != StateAutocomplete {
		t.Error("autocomplete popup SHOULD appear for variable 'price' inside function call")
		return
	}

	// Verify only non-function suggestions are present
	for _, s := range m.autocompleteState.Suggestions {
		kind := suggestionKind(s.Category)
		if kind == kindFunction || kind == kindPhrase {
			t.Errorf("function suggestion %q should be suppressed inside function call", s.InsertText)
		}
	}

	// Verify 'price' variable is suggested
	foundPrice := false
	for _, s := range m.autocompleteState.Suggestions {
		if s.Category == "variable" && s.InsertText == "price" {
			foundPrice = true
		}
	}
	if !foundPrice {
		t.Error("should suggest variable 'price' inside function call")
	}
}

// TestAutocompleteNotSuppressedOutsideFunctionCall verifies that the
// autocomplete popup still appears normally when NOT inside a function call.
func TestAutocompleteNotSuppressedOutsideFunctionCall(t *testing.T) {
	content := `comp`

	doc, err := document.NewDocument(content)
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}

	m := New(doc)
	m.width = 80
	m.height = 24

	// Cursor at end of "comp" -- NOT inside any function call
	m.cursorLine = 0
	m.cursorCol = 4
	m.editBuf = "comp"

	m.updateAutocompleteState()

	if m.mode != StateAutocomplete {
		t.Error("autocomplete popup SHOULD appear when typing 'comp' outside any function call")
	}

	// Should include function suggestions
	foundFn := false
	for _, s := range m.autocompleteState.Suggestions {
		if suggestionKind(s.Category) == kindFunction {
			foundFn = true
			break
		}
	}
	if !foundFn {
		t.Error("function suggestions should appear outside function calls")
	}
}

// TestAutocompleteSuppressedInFrontmatter verifies that autocomplete does not
// trigger when the cursor is on a frontmatter line. Frontmatter is YAML, not
// CalcMark -- autocomplete suggestions (functions, variables) are irrelevant.
func TestAutocompleteSuppressedInFrontmatter(t *testing.T) {
	source := "---\nscale: 9\nconvert_to: si\n---\n\nv = 10 lb\n"
	doc, err := document.NewDocument(source)
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}
	m := New(doc)
	m.width = 80
	m.height = 24

	// Move cursor to frontmatter line 2 ("convert_to: si") and type "conv"
	m.cursorLine = 2
	m.loadCurrentLineIntoEditBuffer()
	m.cursorCol = len("conv") // simulate having typed "conv"

	// Trigger autocomplete -- should NOT activate on frontmatter lines
	m.updateAutocompleteState()

	if m.mode == StateAutocomplete {
		t.Error("Autocomplete should not activate on frontmatter lines")
	}
	if m.autocompleteState.Visible {
		t.Error("Autocomplete popup should not be visible on frontmatter lines")
	}

	// Same prefix on a calc line SHOULD trigger autocomplete
	m.cursorLine = 5 // "v = 10 lb"
	m.editBuf = "conv"
	m.cursorCol = 4
	m.updateAutocompleteState()

	if m.mode != StateAutocomplete {
		t.Error("Autocomplete should activate on calc lines with matching prefix")
	}
}

func TestDirectiveSuggestionSource_Scale(t *testing.T) {
	t.Run("@s prefix matches @scale", func(t *testing.T) {
		suggestions := features.DirectiveSuggestions("@s", "3", nil)
		if len(suggestions) != 1 {
			t.Fatalf("expected 1 suggestion, got %d", len(suggestions))
		}
		if suggestions[0].InsertText != "@scale" {
			t.Errorf("expected InsertText=@scale, got %q", suggestions[0].InsertText)
		}
		if suggestions[0].Category != "directive" {
			t.Errorf("expected Category=directive, got %q", suggestions[0].Category)
		}
	})

	t.Run("no @ prefix returns nothing", func(t *testing.T) {
		suggestions := features.DirectiveSuggestions("sc", "3", nil)
		if len(suggestions) != 0 {
			t.Errorf("expected 0 suggestions for non-@ prefix, got %d", len(suggestions))
		}
	})

	t.Run("no scale in frontmatter returns nothing", func(t *testing.T) {
		suggestions := features.DirectiveSuggestions("@s", "", nil)
		if len(suggestions) != 0 {
			t.Errorf("expected 0 suggestions without scale config, got %d", len(suggestions))
		}
	})
}

func TestDirectiveSuggestionSource_Globals(t *testing.T) {
	globals := map[string]string{
		"tax_rate": "0.32",
		"budget":   "$5000",
	}

	t.Run("@g prefix matches @globals", func(t *testing.T) {
		suggestions := features.DirectiveSuggestions("@g", "", globals)
		if len(suggestions) != 1 {
			t.Fatalf("expected 1 suggestion (@globals), got %d", len(suggestions))
		}
		if suggestions[0].InsertText != "@globals." {
			t.Errorf("expected InsertText=@globals., got %q", suggestions[0].InsertText)
		}
	})

	t.Run("@globals. prefix shows field completions", func(t *testing.T) {
		suggestions := features.DirectiveSuggestions("@globals.", "", globals)
		if len(suggestions) != 2 {
			t.Fatalf("expected 2 field suggestions, got %d", len(suggestions))
		}
	})

	t.Run("@globals.t narrows to tax_rate", func(t *testing.T) {
		suggestions := features.DirectiveSuggestions("@globals.t", "", globals)
		if len(suggestions) != 1 {
			t.Fatalf("expected 1 suggestion, got %d", len(suggestions))
		}
		if suggestions[0].InsertText != "@globals.tax_rate" {
			t.Errorf("expected InsertText=@globals.tax_rate, got %q", suggestions[0].InsertText)
		}
	})

	t.Run("no globals returns nothing", func(t *testing.T) {
		suggestions := features.DirectiveSuggestions("@g", "", nil)
		if len(suggestions) != 0 {
			t.Errorf("expected 0 suggestions without globals, got %d", len(suggestions))
		}
	})
}

func TestDirectiveSuggestionSource_NilFrontmatter(t *testing.T) {
	// With CombinedSuggestionSource, nil frontmatter produces no directives
	combined := NewCombinedSuggestionSource(nil, nil, func() *document.Frontmatter { return nil })
	suggestions := combined.GetSuggestions("@s")
	for _, s := range suggestions {
		if s.Category == "directive" {
			t.Errorf("expected no directive suggestions with nil frontmatter, got %q", s.InsertText)
		}
	}
}

// TestGetCurrentWordPrefix_DirectiveEdgeCases tests that ExtractPrefix
// correctly handles @ prefix patterns for directive autocomplete.
func TestGetCurrentWordPrefix_DirectiveEdgeCases(t *testing.T) {
	tests := []struct {
		name       string
		editBuf    string
		cursorCol  int
		wantPrefix string
	}{
		// Basic directive prefixes
		{"@s produces @s prefix", "@s", 2, "@s"},
		{"@scale produces @scale prefix", "@scale", 6, "@scale"},
		{"@globals produces @globals prefix", "@globals", 8, "@globals"},

		// @globals.field patterns
		{"@globals. returns @globals. prefix (two-stage completion)", "@globals.", 9, "@globals."},
		{"@globals.tax produces @globals.tax prefix", "@globals.tax", 12, "@globals.tax"},
		{"@globals.tax_rate produces full prefix", "@globals.tax_rate", 17, "@globals.tax_rate"},

		// Bare @ returns "@" -- length 1, below minAutocompletePrefix (2),
		// so autocomplete won't trigger. But prefix extraction is correct.
		{"bare @ returns @", "@", 1, "@"},

		// @ in middle of expression
		{"a = @s produces @s", "a = @s", 6, "@s"},
		{"x + @globals.rate produces @globals.rate", "x + @globals.rate", 17, "@globals.rate"},

		// email@example should NOT produce @example -- the '@' is part of an identifier.
		// Only standalone '@' (preceded by non-word chars) is treated as a directive prefix.
		{"email@example produces example (not directive)", "email@example", 13, "example"},

		// No @ present
		{"plain word", "scale", 5, "scale"},
		{"empty at col 0", "", 0, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := features.ExtractPrefix(tc.editBuf, tc.cursorCol)
			if got != tc.wantPrefix {
				t.Errorf("ExtractPrefix() = %q, want %q (editBuf=%q, col=%d)",
					got, tc.wantPrefix, tc.editBuf, tc.cursorCol)
			}
		})
	}
}

// TestDirectiveSuggestionSource_BareAtPrefix verifies that a bare "@" prefix
// correctly returns all available directive suggestions.
func TestDirectiveSuggestionSource_BareAtPrefix(t *testing.T) {
	globals := map[string]string{"tax_rate": "0.32"}

	// "@" should match @scale, each global and @globals
	suggestions := features.DirectiveSuggestions("@", "3", globals)
	if len(suggestions) != 3 {
		t.Errorf("DirectiveSuggestions(\"@\") returned %d suggestions, want 3 (@scale, @tax_rate, @globals)", len(suggestions))
		for _, s := range suggestions {
			t.Logf("  suggestion: %s", s.InsertText)
		}
	}
}

// TestDirectiveSuggestionSource_DotDeletion verifies the two-stage completion
// after the user deletes the dot from @globals. -- they should see @globals again.
func TestDirectiveSuggestionSource_DotDeletion(t *testing.T) {
	globals := map[string]string{"tax_rate": "0.32"}

	// Stage 1: user typed @globals (no dot yet)
	suggestions := features.DirectiveSuggestions("@globals", "", globals)
	if len(suggestions) != 1 {
		t.Fatalf("expected 1 suggestion for @globals, got %d", len(suggestions))
	}
	if suggestions[0].InsertText != "@globals." {
		t.Errorf("expected InsertText=@globals., got %q", suggestions[0].InsertText)
	}

	// Stage 2: user accepted, now has @globals. and sees fields
	suggestions = features.DirectiveSuggestions("@globals.", "", globals)
	if len(suggestions) != 1 {
		t.Fatalf("expected 1 field suggestion for @globals., got %d", len(suggestions))
	}
	if suggestions[0].InsertText != "@globals.tax_rate" {
		t.Errorf("expected InsertText=@globals.tax_rate, got %q", suggestions[0].InsertText)
	}

	// Stage 3: user deletes the dot -- back to @globals prefix, should see @globals again
	suggestions = features.DirectiveSuggestions("@globals", "", globals)
	if len(suggestions) != 1 {
		t.Fatalf("expected 1 suggestion after dot deletion, got %d", len(suggestions))
	}
	if suggestions[0].InsertText != "@globals." {
		t.Errorf("expected InsertText=@globals. after dot deletion, got %q", suggestions[0].InsertText)
	}
}

// TestDirectiveSuggestionSource_FrontmatterUpdate verifies that directive
// suggestions reflect frontmatter changes during a session (lazy callback).
func TestDirectiveSuggestionSource_FrontmatterUpdate(t *testing.T) {
	fm := &document.Frontmatter{}
	combined := NewCombinedSuggestionSource(nil, nil, func() *document.Frontmatter { return fm })

	// Initially no scale, no directive suggestions for @s
	suggestions := combined.GetSuggestions("@s")
	directiveCount := 0
	for _, s := range suggestions {
		if s.Category == "directive" {
			directiveCount++
		}
	}
	if directiveCount != 0 {
		t.Errorf("expected 0 directive suggestions before adding scale, got %d", directiveCount)
	}

	// User edits frontmatter to add scale
	fm.Scale = &document.ScaleConfig{Factor: decimal.NewFromInt(5)}

	// Now suggestions should include @scale
	suggestions = combined.GetSuggestions("@s")
	directiveCount = 0
	for _, s := range suggestions {
		if s.Category == "directive" {
			directiveCount++
		}
	}
	if directiveCount != 1 {
		t.Fatalf("expected 1 directive suggestion after adding scale, got %d", directiveCount)
	}
	for _, s := range suggestions {
		if s.Category == "directive" && s.InsertText != "@scale" {
			t.Errorf("expected InsertText=@scale, got %q", s.InsertText)
		}
	}
}

// TestDateSuggestions verifies date keywords appear in autocomplete.
func TestDateSuggestions(t *testing.T) {
	tests := []struct {
		name      string
		prefix    string
		wantAny   bool     // expect at least one Date suggestion
		wantNames []string // expect these specific names in results
	}{
		{"to prefix", "to", true, []string{"today", "tomorrow"}},
		{"ye prefix", "ye", true, []string{"yesterday", "years"}},
		{"ag prefix", "ag", true, []string{"ago"}},
		{"thi prefix", "thi", true, []string{"this quarter"}},
		{"ne prefix", "ne", true, []string{"next quarter", "next fiscal year"}},
		{"fi prefix", "fi", true, []string{"fiscal quarter", "fiscal year"}},
		{"xx prefix (no match)", "xx", false, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			suggestions := features.DateSuggestions(tt.prefix)

			if tt.wantAny && len(suggestions) == 0 {
				t.Errorf("DateSuggestions(%q) returned no results, expected some", tt.prefix)
			}
			if !tt.wantAny && len(suggestions) > 0 {
				t.Errorf("DateSuggestions(%q) returned %d results, expected none", tt.prefix, len(suggestions))
			}

			for _, wantName := range tt.wantNames {
				found := false
				for _, s := range suggestions {
					if s.Name == wantName {
						found = true
						if s.Category != "Date" {
							t.Errorf("suggestion %q has category %q, want 'Date'", s.Name, s.Category)
						}
						break
					}
				}
				if !found {
					names := make([]string, len(suggestions))
					for i, s := range suggestions {
						names[i] = s.Name
					}
					t.Errorf("DateSuggestions(%q) missing %q; got %v", tt.prefix, wantName, names)
				}
			}
		})
	}
}

// TestCombinedSourceIncludesDateSuggestions verifies date keywords appear in combined source.
func TestCombinedSourceIncludesDateSuggestions(t *testing.T) {
	source := NewCombinedSuggestionSource(
		nil, nil, nil,
	)

	suggestions := source.GetSuggestions("to")

	var dateCount int
	for _, s := range suggestions {
		if s.Category == "Date" {
			dateCount++
		}
	}
	if dateCount == 0 {
		t.Error("CombinedSuggestionSource.GetSuggestions(\"to\") returned no Date suggestions; expected today/tomorrow")
	}
}
