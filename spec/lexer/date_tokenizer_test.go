package lexer_test

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
)

// TestDateKeywordTokenization tests that date keywords are recognized
func TestDateKeywordTokenization(t *testing.T) {
	tests := []struct {
		input    string
		expected lexer.TokenType
	}{
		{"today", lexer.DATE_TODAY},
		{"tomorrow", lexer.DATE_TOMORROW},
		{"yesterday", lexer.DATE_YESTERDAY},
		{"this week", lexer.DATE_THIS_WEEK},
		{"this month", lexer.DATE_THIS_MONTH},
		{"this year", lexer.DATE_THIS_YEAR},
		{"next week", lexer.DATE_NEXT_WEEK},
		{"next month", lexer.DATE_NEXT_MONTH},
		{"next year", lexer.DATE_NEXT_YEAR},
		{"last week", lexer.DATE_LAST_WEEK},
		{"last month", lexer.DATE_LAST_MONTH},
		{"last year", lexer.DATE_LAST_YEAR},

		// Period abbreviations — with relative prefix.
		// Bare forms (CY / FY / CQ / FQ) collide with the notation
		// parser (Q1-Q4, FQ1-FQ4, FY2026, CY26), so users must use
		// the relative forms.
		{"this CY", lexer.DATE_THIS_YEAR},
		{"next CY", lexer.DATE_NEXT_YEAR},
		{"last CY", lexer.DATE_LAST_YEAR},
		{"this FY", lexer.DATE_THIS_FISCAL_YEAR},
		{"next FY", lexer.DATE_NEXT_FISCAL_YEAR},
		{"last FY", lexer.DATE_LAST_FISCAL_YEAR},
		{"this CQ", lexer.DATE_THIS_QUARTER},
		{"next CQ", lexer.DATE_NEXT_QUARTER},
		{"last CQ", lexer.DATE_LAST_QUARTER},
		{"this FQ", lexer.DATE_THIS_FISCAL_QUARTER},
		{"next FQ", lexer.DATE_NEXT_FISCAL_QUARTER},
		{"last FQ", lexer.DATE_LAST_FISCAL_QUARTER},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			lex := lexer.NewLexer(tt.input)
			tokens, err := lex.Tokenize()

			if err != nil {
				t.Fatalf("Tokenize(%q) error = %v", tt.input, err)
			}

			if len(tokens) < 1 {
				t.Fatalf("Tokenize(%q) returned no tokens", tt.input)
			}

			if tokens[0].Type != tt.expected {
				t.Errorf("Tokenize(%q) token type = %v, want %v",
					tt.input, tokens[0].Type, tt.expected)
			}
		})
	}
}

// TestDateLiteralTokenization tests date literal recognition.
// Token Value format (v2.0): "Month:Day:Year:HasExplicitDay" where
// the trailing field is "1" when the user wrote a day number in
// source, "0" otherwise. Discriminator drives the parser's choice
// between DateLiteral (specific date) and RelativeDateLiteral (bare
// month → Period). See U5 in the v2.0 plan.
func TestDateLiteralTokenization(t *testing.T) {
	tests := []struct {
		input         string
		expectedValue string // Format: "Month:Day:Year:HasExplicitDay"
	}{
		{"Dec 12", "December:12::1"},
		{"December 25", "December:25::1"},
		{"Dec 12 2026", "December:12:2026:1"},
		{"December 25 2025", "December:25:2025:1"},
		{"January 2026", "January:1:2026:0"}, // year-only, no explicit day
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			lex := lexer.NewLexer(tt.input)
			tokens, err := lex.Tokenize()

			if err != nil {
				t.Fatalf("Tokenize(%q) error = %v", tt.input, err)
			}

			if len(tokens) < 1 {
				t.Fatalf("Tokenize(%q) returned no tokens", tt.input)
			}

			if tokens[0].Type != lexer.DATE_LITERAL {
				t.Errorf("Tokenize(%q) token type = %v, want DATE_LITERAL",
					tt.input, tokens[0].Type)
			}

			if string(tokens[0].Value) != tt.expectedValue {
				t.Errorf("Tokenize(%q) value = %q, want %q",
					tt.input, string(tokens[0].Value), tt.expectedValue)
			}
		})
	}
}

// TestDurationLiteralTokenization tests duration literal recognition
func TestDurationLiteralTokenization(t *testing.T) {
	tests := []struct {
		input         string
		expectedValue string // Format: "value:unit:value:unit:..."
	}{
		{"2 days", "2:day"},
		{"3 weeks", "3:week"},
		{"1 month", "1:month"},
		{"2 weeks and 3 days", "2:week:3:day"},
		{"1 year and 6 months", "1:year:6:month"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			lex := lexer.NewLexer(tt.input)
			tokens, err := lex.Tokenize()

			if err != nil {
				t.Fatalf("Tokenize(%q) error = %v", tt.input, err)
			}

			if len(tokens) < 1 {
				t.Fatalf("Tokenize(%q) returned no tokens", tt.input)
			}

			if tokens[0].Type != lexer.DURATION_LITERAL {
				t.Errorf("Tokenize(%q) token type = %v, want DURATION_LITERAL",
					tt.input, tokens[0].Type)
			}

			if string(tokens[0].Value) != tt.expectedValue {
				t.Errorf("Tokenize(%q) value = %q, want %q",
					tt.input, string(tokens[0].Value), tt.expectedValue)
			}
		})
	}
}

// A decimal amount of a time unit is a duration literal, exactly like a
// whole amount, so "3.5 hours" converts and adds like "3 hours".
func TestDurationLiteralTokenization_DecimalAmounts(t *testing.T) {
	tests := []struct {
		input         string
		expectedValue string
	}{
		{"3.5 hours", "3.5:hour"},
		{"0.5 days", "0.5:day"},
		{".5 days", "0.5:day"},
		{"2.25 years", "2.25:year"},
		{"1.5 hours and 30 minutes", "1.5:hour:30:minute"},
		{"10 minutes", "10:minute"},
		{"7.50 hrs", "7.50:hour"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			tokens, err := lexer.NewLexer(tt.input).Tokenize()
			if err != nil {
				t.Fatalf("Tokenize(%q) error = %v", tt.input, err)
			}
			if tokens[0].Type != lexer.DURATION_LITERAL {
				t.Fatalf("Tokenize(%q) token type = %v, want DURATION_LITERAL", tt.input, tokens[0].Type)
			}
			if string(tokens[0].Value) != tt.expectedValue {
				t.Errorf("Tokenize(%q) value = %q, want %q", tt.input, string(tokens[0].Value), tt.expectedValue)
			}
		})
	}
}

// Decimal numbers that are not followed by a time unit are unaffected.
func TestDurationLiteralTokenization_DecimalNonDurationsUnchanged(t *testing.T) {
	for _, input := range []string{"3.5 kg", "3.5", "0.5 + 1", ".5 * 2", "3.5 meters", "1.5x", "3. hours"} {
		t.Run(input, func(t *testing.T) {
			tokens, _ := lexer.NewLexer(input).Tokenize()
			for _, tok := range tokens {
				if tok.Type == lexer.DURATION_LITERAL {
					t.Errorf("Tokenize(%q) produced a duration literal %q", input, tok.Value)
				}
			}
		})
	}
}
