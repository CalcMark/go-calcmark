package document

import (
	"strings"
	"testing"
)

// A conversion after a sum converts everything before it, whichever of
// "in", "to" and "as" spells it (go-calcmark#245).
func TestConversionConvertsTheSum(t *testing.T) {
	rates := []string{"EUR_USD: 1.10", "USD_GBP: 0.80"}
	tests := []struct {
		name string
		body string // @ stands for the conversion word
		want string
	}{
		// 1. At the end of a sum, the whole sum.
		{"length", "1 km + 500 m @ m", "1,500 m"},
		{"difference", "1 km - 200 m @ m", "800 m"},
		{"duration", "2 hours + 30 min @ minutes", "150 minutes"},
		{"variables", "x = 10 km\ny = 500 m\nx + y @ m", "10,500 m"},
		{"plain number first", "5 + 10 km @ m", "15,000 m"},
		{"product inside the sum", "1 km + 2 * 500 m @ m", "2,000 m"},
		{"between dates", "Jan 1 2027 - Dec 4 2026 @ weeks", "4 weeks"},
		{"money", "10 USD + 5 USD @ GBP", "£12.00"},
		{"money and a percentage", "100 USD + 10% @ GBP", "£88.00"},

		// 2. Different currencies are converted, then added.
		{"two currencies", "$100 + €50 @ USD", "$155.00"},
		{"two currencies, subtracted", "$100 - €50 @ USD", "$45.00"},
		{"two currencies, target second", "€50 + $100 @ USD", "$155.00"},
		{"three currencies", "$100 + €50 + £8 @ USD", "$165.00"},
		{"two currencies in variables", "a = $100\nb = €50\na + b @ USD", "$155.00"},
		{"product of another currency", "$100 + 2 * €50 @ USD", "$210.00"},
		{"two currencies in parentheses", "($100 + €50) @ USD", "$155.00"},
		{"missing rate", "$100 + €50 @ GBP", "no exchange rate defined for EUR → GBP; add to frontmatter: exchange:\n  EUR_GBP: <rate>"},
		{"money to a length", "$100 + €50 @ km", "cannot convert currency (USD) to unit 'km'; use a currency code like USD, EUR, GBP"},

		// 3. In the middle, what comes before it.
		{"length, then more", "1 km @ m + 500 m", "1.5 km"},
		{"money, then more", "10 USD @ GBP + 1 GBP", "£9.00"},
		{"sum, then more", "$100 + €50 @ GBP + £1", "no exchange rate defined for EUR → GBP; add to frontmatter: exchange:\n  EUR_GBP: <rate>"},
		{"twice", "1 km @ m + 500 m @ cm", "150,000 cm"},

		// 4. Every word takes every kind of target.
		{"rate", "10 km/hour @ m/s", "2.778 m/s"},
		{"rate, spelled out", "10 km/hour @ m per second", "2.778 m/s"},
		{"two-word unit", "10 km @ nautical miles", "5.4 nautical miles"},

		// Unchanged.
		{"parentheses", "(1 km + 500 m) @ m", "1,500 m"},
		{"parentheses around the conversion", "$100 + (€50 @ USD)", "$155.00"},
		{"product", "10 km * 2 @ m", "20,000 m"},
		{"each side of a comparison", "10 km > 500 m @ m", "true"},
	}
	for _, tt := range tests {
		for _, word := range []string{"in", "to", "as"} {
			body := strings.ReplaceAll(tt.body, "@", word)
			t.Run(tt.name+"/"+word, func(t *testing.T) {
				if got := evalLast(t, rates, body); got != tt.want {
					t.Errorf("%q = %q, want %q", body, got, tt.want)
				}
			})
		}
	}
}

// The display words and "% of" stay with "as", and prose that ends in "to"
// and a word that is also a currency code stays prose.
func TestConversionWordsKeepTheirLimits(t *testing.T) {
	rates := []string{"EUR_USD: 1.10"}
	for _, tt := range []struct{ body, want string }{
		{"1 km + 500 m as napkin", "~1.5 km"},
		{"1 km + 500 m in m as napkin", "~1.5 km"},
		{"$50 + $50 as % of $400", "25%"},
		{"$100 + €50", "cannot + different currencies: USD and EUR"},
		{"5 miles + 3 miles to top", `"to top" isn't part of the calculation`},
		{"1 km + 500 m to napkin", `"to napkin" isn't part of the calculation`},
	} {
		t.Run(tt.body, func(t *testing.T) {
			if got := evalLast(t, rates, tt.body); got != tt.want {
				t.Errorf("%q = %q, want %q", tt.body, got, tt.want)
			}
		})
	}
}
