package editor

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// TestPreviewStale_FixFrontmatterRestoresValues breaks an exchange rate, checks
// that the error is reported, then types a valid rate and checks that the error
// clears and the calculation that depends on the frontmatter has its value.
func TestPreviewStale_FixFrontmatterRestoresValues(t *testing.T) {
	doc, err := document.NewDocument("---\nexchange:\n  USD_EUR: 0.92\nglobals:\n  my_var: 42\n---\nx = @globals.my_var + 1")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	m := New(doc)
	m.width, m.height = 80, 24
	var model tea.Model = m

	// Replace " 0.92" on the USD_EUR line with " x".
	model = sendKey(t, model, "down")
	model = sendKey(t, model, "down")
	model = sendKey(t, model, "end")
	for range 5 {
		model = sendKey(t, model, "backspace")
	}
	model = typeText(t, model, " x")
	model = sendKey(t, model, "down")
	if model.(Model).frontmatterErr == nil {
		t.Fatal("no frontmatter error after typing a wrong exchange rate")
	}

	model = sendKey(t, model, "up")
	model = sendKey(t, model, "end")
	model = sendKey(t, model, "backspace")
	model = typeText(t, model, "0.85")
	model = sendKey(t, model, "down")

	ed := model.(Model)
	if ed.frontmatterErr != nil {
		t.Fatalf("frontmatter error after the fix: %v", ed.frontmatterErr)
	}
	if got := ed.doc.GetFrontmatter().Exchange["USD_EUR"].String(); got != "0.85" {
		t.Errorf("USD_EUR = %s, want 0.85", got)
	}
	results := ed.GetLineResults()
	if got := results[len(results)-1].Value; got != "43" {
		t.Errorf("x = %q, want 43", got)
	}
}
