package document

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/CalcMark/go-calcmark/v2/spec/parser"
)

// DiagLabelValue flags a note-style line such as "Rent: $1,200" or
// "rent $1,200": one name, then one amount, with no "=" between them.
// The line is prose, so the amount never takes part in a calculation.
const DiagLabelValue = "label_value"

// LabelValue describes a label-and-amount line.
type LabelValue struct {
	Text       string // the line as typed, without surrounding spaces
	Suggestion string // the same name and amount joined by " = "
	Column     int    // 1-indexed rune column of the name
	EndColumn  int    // 1-indexed rune column just past the amount
}

var (
	// A single identifier, an optional colon, then the rest.
	labelThenRest = regexp.MustCompile(`^([\p{L}_][\p{L}\p{M}\p{N}_]*)(:?)[ \t]+(\S.*)$`)
	// "$1,200", "€40.50": a currency symbol makes a bare number an amount.
	symbolMoney = regexp.MustCompile(`^[$€£¥]\d[\d,]*(\.\d+)?$`)
	// "12 km", "3 days", "500 EUR": a number and one unit word.
	numberAndUnit = regexp.MustCompile(`^\d[\d,]*(\.\d+)?[ \t]*([\p{L}]+)$`)
)

// labelValue reports whether line is a name followed by a single money
// amount or quantity. Bare numbers ("Room 101", "Year: 2026") and longer
// values ("Price: $5 each") are ordinary notes and are not matched.
func labelValue(line string) (LabelValue, bool) {
	indent := len(line) - len(strings.TrimLeft(line, " \t"))
	text := strings.TrimRight(line[indent:], " \t")
	m := labelThenRest.FindStringSubmatch(text)
	if m == nil {
		return LabelValue{}, false
	}
	name, value := m[1], strings.TrimSpace(m[3])
	if notUnitWords[strings.ToLower(name)] || !isSingleAmount(value) {
		return LabelValue{}, false
	}
	suggestion := name + " = " + value
	if _, err := parser.Parse(suggestion + "\n"); err != nil {
		return LabelValue{}, false
	}
	col := utf8.RuneCountInString(line[:indent]) + 1
	return LabelValue{
		Text:       text,
		Suggestion: suggestion,
		Column:     col,
		EndColumn:  col + utf8.RuneCountInString(text),
	}, true
}

// isSingleAmount reports whether value is one money amount or one
// quantity with a known unit.
func isSingleAmount(value string) bool {
	if symbolMoney.MatchString(value) {
		return true
	}
	m := numberAndUnit.FindStringSubmatch(value)
	return m != nil && isUnitWord(m[2])
}

// labelValueMessage builds the diagnostic text. It ends in
// `did you mean "x"?`, and the first quoted text is the part to replace.
func labelValueMessage(lv LabelValue) (msg, detailed string) {
	msg = fmt.Sprintf("%q is text, not a calculation; did you mean %q?", lv.Text, lv.Suggestion)
	detailed = "A name and its value need \"=\" between them to be calculated."
	return msg, detailed
}
