package document

import (
	"bufio"
	"os"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// WP-A1.1: every maths-looking line people typed in the usability study
// either calculates or says why it didn't. A line that does neither is
// "silent": it drops out of the reader's totals with nothing on screen.
// The corpus is testdata/messy-notes/maths-lines.txt.
func TestMessyNotesHaveNoSilentLines(t *testing.T) {
	lines := readCorpus(t, "../../testdata/messy-notes/maths-lines.txt")
	var silent []string
	for _, line := range lines {
		if isSilent(t, line) {
			silent = append(silent, line)
		}
	}
	if len(silent) > 0 {
		t.Errorf("%d of %d maths-looking lines neither calculate nor show a diagnostic:\n  %s",
			len(silent), len(lines), strings.Join(silent, "\n  "))
	}
}

func readCorpus(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out
}

// WP-A1.2: no line in the corpus shows the parser's own wording.
func TestMessyNotesMessagesAreInPlainWords(t *testing.T) {
	for _, line := range readCorpus(t, "../../testdata/messy-notes/maths-lines.txt") {
		for _, msg := range lineMessages(t, line) {
			for _, jargon := range []string{"expected newline", "parse error", "statement", "token", "column"} {
				if strings.Contains(msg, jargon) {
					t.Errorf("%q: message %q uses parser wording %q", line, msg, jargon)
				}
			}
		}
	}
}

func lineMessages(t *testing.T, line string) []string {
	t.Helper()
	doc, err := document.NewDocument(line + "\n")
	if err != nil {
		return []string{err.Error()}
	}
	_ = NewEvaluator().Evaluate(doc)
	var out []string
	for _, n := range doc.GetBlocks() {
		switch b := n.Block.(type) {
		case *document.CalcBlock:
			for _, d := range b.Diagnostics() {
				out = append(out, d.Message)
			}
		case *document.TextBlock:
			for _, d := range b.Diagnostics() {
				out = append(out, d.Message)
			}
		}
	}
	return out
}

// isSilent evaluates the line alone and reports whether it neither
// produced a calc result nor carried any diagnostic.
func isSilent(t *testing.T, line string) bool {
	t.Helper()
	doc, err := document.NewDocument(line + "\n")
	if err != nil {
		return false // a whole-document error is shown
	}
	ev := NewEvaluator()
	_ = ev.Evaluate(doc)
	for _, n := range doc.GetBlocks() {
		switch b := n.Block.(type) {
		case *document.CalcBlock:
			if len(b.Diagnostics()) > 0 {
				return false
			}
			for _, r := range b.Results() {
				if r != nil {
					return false
				}
			}
		case *document.TextBlock:
			if len(b.Diagnostics()) > 0 {
				return false
			}
		}
	}
	return true
}
