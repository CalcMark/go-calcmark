package components

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/charmbracelet/x/ansi"
)

func TestRenderStatusBar(t *testing.T) {
	style := DefaultStatusBarStyle()

	tests := []struct {
		name     string
		state    StatusBarState
		width    int
		wantSubs []string // Substrings that should appear
	}{
		{
			name: "basic with filename",
			state: StatusBarState{
				Filename:   "test.cm",
				Line:       5,
				Column:     3,
				TotalLines: 100,
				CalcCount:  10,
			},
			width:    80,
			wantSubs: []string{"test.cm", "L5:3", "10 calcs"},
		},
		{
			name: "new file",
			state: StatusBarState{
				Filename:   "",
				Line:       1,
				TotalLines: 1,
			},
			width:    80,
			wantSubs: []string{"[New]"},
		},
		{
			name: "modified file",
			state: StatusBarState{
				Filename: "modified.cm",
				Modified: true,
			},
			width:    80,
			wantSubs: []string{"modified.cm", "[+]"},
		},
		{
			name: "with mode",
			state: StatusBarState{
				Filename: "test.cm",
				Mode:     "EDITING", // Mode is set but should not be displayed
			},
			width:    80,
			wantSubs: []string{"test.cm"}, // Changed: mode should not appear in output
		},
		{
			name: "long status message truncated",
			state: StatusBarState{
				StatusMsg:   "Open failed: unsupported file type (.md) — this is a really long error message that should be truncated by the status bar renderer",
				StatusIsErr: true,
			},
			width:    40,
			wantSubs: []string{"Open failed", "…"},
		},
		{
			name: "short status message not truncated",
			state: StatusBarState{
				StatusMsg: "Saved: test.cm",
			},
			width:    80,
			wantSubs: []string{"Saved: test.cm"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RenderStatusBar(tt.state, tt.width, style)
			for _, sub := range tt.wantSubs {
				if !strings.Contains(result, sub) {
					t.Errorf("Expected %q in output, got: %s", sub, result)
				}
			}
		})
	}
}

func TestFilterSuggestions(t *testing.T) {
	suggestions := []Suggestion{
		{Name: "avg"},
		{Name: "absolute"},
		{Name: "sum"},
		{Name: "sqrt"},
	}

	tests := []struct {
		prefix    string
		wantCount int
	}{
		{"", 4},  // Empty returns all
		{"a", 2}, // "avg", "absolute"
		{"av", 1},
		{"s", 2}, // "sum", "sqrt"
		{"x", 0}, // No match
	}

	for _, tt := range tests {
		result := FilterSuggestions(suggestions, tt.prefix)
		if len(result) != tt.wantCount {
			t.Errorf("FilterSuggestions(%q): got %d, want %d", tt.prefix, len(result), tt.wantCount)
		}
	}
}

func TestCleanErrorMessage(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "double frontmatter prefix",
			input: `frontmatter: frontmatter: invalid unit category "Weight"`,
			want:  `invalid unit category "Weight"`,
		},
		{
			name:  "triple frontmatter prefix",
			input: `frontmatter: frontmatter: frontmatter: bad`,
			want:  `bad`,
		},
		{
			name:  "single frontmatter prefix",
			input: `frontmatter: invalid YAML`,
			want:  `invalid YAML`,
		},
		{
			name:  "snake_case error code",
			input: `undefined_variable: Undefined variable "x"`,
			want:  `Undefined variable "x"`,
		},
		{
			name:  "no prefix",
			input: "Division by zero",
			want:  "Division by zero",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CleanErrorMessage(tt.input)
			if got != tt.want {
				t.Errorf("CleanErrorMessage(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestGetHintForDiagnostic_FrontmatterValidation(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    string
	}{
		{
			name:    "invalid unit category with valid list",
			message: `frontmatter: invalid unit category "Weight" in scale.unit_categories; valid categories: All, Area, Currency, Custom`,
			want:    "valid categories: All, Area, Currency, Custom",
		},
		{
			name:    "generic frontmatter error",
			message: "frontmatter: unexpected key 'foo'",
			want:    "Check frontmatter YAML syntax",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diag := &document.Diagnostic{
				Code:    "frontmatter_validation",
				Message: tt.message,
			}
			got := GetHintForDiagnostic(diag)
			if got != tt.want {
				t.Errorf("GetHintForDiagnostic() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestGetHintForDiagnostic_PrefersDetailed verifies that when a diagnostic
// carries a Detailed field from the semantic checker, GetHintForDiagnostic
// uses it instead of computing a generic hint from the code.
func TestGetHintForDiagnostic_PrefersDetailed(t *testing.T) {
	// Diagnostic with Detailed set — should use Detailed verbatim
	diag := &document.Diagnostic{
		Code:     "undefined_variable",
		Message:  `Undefined variable "budget"`,
		Detailed: "Defined variables: income, tax_rate, expenses",
	}
	got := GetHintForDiagnostic(diag)
	if got != diag.Detailed {
		t.Errorf("Expected Detailed field %q, got %q", diag.Detailed, got)
	}

	// Same code but without Detailed — should fall back to semantic hint
	diagNoDetailed := &document.Diagnostic{
		Code:    "undefined_variable",
		Message: `Undefined variable "budget"`,
	}
	got2 := GetHintForDiagnostic(diagNoDetailed)
	if got2 == "" {
		t.Error("Expected fallback hint when Detailed is empty, got empty string")
	}
	if got2 == diag.Detailed {
		t.Error("Should not produce the same output as Detailed when Detailed is empty")
	}
}

// TestRenderContextFooter_ShowsNoteUnderReferences verifies that a
// result's informational note is shown in full in the footer, below the
// variable references, and never treated as an error.
func TestRenderContextFooter_ShowsNoteUnderReferences(t *testing.T) {
	state := ContextFooterState{
		IsCalcLine: true,
		References: []VarReference{{Name: "rate", Value: "$20.00/h"}},
		Note:       "3 days = 72 hours (rate is per hour)",
	}
	out := RenderContextFooter(state, 80, lipgloss.Color("#000000"), 2)
	lines := strings.Split(out, "\n")
	if len(lines) != 2 {
		t.Fatalf("want the default 2 footer lines, got %d: %q", len(lines), out)
	}
	if !strings.Contains(lines[0], "rate = $20.00/h") {
		t.Errorf("line 1 should hold references, got %q", lines[0])
	}
	if !strings.Contains(lines[1], "ⓘ 3 days = 72 hours (rate is per hour)") {
		t.Errorf("line 2 should hold the note, got %q", lines[1])
	}

	alone := RenderContextFooter(ContextFooterState{IsCalcLine: true, Note: "1 year = 52.14 weeks (rate is per week)"}, 80, lipgloss.Color("#000000"), 2)
	if !strings.Contains(alone, "52.14 weeks") {
		t.Errorf("note without references should still render, got %q", alone)
	}
}

// A long path gives way first, so the position and the error count stay whole.
func TestStatusBarShortensALongPath(t *testing.T) {
	state := StatusBarState{Filename: "projects/2026/spring/trip/budget.cm", Modified: true, Line: 11, Column: 21, ErrorCount: 3, Hints: "Ctrl+Q quit"}
	bar := ansi.Strip(strings.Split(RenderStatusBar(state, 45, DefaultStatusBarStyle()), "\n")[0])
	if lipgloss.Width(bar) > 45 || !strings.Contains(bar, "budget.cm [+]") || !strings.Contains(bar, "L11:21 | 3 errors (F8)") {
		t.Errorf("status bar: %q", bar)
	}
}
