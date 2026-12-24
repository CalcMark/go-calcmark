package highlight

import (
	"slices"
	"strings"
	"testing"
)

// marked writes a line's tokens as source with each kind in brackets, so a
// test reads like the line: "[d:tax] = [v:rent] * 2".
func marked(tokens []Token) string {
	var b strings.Builder
	for _, t := range tokens {
		if t.Kind == "" {
			b.WriteString(t.Text)
			continue
		}
		b.WriteString("[" + string(t.Kind[0]) + ":" + t.Text + "]")
	}
	return b.String()
}

func TestLine(t *testing.T) {
	known := func(name string) bool {
		return slices.Contains([]string{"rent", "income", "a", "rate", "rates", "café"}, name)
	}
	cases := []struct{ source, want string }{
		{"", ""},
		{"rent = $1000", "[d:rent] = $1000"},
		{"  tax = rent * 2", "  [d:tax] = [v:rent] * 2"},
		{"rent + nope", "[v:rent] + nope"},
		{"avg(rent, 2)", "[f:avg]([v:rent], 2)"},
		{"average of 3, rent", "[f:average of] 3, [v:rent]"},
		{"compound $1000 by 5% over 10 years", "[f:compound] $1000 [k:by] 5% [k:over] 10 years"},
		{"x = rent as napkin", "[d:x] = [v:rent] [k:as] [k:napkin]"},
		{"~rent * 2", "[k:~][v:rent] * 2"},
		{"end of this month", "[k:end of] [k:this month]"},
		{"2 weeks ago", "2 weeks [k:ago]"},
		// The article in "as a % of" is not the variable a.
		{"rent as a % of income", "[v:rent] [k:as] [k:a] [k:%] [k:of] [v:income]"},
		{"rent * a % income", "[v:rent] * [v:a] % [v:income]"},
		// A global is a name too, in both of its spellings.
		{"x = 2 * @globals.rate", "[d:x] = 2 * [v:@globals.rate]"},
		{"x = 2 * @rate", "[d:x] = 2 * [v:@rate]"},
		// A column of a table is coloured with its table.
		{"rates.hc * 2", "[v:rates.hc] * 2"},
		// "in" is inches when nothing follows it to convert to.
		{"5 in + 1 cm", "5 in + 1 cm"},
		{"5 in in cm", "5 in [k:in] cm"},
		{"rent in EUR", "[v:rent] [k:in] EUR"},
		// Offsets count characters, not bytes.
		{"café = €5 in USD", "[d:café] = €5 [k:in] USD"},
		{"x = café * π + rent", "[d:x] = [v:café] * π + [v:rent]"},
		// A variable's name wins over a function's, except in a call.
		{"rate == 2", "[v:rate] == 2"},
		// A line the lexer can't read stays plain.
		{`x = "hi`, `x = "hi`},
	}
	for _, c := range cases {
		tokens := Line(c.source, known)
		if got := marked(tokens); got != c.want {
			t.Errorf("Line(%q)\n got %s\nwant %s", c.source, got, c.want)
		}
	}
}

// Tools rebuild the line from its tokens, so no character may be lost.
func FuzzLineKeepsEveryCharacter(f *testing.F) {
	for _, seed := range []string{"a = 1", "€5 in USD", "x = 1,000 m", "@", "a.b.c", "\t~2", "½ + 1", "10k as a % of 3"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if strings.ContainsAny(source, "\r\n") {
			return
		}
		var got strings.Builder
		for _, tok := range Line(source, func(string) bool { return true }) {
			got.WriteString(tok.Text)
		}
		if got.String() != source {
			t.Errorf("tokens of %q join to %q", source, got.String())
		}
	})
}
