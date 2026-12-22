package parser

import (
	"fmt"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
)

// parseMultiplicative parses multiplication, division and modulus.
// Multiplicative → Exponent ( ('*'|'/'|'%') Exponent )*
func (p *RecursiveDescentParser) parseMultiplicative() (ast.Node, error) {
	left, err := p.parseExponent()
	if err != nil {
		return nil, err
	}

	for p.match(lexer.MULTIPLY, lexer.DIVIDE, lexer.MODULUS) {
		op := p.previous()

		// Special case: Check if DIVIDE might be a rate (e.g., "100 MB/s")
		// Use helper to try parsing as a rate first
		if op.Type == lexer.DIVIDE {
			// A unit binds tighter than arithmetic: in "2 mol * 18 g/mol"
			// and "36 g / 18 g/mol" the "/mol" belongs to "18 g", not to
			// the whole product or quotient on its left.
			if bin, ok := left.(*ast.BinaryOp); ok && isArithmeticOp(bin.Operator) && hasUnitLiteral(bin.Right) {
				if rate, ok := p.tryParseRateFromDivision(bin.Right, op); ok {
					left = &ast.BinaryOp{
						Operator: bin.Operator,
						Spelled:  bin.Spelled,
						Left:     bin.Left,
						Right:    rate,
						Range:    ast.SpanNodes(bin.Left, rate),
					}
					continue
				}
			}
			if rate, ok := p.tryParseRateFromDivision(left, op); ok {
				left = rate
				// Continue to allow further operations: (100 MB/s * 3600)
				// This works because the rate is now 'left' and the loop continues
				continue
			}
		}

		// Not a rate, parse as normal binary operation
		right, err := p.parseExponent()
		if err != nil {
			return nil, err
		}

		// After parsing right operand for division, check if it should be a rate too
		// This handles expressions like (10 req/s / 5 req/s)
		if op.Type == lexer.DIVIDE {
			if rate, ok := p.tryParseRateFromDivision(right, op); ok {
				right = rate
			}
		}

		left = &ast.BinaryOp{
			Operator: string(op.Value),
			Spelled:  spelledOperator(op),
			Left:     left,
			Right:    right,
			Range:    ast.SpanNodes(left, right),
		}
	}

	// CRITICAL: Check for "downtime" identifier BEFORE checking for PER
	// This prevents "99.9% downtime per month" from being parsed as a rate
	// Must check: percentage/number + "downtime" + "per" + timeunit
	if p.check(lexer.IDENTIFIER) && string(p.peek().Value) == "downtime" {
		downtimeToken := p.peek()
		p.advance() // Consume "downtime"

		// Expect "per" keyword
		if !p.match(lexer.PER) {
			return nil, p.error("expected 'per' after 'downtime'")
		}

		// Parse time period (identifier like "month", "year", etc.)
		if !p.match(lexer.IDENTIFIER) {
			return nil, p.error("expected time period after 'downtime per'")
		}
		timePeriod := p.previous()

		// Validate it's a valid time unit
		if !isTimeUnit(string(timePeriod.Value)) {
			return nil, p.error(fmt.Sprintf("'%s' is not a valid time unit", timePeriod.Value))
		}

		// Create function call: downtime(left, time_period_identifier)
		return &ast.FunctionCall{
			Name: "downtime",
			Arguments: []ast.Node{
				left,
				&ast.Identifier{Name: string(timePeriod.Value)},
			},
			Range: rangeOrFallback(left, downtimeToken),
		}, nil
	}

	// Check for rate with "per" keyword: "5 GB per day"
	// But skip if left is already a RateLiteral (from slash syntax)
	if _, isRate := left.(*ast.RateLiteral); !isRate {
		if p.match(lexer.PER) {
			// When LHS is an Identifier (potentially a rate variable),
			// `<rate> per <period>` desugars to convert_rate(rate, period).
			// The period can be a bare time-unit identifier (fast path),
			// a variable holding a Duration, or a duration literal — runtime
			// extracts the unit. Anything else is rate creation, which still
			// requires a bare time-unit identifier.
			if _, isIdent := left.(*ast.Identifier); isIdent {
				rhs, err := p.parsePerRHS(left.GetRange())
				if err != nil {
					return nil, err
				}
				return &ast.FunctionCall{
					Name:      "convert_rate",
					Arguments: []ast.Node{left, rhs},
					Range:     left.GetRange(),
				}, nil
			}

			// Rate creation: `5 GB per day`, `18 g per mol`, `8 people per table`.
			// The RHS is a bare unit word: a time unit, a standard unit, or
			// a custom one, since "per" states the intent outright.
			if !p.match(lexer.IDENTIFIER) {
				return nil, p.error(fmt.Sprintf("expected a unit after 'per' (e.g. %s, or mol, L, kg)", joinedTimeUnits()))
			}
			perUnit := string(p.previous().Value)

			left = &ast.RateLiteral{
				Amount:     left,
				PerUnit:    perUnit,
				ViaPer:     true,
				SourceText: "",
				Range:      p.spanFromNode(left),
			}
		}
	}

	// Check for "over" keyword: "100 MB/s over 1 day"
	// Natural syntax for accumulate(rate, time_period)
	if p.check(lexer.OVER) {
		overToken := p.peek()
		p.advance() // consume OVER

		// Parse duration/time period
		duration, err := p.parseExponent()
		if err != nil {
			return nil, err
		}

		// Create function call: accumulate(left, duration)
		return &ast.FunctionCall{
			Name:      "accumulate",
			Arguments: []ast.Node{left, duration},
			Range:     rangeOrFallback(left, overToken),
		}, nil
	}

	// Check for "per" after a rate (conversion context)
	// Example: "(100 MB/day) per second" — converts existing rate.
	// Same NL contract as the Identifier-LHS branch above: the period
	// can be a bare time-unit identifier, a Duration variable, or a
	// duration literal.
	if _, isRate := left.(*ast.RateLiteral); isRate {
		if p.match(lexer.PER) {
			rhs, err := p.parsePerRHS(left.GetRange())
			if err != nil {
				return nil, err
			}
			return &ast.FunctionCall{
				Name:      "convert_rate",
				Arguments: []ast.Node{left, rhs},
				Range:     left.GetRange(),
			}, nil
		}
	}

	// Check for "at" keyword: "10 TB at 2 TB per disk"
	// Natural syntax for capacity(demand, capacity_per_unit, unit, buffer?)
	// Returns a Quantity with the specified unit
	if p.match(lexer.AT) {
		// Parse capacity expression - use parseExponent() to avoid consuming "per"
		// The "per" keyword belongs to our syntax, not a rate expression
		capacityExpr, err := p.parseCapacityValue()
		if err != nil {
			return nil, err
		}

		// Require "per" keyword OR "/" operator
		// Supports both: "10 TB at 2 TB per disk" and "10 TB at 2 TB/disk"
		var unitName string
		if p.match(lexer.PER) {
			// "per disk" syntax
			if !p.match(lexer.IDENTIFIER) {
				return nil, p.error("expected unit name after 'per' (e.g., 'disk', 'server', 'crate')")
			}
			unitName = string(p.previous().Value)
		} else if p.match(lexer.DIVIDE) {
			// "/disk" syntax
			if !p.match(lexer.IDENTIFIER) {
				return nil, p.error("expected unit name after '/' (e.g., 'disk', 'server', 'crate')")
			}
			unitName = string(p.previous().Value)
		} else {
			return nil, p.error("expected 'per' or '/' after capacity in 'X at Y per UNIT' syntax")
		}
		unitNode := &ast.Identifier{
			Name:  unitName,
			Range: left.GetRange(),
		}

		// Check for optional "with N% buffer"
		var args []ast.Node
		if p.match(lexer.WITH) {
			// Parse buffer percentage
			bufferExpr, err := p.parseExponent()
			if err != nil {
				return nil, err
			}

			// Require "buffer" keyword after the percentage
			if !p.match(lexer.IDENTIFIER) || p.previous().Value != "buffer" {
				return nil, p.error("expected 'buffer' after percentage in 'with N% buffer' syntax")
			}

			args = []ast.Node{left, capacityExpr, unitNode, bufferExpr}
		} else {
			args = []ast.Node{left, capacityExpr, unitNode}
		}

		// Create function call: capacity(demand, capacity_per_unit, unit, buffer?)
		return &ast.FunctionCall{
			Name:      "capacity",
			Arguments: args,
			Range:     left.GetRange(),
		}, nil
	}

	return left, nil
}

// isArithmeticOp reports whether op is multiplication or division, the two
// operators a trailing "/unit" must not swallow.
func isArithmeticOp(op string) bool {
	return op == "*" || op == "/"
}

// hasUnitLiteral reports whether node is a literal carrying a unit
// ("18 g", "$4"), the only operand a trailing "/unit" re-attaches to.
func hasUnitLiteral(node ast.Node) bool {
	switch node.(type) {
	case *ast.QuantityLiteral, *ast.CurrencyLiteral:
		return true
	}
	return false
}

// parsePerRHS parses the right-hand side of the NL `<rate> per <period>`
// conversion form. The fast path is a bare time-unit identifier
// (`day`, `quarter`, `s`) — returned as an Identifier node so the
// interpreter treats the name as the target unit.
//
// Otherwise the RHS is parsed as a full expression (parseExponent) so a
// variable holding a Duration or a duration literal like `1 day` can
// stand in for the period. The runtime extracts the unit from the
// evaluated value; the numerical magnitude is ignored.
//
// fallbackRange is used as the Range for the synthesized Identifier
// when we take the fast path.
func (p *RecursiveDescentParser) parsePerRHS(fallbackRange *ast.Range) (ast.Node, error) {
	// Fast path: bare IDENTIFIER that's a recognized time unit.
	if p.check(lexer.IDENTIFIER) {
		name := string(p.peek().Value)
		if isTimeUnit(name) {
			p.advance()
			return &ast.Identifier{
				Name:  name,
				Range: fallbackRange,
			}, nil
		}
	}
	// Defer to runtime — RHS can be a Duration variable, a duration
	// literal, or an unknown identifier that the interpreter will
	// report cleanly.
	return p.parseExponent()
}

// joinedTimeUnits returns the comma-separated canonical time-unit list
// used in parse-time diagnostics so users see what's accepted after
// `per`. Kept here (rather than in the identifiers package) so the
// parser package stays free of an interpreter-layer dependency.
func joinedTimeUnits() string {
	return "second, minute, hour, day, week, month, quarter, year"
}

// spelledOperator returns the sign the reader typed when it differs from
// the operator's canonical form ("x" or "×" for "*", "÷" for "/").
func spelledOperator(op lexer.Token) string {
	if op.OriginalText != "" && op.OriginalText != op.Value {
		return op.OriginalText
	}
	return ""
}
