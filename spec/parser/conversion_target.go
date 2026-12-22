package parser

import (
	"fmt"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
)

// parseConversionTarget parses the unit or currency that value is converted
// to, after "in", "to" or "as": one word, several words ("nautical miles"),
// hyphenated ("pound-force"), or a rate ("m/s", "inch per second").
func (p *RecursiveDescentParser) parseConversionTarget(value ast.Node) (*ast.UnitConversion, error) {
	if !p.match(lexer.IDENTIFIER, lexer.CURRENCY_CODE) {
		return nil, p.error("expected unit name or currency code after 'in'")
	}
	targetUnit := p.previous()
	targetUnitName := string(targetUnit.Value)

	// Check for multi-word target unit: "in nautical miles", "in meters per second squared"
	if p.check(lexer.IDENTIFIER) {
		nextWord := string(p.peek().Value)
		if multiWordUnit := units.IsMultiWordUnit(targetUnitName, nextWord); multiWordUnit != "" {
			p.advance() // Consume the second word
			targetUnitName = multiWordUnit

			// Check for 3rd word: "in meters per second"
			if p.check(lexer.IDENTIFIER) {
				thirdWord := string(p.peek().Value)
				if multiWordUnit3 := units.IsMultiWordUnit(targetUnitName, thirdWord); multiWordUnit3 != "" {
					p.advance() // Consume the third word
					targetUnitName = multiWordUnit3

					// Check for 4th word: "in meters per second squared"
					if p.check(lexer.IDENTIFIER) {
						fourthWord := string(p.peek().Value)
						if multiWordUnit4 := units.IsMultiWordUnit(targetUnitName, fourthWord); multiWordUnit4 != "" {
							p.advance() // Consume the fourth word
							targetUnitName = multiWordUnit4
						}
					}
				}
			}
		}
	}

	// Check for hyphenated target unit: "in pound-force", "in newton-seconds"
	if p.check(lexer.MINUS) {
		savedPos := p.current
		p.advance() // Consume MINUS
		if p.check(lexer.IDENTIFIER) {
			nextWord := string(p.peek().Value)
			if hyphenUnit := units.IsHyphenatedUnit(targetUnitName, nextWord); hyphenUnit != "" {
				p.advance() // Consume the second word
				targetUnitName = hyphenUnit

				// Check for triple-hyphenated: "in pound-force-seconds"
				if p.check(lexer.MINUS) {
					savedPos3 := p.current
					p.advance() // Consume second MINUS
					if p.check(lexer.IDENTIFIER) {
						thirdWord := string(p.peek().Value)
						if tripleUnit := units.IsHyphenatedTripleUnit(targetUnitName, thirdWord); tripleUnit != "" {
							p.advance() // Consume the third word
							targetUnitName = tripleUnit
						} else {
							p.current = savedPos3
						}
					} else {
						p.current = savedPos3
					}
				}
			} else {
				p.current = savedPos
			}
		} else {
			p.current = savedPos
		}
	}

	// Check for rate target unit: "in inch/s", "in inch per second", "in mmol/mL"
	var targetTimeUnit string
	if p.match(lexer.DIVIDE) {
		// Rate syntax: "in inch/s", "in mmol/mL"
		if !p.match(lexer.IDENTIFIER) {
			return nil, p.error("expected a unit after '/' in rate conversion")
		}
		perUnit := string(p.previous().Value)
		if !isRatioDenominator(perUnit) {
			return nil, p.error(fmt.Sprintf("'%s' is not a unit a rate can be per (try a time unit like hour, or a unit like mol, L, kg)", perUnit))
		}
		targetTimeUnit = perUnit
	} else if p.match(lexer.PER) {
		// Natural syntax: "in inch per second", "in g per mmol"
		if !p.match(lexer.IDENTIFIER) {
			return nil, p.error("expected a unit after 'per' in rate conversion")
		}
		targetTimeUnit = string(p.previous().Value)
	}

	// Resolve time unit abbreviations for duration-only conversions (e.g., "ms" → "millisecond")
	// Only normalize when there's no rate time unit (targetTimeUnit == ""),
	// to avoid converting quantity units like "m" (meters) to "minute".
	if targetTimeUnit == "" {
		targetUnitName = resolveConversionTarget(targetUnitName)
	}

	return &ast.UnitConversion{
		Quantity:       value,
		TargetUnit:     targetUnitName,
		TargetTimeUnit: targetTimeUnit,
		Range:          value.GetRange(),
	}, nil
}
