package lsp

import (
	"testing"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
)

const missingVolume = "---\ncalcmark:\n  measurement:\n    volume: \n    ton: short\n---\n\nx = 1 + 1\n"

func withCode(diags []specDoc.Diagnostic, code string) []specDoc.Diagnostic {
	var out []specDoc.Diagnostic
	for _, d := range diags {
		if d.Code == code {
			out = append(out, d)
		}
	}
	return out
}

// go-calcmark#238 S2: the warning appears once the caret leaves the line.
func TestFrontmatterDiagnostics_NoValueWarnsOnceTheCaretLeaves(t *testing.T) {
	s := NewServer()
	const volumeLine = 3
	if got := withCode(s.evaluateEditing(missingVolume, volumeLine).Diagnostics, DiagFrontmatterNoValue); len(got) != 0 {
		t.Errorf("caret on the line: %+v, want nothing", got)
	}
	for _, caret := range []int{-1, 4, 7} {
		snap := s.evaluateEditing(missingVolume, caret)
		got := withCode(snap.Diagnostics, DiagFrontmatterNoValue)
		if len(got) != 1 {
			t.Fatalf("caret %d: %+v, want one warning", caret, snap.Diagnostics)
		}
		d := toLSPDiagnostic(got[0])
		if d.Range.Start.Line != volumeLine || d.Range.Start.Character != 4 || d.Range.End.Character != 10 {
			t.Errorf("range = %+v, want `volume` on line %d", d.Range, volumeLine)
		}
		if got[0].Severity != "warning" {
			t.Errorf("severity = %q, want warning", got[0].Severity)
		}
		if snap.Document == nil {
			t.Error("the document doesn't calculate")
		}
	}
}

func TestFrontmatterDiagnostics_MovingOffOrOntoTheEmptyEntryReevaluates(t *testing.T) {
	s := NewServer()
	snap := s.evaluateEditing(missingVolume, 3)
	if !caretMoveNeedsReevaluation(snap, 3, 4) {
		t.Error("leaving the empty entry should re-evaluate, to warn")
	}
	if !caretMoveNeedsReevaluation(snap, -1, 3) || !caretMoveNeedsReevaluation(snap, 7, 3) {
		t.Error("landing on the empty entry should re-evaluate, to clear the warning")
	}
	if caretMoveNeedsReevaluation(snap, 4, 7) {
		t.Error("moving between other lines should not re-evaluate")
	}
}

// go-calcmark#238 S3 and S4.
func TestFrontmatterDiagnostics_WrongEntriesAreErrorsOnTheirOwnLines(t *testing.T) {
	src := "---\ncalcmark:\n  measurement:\n    volume: pints\n    mass:\n    ton: heavy\n---\n\nx = 1\n"
	snap := NewServer().evaluateEditing(src, 3)
	got := withCode(snap.Diagnostics, DiagFrontmatterWrongValue)
	if len(got) != 2 {
		t.Fatalf("diagnostics = %+v, want two errors", snap.Diagnostics)
	}
	first, second := toLSPDiagnostic(got[0]), toLSPDiagnostic(got[1])
	if first.Range.Start.Line != 3 || first.Range.Start.Character != 12 || first.Range.End.Character != 17 {
		t.Errorf("first range = %+v, want `pints`", first.Range)
	}
	if second.Range.Start.Line != 5 {
		t.Errorf("second range = %+v, want line 5", second.Range)
	}
	if len(withCode(snap.Diagnostics, DiagFrontmatterNoValue)) != 1 {
		t.Errorf("mass has no value and should still warn: %+v", snap.Diagnostics)
	}
	if len(withCode(snap.Diagnostics, "parse_error")) != 0 {
		t.Errorf("the same problem is reported twice: %+v", snap.Diagnostics)
	}
}
