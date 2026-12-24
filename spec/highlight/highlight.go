// Package highlight names the parts of a calc line (the name it defines,
// the variables it uses, functions and keywords) for tools that color it.
package highlight

import (
	"strings"
	"unicode/utf8"

	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
)

// Kind is what a piece of a calc line is. The empty Kind is everything
// without a color of its own: numbers, units, operators and spaces.
type Kind string

const (
	Definition Kind = "definition" // the name left of "="
	Variable   Kind = "variable"   // a name that has a value, or an @global
	Function   Kind = "function"   // avg, compound, "average of"
	Keyword    Kind = "keyword"    // as, over, "end of", "this month"
)

// Token is a piece of a line's source.
type Token struct {
	Text string `json:"text"`
	Kind Kind   `json:"kind,omitempty"`
}

// Line splits one line of calc source into tokens. Their texts join to the
// source exactly. known reports whether a name has a value where the line
// stands; other names stay plain. A line the lexer can't read is one plain
// token. Complexity: O(len(source)).
func Line(source string, known func(name string) bool) []Token {
	if source == "" {
		return []Token{}
	}
	plain := []Token{{Text: source}}
	if !utf8.ValidString(source) {
		return plain
	}
	tokens, err := lexer.NewLexer(source).Tokenize()
	if err != nil {
		return plain
	}
	l := line{text: []rune(source), tokens: tokens}

	out := []Token{}
	pos := 0 // runes of text already in out
	for i := 0; i < len(tokens); {
		kind, n := l.classify(i, known)
		start, end := tokens[i].StartPos, tokens[i+n-1].EndPos
		i += n
		if kind == "" || start < pos || end <= start || end > len(l.text) {
			continue
		}
		if start > pos {
			out = append(out, Token{Text: string(l.text[pos:start])})
		}
		out = append(out, Token{Text: string(l.text[start:end]), Kind: kind})
		pos = end
	}
	if pos < len(l.text) {
		out = append(out, Token{Text: string(l.text[pos:])})
	}
	return out
}

// line is a lexed line. Lexer positions count runes, so text holds runes.
type line struct {
	text   []rune
	tokens []lexer.Token
}

// typeAt returns the type of token i, or EOF outside the line.
func (l line) typeAt(i int) lexer.TokenType {
	if i < 0 || i >= len(l.tokens) {
		return lexer.EOF
	}
	return l.tokens[i].Type
}

// textAt returns token i as written.
func (l line) textAt(i int) string {
	start, end := l.tokens[i].StartPos, l.tokens[i].EndPos
	if start < 0 || end < start || end > len(l.text) {
		return ""
	}
	return string(l.text[start:end])
}

// classify returns the kind of the piece that starts at token i and how
// many tokens it spans.
func (l line) classify(i int, known func(string) bool) (Kind, int) {
	switch l.typeAt(i) {
	case lexer.IDENTIFIER:
		return l.classifyName(i, known)
	case lexer.AT_SIGN:
		if l.typeAt(i+1) == lexer.IDENTIFIER {
			return Variable, 1 + l.dottedName(i+1)
		}
		return "", 1
	case lexer.TILDE, lexer.AGO:
		return Keyword, 1
	case lexer.FUNC_AVERAGE_OF, lexer.FUNC_SQUARE_ROOT_OF, lexer.FUNC_SUM_OF:
		return Function, 1
	case lexer.MODULUS:
		// "as a % of" and "as % of" are phrases, not a remainder.
		if l.typeAt(i-1) == lexer.AS || l.isArticle(i-1) {
			return Keyword, 1
		}
		return "", 1
	case lexer.IN:
		if l.isInches(i) {
			return "", 1
		}
	}
	return l.wordKind(i), 1
}

// classifyName classifies the identifier at token i. A name with a value is
// a variable even when it is also a function's name, except in a call.
func (l line) classifyName(i int, known func(string) bool) (Kind, int) {
	if i == 0 && l.typeAt(1) == lexer.ASSIGN {
		return Definition, 1
	}
	if l.isArticle(i) {
		return Keyword, 1
	}
	kind := l.wordKind(i)
	if kind == Function && l.typeAt(i+1) == lexer.LPAREN {
		return Function, 1
	}
	if known(l.textAt(i)) {
		return Variable, l.dottedName(i)
	}
	return kind, 1
}

// wordKind looks token i up in the language's vocabulary.
func (l line) wordKind(i int) Kind {
	return kindByWord()[strings.ToLower(l.textAt(i))]
}

// dottedName counts the tokens of the name at i with its fields:
// `rates.rate` is three.
func (l line) dottedName(i int) int {
	n := 1
	for l.typeAt(i+n) == lexer.DOT && l.typeAt(i+n+1) == lexer.IDENTIFIER {
		n += 2
	}
	return n
}

// isArticle reports whether token i is the "a" of "as a % of".
func (l line) isArticle(i int) bool {
	return l.typeAt(i) == lexer.IDENTIFIER && l.textAt(i) == "a" &&
		l.typeAt(i-1) == lexer.AS && l.typeAt(i+1) == lexer.MODULUS
}

// isInches reports whether the "in" at token i is the unit after a number
// (`5 in`, `5 in in cm`): there is no target after it to convert to.
func (l line) isInches(i int) bool {
	if l.typeAt(i-1) != lexer.NUMBER {
		return false
	}
	switch l.typeAt(i + 1) {
	case lexer.IDENTIFIER, lexer.CURRENCY_CODE, lexer.CURRENCY_SYM:
		return false
	}
	return true
}
