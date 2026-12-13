package document

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/CalcMark/go-calcmark/v2/spec/parser"
)

// DiagHyphenatedName flags an assignment whose target is written with
// hyphens (`days_in-year = …`). `-` is the minus operator, so the target
// reads as `days_in - year` and the line can never be an assignment.
const DiagHyphenatedName = "hyphenated_name"

// HyphenatedTarget describes a hyphenated assignment target on one line.
type HyphenatedTarget struct {
	Name       string // as typed, e.g. "days_in-year"
	Suggestion string // hyphens replaced by underscores, e.g. "days_in_year"
	Column     int    // 1-indexed rune column of the first character
	EndColumn  int    // 1-indexed rune column just past the last character
}

// hyphenatedAssignment reports whether line is `name-with-hyphens = expr`
// and the same line with underscores in the name parses as a calculation.
// The parse check keeps prose like "x-ray = what you get at the dentist"
// quiet: only lines that would work with the suggested name are flagged.
func hyphenatedAssignment(line string) (HyphenatedTarget, bool) {
	eq := assignIndex(line)
	if eq < 0 {
		return HyphenatedTarget{}, false
	}
	indent := len(line) - len(strings.TrimLeft(line, " \t"))
	name := strings.TrimRight(line[indent:eq], " \t")
	if !isHyphenatedName(name) {
		return HyphenatedTarget{}, false
	}

	suggestion := strings.ReplaceAll(name, "-", "_")
	rewritten := line[:indent] + suggestion + line[indent+len(name):]
	if _, err := parser.Parse(strings.TrimSpace(rewritten) + "\n"); err != nil {
		return HyphenatedTarget{}, false
	}

	col := utf8.RuneCountInString(line[:indent]) + 1
	return HyphenatedTarget{
		Name:       name,
		Suggestion: suggestion,
		Column:     col,
		EndColumn:  col + utf8.RuneCountInString(name),
	}, true
}

// assignIndex returns the byte index of the first lone `=` (not part of
// `==`, `!=`, `<=`, `>=`), or -1.
func assignIndex(line string) int {
	i := strings.IndexByte(line, '=')
	if i < 0 {
		return -1
	}
	if i+1 < len(line) && line[i+1] == '=' {
		return -1
	}
	if i > 0 && strings.ContainsRune("!<>", rune(line[i-1])) {
		return -1
	}
	return i
}

// isHyphenatedName reports whether s is two or more identifier words joined
// by single hyphens, e.g. "days_in-year". Each word follows the identifier
// rules in spec/ENCODING_SPEC.md (letter or underscore first).
func isHyphenatedName(s string) bool {
	words := strings.Split(s, "-")
	if len(words) < 2 {
		return false
	}
	for _, w := range words {
		if !isIdentifierWord(w) {
			return false
		}
	}
	return true
}

func isIdentifierWord(w string) bool {
	if w == "" {
		return false
	}
	for i, r := range w {
		switch {
		case unicode.IsLetter(r) || r == '_':
		case i > 0 && (unicode.IsDigit(r) || unicode.IsMark(r)):
		default:
			return false
		}
	}
	return true
}

// hyphenatedNameMessage builds the diagnostic text. The message ends in
// `did you mean "x"?` so the LSP quick fix can read the suggestion back.
func hyphenatedNameMessage(t HyphenatedTarget) (msg, detailed string) {
	msg = fmt.Sprintf(`%q can't be a variable name because "-" means minus; did you mean %q?`, t.Name, t.Suggestion)
	detailed = "Names can use letters, digits and underscores. Use _ where you would use -."
	return msg, detailed
}
