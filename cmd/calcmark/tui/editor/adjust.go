package editor

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/components"
	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
	"github.com/shopspring/decimal"
)

// adjust.go changes a number with the arrow keys while the results follow.

// writtenNumber is a number as a line spells it: 1,200.50 in "$1,200.50".
type writtenNumber struct {
	start int // Rune it starts at
	text  string
}

func (n writtenNumber) end() int { return n.start + runeLen(n.text) }

func (n writtenNumber) value() decimal.Decimal {
	v, _ := decimal.NewFromString(strings.NewReplacer(",", "", "_", "").Replace(n.text))
	return v
}

// decimals is how many digits follow the decimal point.
func (n writtenNumber) decimals() int32 {
	_, fraction, _ := strings.Cut(n.text, ".")
	return int32(len(fraction))
}

// firstStep is the power of ten to change n by at first: the place of its last
// digit that isn't 0, but below the first digit's, so 640 goes to 650 and 100
// to 110.
func (n writtenNumber) firstStep() int32 {
	digits := strings.NewReplacer(",", "", "_", "", ".", "").Replace(n.text)
	significant := strings.TrimLeft(digits, "0")
	if significant == "" {
		return -n.decimals()
	}
	zeros := len(digits) - len(strings.TrimRight(digits, "0"))
	step := int32(zeros) - n.decimals()
	if first := int32(len(significant)-1) - n.decimals(); step == first && step > 0 {
		step--
	}
	return step
}

// write spells v the way n is written.
func (n writtenNumber) write(v decimal.Decimal) string {
	// As many decimals as before, or as the value needs
	decimals := n.decimals()
	for !v.Equal(v.Truncate(decimals)) {
		decimals++
	}
	text := v.StringFixed(decimals)
	separator := ""
	if i := strings.IndexAny(n.text, ",_"); i >= 0 {
		separator = n.text[i : i+1]
	}
	whole, fraction, hasFraction := strings.Cut(text, ".")
	if separator != "" {
		for i := len(whole) - 3; i > 0; i -= 3 {
			whole = whole[:i] + separator + whole[i:]
		}
	}
	if hasFraction {
		whole += "." + fraction
	}
	return whole
}

// numbersIn lists the numbers of a calculation. Dates aren't among them.
func numbersIn(calculation string) []writtenNumber {
	tokens, err := lexer.NewLexer(calculation).Tokenize()
	if err != nil {
		return nil
	}
	var found []writtenNumber
	for _, t := range tokens {
		switch t.Type {
		case lexer.NUMBER, lexer.NUMBER_PERCENT, lexer.NUMBER_K, lexer.NUMBER_M, lexer.NUMBER_B,
			lexer.NUMBER_T, lexer.NUMBER_SCI, lexer.QUANTITY, lexer.DURATION_LITERAL:
			if text := leadingNumber(t.OriginalText); text != "" {
				found = append(found, writtenNumber{t.StartPos, text})
			}
		}
	}
	return found
}

// leadingNumber returns the digits that text starts with, separators and
// decimals included, without a suffix such as k or kg.
func leadingNumber(text string) string {
	end, point := 0, false
	for i, r := range text {
		if r == '.' && !point {
			point = true
			continue
		}
		if unicode.IsDigit(r) {
			end = i + 1
			continue
		}
		if r != ',' && r != '_' || point {
			break
		}
	}
	return text[:end]
}

// numberAtCursor picks the number to change on the cursor line: the one at the
// cursor, else the next, else the last one before it.
func (m *Model) numberAtCursor() (writtenNumber, bool) {
	line, offset := m.editBuf, 0
	if m.cursorLine < m.frontmatterLineCount() {
		// "  tax: 0.2" sets a value after the colon.
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return writtenNumber{}, false
		}
		line, offset = value, runeLen(key)+1
	} else if results := m.GetLineResults(); m.cursorLine >= len(results) || !results[m.cursorLine].IsCalc {
		return writtenNumber{}, false
	}
	var picked writtenNumber
	found := false
	for _, n := range numbersIn(line) {
		n.start += offset
		picked, found = n, true
		if m.cursorCol <= n.end() {
			break
		}
	}
	return picked, found
}

// adjustState is the number being changed.
type adjustState struct {
	original writtenNumber
	now      string
	step     int32 // Power of ten
	cursor   position
	modified bool // Whether the document had unsaved changes before
}

func (a adjustState) number() writtenNumber { return writtenNumber{a.original.start, a.now} }

func (a adjustState) bar() *components.Bar {
	return &components.Bar{
		Title:  "Adjust " + a.now,
		Status: "step " + decimal.New(1, a.step).String(),
		Keys:   "↑↓ change · ← bigger step · → smaller · Enter keep · Esc put it back",
	}
}

const noNumber = "No number to adjust on this line"

func (m Model) enterAdjust() (tea.Model, tea.Cmd) {
	m.ClearSelection()
	m.openBar(StateAdjust)
	n, ok := m.numberAtCursor()
	if !ok {
		m.mode = StateDefault
		m.statusMsg = noNumber
		return m, nil
	}
	m.adjust = adjustState{
		original: n, now: n.text, step: n.firstStep(),
		cursor: position{m.cursorLine, m.cursorCol}, modified: m.modified,
	}
	m.selectText(m.cursorLine, n.start, runeLen(n.text))
	return m, nil
}

// maxStep and minStep keep the step within what a document shows.
const maxStep, minStep = 9, -6

func (m *Model) handleAdjustKey(msg tea.KeyPressMsg) bool {
	switch msg.String() {
	case "up", "ctrl+up":
		m.adjustBy(1)
	case "down", "ctrl+down":
		m.adjustBy(-1)
	case "left":
		m.adjust.step = min(m.adjust.step+1, maxStep)
	case "right":
		m.adjust.step = max(m.adjust.step-1, minStep)
	case "enter", "ctrl+u":
		m.closeBar()
		m.ClearSelection()
	case "esc":
		if m.adjust.now != m.adjust.original.text {
			m.replaceOnLine(m.adjust.original.start, m.adjust.number().end(), m.adjust.original.text)
			m.modified = m.adjust.modified
		}
		m.mode = StateDefault
		m.ClearSelection()
		m.cursorCol = m.adjust.cursor.col
	default:
		return false
	}
	return true
}

// adjustBy changes the number and calculates the document, so the results on
// screen are those of the number on screen.
func (m *Model) adjustBy(times int64) {
	was := m.adjust.number()
	// The sign is written apart from the number, so 0 is the least.
	v := decimal.Max(was.value().Add(decimal.New(times, m.adjust.step)), decimal.Zero)
	m.adjust.now = m.adjust.original.write(v)
	if m.adjust.now == was.text {
		return
	}
	m.replaceOnLine(was.start, was.end(), m.adjust.now)
	m.selectText(m.cursorLine, was.start, runeLen(m.adjust.now))
}

// recordAdjusted makes the whole change one step to undo.
func (m *Model) recordAdjusted() {
	a := m.adjust
	if a.now == a.original.text {
		return
	}
	m.undoManager.AddOperation(EditOperation{
		Type: OpReplace, Line: a.cursor.line, Col: a.original.start, OldText: a.original.text, NewText: a.now,
		CursorLine: a.cursor.line, CursorCol: a.cursor.col, ScrollOffset: m.scrollOffset,
	})
	m.undoBoundary()
}

// stepNumber changes the number at the cursor once, without opening the tool.
func (m Model) stepNumber(times int64) (tea.Model, tea.Cmd) {
	next, _ := m.enterAdjust()
	m = next.(Model)
	if m.mode != StateAdjust {
		return m, nil
	}
	m.adjustBy(times)
	m.closeBar()
	m.ClearSelection()
	m.cursorCol = min(m.adjust.cursor.col, m.adjust.number().end())
	return m, nil
}
