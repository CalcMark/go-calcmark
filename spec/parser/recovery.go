package parser

import (
	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
)

// Statement is one source statement from ParseStatements: either a
// parsed Node or the ParseError that stopped it, never both.
type Statement struct {
	Node ast.Node
	Err  *ParseError
	Line int // 1-based line the statement starts on
}

// ParseStatements parses source like Parse but recovers from parse
// errors at the end of the failing line. Each non-blank line that does
// not parse yields one Statement carrying its error, and parsing resumes
// on the next line, so a half-typed line (`100 /`) leaves every other
// statement intact.
//
// The returned error is reserved for failures that make the whole
// source unparseable (security limits), never for an ordinary parse
// error.
func ParseStatements(source string) ([]Statement, error) {
	p := NewRecursiveDescentParser(source)
	if err := p.checkTokenLimit(); err != nil {
		return nil, err
	}
	return p.parseStatementsRecovering()
}

func (p *RecursiveDescentParser) parseStatementsRecovering() ([]Statement, error) {
	var out []Statement
	tooLong := p.limitsByLine()
	for !p.isAtEnd() {
		if p.match(lexer.NEWLINE) {
			continue
		}
		start := p.current
		line := p.peek().Line

		if limit, ok := tooLong[line]; ok {
			out = append(out, Statement{Err: limit, Line: line})
			p.skipLine(start)
			continue
		}

		node, err := p.parseStatement()
		if err == nil && !p.isAtEnd() && !p.match(lexer.NEWLINE) {
			err = p.error("expected newline after statement")
		}
		if err == nil {
			if node != nil {
				out = append(out, Statement{Node: node, Line: line})
			}
			continue
		}

		pe, ok := err.(*ParseError)
		if !ok {
			// Security errors (nesting depth) abort the whole parse.
			return nil, err
		}
		out = append(out, Statement{Err: pe, Line: line})
		p.depth = 0
		p.skipLine(start)
	}
	return out, nil
}

// limitsByLine maps each line holding a number or name that is too long to
// the error for the first one on it.
func (p *RecursiveDescentParser) limitsByLine() map[int]*ParseError {
	byLine := make(map[int]*ParseError, len(p.limits))
	for _, limit := range p.limits {
		if _, seen := byLine[limit.Line]; !seen {
			byLine[limit.Line] = &ParseError{Message: limit.Message, Line: limit.Line, Column: limit.Column}
		}
	}
	return byLine
}

// skipLine rewinds to the failing statement's first token and consumes
// through the end of that line. Rewinding matters when the parser had
// already read past a newline before failing: the next line still gets
// its own attempt instead of being swallowed by this error.
func (p *RecursiveDescentParser) skipLine(start int) {
	p.current = start
	for !p.isAtEnd() {
		if p.advance().Type == lexer.NEWLINE {
			return
		}
	}
}
