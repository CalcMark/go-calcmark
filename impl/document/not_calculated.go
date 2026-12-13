package document

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
)

// notCalculatedMessage explains, in plain words, why a line that looks
// like a calculation was not calculated, and how to fix it. msg is the
// one-line reason; detail is the fix, usually the corrected line. It never
// cites positions inside the statement: editors already show the warning
// on the document line. Checks run from most to least specific.
func notCalculatedMessage(line string, parseErr error) (msg, detail string) {
	trimmed := strings.TrimSpace(line)

	if inner, ok := listItemCalculation(trimmed); ok {
		return fmt.Sprintf("list items are text, so %q isn't calculated", inner),
			"Remove the list marker to calculate it: " + inner
	}
	if strings.ContainsAny(trimmed, "~≈") {
		fixed := strings.NewReplacer("~", "", "≈", "").Replace(trimmed)
		return "\"~\" isn't supported: remove it to calculate this line",
			"Write: " + strings.Join(strings.Fields(fixed), " ")
	}
	if name, ok := digitLedName(trimmed); ok {
		return fmt.Sprintf("names must start with a letter, and %q starts with a digit", name),
			"Rename it, for example by moving the number to the end"
	}
	if strings.Contains(trimmed, " #") {
		return "\"#\" doesn't start a comment here: move the note to its own line", ""
	}
	if name, rest, ok := multiWordName(trimmed); ok {
		snake := strings.Join(strings.Fields(name), "_")
		return fmt.Sprintf("names can't contain spaces: try %s", snake),
			fmt.Sprintf("Write: %s = %s", snake, rest)
	}
	if loc := letterXMultiply.FindStringIndex(trimmed); loc != nil {
		fixed := trimmed[:loc[0]] + " * " + strings.TrimLeft(trimmed[loc[0]+3:], " ")
		return "use * to multiply", "Write: " + fixed
	}
	if op, ok := trailingOperator(trimmed); ok {
		return fmt.Sprintf("the line ends after %q: add the value that comes next", op), ""
	}
	if calc, note, ok := calculationThenNote(trimmed); ok {
		return fmt.Sprintf("%q isn't part of the calculation", note),
			fmt.Sprintf("Move notes like %q to their own line, or the line will stay text. The calculation part is: %s", note, calc)
	}
	return unreadableFrom(trimmed, parseErr), ""
}

// letterXMultiply finds " x " or " × " used as multiplication before a
// number or money amount ("$35/person x 18").
var letterXMultiply = regexp.MustCompile(`\s[x×]\s+[$€£¥]?[0-9.]`)

// listItemCalculation reports whether a markdown list item holds a whole
// calculation ("- rent = $1800") and returns that calculation.
func listItemCalculation(trimmed string) (string, bool) {
	for _, marker := range []string{"- ", "* ", "+ "} {
		inner, found := strings.CutPrefix(trimmed, marker)
		if !found {
			continue
		}
		inner = strings.TrimSpace(inner)
		if !strings.Contains(inner, "=") {
			return "", false
		}
		if _, err := parser.Parse(inner + "\n"); err == nil {
			return inner, true
		}
	}
	return "", false
}

// multiWordName splits "under budget = expr" into the spaced name and the
// right-hand side. It only matches when the right-hand side has a number,
// money amount or operator, so prose with "=" stays quiet.
func multiWordName(trimmed string) (name, rest string, ok bool) {
	before, after, found := strings.Cut(trimmed, "=")
	if !found {
		return "", "", false
	}
	words := strings.Fields(before)
	if len(words) < 2 || len(words) > 4 {
		return "", "", false
	}
	for _, w := range words {
		if !isNameWord(w) {
			return "", "", false
		}
	}
	rest = strings.TrimSpace(after)
	if !hasCalculationToken(rest) {
		return "", "", false
	}
	return strings.Join(words, " "), rest, true
}

// isNameWord reports whether w could be one word of a variable name.
func isNameWord(w string) bool {
	for i, r := range w {
		if r == '_' || unicode.IsLetter(r) || (i > 0 && unicode.IsDigit(r)) {
			continue
		}
		return false
	}
	return w != ""
}

// hasCalculationToken reports whether s has a number, money amount or
// operator.
func hasCalculationToken(s string) bool {
	tokens, err := lexer.NewLexer(s).Tokenize()
	return err == nil && tokensHaveCalculation(tokens)
}

// trailingOperator reports a line that stops right after an operator.
func trailingOperator(trimmed string) (string, bool) {
	for _, op := range []string{"+", "-", "*", "/", "^", "×", "÷"} {
		if strings.HasSuffix(trimmed, op) {
			return op, true
		}
	}
	return "", false
}

// calculationThenNote finds the longest leading part of the line that is a
// calculation and returns it with the words after it. It needs at least
// "name = value" before the note.
func calculationThenNote(trimmed string) (calc, note string, ok bool) {
	words := strings.Fields(trimmed)
	for cut := len(words) - 1; cut >= 3; cut-- {
		if !startsWithLetter(words[cut]) {
			continue
		}
		head := strings.Join(words[:cut], " ")
		if _, err := parser.Parse(head + "\n"); err == nil {
			return head, strings.Join(words[cut:], " "), true
		}
	}
	return "", "", false
}

// unreadableFrom is the fallback: say where reading stopped, in the
// reader's own text, never as a column number or token name.
func unreadableFrom(trimmed string, parseErr error) string {
	var pe *parser.ParseError
	if errors.As(parseErr, &pe) && pe.Column > 1 {
		runes := []rune(trimmed)
		if pe.Column-1 < len(runes) {
			return fmt.Sprintf("this line isn't calculated: CalcMark can't read it from %q", string(runes[pe.Column-1:]))
		}
	}
	return "this line isn't calculated: CalcMark can't read it as a calculation"
}

// startsWithLetter reports whether w begins with a letter, as a note does.
func startsWithLetter(w string) bool {
	for _, r := range w {
		return unicode.IsLetter(r)
	}
	return false
}

// digitLedName reports an assignment whose name starts with a digit
// ("2nd_quote = 500") and returns that name.
func digitLedName(trimmed string) (string, bool) {
	before, _, found := strings.Cut(trimmed, "=")
	name := strings.TrimSpace(before)
	if !found || name == "" || strings.ContainsAny(name, " \t") {
		return "", false
	}
	first := []rune(name)[0]
	if !unicode.IsDigit(first) {
		return "", false
	}
	hasLetter := strings.IndexFunc(name, unicode.IsLetter) >= 0
	return name, hasLetter && isNameWord(strings.TrimLeftFunc(name, unicode.IsDigit))
}
