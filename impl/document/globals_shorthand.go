package document

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
	"github.com/CalcMark/go-calcmark/v2/spec/semantic"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
)

// addShorthandHints explains text lines that start with `@name` and were
// probably meant to calculate: a name close to a global, or a global with
// prose after it. A mention ("@sam thanks") gets nothing. Code samples and
// documents where only cm fences calculate get nothing either.
func (e *Evaluator) addShorthandHints(doc *document.Document, blockID string, block *document.TextBlock, lineOff int) {
	fm := doc.GetFrontmatter()
	if fm == nil || doc.FencesOnly() {
		return
	}
	inCode := document.CodeLines(block.Source())
	for i, line := range block.Source() {
		if inCode[i] {
			continue
		}
		msg, name, ok := shorthandHint(line, fm)
		if !ok {
			continue
		}
		start := utf8.RuneCountInString(line) - utf8.RuneCountInString(strings.TrimLeft(line, " ")) + 1
		block.AddDiagnostic(document.Diagnostic{
			BlockID:   blockID,
			Severity:  "hint",
			Code:      semantic.DiagUndefinedGlobal,
			Message:   msg,
			Line:      i + 1,
			Column:    start,
			EndColumn: start + utf8.RuneCountInString(name) + 1,
			DocLine:   i + 1 + lineOff,
			EndLine:   i + 1 + lineOff,
		})
	}
}

// shorthandHint is what to say about a text line that starts with "@name".
func shorthandHint(line string, fm *document.Frontmatter) (msg, name string, ok bool) {
	trimmed := strings.TrimSpace(line)
	name, rest, ok := document.LeadingReference(trimmed)
	if !ok || name == "globals" {
		return "", "", false
	}
	if name == "scale" {
		if !fm.HasScale() {
			return "", "", false
		}
		return fmt.Sprintf("this line is text: \"@scale\" is the scale factor, but CalcMark can't read %q as a calculation", rest), name, true
	}
	if fm.HasGlobal(name) {
		return fmt.Sprintf("this line is text: \"@%s\" is a global, but CalcMark can't read %q as a calculation", name, rest), name, true
	}
	similar := semantic.SimilarGlobals(name, fm.GlobalKeys())
	if len(similar) == 0 || !calculatesAfterName(trimmed) {
		return "", "", false
	}
	return fmt.Sprintf("no global named %q: %s", name, semantic.DidYouMean(similar)), name, true
}

// calculatesAfterName reports whether a line starting with "@name" would
// calculate if the name were a global. "@sam thanks" parses, as an amount
// of "thanks", so a unit counts only when CalcMark knows it.
func calculatesAfterName(line string) bool {
	nodes, err := parser.Parse(line + "\n")
	if err != nil || len(nodes) != 1 {
		return false
	}
	node := nodes[0]
	if expr, ok := node.(*ast.Expression); ok {
		node = expr.Expr
	}
	q, ok := node.(*ast.QuantityLiteral)
	if !ok {
		return true
	}
	_, isUnit := units.NormalizeUnitName(q.Unit)
	return isUnit || types.IsValidDurationUnit(types.NormalizeTimeUnit(q.Unit))
}

// explainGlobalAssignment swaps the parse error on a line that assigns to a
// global ("@tax_rate = 5") for where its value is set. line is 1-indexed
// within the block.
func explainGlobalAssignment(block *document.CalcBlock, line int, doc *document.Document) {
	source := block.Source()
	if doc == nil || line < 1 || line > len(source) {
		return
	}
	target, _, found := strings.Cut(source[line-1], "=")
	target = strings.TrimSpace(target)
	name, rest, ok := document.LeadingReference(target)
	if !found || !ok {
		return
	}
	if long, isLong := strings.CutPrefix(rest, "."); name == "globals" && isLong {
		name, rest = long, ""
	}
	if rest != "" || !doc.GetFrontmatter().HasGlobal(name) {
		return
	}
	diags := block.Diagnostics()
	for i := range diags {
		if diags[i].Code != "parse_error" || diags[i].Line != line {
			continue
		}
		start := utf8.RuneCountInString(source[line-1][:strings.Index(source[line-1], "@")]) + 1
		diags[i].Message = fmt.Sprintf("%q is set under 'globals:' in frontmatter, not in a calculation", target)
		diags[i].Detailed = ""
		diags[i].Column = start
		diags[i].EndColumn = start + utf8.RuneCountInString(target)
		diags[i].EndLine = diags[i].DocLine
	}
	block.SetDiagnostics(diags)
}
