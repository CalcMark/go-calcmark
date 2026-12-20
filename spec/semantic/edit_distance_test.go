package semantic

import "testing"

func TestEditDistance(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"day", "day", 0},
		{"dya", "day", 1},
		{"hourr", "hour", 1},
		{"", "abc", 3},
		{"table", "daily", 3},
	}
	for _, c := range cases {
		if got := editDistance(c.a, c.b); got != c.want {
			t.Errorf("editDistance(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestClosestTimeUnitWord(t *testing.T) {
	cases := map[string]string{
		"hourr":  "hour",
		"minuts": "minute",
		"table":  "",
		"person": "",
		"ab":     "",
	}
	for word, want := range cases {
		if got := closestTimeUnitWord(word); got != want {
			t.Errorf("closestTimeUnitWord(%q) = %q, want %q", word, got, want)
		}
	}
}
