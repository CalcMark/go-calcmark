package document

import (
	"errors"
	"fmt"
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

	if tooLong, ok := errors.AsType[*lexer.LimitError](parseErr); ok {
		return "this line isn't calculated: " + tooLong.Message, ""
	}
	if inner, ok := listItemCalculation(trimmed); ok {
		return fmt.Sprintf("list items are text, so %q isn't calculated", inner),
			"Remove the list marker to calculate it: " + inner
	}
	if name, value, ok := approxAssignment(trimmed); ok {
		return "\"~\" can't stand for \"=\": write \"=\" to calculate this line, and \"~\" right before a value marks it as an estimate",
			fmt.Sprintf("Write: %s = ~%s", name, value)
	}
	if inner, ok := strayMarkerAssignment(trimmed); ok {
		return "\"@\" before a name isn't allowed: remove it to calculate this line",
			"Write: " + inner
	}
	if name, value, ok := doubleEquals(trimmed); ok {
		return fmt.Sprintf("\"==\" compares two values, so %s isn't set: write %s = %s", name, name, value),
			fmt.Sprintf("Write: %s = %s", name, value)
	}
	if name, rest, ok := symbolName(trimmed); ok {
		fixed := nameFromWords(name)
		return fmt.Sprintf("%q can't be a name because names can only use letters, digits and _; did you mean %q?", name, fixed),
			fmt.Sprintf("Write: %s = %s", fixed, rest)
	}
	if strings.ContainsAny(trimmed, "~≈") {
		return looseEstimateMessage(trimmed)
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
		// Ends in `did you mean "x"?` with the spaced name quoted first,
		// so editors can apply the fix as a text swap.
		return fmt.Sprintf("%q can't be a name because names can't contain spaces; did you mean %q?", strings.TrimSpace(name), snake),
			fmt.Sprintf("Write: %s = %s", snake, rest)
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

// doubleEquals splits "x == 5" into the name and the value.
func doubleEquals(trimmed string) (name, value string, ok bool) {
	before, after, found := strings.Cut(trimmed, "==")
	name = strings.TrimSpace(before)
	if !found || !isNameWord(name) {
		return "", "", false
	}
	return name, strings.TrimSpace(after), true
}

// symbolName splits "phone+internet = $145" into a would-be name that has
// characters other than letters, digits, _ and spaces, and the value.
func symbolName(trimmed string) (name, rest string, ok bool) {
	before, after, found := strings.Cut(trimmed, "=")
	name = strings.TrimSpace(before)
	if !found || name == "" || !unicode.IsLetter([]rune(name)[0]) {
		return "", "", false
	}
	hasSymbol := false
	for _, r := range name {
		if r == '_' || r == ' ' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			continue
		}
		hasSymbol = true
	}
	rest = strings.TrimSpace(after)
	if !hasSymbol || nameFromWords(name) == "" || !hasCalculationToken(rest) {
		return "", "", false
	}
	return name, rest, true
}

// nameFromWords joins the letter-and-digit runs of s with "_":
// "B is what % cheaper" becomes "B_is_what_cheaper".
func nameFromWords(s string) string {
	words := strings.FieldsFunc(s, func(r rune) bool {
		return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return strings.Join(words, "_")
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

// looseEstimateMessage explains a "~" that isn't touching its value
// ("~ 1200") or an "≈" used for an estimate. When the line calculates
// once the estimate is written "~1200", that's the fix; otherwise the
// marks are removed.
func looseEstimateMessage(trimmed string) (msg, detail string) {
	msg = "\"~\" goes right before the value it estimates, as in ~1200"
	if strings.Contains(trimmed, "≈") {
		msg = "write \"~\" instead of \"≈\" right before a value to mark it as an estimate"
	}
	fixed := strings.ReplaceAll(trimmed, "≈", "~")
	for strings.Contains(fixed, "~ ") {
		fixed = strings.ReplaceAll(fixed, "~ ", "~")
	}
	fixed = strings.Join(strings.Fields(fixed), " ")
	if nodes, err := parser.Parse(fixed + "\n"); err == nil && len(nodes) == 1 {
		return msg, "Write: " + fixed
	}
	removed := strings.NewReplacer("~", "", "≈", "").Replace(trimmed)
	return msg, "Write: " + strings.Join(strings.Fields(removed), " ")
}
