package docrun

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
)

// Format returns s with the spacing of its calculations made even: one space
// around operators, none inside parentheses, one after a comma. Prose,
// frontmatter and code in other languages stay as they are, and so does any
// line whose meaning would change. It stops with an error when ctx ends.
func Format(ctx context.Context, s Source) (string, error) {
	doc, err := s.parse()
	if err != nil {
		return "", &ParseError{err}
	}
	lines := strings.Split(s.Text, "\n")
	var changed []int
	tidied := map[int]string{}
	for _, i := range calcLines(doc, len(lines)) {
		if tidy := tidyLine(lines[i]); tidy != lines[i] {
			changed = append(changed, i)
			tidied[i] = tidy
		}
	}
	if len(changed) == 0 {
		return s.Text, nil
	}

	before := meaning(ctx, s)
	// apply rewrites the lines in batch, or, when that changes what the
	// document means, the halves of batch that don't.
	var apply func(batch []int)
	apply = func(batch []int) {
		if ctx.Err() != nil {
			return
		}
		next := slices.Clone(lines)
		for _, i := range batch {
			next[i] = tidied[i]
		}
		if slices.Equal(meaning(ctx, Source{Text: strings.Join(next, "\n"), Mode: s.Mode}), before) {
			lines = next
			return
		}
		if len(batch) == 1 {
			return
		}
		apply(batch[:len(batch)/2])
		apply(batch[len(batch)/2:])
	}
	apply(changed)
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("format stopped: %w", err)
	}
	return strings.Join(lines, "\n"), nil
}

// meaning lists what each calculated line of s defines and gives.
func meaning(ctx context.Context, s Source) []string {
	run, err := Evaluate(ctx, s, nil, display.DefaultFormatter())
	if err != nil {
		return []string{err.Error()}
	}
	var out []string
	for _, r := range run.Results() {
		// A failed line has no value to compare, only that it failed: its
		// message may quote the spacing.
		if r.Error != "" {
			r.Value = "failed"
		}
		out = append(out, r.Variable+"\x00"+r.Type+"\x00"+r.Value+"\x00"+r.Unit)
	}
	return out
}

// tidyLine evens the spacing between a calculation's tokens. It returns the
// line unchanged when the tokens would not read back the same.
func tidyLine(line string) string {
	carriage := ""
	if text, ok := strings.CutSuffix(line, "\r"); ok {
		line, carriage = text, "\r"
	}
	before, ok := split(line)
	if !ok || len(before) == 0 {
		return line + carriage
	}
	var b strings.Builder
	b.WriteString(line[:len(line)-len(strings.TrimLeft(line, " \t"))])
	for i, w := range before {
		if i > 0 {
			b.WriteString(gap(before, i))
		}
		b.WriteString(w.text)
	}
	tidy := b.String()
	after, ok := split(tidy)
	if !ok || !slices.EqualFunc(before, after, sameToken) {
		return line + carriage
	}
	return tidy + carriage
}

// word is one token as the line spells it.
type word struct {
	lexer.Token
	text   string
	spaced bool // followed by white space
}

func split(line string) ([]word, bool) {
	tokens, err := lexer.NewLexer(line).Tokenize()
	if err != nil {
		return nil, false
	}
	tokens = slices.DeleteFunc(tokens, func(t lexer.Token) bool {
		return t.Type == lexer.EOF || t.Type == lexer.NEWLINE
	})
	runes := []rune(line)
	words := make([]word, len(tokens))
	for i, t := range tokens {
		end := len(runes)
		if i+1 < len(tokens) {
			end = tokens[i+1].StartPos
		}
		if t.StartPos > end || end > len(runes) {
			return nil, false
		}
		text := string(runes[t.StartPos:end])
		trimmed := strings.TrimRight(text, " \t")
		words[i] = word{Token: t, text: trimmed, spaced: trimmed != text}
	}
	return words, true
}

func sameToken(a, b word) bool { return a.Type == b.Type && a.Value == b.Value }

// gap is the space to put between words i-1 and i.
func gap(words []word, i int) string {
	prev, next := words[i-1].Type, words[i].Type
	asWritten := ""
	if words[i-1].spaced {
		asWritten = " "
	}
	switch {
	case next == lexer.COMMA, next == lexer.RPAREN, prev == lexer.LPAREN:
		return ""
	case prev == lexer.COMMA:
		return " "
	case isSign(words, i-1), isHyphen(words, i-1), isHyphen(words, i):
		return asWritten
	case isOperator(prev), isOperator(next):
		return " "
	}
	return asWritten
}

// isOperator reports whether t takes a space on both sides. "/" and "^" stay
// as written, because 100 MB/s, $5/day and x^2 read better without.
func isOperator(t lexer.TokenType) bool {
	switch t {
	case lexer.ASSIGN, lexer.PLUS, lexer.MINUS, lexer.MULTIPLY, lexer.MODULUS,
		lexer.GREATER_THAN, lexer.LESS_THAN, lexer.GREATER_EQUAL, lexer.LESS_EQUAL,
		lexer.EQUAL, lexer.NOT_EQUAL:
		return true
	}
	return false
}

// isSign reports whether token i is a sign on the value after it, as in -a,
// rather than an operator between two values.
func isSign(words []word, i int) bool {
	if t := words[i].Type; t != lexer.MINUS && t != lexer.PLUS {
		return false
	}
	if i == 0 {
		return true
	}
	switch prev := words[i-1].Type; prev {
	case lexer.LPAREN, lexer.COMMA, lexer.DIVIDE, lexer.EXPONENT, lexer.TILDE,
		lexer.OF, lexer.PER, lexer.FROM, lexer.OVER, lexer.AND, lexer.OR, lexer.NOT:
		return true
	default:
		return isOperator(prev)
	}
}

// isHyphen reports whether token i is a minus with words tight on both sides,
// as in newton-seconds, which reads as one unit.
func isHyphen(words []word, i int) bool {
	if words[i].Type != lexer.MINUS || i == 0 || i+1 >= len(words) || words[i+1].Type != lexer.IDENTIFIER {
		return false
	}
	prev := words[i-1]
	return (prev.Type == lexer.IDENTIFIER || prev.Type == lexer.QUANTITY) && !prev.spaced && !words[i].spaced
}
