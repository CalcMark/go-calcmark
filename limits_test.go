package calcmark

import (
	"strings"
	"testing"
	"time"

	impldoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// Every limit is reported end to end, and quickly.
func TestLimitsReportedByEval(t *testing.T) {
	// Without the ceiling, the runaway inputs below would use all the memory.
	if _, err := Eval("2 ^ 1001"); err == nil {
		t.Fatal("2 ^ 1001 has no error, so runaway inputs are not tried")
	}
	cases := map[string]struct{ src, want string }{
		"power":            {"2 ^ 1001", "exponent 1001 exceeds maximum allowed magnitude (1000)"},
		"negative power":   {"2 ^ -1001", "exponent -1001 exceeds maximum allowed magnitude (1000)"},
		"fraction power":   {"(1/2) ^ 1001", "exponent 1001 exceeds maximum allowed magnitude (1000)"},
		"huge power":       {"2 ^ 1e99999999", "exceeds maximum allowed magnitude (1000)"},
		"huge fraction":    {"(1/2) ^ 1e99999999", "exceeds maximum allowed magnitude (1000)"},
		"power of a power": {"x = 10 ^ 1000\ny = x ^ 1000", "larger than 10000 digits"},
		"compound":         {"compound(100, 5%, -5)", "compound periods must be non-negative, got -5"},
		"long number":      {"x = " + strings.Repeat("1", 101), "number literal exceeds maximum length of 100 characters"},
		"long name":        {"x = " + strings.Repeat("a", 257), "identifier exceeds maximum length of 256 characters"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			start := time.Now()
			_, err := Eval(c.src)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want it to contain %q", err, c.want)
			}
			if took := time.Since(start); took > 2*time.Second {
				t.Errorf("took %v", took)
			}
		})
	}
}

// A literal over the limit in a document says why it has no result, whether
// the line is bare or in a fence.
func TestDocumentNamesTheLongNumber(t *testing.T) {
	long := "x = " + strings.Repeat("1", 101)
	for name, src := range map[string]string{
		"bare line": long + "\n",
		"fence":     "```cm\n" + long + "\n```\n",
	} {
		t.Run(name, func(t *testing.T) {
			doc, err := document.NewDocument(src)
			if err != nil {
				t.Fatal(err)
			}
			_ = impldoc.NewEvaluator().Evaluate(doc)
			var said []string
			for _, node := range doc.GetBlocks() {
				switch b := node.Block.(type) {
				case *document.CalcBlock:
					if b.Error() != nil {
						said = append(said, b.Error().Error())
					}
				case *document.TextBlock:
					for _, d := range b.Diagnostics() {
						said = append(said, d.Message+" "+d.Detailed)
					}
				}
			}
			if want := "number literal exceeds maximum length of 100 characters"; !strings.Contains(strings.Join(said, "\n"), want) {
				t.Errorf("reported %q, want it to contain %q", said, want)
			}
		})
	}
}

// Only the line with the long number fails; the rest of the block calculates.
func TestLongNumberLeavesOtherLinesAlone(t *testing.T) {
	doc, err := document.NewDocument("```cm\na = 2\nb = " + strings.Repeat("1", 101) + "\nc = a * 3\n```\n")
	if err != nil {
		t.Fatal(err)
	}
	eval := impldoc.NewEvaluator()
	_ = eval.Evaluate(doc)
	if c, ok := eval.GetEnvironment().Get("c"); !ok || c.String() != "6" {
		t.Errorf("c = %v, want 6", c)
	}
	for _, node := range doc.GetBlocks() {
		if calc, ok := node.Block.(*document.CalcBlock); ok {
			diags := calc.Diagnostics()
			if len(diags) != 1 || diags[0].DocLine != 3 {
				t.Errorf("diagnostics = %+v, want one on document line 3", diags)
			}
		}
	}
}
