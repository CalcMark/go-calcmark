package intent_test

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/impl/intent"
	"github.com/CalcMark/go-calcmark/v2/impl/interpreter"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

// scope evaluates prelude and returns an evaluator for expressions in
// the resulting environment, the way the LSP evaluates a rewrite.
func scope(t *testing.T, prelude string) intent.EvalFunc {
	t.Helper()
	interp := interpreter.NewInterpreter()
	if prelude != "" {
		nodes, err := parser.Parse(prelude + "\n")
		if err != nil {
			t.Fatalf("prelude does not parse: %v", err)
		}
		if _, err := interp.Eval(nodes); err != nil {
			t.Fatalf("prelude does not evaluate: %v", err)
		}
	}
	env := interp.GetEnvironment()
	return func(expr string) (types.Type, error) {
		nodes, err := parser.Parse(expr + "\n")
		if err != nil {
			return nil, err
		}
		results, err := interpreter.NewInterpreterWithEnv(env.Clone()).Eval(nodes)
		if err != nil {
			return nil, err
		}
		if len(results) == 0 {
			return nil, nil
		}
		return results[len(results)-1], nil
	}
}

const prelude = `a = 20
b = 100
new = 120
old = 100
price = $80
m = 90 minutes
secs = 5400 seconds
s = 5000000 bytes`

type want struct {
	rule   string
	line   string // the line after applying the suggestion
	result string // the rewrite's displayed result
}

func TestFindSuggestsIntent(t *testing.T) {
	cases := []struct {
		name string
		line string
		want want
	}{
		// spec: B-SUGGEST-01
		{"share of two names", "r = a / b", want{intent.RuleShareAsPercent, "r = a as % of b", "20%"}},
		{"share of two amounts", "share = $30 / $120", want{intent.RuleShareAsPercent, "share = $30 as % of $120", "25%"}},
		{"growth keeps its parentheses", "growth = (new - old) / old", want{intent.RuleShareAsPercent, "growth = (new - old) as % of old", "20%"}},
		{"bare expression", "a / b", want{intent.RuleShareAsPercent, "a as % of b", "20%"}},
		{"literals", "x = 3 / 4", want{intent.RuleShareAsPercent, "x = 3 as % of 4", "75%"}},
		{"same-dimension quantities", "x = 5 km / 10 km", want{intent.RuleShareAsPercent, "x = 5 km as % of 10 km", "50%"}},
		{"negative share", "x = (old - new) / old", want{intent.RuleShareAsPercent, "x = (old - new) as % of old", "-20%"}},
		// spec: B-SUGGEST-02
		{"share times 100", "r = a / b * 100", want{intent.RuleShareTimes100, "r = a as % of b", "20%"}},
		{"parenthesised share times 100", "r = (a / b) * 100", want{intent.RuleShareTimes100, "r = a as % of b", "20%"}},
		{"share over one times 100", "r = new / old * 100", want{intent.RuleShareTimes100, "r = new as % of old", "120%"}},
		// spec: B-SUGGEST-03
		{"value times N over 100", "tip = price * 15 / 100", want{intent.RulePercentOfValue, "tip = 15% of price", "$12.00"}},
		{"N times value over 100", "tip = 15 * price / 100", want{intent.RulePercentOfValue, "tip = 15% of price", "$12.00"}},
		{"value over 100 times N", "tip = price / 100 * 15", want{intent.RulePercentOfValue, "tip = 15% of price", "$12.00"}},
		// spec: B-SUGGEST-04
		{"minutes over 60", "r = m / 60", want{intent.RuleUnitStep, "r = m in hours", "1.5 hours"}},
		{"seconds over 60", "r = secs / 60", want{intent.RuleUnitStep, "r = secs in minutes", "90 minutes"}},
		{"seconds over 3600", "r = secs / 3600", want{intent.RuleUnitStep, "r = secs in hours", "1.5 hours"}},
		// spec: B-SUGGEST-05
		{"bytes over 1024 twice", "r = s / 1024 / 1024", want{intent.RuleUnitStep, "r = s in MiB", "4.768 MiB"}},
		{"bytes over 1024 squared", "r = s / 1024^2", want{intent.RuleUnitStep, "r = s in MiB", "4.768 MiB"}},
		{"bytes over 1024 once", "r = s / 1024", want{intent.RuleUnitStep, "r = s in KiB", "4,882.81 KiB"}},
		{"bytes over 1000 twice", "r = s / 1000 / 1000", want{intent.RuleUnitStep, "r = s in MB", "5 MB"}},
	}
	eval := scope(t, prelude)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := intent.Find(tc.line, eval)
			if !ok {
				t.Fatalf("Find(%q) offered nothing, want %q", tc.line, tc.want.line)
			}
			if got.Rule != tc.want.rule {
				t.Errorf("rule = %q, want %q", got.Rule, tc.want.rule)
			}
			if applied := got.Apply(tc.line); applied != tc.want.line {
				t.Errorf("applied = %q, want %q", applied, tc.want.line)
			}
			if r := display.Format(got.Result); r != tc.want.result {
				t.Errorf("result = %q, want %q", r, tc.want.result)
			}
			if got.Title == "" {
				t.Error("suggestion has no title")
			}
		})
	}
}

func TestFindStaysQuiet(t *testing.T) {
	// spec: B-SUGGEST-01
	quiet := []string{
		"x = 7 / 2",           // more than 1: an ordinary quotient
		"x = 4 / 4",           // exactly 1
		"x = 0 / 4",           // zero
		"x = 5 km / 2 hours",  // different kinds
		"x = price / 4",       // money split four ways, not a share
		"x = a as % of b",     // already a percentage
		"x = a * b",           // not a division
		"x = m / 7",           // a duration over 7 is no unit step
		"x = s / 1023",        // not a byte step
		"x = a / b / ",        // does not parse
		"Rent is a / b of it", // prose
		"x = undefined_thing / b",
		"",
	}
	eval := scope(t, prelude)
	for _, line := range quiet {
		if got, ok := intent.Find(line, eval); ok {
			t.Errorf("Find(%q) offered %q (%s), want nothing", line, got.Apply(line), got.Rule)
		}
	}
}

// spec: I-SUGGEST-02
func TestFindOnlyOffersRewritesThatEvaluate(t *testing.T) {
	failing := func(expr string) (types.Type, error) {
		if strings.Contains(expr, "as % of") {
			return nil, errRewrite
		}
		return scope(t, prelude)(expr)
	}
	if got, ok := intent.Find("r = a / b", failing); ok {
		t.Fatalf("offered %q although the rewrite errors", got.Text)
	}
}

type rewriteError struct{}

func (rewriteError) Error() string { return "rewrite does not evaluate" }

var errRewrite = rewriteError{}

func TestSuggestionRangeCoversOnlyTheExpression(t *testing.T) {
	// spec: B-SUGGEST-07
	eval := scope(t, prelude)
	line := "größe = a / b"
	got, ok := intent.Find(line, eval)
	if !ok {
		t.Fatal("no suggestion")
	}
	if line[:got.From] != "größe = " {
		t.Errorf("prefix kept = %q, want %q", line[:got.From], "größe = ")
	}
	if got.To != len(line) {
		t.Errorf("To = %d, want %d", got.To, len(line))
	}
	if got.StartColumn() != 9 || got.EndColumn() != 14 {
		t.Errorf("rune columns = %d..%d, want 9..14", got.StartColumn(), got.EndColumn())
	}
}
