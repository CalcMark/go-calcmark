package editor

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/charmbracelet/x/ansi"
)

// The preview shows the result of a line that starts with a global's short
// form (go-calcmark#250 S3).
func TestPreviewShowsTheResultOfAShorthandLine(t *testing.T) {
	doc, err := document.NewDocument("---\nglobals:\n  rooms: 7\n---\n@rooms * 6\n")
	if err != nil {
		t.Fatal(err)
	}
	m := New(doc)
	m.width, m.height = 100, 24
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "→ 42") {
		t.Errorf("no result for @rooms * 6 in:\n%s", view)
	}
}
