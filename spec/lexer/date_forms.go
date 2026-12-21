package lexer

import (
	"strings"
	"unicode"
)

// Date forms people write and CalcMark prints (go-calcmark#224):
//
//	Jan 3, 2027            comma before the year
//	Sun, Jan 3, 2027       a leading weekday, checked against the date
//	2027-01-03             ISO 8601 calendar date
//
// All three produce an ordinary DATE_LITERAL token.

// weekdayNames maps every accepted spelling to its canonical name.
var weekdayNames = map[string]string{
	"mon": "Monday", "monday": "Monday",
	"tue": "Tuesday", "tues": "Tuesday", "tuesday": "Tuesday",
	"wed": "Wednesday", "wednesday": "Wednesday",
	"thu": "Thursday", "thur": "Thursday", "thurs": "Thursday", "thursday": "Thursday",
	"fri": "Friday", "friday": "Friday",
	"sat": "Saturday", "saturday": "Saturday",
	"sun": "Sunday", "sunday": "Sunday",
}

// canonicalMonths is indexed by month number (1-12).
var canonicalMonths = [...]string{"", "January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December"}

// tryReadWeekdayDate reads `Weekday[,] Month ...` as a date literal that
// remembers its weekday. It only matches when a month name follows, so a
// variable named `sun` or `mon` is untouched.
func (l *Lexer) tryReadWeekdayDate() (Token, bool) {
	start := l.pos
	word := l.peekWord()
	weekday, ok := weekdayNames[strings.ToLower(word)]
	if !ok {
		return Token{}, false
	}
	pos := start + len([]rune(word))
	if pos < len(l.text) && l.text[pos] == '.' {
		pos++
	}
	if pos < len(l.text) && l.text[pos] == ',' {
		pos++
	}
	afterSep := pos
	for pos < len(l.text) && l.text[pos] == ' ' {
		pos++
	}
	if pos == afterSep {
		return Token{}, false // a space must separate weekday and month
	}
	l.pos = pos
	if _, ok := l.tryReadMonthName(); !ok {
		l.pos = start
		return Token{}, false
	}
	line, col := l.lineAt(start), l.colAt(start)
	tok := l.readDateLiteral()
	tok.Value += ":" + weekday
	tok.OriginalText = string(l.text[start:l.pos])
	tok.StartPos = start
	tok.Line, tok.Column = line, col
	return tok, true
}

// commaYearLength reports how many runes `, YYYY` (or `,YYYY`) takes at the
// cursor, or 0 when what follows the comma is not exactly a four-digit year.
func (l *Lexer) commaYearLength() int {
	pos := l.pos
	if pos >= len(l.text) || l.text[pos] != ',' {
		return 0
	}
	pos++
	for pos < len(l.text) && l.text[pos] == ' ' {
		pos++
	}
	digits := 0
	for pos < len(l.text) && unicode.IsDigit(l.text[pos]) {
		digits++
		pos++
	}
	if digits != 4 {
		return 0
	}
	if pos < len(l.text) && (unicode.IsLetter(l.text[pos]) || l.text[pos] == '_' || l.text[pos] == '.') {
		return 0
	}
	return pos - l.pos
}

// tryReadISODate reads YYYY-MM-DD as a date literal. The month must be
// 01-12 and the day 01-31; whether the day exists in that month is checked
// when the date is evaluated. `2027 - 1 - 3` (spaced) stays a subtraction.
func (l *Lexer) tryReadISODate() (Token, bool) {
	start := l.pos
	t := l.text
	if start > 0 && (unicode.IsLetter(t[start-1]) || unicode.IsDigit(t[start-1]) || t[start-1] == '_' || t[start-1] == '.') {
		return Token{}, false
	}
	end := start + 10
	if end > len(t) {
		return Token{}, false
	}
	for i, r := range t[start:end] {
		isDash := i == 4 || i == 7
		if isDash != (r == '-') || (!isDash && !unicode.IsDigit(r)) {
			return Token{}, false
		}
	}
	if end < len(t) && (unicode.IsLetter(t[end]) || unicode.IsDigit(t[end]) || t[end] == '_' || t[end] == '.' || t[end] == '-') {
		return Token{}, false
	}
	month := atoi2(t[start+5 : start+7])
	day := atoi2(t[start+8 : start+10])
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return Token{}, false
	}
	year := string(t[start : start+4])
	l.pos = end
	return Token{
		Type:         DATE_LITERAL,
		Value:        canonicalMonths[month] + ":" + itoa(day) + ":" + year + ":1",
		OriginalText: string(t[start:end]),
		Line:         l.lineAt(start),
		Column:       l.colAt(start),
		StartPos:     start,
		EndPos:       end,
	}, true
}

func atoi2(r []rune) int {
	return int(r[0]-'0')*10 + int(r[1]-'0')
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}
