package interpreter

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/shopspring/decimal"
)

func TestDescribeValueUsesPlainWords(t *testing.T) {
	cases := []struct {
		v    types.Type
		want string
	}{
		{types.NewNumber(decimal.NewFromInt(5000)), "number (5,000)"},
		{types.NewPercentage(decimal.RequireFromString("0.5")), "percentage (50%)"},
		{types.NewBoolean(true), "true/false value (true)"},
		{nil, "nothing"},
	}
	for _, c := range cases {
		if got := describeValue(c.v); got != c.want {
			t.Errorf("describeValue(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

func TestShortNumber(t *testing.T) {
	cases := map[string]string{"5000": "5k", "2000000": "2M", "1500": "1500", "0": "0", "12.5": "12.5", "250000": "250k"}
	for in, want := range cases {
		if got := shortNumber(decimal.RequireFromString(in)); got != want {
			t.Errorf("shortNumber(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestComparisonErrorHints(t *testing.T) {
	money := types.NewCurrency(decimal.NewFromInt(4680), "$")
	err := comparisonError(money, types.NewNumber(decimal.NewFromInt(5000)), "<")
	if !strings.Contains(err.Error(), "write $5k") {
		t.Errorf("money vs number: %v", err)
	}
}
