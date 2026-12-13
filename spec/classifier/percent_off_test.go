package classifier

import "testing"

// "N% off" is a calculation only when every name in it is defined; prose
// that happens to contain "off" stays prose.
func TestPercentOffClassification(t *testing.T) {
	env := namesResolver{"price": true, "discount": true}
	cases := []struct {
		line string
		want LineType
	}{
		{"10% off $200", Calculation},
		{"10% off price", Calculation},
		{"discount off price", Calculation},
		{"price * 10% off", Calculation},
		{"lights off", Markdown},
		{"10% off the sofa", Markdown},
		{"discount off sofa", Markdown},
		{"music off tonight", Markdown},
	}
	for _, c := range cases {
		got, err := ClassifyLine(c.line, env)
		if err != nil {
			t.Fatalf("ClassifyLine(%q): %v", c.line, err)
		}
		if got != c.want {
			t.Errorf("ClassifyLine(%q) = %s, want %s", c.line, got, c.want)
		}
	}
}
