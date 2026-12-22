package parser

import (
	"strings"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
)

// matchConversionTo consumes a "to" that converts value, as in "32 USD to
// GBP" or "10 km to m". "to" is an ordinary word, so it converts only when
// a known unit or a currency follows: "5 miles to go" and "9 to 5" are
// left alone.
func (p *RecursiveDescentParser) matchConversionTo(value ast.Node) bool {
	if !p.checkIdentValue("to") {
		return false
	}
	target := p.peekAhead(1)
	name := string(target.Value)
	switch target.Type {
	case lexer.IDENTIFIER:
		if !p.isUnitTarget(name) && !(isCurrencyWord(name) && canBeMoney(value)) {
			return false
		}
	case lexer.CURRENCY_CODE:
		if !isCurrencyWord(name) || !canBeMoney(value) {
			return false
		}
	default:
		return false
	}
	p.advance() // consume "to"
	return true
}

// isUnitTarget reports whether name, the word after "to", is a unit or
// time unit, or starts one of two words ("nautical miles").
func (p *RecursiveDescentParser) isUnitTarget(name string) bool {
	if _, ok := units.NormalizeUnitName(name); ok || isTimeUnit(name) {
		return true
	}
	next := p.peekAhead(2)
	return next.Type == lexer.IDENTIFIER && units.IsMultiWordUnit(name, string(next.Value)) != ""
}

// isCurrencyWord reports whether name is a currency code in any case. A
// lowercase code is still a conversion, so its error can suggest capitals.
func isCurrencyWord(name string) bool {
	return types.IsISOCurrency(strings.ToUpper(name))
}

// canBeMoney reports whether value could be an amount of money. Some codes
// are everyday words, so a literal that is plainly something else rules a
// currency out: "5 miles to top" is not a conversion to Tongan paʻanga.
func canBeMoney(value ast.Node) bool {
	switch v := value.(type) {
	case *ast.NumberLiteral:
		return false
	case *ast.QuantityLiteral:
		return isCurrencyWord(v.Unit)
	case *ast.BinaryOp:
		// A sum is money when a term could be and none has another unit.
		if v.Operator == "+" || v.Operator == "-" {
			return (canBeMoney(v.Left) || canBeMoney(v.Right)) && !hasOtherUnit(v.Left) && !hasOtherUnit(v.Right)
		}
	}
	return true
}

// hasOtherUnit reports whether node is a literal amount of something that
// is not money.
func hasOtherUnit(node ast.Node) bool {
	quantity, ok := node.(*ast.QuantityLiteral)
	return ok && !isCurrencyWord(quantity.Unit)
}
