package lsp

import specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"

const (
	// DiagFrontmatterNoValue marks an entry typed with no value (`volume:`).
	// It counts as not set.
	DiagFrontmatterNoValue = "frontmatter_no_value"
	// DiagFrontmatterWrongValue marks an entry CalcMark can't use: a wrong
	// name or a wrong value. The document doesn't calculate until it is fixed.
	DiagFrontmatterWrongValue = "frontmatter_wrong_value"
)

// noValueDiagnostics warns about each entry with no value, except the one on
// editingLine (0-based, -1 for none): the author is still typing there.
func noValueDiagnostics(missing []specDoc.FrontmatterProblem, editingLine int) []specDoc.Diagnostic {
	var out []specDoc.Diagnostic
	for _, p := range missing {
		if p.Range.Start.Line-1 != editingLine {
			out = append(out, problemDiagnostic(p, "warning", DiagFrontmatterNoValue))
		}
	}
	return out
}

func wrongEntryDiagnostics(problems []specDoc.FrontmatterProblem) []specDoc.Diagnostic {
	out := make([]specDoc.Diagnostic, 0, len(problems))
	for _, p := range problems {
		out = append(out, problemDiagnostic(p, "error", DiagFrontmatterWrongValue))
	}
	return out
}

func problemDiagnostic(p specDoc.FrontmatterProblem, severity, code string) specDoc.Diagnostic {
	return specDoc.Diagnostic{
		Severity:  severity,
		Code:      code,
		Message:   p.Message,
		DocLine:   p.Range.Start.Line,
		Column:    p.Range.Start.Column,
		EndColumn: p.Range.End.Column,
	}
}

// missingValueOn reports whether line (0-based) holds an entry with no value.
func missingValueOn(snap *DocumentSnapshot, line int) bool {
	for _, p := range snap.missing {
		if p.Range.Start.Line-1 == line {
			return true
		}
	}
	return false
}
