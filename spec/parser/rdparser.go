package parser

import (
	"fmt"
	"maps"
	"slices"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
)

// RecursiveDescentParser implements a recursive descent parser for CalcMark.
// It uses the hand-written lexer and builds an AST directly.
type RecursiveDescentParser struct {
	tokens  []lexer.Token
	current int
	source  string

	// limits are the numbers and names in source that are too long.
	limits []*lexer.LimitError

	// Security: track nesting depth to prevent stack overflow
	depth    int
	maxDepth int
}

// NewRecursiveDescentParser creates a new parser for the given source text.
func NewRecursiveDescentParser(source string) *RecursiveDescentParser {
	lex := lexer.NewLexer(source)
	tokens, limits, err := lex.TokenizeWithLimits()
	if err != nil {
		// If tokenization fails, create parser with just EOF token
		tokens = []lexer.Token{{Type: lexer.EOF}}
	}

	return &RecursiveDescentParser{
		tokens:   tokens,
		current:  0,
		source:   source,
		limits:   limits,
		depth:    0,
		maxDepth: MaxNestingDepth,
	}
}

// linesOverTokenLimit returns, for each line with more than MaxTokenCount
// tokens, how many it has. O(tokens).
func (p *RecursiveDescentParser) linesOverTokenLimit() map[int]int {
	over := map[int]int{}
	line, count := 0, 0
	for _, t := range p.tokens {
		if t.Type == lexer.NEWLINE || t.Type == lexer.EOF {
			continue
		}
		if t.Line != line {
			line, count = t.Line, 0
		}
		if count++; count > MaxTokenCount {
			over[line] = count
		}
	}
	return over
}

func tokenLimitMessage(count int) string {
	return fmt.Sprintf("token count exceeds security limit: %d tokens (max %d)", count, MaxTokenCount)
}

// checkTokenLimit rejects source with a line past the token limit, naming the
// first one.
func (p *RecursiveDescentParser) checkTokenLimit() error {
	over := p.linesOverTokenLimit()
	if len(over) == 0 {
		return nil
	}
	count := over[slices.Min(slices.Collect(maps.Keys(over)))]
	return &SecurityError{Message: tokenLimitMessage(count), Limit: "MaxTokenCount", Actual: count}
}

// Parse parses the source and returns an AST.
func (p *RecursiveDescentParser) Parse() ([]ast.Node, error) {
	// Security: check token count limit before parsing
	if err := p.checkTokenLimit(); err != nil {
		return nil, err
	}
	if len(p.limits) > 0 {
		return nil, p.limits[0]
	}
	return p.parseProgram()
}

// ============================================================================
// Helper methods for token navigation
// ============================================================================

// peek returns the current token without advancing.
func (p *RecursiveDescentParser) peek() lexer.Token {
	if p.isAtEnd() {
		return p.tokens[len(p.tokens)-1] // EOF
	}
	return p.tokens[p.current]
}

// peekAhead returns the token N positions ahead without advancing.
func (p *RecursiveDescentParser) peekAhead(n int) lexer.Token {
	pos := p.current + n
	if pos >= len(p.tokens) {
		return p.tokens[len(p.tokens)-1] // EOF
	}
	return p.tokens[pos]
}

// tokenRange returns a Range covering a single token's position.
func tokenRange(tok lexer.Token) *ast.Range {
	return &ast.Range{
		Start: ast.Position{Line: tok.Line, Column: tok.Column},
		End:   ast.Position{Line: tok.Line, Column: tok.Column + len(tok.Value)},
	}
}

// spanFrom returns the range from the start of `start` to the end of the
// most recently consumed token — the source span of whatever was just
// parsed. Token end columns come from byte length so `1,000` spans its
// separators, not just the normalized value.
func (p *RecursiveDescentParser) spanFrom(start lexer.Token) *ast.Range {
	end := p.previous()
	return &ast.Range{
		Start: ast.Position{Line: start.Line, Column: start.Column},
		End:   ast.Position{Line: end.Line, Column: end.Column + (end.EndPos - end.StartPos)},
	}
}

// spanFromNode returns the range from the start of node (when it has one)
// to the end of the most recently consumed token. Used for postfix forms
// that extend an already-parsed operand, such as `100 MB/s`.
func (p *RecursiveDescentParser) spanFromNode(node ast.Node) *ast.Range {
	end := p.previous()
	endPos := ast.Position{Line: end.Line, Column: end.Column + (end.EndPos - end.StartPos)}
	if r := node.GetRange(); r != nil && r.Start.Line > 0 {
		return &ast.Range{Start: r.Start, End: endPos}
	}
	return &ast.Range{Start: ast.Position{Line: end.Line, Column: end.Column}, End: endPos}
}

// rangeOrFallback returns the node's range if it has a valid line number,
// otherwise a range from the fallback token. Use this when creating
// implicit/postfix FunctionCall nodes where the left operand may lack a range.
func rangeOrFallback(node ast.Node, fallback lexer.Token) *ast.Range {
	if r := node.GetRange(); r != nil && r.Start.Line > 0 {
		return r
	}
	return tokenRange(fallback)
}

// previous returns the most recently consumed token.
func (p *RecursiveDescentParser) previous() lexer.Token {
	if p.current == 0 {
		return p.tokens[0]
	}
	return p.tokens[p.current-1]
}

// advance consumes the current token and returns it.
func (p *RecursiveDescentParser) advance() lexer.Token {
	if !p.isAtEnd() {
		p.current++
	}
	return p.previous()
}

// isAtEnd returns true if we've consumed all tokens.
func (p *RecursiveDescentParser) isAtEnd() bool {
	return p.current >= len(p.tokens) || p.tokens[p.current].Type == lexer.EOF
}

// match checks if the current token matches any of the given types.
// If it matches, consumes the token and returns true.
func (p *RecursiveDescentParser) match(types ...lexer.TokenType) bool {
	if slices.ContainsFunc(types, p.check) {
		p.advance()
		return true
	}
	return false
}

// check returns true if the current token is of the given type.
// Does NOT consume the token.
func (p *RecursiveDescentParser) check(t lexer.TokenType) bool {
	if p.isAtEnd() {
		return false
	}
	return p.peek().Type == t
}

// consume checks that the current token is of the given type and consumes it.
// If not, returns an error.
func (p *RecursiveDescentParser) consume(t lexer.TokenType, message string) (lexer.Token, error) {
	if p.check(t) {
		return p.advance(), nil
	}

	current := p.peek()
	return lexer.Token{}, p.errorAt(current, message)
}

// ============================================================================
// Error handling
// ============================================================================

// error creates a parse error at the current position.
func (p *RecursiveDescentParser) error(message string) error {
	return p.errorAt(p.peek(), message)
}

// errorAt creates a parse error at the given token's position.
func (p *RecursiveDescentParser) errorAt(tok lexer.Token, message string) error {
	return &ParseError{
		Message: message,
		Line:    tok.Line,
		Column:  tok.Column,
	}
}

// tryConsumeUnit checks if the next token is a non-keyword IDENTIFIER
// and consumes it as a unit name. Handles multi-word units like
// "nautical mile". Returns the normalized unit name and true if a unit
// was consumed, or ("", false) if no unit follows.
func (p *RecursiveDescentParser) tryConsumeUnit() (string, bool) {
	if !p.check(lexer.IDENTIFIER) {
		return "", false
	}
	unitName := string(p.peek().Value)

	// NL keywords (growing, declining, etc.) are NOT units
	if isNaturalSyntaxKeyword(unitName) {
		return "", false
	}

	p.advance()

	if normalized, ok := units.NormalizeUnitName(unitName); ok {
		unitName = normalized
	}

	// Multi-word units: "nautical mile", "metric ton"
	if p.check(lexer.IDENTIFIER) {
		nextWord := string(p.peek().Value)
		if multiWordUnit := units.IsMultiWordUnit(unitName, nextWord); multiWordUnit != "" {
			p.advance()
			unitName = multiWordUnit
			if normalized, ok := units.NormalizeUnitName(multiWordUnit); ok {
				unitName = normalized
			}
		}
	}

	return unitName, true
}

// enterDepth increments nesting depth and checks security limit
func (p *RecursiveDescentParser) enterDepth() error {
	p.depth++
	if p.depth > p.maxDepth {
		return &SecurityError{
			Message: fmt.Sprintf("expression nesting depth exceeds security limit: %d levels (max %d)", p.depth, p.maxDepth),
			Limit:   "MaxNestingDepth",
			Actual:  p.depth,
		}
	}
	return nil
}

// exitDepth decrements nesting depth
func (p *RecursiveDescentParser) exitDepth() {
	p.depth--
}

// ============================================================================
// Grammar rules (to be implemented)
// ============================================================================

// parseProgram is the top-level grammar rule.
// Program → StatementList
func (p *RecursiveDescentParser) parseProgram() ([]ast.Node, error) {
	var statements []ast.Node

	// Skip leading newlines
	for p.match(lexer.NEWLINE) {
		// consume newlines
	}

	for !p.isAtEnd() {
		// Skip empty lines
		if p.match(lexer.NEWLINE) {
			continue
		}

		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}

		if stmt != nil {
			statements = append(statements, stmt)
		}

		// Expect newline or EOF after statement
		if !p.isAtEnd() && !p.match(lexer.NEWLINE) {
			return nil, p.error("expected newline after statement")
		}
	}

	return statements, nil
}

// parseStatement parses a single statement.
// Statement → Assignment | Expression
func (p *RecursiveDescentParser) parseStatement() (ast.Node, error) {
	// Try assignment (identifier '=' expression)
	if p.check(lexer.IDENTIFIER) && p.peekAhead(1).Type == lexer.ASSIGN {
		return p.parseAssignment()
	}

	// v2.0 migration diagnostic: `between = <expr>`. Pre-v2.0,
	// `between` could be used as a variable name. v2.0 reserves it
	// for the period operator. Surface a clear migration message
	// rather than the generic "unexpected token: BETWEEN".
	if p.check(lexer.BETWEEN) && p.peekAhead(1).Type == lexer.ASSIGN {
		return nil, p.error("'between' is a reserved keyword in v2.0; rename the variable (e.g., 'between_value')")
	}

	// Otherwise, it's an expression
	return p.parseExpression()
}

// parseAssignment parses a variable assignment.
// Assignment → IDENTIFIER '=' Expression
func (p *RecursiveDescentParser) parseAssignment() (ast.Node, error) {
	name := p.advance() // consume identifier

	if _, err := p.consume(lexer.ASSIGN, "expected '=' in assignment"); err != nil {
		return nil, err
	}

	value, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	return &ast.Assignment{
		Name:  string(name.Value),
		Value: value,
		Range: &ast.Range{
			Start: ast.Position{
				Line:   name.Line,
				Column: name.Column,
			},
			End: ast.Position{
				Line:   name.Line,
				Column: name.Column + len(name.Value),
			},
		},
	}, nil
}

// parseExpression parses an expression.
// Expression → Or
// Note: No depth tracking here since parseUnary and parsePrimary handle it
func (p *RecursiveDescentParser) parseExpression() (ast.Node, error) {
	return p.parseOr()
}

// parseOr parses OR expressions.
// Or → And ( 'or' And )*
func (p *RecursiveDescentParser) parseOr() (ast.Node, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}

	for p.match(lexer.OR) {
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}

		left = &ast.BinaryOp{
			Operator: "or",
			Left:     left,
			Right:    right,
			Range:    ast.SpanNodes(left, right),
		}
	}

	return left, nil
}

// parseAnd parses AND expressions.
// And → Comparison ( 'and' Comparison )*
func (p *RecursiveDescentParser) parseAnd() (ast.Node, error) {
	left, err := p.parseComparison()
	if err != nil {
		return nil, err
	}

	for p.match(lexer.AND) {
		right, err := p.parseComparison()
		if err != nil {
			return nil, err
		}

		left = &ast.BinaryOp{
			Operator: "and",
			Left:     left,
			Right:    right,
			Range:    ast.SpanNodes(left, right),
		}
	}

	return left, nil
}

// parseComparison parses comparison operators.
// Comparison → Additive ( ('=='|'!='|'>'|'<'|'>='|'<=') Additive )*
func (p *RecursiveDescentParser) parseComparison() (ast.Node, error) {
	left, err := p.parseAdditive()
	if err != nil {
		return nil, err
	}

	for p.match(lexer.EQUAL, lexer.NOT_EQUAL, lexer.GREATER_THAN, lexer.LESS_THAN, lexer.GREATER_EQUAL, lexer.LESS_EQUAL) {
		op := p.previous()
		right, err := p.parseAdditive()
		if err != nil {
			return nil, err
		}

		left = &ast.ComparisonOp{
			Operator: string(op.Value),
			Left:     left,
			Right:    right,
			Range:    ast.SpanNodes(left, right),
		}
	}

	return left, nil
}

// parseAdditive parses addition, subtraction and conversions. A conversion
// applies to the whole sum before it, and the sum can carry on after it:
// "1 km + 500 m in m" is 1,500 m and "10 USD in GBP + 1 GBP" is £9.
// Additive → Multiplicative ( ('+'|'-') Multiplicative | Conversion )*
func (p *RecursiveDescentParser) parseAdditive() (ast.Node, error) {
	left, err := p.parseMultiplicative()
	if err != nil {
		return nil, err
	}

	// Only "as" may follow a conversion directly: "1 km in m in cm" is not
	// a calculation, "1 km in m as napkin" is.
	justConverted := false
	for {
		switch {
		case p.match(lexer.PLUS, lexer.MINUS):
			op := p.previous()
			right, err := p.parseMultiplicative()
			if err != nil {
				return nil, err
			}
			left = &ast.BinaryOp{
				Operator: string(op.Value),
				Left:     left,
				Right:    right,
				Range:    ast.SpanNodes(left, right),
			}
			justConverted = false

		case !justConverted && (p.match(lexer.IN) || p.matchConversionTo(left)):
			left, err = p.parseConversionTarget(left)
			if err != nil {
				return nil, err
			}
			justConverted = true

		case p.match(lexer.AS):
			left, err = p.parseAs(left)
			if err != nil {
				return nil, err
			}
			if _, ok := left.(*ast.UnitConversion); !ok {
				return left, nil
			}
			justConverted = true

		default:
			return left, nil
		}
	}
}

// parseAs parses what follows "as": "% of <total>", "napkin", "precise", or
// anything "in" converts to. The display words end the expression.
func (p *RecursiveDescentParser) parseAs(value ast.Node) (ast.Node, error) {
	// "X as % of Y" or "X as a % of Y" — compute X/Y as a percentage
	if p.check(lexer.IDENTIFIER) && string(p.peek().Value) == "a" && p.peekAhead(1).Type == lexer.MODULUS {
		p.advance() // consume "a"
	}
	if p.match(lexer.MODULUS) {
		if !p.match(lexer.OF) {
			return nil, p.error("expected 'of' after 'as %'")
		}
		denominator, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		return &ast.AsPercentOf{
			Numerator:   value,
			Denominator: denominator,
			Range:       value.GetRange(),
		}, nil
	}
	if display := p.matchDisplayWord(value); display != nil {
		return display, nil
	}
	// Any other word is a target. The evaluator checks it, so that a line
	// with "as <anything>" stays a calculation and not prose.
	if !p.check(lexer.IDENTIFIER) && !p.check(lexer.CURRENCY_CODE) {
		return nil, p.error("expected 'napkin', 'precise', or a valid unit after 'as'")
	}
	conversion, err := p.parseConversionTarget(value)
	if err != nil {
		return nil, err
	}
	// "1 second as hour as precise"
	if p.match(lexer.AS) {
		if display := p.matchDisplayWord(conversion); display != nil {
			return display, nil
		}
		return nil, p.error("expected 'napkin' or 'precise' after unit conversion 'as'")
	}
	return conversion, nil
}

// matchDisplayWord consumes "napkin" or "precise" and wraps value in it, or
// returns nil when neither is next.
func (p *RecursiveDescentParser) matchDisplayWord(value ast.Node) ast.Node {
	switch {
	case p.match(lexer.NAPKIN):
		return &ast.NapkinConversion{Expression: value, Range: value.GetRange()}
	case p.match(lexer.PRECISE):
		return &ast.PreciseConversion{Expression: value, Range: value.GetRange()}
	}
	return nil
}
