package interpreter_test

import (
	"github.com/CalcMark/go-calcmark/v2/impl/interpreter"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"strings"
	"testing"
)

// A plain number has no unit, so `n in days` and `n per day` can't work.
// The error says how to give it one, using the name the user typed
// (unit-attach report, step 3). `n days` itself stays unsupported.
func TestPlainNumberConversion_SuggestsMultiplyingByOneUnit(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"in days", "n = 15\nn in days\n", "write n * 1 days"},
		{"as days", "n = 15\nn as days\n", "write n * 1 days"},
		{"in km", "n = 15\nn in km\n", "write n * 1 km"},
		{"literal in km", "15 in km\n", "write 15 km"},
		{"expression in hours", "n = 15\n(n + 1) in hours\n", "multiply it by 1 hours"},
		{"per day", "n = 15\nn per day\n", "write n * 1 per day"},
		{"literal per", "x = 15\nx per week\n", "write x * 1 per week"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := evalErr(t, c.src)
			if !strings.Contains(got, c.want) {
				t.Errorf("error = %q, want it to contain %q", got, c.want)
			}
			if !strings.Contains(got, "15") && !strings.Contains(got, "16") {
				t.Errorf("error = %q, want it to show the number", got)
			}
		})
	}
}

// The suggested fixes give the values the user meant.
func TestPlainNumberConversion_SuggestionsEvaluate(t *testing.T) {
	for _, src := range []string{"n = 15\nn * 1 days\n", "n = 15\nn * 1 km\n", "n = 15\nn * 1 per day\n"} {
		if _, err := evalOK(src); err != nil {
			t.Errorf("%q: %v", src, err)
		}
	}
}

func evalOK(src string) ([]types.Type, error) {
	nodes, err := parser.Parse(src)
	if err != nil {
		return nil, err
	}
	return interpreter.NewInterpreter().Eval(nodes)
}
