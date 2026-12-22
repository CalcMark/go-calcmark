package document

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/CalcMark/go-calcmark/v2/impl/interpreter"
	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
)

// DiagCurrencyCase flags currency codes that are not in capitals: "gbp" in
// "32 gbp in usd" is a made-up unit, not pounds. It is an error when that
// is why the line fails, and a hint when the line works.
const DiagCurrencyCase = "currency_case"

// CurrencyCaseData is the diagnostic's data: what to put in its range, and
// each code in it, so an editor can fix them all or one at a time.
type CurrencyCaseData struct {
	CurrencyFix string         `json:"currencyFix"` // the expression with every code in capitals
	Codes       []CurrencyCode `json:"codes"`
}

// CurrencyCode is one code to put in capitals. From and To are UTF-16
// offsets from the start of the diagnostic's range, as LSP counts.
type CurrencyCode struct {
	From        int    `json:"from"`
	To          int    `json:"to"`
	Text        string `json:"text"`        // as typed, "gbp"
	Replacement string `json:"replacement"` // "GBP"
}

// currencyCaseFix is a line's expression with its currency codes put in
// capitals. As an error it stands in for the failure it explains.
type currencyCaseFix struct {
	data           CurrencyCaseData
	column, endCol int // 1-indexed rune columns of the expression
}

func (f *currencyCaseFix) Error() string {
	return fmt.Sprintf("Currency codes are written in capitals: did you mean %q?", f.data.CurrencyFix)
}

// diagnostic is the finding for stmt, which sits lineOff lines into the
// document.
func (f *currencyCaseFix) diagnostic(severity string, stmt ast.Node, lineOff int) document.Diagnostic {
	line := stmt.GetRange().Start.Line
	return document.Diagnostic{
		Severity:  severity,
		Code:      DiagCurrencyCase,
		Message:   f.Error(),
		Line:      line,
		Column:    f.column,
		EndColumn: f.endCol,
		DocLine:   line + lineOff,
		EndLine:   line + lineOff,
		Data:      f.data,
	}
}

// explainEvalError swaps a failed statement's error for the capitals fix
// when that is what the statement needs: with it the line calculates, or
// lacks only an exchange rate. Any other error is returned as it is.
// interp and env hold the statement's scope.
func explainEvalError(err error, source []string, stmt ast.Node, interp *interpreter.Interpreter, env *interpreter.Environment) error {
	var cascading *interpreter.CascadingError
	if errors.As(err, &cascading) {
		return err
	}
	fix, ok := findCurrencyCase(source, stmt, env, func(code string) bool {
		return types.IsISOCurrency(code) || env.DeclaresCurrency(code)
	})
	if !ok {
		return err
	}
	var missing *interpreter.MissingRateError
	if tryErr := tryExpression(interp, fix.data.CurrencyFix); tryErr != nil && !errors.As(tryErr, &missing) {
		return err
	}
	return fix
}

// hintCurrencyCase adds a hint to block when a statement that works uses,
// not in capitals, a code the document has a rate for. Other codes are too
// often everyday words ("3 all", "50 mad").
func hintCurrencyCase(block *document.CalcBlock, stmt ast.Node, interp *interpreter.Interpreter, env *interpreter.Environment, lineOff int) {
	if !env.HasExchangeRates() {
		return
	}
	fix, ok := findCurrencyCase(block.Source(), stmt, env, env.DeclaresCurrency)
	if !ok || tryExpression(interp, fix.data.CurrencyFix) != nil {
		return
	}
	block.AddDiagnostic(fix.diagnostic("hint", stmt, lineOff))
}

// findCurrencyCase puts in capitals every word of stmt's expression that
// isCurrency accepts once capitalised. Names the document defines and
// built-in units ("cup") are left alone.
func findCurrencyCase(source []string, stmt ast.Node, env *interpreter.Environment, isCurrency func(string) bool) (*currencyCaseFix, bool) {
	r := stmt.GetRange()
	if r == nil || r.Start.Line < 1 || r.Start.Line > len(source) {
		return nil, false
	}
	line := source[r.Start.Line-1]
	from := expressionStart(line, stmt)
	expr := strings.TrimRight(line[from:], " \t\r")

	var codes []CurrencyCode
	fixed := expr
	for _, w := range wordPattern.FindAllStringIndex(expr, -1) {
		word := expr[w[0]:w[1]]
		code := strings.ToUpper(word)
		if len(word) != 3 || word == code || !isCurrency(code) || isNameOrUnit(word, env) || isReference(expr, w[0]) {
			continue
		}
		start := utf16Len(expr[:w[0]])
		codes = append(codes, CurrencyCode{From: start, To: start + len(word), Text: word, Replacement: code})
		fixed = fixed[:w[0]] + code + fixed[w[1]:]
	}
	if len(codes) == 0 {
		return nil, false
	}
	col := utf8.RuneCountInString(line[:from]) + 1
	return &currencyCaseFix{
		data:   CurrencyCaseData{CurrencyFix: fixed, Codes: codes},
		column: col,
		endCol: col + utf8.RuneCountInString(expr),
	}, true
}

// expressionStart is the byte offset in line where stmt's value starts:
// after "name =" for an assignment, else the first non-space.
func expressionStart(line string, stmt ast.Node) int {
	from := 0
	if _, ok := stmt.(*ast.Assignment); ok {
		from = strings.Index(line, "=") + 1
	}
	return from + len(line[from:]) - len(strings.TrimLeft(line[from:], " \t"))
}

// isNameOrUnit reports whether word already means something: a name the
// document defines (even one whose line failed), or a built-in unit.
func isNameOrUnit(word string, env *interpreter.Environment) bool {
	if _, ok := env.Get(word); ok {
		return true
	}
	if _, ok := env.GetError(word); ok {
		return true
	}
	_, isUnit := units.NormalizeUnitName(word)
	return isUnit || types.IsValidDurationUnit(types.NormalizeTimeUnit(word))
}

// isReference reports whether the word at byte offset at is part of a
// directive such as "@globals.usd".
func isReference(expr string, at int) bool {
	return at > 0 && (expr[at-1] == '.' || expr[at-1] == '@')
}

// tryExpression evaluates expr in interp's scope and returns its error.
// Assignments are refused, so the scope never changes.
func tryExpression(interp *interpreter.Interpreter, expr string) error {
	nodes, err := parser.Parse(expr + "\n")
	if err != nil {
		return err
	}
	for _, n := range nodes {
		if _, ok := n.(*ast.Assignment); ok {
			return errors.New("not an expression")
		}
	}
	_, err = interp.Eval(nodes)
	interp.TakeNotes() // notes on a line nobody wrote
	return err
}

// utf16Len is the length of s in UTF-16 code units.
func utf16Len(s string) int {
	return len(utf16.Encode([]rune(s)))
}
