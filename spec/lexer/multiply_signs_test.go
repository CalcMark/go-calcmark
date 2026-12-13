package lexer

import "testing"

func TestMultiplySignTokens(t *testing.T) {
	cases := []struct {
		src      string
		wantType TokenType
		wantOrig string
		index    int
	}{
		{"3 x 4", MULTIPLY, "x", 1},
		{"3 X 4", MULTIPLY, "X", 1},
		{"3 × 4", MULTIPLY, "×", 1},
		{"12 ÷ 4", DIVIDE, "÷", 1},
		{"$35 x 18", MULTIPLY, "x", 2},
		{"(1) x 2", MULTIPLY, "x", 3},
	}
	for _, c := range cases {
		toks, err := NewLexer(c.src).Tokenize()
		if err != nil {
			t.Fatalf("%q: %v", c.src, err)
		}
		got := toks[c.index]
		if got.Type != c.wantType || got.OriginalText != c.wantOrig {
			t.Errorf("%q token %d = %s(%q, orig %q), want %s orig %q", c.src, c.index, got.Type, got.Value, got.OriginalText, c.wantType, c.wantOrig)
		}
	}
}

// x that is not between two values stays a name or a unit.
func TestLetterXStaysANameOrUnit(t *testing.T) {
	cases := map[string]TokenType{
		"5 x":    QUANTITY,
		"x * 2":  IDENTIFIER,
		"2 * x":  NUMBER, // first token; x is checked below
		"x = 5":  IDENTIFIER,
		"box x5": IDENTIFIER,
	}
	for src, first := range cases {
		toks, err := NewLexer(src).Tokenize()
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if toks[0].Type != first {
			t.Errorf("%q first token = %s, want %s", src, toks[0].Type, first)
		}
		for _, tk := range toks {
			if tk.Type == MULTIPLY && tk.OriginalText == "x" {
				t.Errorf("%q: x read as multiply", src)
			}
		}
	}
}
