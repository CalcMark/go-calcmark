package ast

import "testing"

func TestDurationLiteralUnitWord(t *testing.T) {
	cases := map[string]string{
		"3 h":                "h",
		"3h":                 "h",
		"3.5 hours":          "hours",
		".5 s":               "s",
		"1,000 ms":           "ms",
		"2 hours and 5 min":  "",
		"3 weeks and 4 days": "",
		"":                   "",
	}
	for src, want := range cases {
		d := &DurationLiteral{SourceText: src}
		if got := d.UnitWord(); got != want {
			t.Errorf("UnitWord(%q) = %q, want %q", src, got, want)
		}
	}
}
