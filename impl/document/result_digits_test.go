package document

import (
	"slices"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

const tooManyDigits = "the result has more than 10000 digits"

// A value with more than 10,000 digits before the decimal point fails its own
// line, whatever made it, and the lines that don't use it keep their results
// (go-calcmark#282).
func TestResultsHaveAtMostTenThousandDigits(t *testing.T) {
	for _, expr := range []string{
		"1e6000 * 1e6000",
		"1e10001",
		"-1e10001",
		"1e10001 kg",
		"$1e10001",
		"1e10001 days",
		"1e10001 MB/s",
		"1e6000 kg * 1e6000",
		"$1e6000 * 1e6000",
		"1e6000 MB/s * 1e6000",
		"5 / 1e-9000 * 1e6000",
		"1e2000000000 * 1e2000000000", // the exponent no longer fits
		"1/3 * 1e10001",
	} {
		t.Run(expr, func(t *testing.T) {
			cb := evaluateSingleBlock(t, "a = 2 kg\ns = "+expr+"\nb = a * 3\n")
			results := cb.Results()
			if len(results) != 3 || results[0] == nil || results[1] != nil || results[2] == nil {
				t.Fatal("want only line 2 to have no result")
			}
			if got := results[2].String(); got != "6 kg" {
				t.Errorf("line 3 = %q, want 6 kg", got)
			}
			found := false
			for _, d := range cb.Diagnostics() {
				if d.Severity != "error" {
					continue
				}
				if d.Line != 2 || d.Message != tooManyDigits {
					t.Errorf("diagnostic %q on line %d, want %q on line 2", d.Message, d.Line, tooManyDigits)
				}
				found = true
			}
			if !found {
				t.Error("no error on line 2")
			}
		})
	}
}

func TestFractionsHaveAtMostTenThousandDigits(t *testing.T) {
	cb := evaluateSingleBlock(t, "x = (3/2) * 1e6000 * 1e6000\n")
	if !hasMessage(cb.Diagnostics(), tooManyDigits) {
		t.Errorf("no %q error", tooManyDigits)
	}
}

// Digits after the decimal point are rounded at the 10,000th.
func TestDecimalPlacesStopAtTenThousand(t *testing.T) {
	for expr, want := range map[string]string{
		"1e-6000 * 1e-6000":             "0",
		"1e-10001":                      "0",
		"1 + 1e-10001":                  "1",
		"1e-2000000000 * 1e-2000000000": "0",
		"2 kg + 1e-10001 kg":            "2 kg",
	} {
		results := evaluateSingleBlock(t, "x = "+expr+"\n").Results()
		if len(results) != 1 || results[0] == nil {
			t.Errorf("%s has no result", expr)
		} else if got := results[0].String(); got != want {
			t.Errorf("%s = %.40s, want %s", expr, got, want)
		}
	}

	last := evaluateSingleBlock(t, "x = 1.23456789 ^ 1000 * 1.23456789 ^ 1000\n").Results()[0]
	if last == nil {
		t.Fatal("a number of modest size has no result")
	}
	if _, places, _ := strings.Cut(last.String(), "."); len(places) > 10_000 {
		t.Errorf("%d digits after the point, want at most 10000", len(places))
	}
}

func TestValuesWithinTheDigitLimitAreUnchanged(t *testing.T) {
	for _, expr := range []string{"1e9999", "1e5000 * 1e4999"} {
		got := evaluateSingleBlock(t, "x = "+expr+"\n").Results()[0]
		if got == nil || got.String() != "1"+strings.Repeat("0", 9999) {
			t.Errorf("%s doesn't give 10^9999", expr)
		}
	}
}

// The document's scale can't take a result past the limit.
func TestScaleKeepsResultsWithinTheDigitLimit(t *testing.T) {
	doc := evaluated(t, "---\nscale:\n  factor: 1000\n  unit_categories: [Mass]\n---\na = 1e9999 kg\nb = 2 kg\n")
	cb := doc.GetBlocks()[0].Block.(*document.CalcBlock)
	if results := cb.Results(); results[0] != nil || results[1] == nil {
		t.Error("want only line 1 to have no result")
	}
	if !hasMessage(cb.Diagnostics(), tooManyDigits) {
		t.Errorf("no %q error", tooManyDigits)
	}
}

func hasMessage(diagnostics []document.Diagnostic, message string) bool {
	return slices.ContainsFunc(diagnostics, func(d document.Diagnostic) bool { return d.Message == message })
}

// A number too large for ordinary floating point is worked out exactly or
// refused on its line. It never panics.
func TestHugeNumbersNeverStopTheEngine(t *testing.T) {
	for expr, want := range map[string]string{
		"sqrt(1e8000)":                                "1" + strings.Repeat("0", 4000),
		"1.26e400 as napkin":                          "13" + strings.Repeat("0", 399),
		"-1.26e400 as napkin":                         "-13" + strings.Repeat("0", 399),
		"1.26e40 as napkin":                           "13" + strings.Repeat("0", 39),
		"1e9000 as napkin":                            "1" + strings.Repeat("0", 9000),
		"1260000000000 as napkin":                     "1300000000000",
		"capacity(1e9000 req/s, 1 req/s, server)":     "",
		"capacity(1e9000 MB/s, 100 Mbps, link)":       "",
		"read(1e9000 GB, ssd)":                        "",
		"transfer_time(1e9000 GB, regional, gigabit)": "",
	} {
		t.Run(expr, func(t *testing.T) {
			cb := evaluateSingleBlock(t, "x = "+expr+"\ny = 1 + 1\n")
			results := cb.Results()
			if len(results) != 2 || results[1] == nil {
				t.Fatal("line 2 has no result")
			}
			if want == "" {
				if results[0] != nil || !hasMessage(cb.Diagnostics(), "the number is too large for this calculation") {
					t.Errorf("result %v, diagnostics %v", results[0], cb.Diagnostics())
				}
				return
			}
			if results[0] == nil {
				t.Fatalf("no result: %v", cb.Diagnostics())
			}
			if got := strings.TrimPrefix(results[0].String(), "~"); got != want {
				t.Errorf("got %.60s, want %.60s", got, want)
			}
		})
	}
}
