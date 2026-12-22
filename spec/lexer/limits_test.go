package lexer

import (
	"errors"
	"strings"
	"testing"
)

// limitErrorOf tokenizes input and returns its LimitError, or nil when the
// input lexes cleanly. Any other error fails the test.
func limitErrorOf(t *testing.T, input string) *LimitError {
	t.Helper()
	_, err := NewLexer(input).Tokenize()
	if err == nil {
		return nil
	}
	var limit *LimitError
	if !errors.As(err, &limit) {
		t.Fatalf("Tokenize error = %v (%T), want a *LimitError", err, err)
	}
	return limit
}

func TestNumberLengthLimit(t *testing.T) {
	digits := func(n int) string { return strings.Repeat("7", n) }
	const tooLong = "number literal exceeds maximum length of 100 characters"

	accepted := map[string]string{
		"100 digits":                   digits(100),
		"100 with the decimal point":   "1." + digits(98),
		"100 with a suffix":            digits(99) + "k",
		"100 with an exponent":         digits(96) + "e+10",
		"underscores do not count":     "7" + strings.Repeat("_777", 33),
		"100 digits before a unit":     digits(100) + " kg",
		"100 digits touching a unit":   digits(100) + "kg",
		"100 digits before a duration": digits(100) + " days",
		"100 with the fraction slash":  "1/" + digits(98),
		"short scientific notation":    "1e30",
	}
	for name, input := range accepted {
		t.Run("accepts "+name, func(t *testing.T) {
			if err := limitErrorOf(t, input); err != nil {
				t.Errorf("got %v, want no error", err)
			}
		})
	}

	rejected := map[string]string{
		"101 digits":                   digits(101),
		"101 with the decimal point":   "1." + digits(99),
		"101 with a suffix":            digits(100) + "k",
		"101 with a percent sign":      digits(100) + "%",
		"101 with an exponent":         digits(97) + "e+10",
		"101 digits before a unit":     digits(101) + " kg",
		"101 digits touching a unit":   digits(101) + "kg",
		"101 digits before a duration": digits(101) + " days",
		"101 with the fraction slash":  "1/" + digits(99),
		"101 digits of dollars":        "$" + digits(101),
		"101 digits of a coded amount": "USD" + digits(101),
	}
	for name, input := range rejected {
		t.Run("rejects "+name, func(t *testing.T) {
			err := limitErrorOf(t, "x = "+input)
			if err == nil {
				t.Fatal("got no error, want a LimitError")
			}
			if err.Message != tooLong {
				t.Errorf("message = %q, want %q", err.Message, tooLong)
			}
			if err.Line != 1 || err.Column < 5 {
				t.Errorf("position = %d:%d, want the literal on line 1", err.Line, err.Column)
			}
		})
	}
}

func TestIdentifierLengthLimit(t *testing.T) {
	name := func(n int) string { return strings.Repeat("a", n) }
	if err := limitErrorOf(t, name(256)+" = 1"); err != nil {
		t.Errorf("256 characters: got %v, want no error", err)
	}
	for label, input := range map[string]string{
		"a name":         name(257) + " = 1",
		"a unit":         "x = 5 " + name(257),
		"a touching one": "x = 5" + name(257),
	} {
		err := limitErrorOf(t, input)
		if err == nil {
			t.Errorf("%s of 257 characters: got no error, want a LimitError", label)
			continue
		}
		if want := "identifier exceeds maximum length of 256 characters"; err.Message != want {
			t.Errorf("%s: message = %q, want %q", label, err.Message, want)
		}
	}
}

// Callers that look for a *LexerError keep finding one.
func TestLimitErrorIsALexerError(t *testing.T) {
	_, err := NewLexer(strings.Repeat("a", 257)).Tokenize()
	var lexErr *LexerError
	if !errors.As(err, &lexErr) {
		t.Fatalf("errors.As(%T, *LexerError) = false", err)
	}
	if lexErr.Error() != err.Error() {
		t.Errorf("text = %q, want %q", err.Error(), lexErr.Error())
	}
}
