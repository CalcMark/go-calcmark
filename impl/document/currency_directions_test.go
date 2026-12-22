package document

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// evalLast evaluates body under the given exchange rates and returns what
// its last line shows: the displayed value, or the error's message. A line
// that is not calculated returns "text".
func evalLast(t *testing.T, rates []string, body string) string {
	t.Helper()
	doc, err := document.NewDocument(withRates(rates, body))
	if err != nil {
		t.Fatal(err)
	}
	_ = NewEvaluator().Evaluate(doc) // errors are read from the block below
	blocks := doc.GetBlocks()
	cb, ok := blocks[len(blocks)-1].Block.(*document.CalcBlock)
	if !ok {
		return "text"
	}
	last := len(cb.Source())
	for _, d := range cb.Diagnostics() {
		if d.Line == last && d.Severity == "error" {
			return d.Message
		}
	}
	return display.Format(cb.Results()[len(cb.Results())-1])
}

// withRates puts body under a frontmatter block that sets rates.
func withRates(rates []string, body string) string {
	if len(rates) == 0 {
		return body + "\n"
	}
	return "---\ncalcmark:\n  exchange:\n    " + strings.Join(rates, "\n    ") + "\n---\n" + body + "\n"
}

// One rate converts both ways; a rate the document sets is always used as
// written; rates are never chained (go-calcmark#243 C1, C2, C3).
func TestExchangeRateDirections(t *testing.T) {
	one := []string{"GBP_USD: 1.25"}
	both := []string{"GBP_USD: 1.25", "USD_GBP: 0.79"}
	bothReversed := []string{"USD_GBP: 0.79", "GBP_USD: 1.25"}
	chain := []string{"GBP_USD: 1.25", "USD_EUR: 0.9"}

	tests := []struct {
		name  string
		rates []string
		body  string
		want  string
	}{
		{"as written", one, "32 GBP in USD", "$40.00"},
		{"reversed", one, "32 USD in GBP", "£25.60"},
		{"reversed, symbol and as", one, "$32 as GBP", "£25.60"},
		{"reversed, uneven", []string{"GBP_USD: 1.27"}, "100 USD in GBP", "£78.74"},
		{"there and back", []string{"GBP_USD: 1.27"}, "p = 100 USD in GBP\np in USD", "$100.00"},
		{"rates added, reversed", one, "5 GBP/hour + 3 USD/hour", "7.4 GBP/h"},
		{"rates added, as written", one, "5 USD/hour + 3 GBP/hour", "8.75 USD/h"},

		{"both set, one way", both, "100 USD in GBP", "£79.00"},
		{"both set, other way", both, "100 GBP in USD", "$125.00"},
		{"order does not matter, one way", bothReversed, "100 USD in GBP", "£79.00"},
		{"order does not matter, other way", bothReversed, "100 GBP in USD", "$125.00"},

		{"not chained", chain, "10 GBP in EUR", "no exchange rate defined for GBP → EUR; add to frontmatter: exchange:\n  GBP_EUR: <rate>"},
		{"adding currencies stays an error", one, "10 USD + 5 GBP", "cannot + different currencies: USD and GBP"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := evalLast(t, tt.rates, tt.body); got != tt.want {
				t.Errorf("%q = %q, want %q", tt.body, got, tt.want)
			}
		})
	}
}

// "to" converts wherever "in" does, when a unit or currency follows it,
// and means what it always meant everywhere else (go-calcmark#243 C4).
func TestToConverts(t *testing.T) {
	one := []string{"GBP_USD: 1.25"}
	tests := []struct {
		body string
		want string
	}{
		{"32 USD to GBP", "£25.60"},
		{"$32 to GBP", "£25.60"},
		{"p = 32 USD\np to GBP", "£25.60"},
		{"b = 32 USD to GBP", "£25.60"},
		{"10 km to m", "10,000 m"},
		{"10 km to nautical miles", "5.4 nautical miles"},
		{"10 km/hour to m/s", "2.778 m/s"},
		{"2 hours to minutes", "120 minutes"},
		{"10 USD to GBP + 1 GBP", "£9.00"},
		{"10 USD + 5 USD to GBP", "cannot + different currencies: USD and GBP"},
		{"(10 USD + 5 USD) to GBP", "£12.00"},

		{"depreciate 50000 by 15% over 5 to 5000", "22,185.27"},
		{"to = 5", "5"},
	}
	for _, tt := range tests {
		t.Run(tt.body, func(t *testing.T) {
			if got := evalLast(t, one, tt.body); got != tt.want {
				t.Errorf("%q = %q, want %q", tt.body, got, tt.want)
			}
		})
	}

	for _, line := range []string{
		"5 miles to go", "9 to 5", "3 days to launch", "10 minutes to midnight",
		"100 to napkin", "3 steps to all", "5 miles to top",
	} {
		t.Run(line, func(t *testing.T) {
			got := evalLast(t, one, line)
			if got != "text" && !strings.HasPrefix(got, "this line isn't calculated") {
				t.Errorf("%q = %q, want it left uncalculated", line, got)
			}
		})
	}
}
