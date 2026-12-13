package interpreter

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
)

// `as precise` is documented as "skips all display rounding". For plain
// numbers that means no K/M suffix and no magnitude rounding: the exact
// value with group separators, the same as an explicit quantity.
func TestPreciseNumberShowsFullValue(t *testing.T) {
	f := display.DefaultFormatter()
	tests := []struct {
		input, want string
	}{
		{"5024.97 as precise\n", "5,024.97"},
		{"1234567.891 as precise\n", "1,234,567.891"},
		{"(10 / 3) as precise\n", "3.333333"},
		{"42 as precise\n", "42"},
		{"-5024.97 as precise\n", "-5,024.97"},
		// Without `as precise` the compact display is unchanged.
		{"1234567.891\n", "1.235M"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			nodes, err := parser.Parse(tt.input)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			results, err := NewInterpreter().Eval(nodes)
			if err != nil {
				t.Fatalf("eval: %v", err)
			}
			if got := f.Format(results[len(results)-1]); got != tt.want {
				t.Errorf("display = %q, want %q", got, tt.want)
			}
		})
	}
}
