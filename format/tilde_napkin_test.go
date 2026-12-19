package format

import "testing"

// lastResult evaluates source and returns the last result of the first
// calculation block.
func lastResult(t *testing.T, source string) JSONResult {
	t.Helper()
	doc := formatJSON(t, source, Options{})
	block := findCalcBlock(doc)
	if block == nil || len(block.Results) == 0 {
		t.Fatalf("no calculation result for %q", source)
	}
	return block.Results[len(block.Results)-1]
}

// A "~" right before a value is shorthand for "as napkin" on that value:
// the line shows the same estimate, marked approximate.
func TestTildeShowsTheNapkinEstimate(t *testing.T) {
	cases := []struct{ name, source, want string }{
		{"number", "a = ~1234567\n", "~1.2M"},
		{"currency", "a = ~$1234567\n", "~$1.2M"},
		{"quantity", "a = ~432000 MB\n", "~430 GB"},
		{"variable", "n = 1143000\nb = ~n\n", "~1.1M"},
		{"group", "a = ~(1234567 * 2)\n", "~2.5M"},
		{"bare expression", "~1234567\n", "~1.2M"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := lastResult(t, c.source)
			if r.Value != c.want {
				t.Errorf("%q shows %q, want %q", c.source, r.Value, c.want)
			}
			if !r.IsApproximate {
				t.Errorf("%q is not marked approximate", c.source)
			}
		})
	}
}

// "~x" and "x as napkin" are the same calculation.
func TestTildeMatchesAsNapkin(t *testing.T) {
	values := []string{"47", "-47", "8734", "1234567", "$1234567", "100 MB", "3 days", "2/3", "rate", "(rate * 12)", "15%"}
	for _, v := range values {
		t.Run(v, func(t *testing.T) {
			pre := "rate = 4321\n"
			tilde := lastResult(t, pre+"x = ~"+v+"\n")
			napkin := lastResult(t, pre+"x = "+v+" as napkin\n")
			if tilde.Value != napkin.Value || tilde.IsApproximate != napkin.IsApproximate {
				t.Errorf("~%s = %q (approx %v), %s as napkin = %q (approx %v)",
					v, tilde.Value, tilde.IsApproximate, v, napkin.Value, napkin.IsApproximate)
			}
		})
	}
}

// "~" binds to the value right after it, like a minus sign does.
func TestTildeAppliesToTheNextValueOnly(t *testing.T) {
	r := lastResult(t, "a = ~1234567 + 1\n")
	want := lastResult(t, "a = (1234567 as napkin) + 1\n")
	if r.Value != want.Value {
		t.Errorf("~1234567 + 1 = %q, want %q", r.Value, want.Value)
	}
}

// Prose that happens to use "~" stays prose.
func TestTildeProseStaysText(t *testing.T) {
	lines := []string{
		"~~struck out~~",
		"~~5~~",
		"Growth rose to ~68% in Q3",
		"about ~ 5 people came",
		"~5 people came to the party",
		"we left ~30 minutes later",
	}
	for _, line := range lines {
		t.Run(line, func(t *testing.T) {
			doc := formatJSON(t, line+"\n", Options{})
			if b := findCalcBlock(doc); b != nil && len(b.Results) > 0 {
				t.Errorf("%q calculated to %q; want it to stay text", line, b.Results[0].Value)
			}
		})
	}
}
