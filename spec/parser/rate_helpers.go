package parser

import (
	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
)

// isRatioDenominator reports whether name can follow a slash as the unit a
// rate is per: a time unit ("MB/s") or any standard unit ("g/mol", "mol/L",
// "$/kg"). Custom words are left alone after a slash, so "total/count"
// stays a division; "per" accepts them instead ("8 people per table").
// Time wins where a symbol is both ("m" is minute after a slash).
func isRatioDenominator(name string) bool {
	return isTimeUnit(name) || units.CategoryForUnit(name) != units.CategoryCustom
}

// parseCapacityValue parses a capacity value for "at ... per UNIT" syntax.
// This handles quantities (2 TB) and slash-rates (450 req/s) but does NOT consume "per".
// The "per" keyword is reserved for the capacity syntax, not rate syntax.
// IMPORTANT: This also does NOT consume "/" followed by a non-time-unit identifier,
// as that "/" should be parsed as part of the capacity syntax (e.g., "2 TB/disk").
func (p *RecursiveDescentParser) parseCapacityValue() (ast.Node, error) {
	// Parse the base expression
	left, err := p.parseExponent()
	if err != nil {
		return nil, err
	}

	// Check for slash-rate syntax: "450 req/s"
	// We need to handle multiply/divide to get the full value
	for p.check(lexer.MULTIPLY) || p.check(lexer.DIVIDE) {
		// Special handling for DIVIDE: check if it's a rate or capacity syntax
		if p.check(lexer.DIVIDE) {
			// Look ahead to see what follows the /
			// Save position to potentially backtrack
			savedPos := p.current

			p.advance() // consume the /

			// Check if next token is an identifier
			if p.check(lexer.IDENTIFIER) {
				nextIdent := string(p.peek().Value)
				if isTimeUnit(nextIdent) {
					// It's a rate (e.g., "450 req/s") - consume the time unit
					p.advance()
					left = &ast.RateLiteral{
						Amount:     left,
						PerUnit:    nextIdent,
						SourceText: "",
						Range:      p.spanFromNode(left),
					}
					continue
				} else {
					// It's capacity syntax (e.g., "2 TB/disk") - backtrack
					// Leave the "/" and identifier for the main parser
					p.current = savedPos
					break
				}
			}

			// Not an identifier after /, treat as division
			right, err := p.parseExponent()
			if err != nil {
				return nil, err
			}
			left = &ast.BinaryOp{
				Operator: "/",
				Left:     left,
				Right:    right,
			}
			continue
		}

		// Handle MULTIPLY
		p.advance() // consume the *
		right, err := p.parseExponent()
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryOp{
			Operator: "*",
			Left:     left,
			Right:    right,
		}
	}

	return left, nil
}

// tryParseRateFromDivision attempts to parse a rate from a division operator
// followed by a denominator unit (see isRatioDenominator).
// Returns (rateNode, true) if successful, (nil, false) otherwise.
// This is a pure function that doesn't modify parser state except for advancing tokens if successful.
//
// When the left operand is a bare identifier (variable reference) AND the slash
// is spaced ("total / days"), the expression is treated as division, not a rate.
// Tight slash syntax ("weekly_posts/week") is still parsed as a rate even with
// an identifier on the left — the lack of whitespace signals rate intent.
func (p *RecursiveDescentParser) tryParseRateFromDivision(left ast.Node, divideOp lexer.Token) (*ast.RateLiteral, bool) {
	// Check if next token is a denominator unit ("s" in "100 MB/s", "mol" in "18 g/mol")
	if !p.check(lexer.IDENTIFIER) {
		return nil, false
	}

	perUnit := string(p.peek().Value)
	if !isRatioDenominator(perUnit) {
		return nil, false
	}

	// When the left side is an identifier, use whitespace to disambiguate:
	//   "weekly_posts/week"  → tight slash → rate (no space between / and time unit)
	//   "total / days"       → spaced slash → division (variable reference)
	if _, isIdent := left.(*ast.Identifier); isIdent {
		if divideOp.EndPos != p.peek().StartPos {
			return nil, false
		}
	}

	// Success - consume the denominator unit and create rate
	p.advance()
	return &ast.RateLiteral{
		Amount:     left,
		PerUnit:    perUnit,
		SourceText: "",
		Range:      p.spanFromNode(left),
	}, true
}
