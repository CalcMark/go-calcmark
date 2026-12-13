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

// unitOnPlainName finds "name unit" pairs on line, where isPlainNumber
// says the name holds a plain number and the next word is a known unit,
// time unit or currency code. isDeclaredCurrency covers codes outside the
// built-in table that the document's exchange rates name (CLP). It reports the first pair only when writing
// every pair as "name * 1 unit" makes the whole line parse, which keeps
// ordinary prose quiet.
func unitOnPlainName(line string, isPlainNumber, isDeclaredCurrency func(string) bool) (UnitOnName, bool) {
	words := wordPattern.FindAllStringIndex(line, -1)
	var pairs [][2][]int
	for i := 0; i+1 < len(words); i++ {
		name, unit := words[i], words[i+1]
		if !isUnitAfterName(line, name, unit, isPlainNumber, isDeclaredCurrency) {
			continue
		}
		pairs = append(pairs, [2][]int{name, unit})
		i++ // a unit can't also be the next pair's name
	}
	if len(pairs) == 0 {
		return UnitOnName{}, false
	}

	rewritten := line
	for _, pair := range slices.Backward(pairs) {
		end := pair[0][1]
		rewritten = rewritten[:end] + " * 1" + rewritten[end:]
	}
	if _, err := parser.Parse(strings.TrimSpace(rewritten) + "\n"); err != nil {
		return UnitOnName{}, false
	}

	first := pairs[0]
	name := line[first[0][0]:first[0][1]]
	unit := line[first[1][0]:first[1][1]]
	col := utf8.RuneCountInString(line[:first[0][0]]) + 1
	text := line[first[0][0]:first[1][1]]
	return UnitOnName{
		Name:       name,
		Text:       text,
		Suggestion: name + " * 1 " + unit,
		Column:     col,
		EndColumn:  col + utf8.RuneCountInString(text),
	}, true
}

// isUnitAfterName reports whether the two adjacent words are a plain-number
// name followed, after spaces only, by a unit word. The name must not be
// glued to a number or a dot ("15days", "a.b").
func isUnitAfterName(line string, name, unit []int, isPlainNumber, isDeclaredCurrency func(string) bool) bool {
	if strings.Trim(line[name[1]:unit[0]], " \t") != "" || name[1] == unit[0] {
		return false
	}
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
