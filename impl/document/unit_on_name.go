package document

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/CalcMark/go-calcmark/v2/spec/parser"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
)

// DiagUnitOnName flags a unit written straight after the name of a plain
// number: with n = 15, "n days" or "y CLP in GBP". A unit after a number
// literal makes a quantity ("15 days"), but after a name the line doesn't
// parse and would otherwise fall silently to prose.
const DiagUnitOnName = "unit_on_name"

// UnitOnName describes the first "name unit" pair on a line.
type UnitOnName struct {
	Name       string // the plain-number name, e.g. "n"
	Text       string // as typed, e.g. "n days"
	Suggestion string // e.g. "n * 1 days"
	Column     int    // 1-indexed rune column of the name
	EndColumn  int    // 1-indexed rune column just past the unit
}

// wordPattern matches identifier-shaped words (spec/ENCODING_SPEC.md).
var wordPattern = regexp.MustCompile(`[\p{L}_][\p{L}\p{M}\p{N}_]*`)

// notUnitWords are keywords that can follow a value and must not be read
// as units. "in" is also the inch abbreviation, which is exactly why it
// has to be excluded: "n in km" is a conversion, not "n inches".
var notUnitWords = map[string]bool{
	"in": true, "as": true, "of": true, "per": true, "to": true,
	"from": true, "over": true, "by": true, "x": true, "and": true,
	"or": true, "not": true, "ago": true, "off": true,
}

// unitFix is one place on a line where a unit sits on a plain-number
// name, as a byte range and the text that should replace it.
type unitFix struct {
	start, end  int    // byte range of the text to replace
	name        string // the plain-number name
	replacement string // e.g. "n * 1 days" or "n * $1"
}

// unitOnPlainName finds places on line where a unit is written on a name
// that isPlainNumber says holds a plain number: "n days", "(n) days" or
// "$n". The unit may be a known unit, time unit or currency code;
// isDeclaredCurrency covers codes outside the built-in table that the
// document's exchange rates name (CLP). It reports the first place only
// when applying every fix makes the whole line parse, which keeps
// ordinary prose quiet.
func unitOnPlainName(line string, isPlainNumber, isDeclaredCurrency func(string) bool) (UnitOnName, bool) {
	fixes := unitFixes(line, isPlainNumber, isDeclaredCurrency)
	if len(fixes) == 0 {
		return UnitOnName{}, false
	}

	rewritten := line
	for _, f := range slices.Backward(fixes) {
		rewritten = rewritten[:f.start] + f.replacement + rewritten[f.end:]
	}
	if _, err := parser.Parse(strings.TrimSpace(rewritten) + "\n"); err != nil {
		return UnitOnName{}, false
	}

	first := fixes[0]
	text := line[first.start:first.end]
	col := utf8.RuneCountInString(line[:first.start]) + 1
	return UnitOnName{
		Name:       first.name,
		Text:       text,
		Suggestion: first.replacement,
		Column:     col,
		EndColumn:  col + utf8.RuneCountInString(text),
	}, true
}

// unitFixes lists every unit-on-name place on line, left to right.
func unitFixes(line string, isPlainNumber, isDeclaredCurrency func(string) bool) []unitFix {
	words := wordPattern.FindAllStringIndex(line, -1)
	var fixes []unitFix
	for i := 0; i < len(words); i++ {
		name := words[i]
		if f, ok := symbolOnName(line, name, isPlainNumber); ok {
			fixes = append(fixes, f)
			continue
		}
		if i+1 >= len(words) {
			break
		}
		unit := words[i+1]
		start, ok := nameStart(line, name, unit)
		if !ok || !isUnitAfterName(line, name, unit, isPlainNumber, isDeclaredCurrency) {
			continue
		}
		n := line[name[0]:name[1]]
		fixes = append(fixes, unitFix{
			start:       start,
			end:         unit[1],
			name:        n,
			replacement: n + " * 1 " + line[unit[0]:unit[1]],
		})
		i++ // a unit can't also be the next pair's name
	}
	return fixes
}

// nameStart returns where the text to replace starts: the name itself,
// or its opening parenthesis in "(n) days". ok is false unless only
// spaces (after that one closing parenthesis) sit between name and unit.
func nameStart(line string, name, unit []int) (start int, ok bool) {
	between := line[name[1]:unit[0]]
	if !strings.HasPrefix(between, ")") {
		return name[0], strings.Trim(between, " \t") == "" && between != ""
	}
	if name[0] == 0 || line[name[0]-1] != '(' {
		return 0, false
	}
	rest := between[1:]
	return name[0] - 1, strings.Trim(rest, " \t") == "" && rest != ""
}

// currencySymbols are the symbols a money amount can start with.
const currencySymbols = "$€£¥"

// symbolOnName reports "$n": a currency symbol written straight before a
// plain-number name. The fix is "n * $1".
func symbolOnName(line string, name []int, isPlainNumber func(string) bool) (unitFix, bool) {
	before := line[:name[0]]
	r, size := utf8.DecodeLastRuneInString(before)
	if size == 0 || !strings.ContainsRune(currencySymbols, r) {
		return unitFix{}, false
	}
	start := name[0] - size
	if start > 0 && !strings.ContainsAny(line[start-1:start], " \t(=+-*/") {
		return unitFix{}, false
	}
	n := line[name[0]:name[1]]
	if !isPlainNumber(n) {
		return unitFix{}, false
	}
	return unitFix{start: start, end: name[1], name: n, replacement: n + " * " + string(r) + "1"}, true
}

// isUnitAfterName reports whether the two adjacent words are a plain-number
// name followed by a unit word (nameStart checks what sits between them).
// The name must not be glued to a number or a dot ("15days", "a.b").
func isUnitAfterName(line string, name, unit []int, isPlainNumber, isDeclaredCurrency func(string) bool) bool {
	if name[0] > 0 && strings.ContainsAny(line[name[0]-1:name[0]], "0123456789.@") {
		return false
	}
	if !isPlainNumber(line[name[0]:name[1]]) {
		return false
	}
	word := line[unit[0]:unit[1]]
	return isUnitWord(word) || isDeclaredCurrency(word)
}

// isUnitWord reports whether w names a unit, a time unit or a currency.
func isUnitWord(w string) bool {
	if notUnitWords[strings.ToLower(w)] {
		return false
	}
	if types.IsTimeUnit(w) || types.IsCurrencyCode(w) {
		return true
	}
	_, found := units.NormalizeUnitName(w)
	return found
}

// unitOnNameMessage builds the diagnostic text. It ends in
// `did you mean "x"?` so the LSP quick fix can read the suggestion back.
func unitOnNameMessage(u UnitOnName) (msg, detailed string) {
	msg = fmt.Sprintf("%q isn't calculated because a unit after a name doesn't attach to it; did you mean %q?", u.Text, u.Suggestion)
	detailed = fmt.Sprintf("Units attach to numbers, as in 15 days. To give %s a unit, multiply by one of that unit.", u.Name)
	return msg, detailed
}
