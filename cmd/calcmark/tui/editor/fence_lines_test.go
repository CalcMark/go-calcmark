package editor

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// Fence delimiter lines (the ```cm and ``` around a calc fence) are dimmed
// in the source pane, so the calc inside stands out. Other code fences
// are ordinary markdown.

func TestFenceDelimiterLines(t *testing.T) {
	src := "---\ncalcmark:\n  mode: embedded\n---\n# Trip\n\n```cm\na = 2\n```\n\n```python\nx = 1\n```\n"
	doc, err := document.NewDocument(src)
	if err != nil {
		t.Fatal(err)
	}
	got := fenceDelimiterLines(doc)
	want := map[int]bool{6: true, 8: true}
	if len(got) != len(want) {
		t.Fatalf("fence lines = %v, want %v", got, want)
	}
	for line := range want {
		if !got[line] {
			t.Errorf("line %d not marked; got %v", line, got)
		}
	}
}

func TestFenceDelimiterLines_NilDocument(t *testing.T) {
	if got := fenceDelimiterLines(nil); len(got) != 0 {
		t.Errorf("nil document: %v", got)
	}
}

func TestBlockTint_DimsFenceLines(t *testing.T) {
	fence, _ := blockTintColors(7, 0, lineFence, nil)
	text, _ := blockTintColors(7, 0, lineText, nil)
	if fence == text {
		t.Error("fence delimiter lines should not share the markdown colour")
	}
}

func TestWrapInFence(t *testing.T) {
	lines := []string{"# Notes", "", "a = 1", "b = 2", "text"}
	got := wrapInFence(lines, 2, 3)
	want := []string{"# Notes", "", "```cm", "a = 1", "b = 2", "```", "text"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got %q, want %q", got, want)
	}
	if len(lines) != 5 {
		t.Error("wrapInFence changed its input")
	}
}

func TestFenceWrapRefusal(t *testing.T) {
	src := "---\ntitle: x\n---\n# Notes\nrent = 1\n```cm\na = 2\n```\n"
	doc, err := document.NewDocument(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name       string
		start, end int
		refused    bool
	}{
		{"prose line", 4, 4, false},
		{"frontmatter", 1, 1, true},
		{"fence content", 6, 6, true},
		{"range reaching a delimiter", 4, 5, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := fenceWrapRefusal(doc, tc.start, tc.end) != ""; got != tc.refused {
				t.Errorf("refused = %v, want %v", got, tc.refused)
			}
		})
	}
}

func TestFenceNeedsCloser(t *testing.T) {
	cases := []struct {
		name  string
		lines []string
		at    int
		want  bool
	}{
		{"opener at the end", []string{"# A", "```cm"}, 1, true},
		{"calcmark opener", []string{"```calcmark", "", "text"}, 0, true},
		{"already closed", []string{"```cm", "a = 1", "```"}, 0, false},
		{"next opener comes first", []string{"```cm", "a = 1", "```cm", "b = 2", "```"}, 0, true},
		{"not a cm opener", []string{"```python"}, 0, false},
		{"a closer line", []string{"```"}, 0, false},
		{"opener with text after", []string{"```cm x"}, 0, false},
	}
	for _, c := range cases {
		if got := fenceNeedsCloser(c.lines, c.at); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// Typing a ```cm opener and pressing Enter closes the fence, with the
// cursor on the empty line inside it; one undo removes both.
func TestEnterAfterOpenerClosesTheFence(t *testing.T) {
	doc, err := document.NewDocument("# Notes\n```cm\n")
	if err != nil {
		t.Fatal(err)
	}
	var m tea.Model = New(doc)
	m = sendKey(t, m, "down")
	m = sendKey(t, m, "end")
	m = sendKey(t, m, "enter")
	got := m.(Model)
	if content := got.getDocumentContent(); content != "# Notes\n```cm\n\n```\n" {
		t.Errorf("content %q", content)
	}
	if got.cursorLine != 2 || got.cursorCol != 0 {
		t.Errorf("cursor at %d:%d, want 2:0", got.cursorLine, got.cursorCol)
	}
	m = sendKey(t, m, "ctrl+z")
	undone := m.(Model)
	if content := undone.getDocumentContent(); content != "# Notes\n```cm\n" {
		t.Errorf("after undo %q", content)
	}
}

func TestEnterAfterClosedOpenerJustSplits(t *testing.T) {
	doc, err := document.NewDocument("```cm\na = 1\n```\n")
	if err != nil {
		t.Fatal(err)
	}
	var m tea.Model = New(doc)
	m = sendKey(t, m, "end")
	m = sendKey(t, m, "enter")
	split := m.(Model)
	if content := split.getDocumentContent(); content != "```cm\n\na = 1\n```\n" {
		t.Errorf("content %q", content)
	}
}
