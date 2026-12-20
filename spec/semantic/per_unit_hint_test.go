package semantic_test

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/parser"
	"github.com/CalcMark/go-calcmark/v2/spec/semantic"
)

// "per" accepts any word so "8 people per table" works. A word that looks
// like a time unit but isn't one ("per fortnight", "per dya") then quietly
// makes a ratio instead of a time rate, so the checker hints at it.
func TestPerNonTimeUnitHint(t *testing.T) {
	tests := []struct {
		src      string
		wantHint bool
		mention  string // text the hint must contain
	}{
		{"x = 100 MB per fortnight\n", true, "(amount per week) / 2"},
		{"x = 5 GB per dya\n", true, "per day"},
		{"x = 20 dollars per hourr\n", true, "per hour"},
		{"x = 100 MB per decade\n", true, "(amount per year) / 10"},
		{"x = 8 people per table\n", false, ""},
		{"x = 18 g per mol\n", false, ""},
		{"x = 5 GB per day\n", false, ""},
		{"x = 60 per minute\n", false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			nodes, err := parser.Parse(tt.src)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			var hint *semantic.Diagnostic
			for _, d := range semantic.NewChecker().Check(nodes) {
				if d.Code == semantic.DiagPerNonTimeUnit {
					hint = &d
				}
			}
			if !tt.wantHint {
				if hint != nil {
					t.Fatalf("unexpected hint: %s", hint.Message)
				}
				return
			}
			if hint == nil {
				t.Fatal("expected a per_non_time_unit hint, got none")
			}
			if hint.Severity != semantic.Hint {
				t.Errorf("severity = %s, want hint", hint.Severity)
			}
			if !strings.Contains(hint.Message, tt.mention) {
				t.Errorf("hint %q should mention %q", hint.Message, tt.mention)
			}
		})
	}
}
