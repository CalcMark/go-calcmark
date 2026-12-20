package embedded

import (
	"testing"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
)

const embeddedModeDoc = "---\ncalcmark:\n  mode: embedded\n---\n# Budget\n\nrent = 100\n\n```cm\na = 2\nb = a * 3\n```\n"

func TestModeOf(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   specDoc.Mode
	}{
		{"no frontmatter", "a = 1\n", specDoc.ModeFreeform},
		{"frontmatter without mode", "---\ntitle: x\n---\na = 1\n", specDoc.ModeFreeform},
		{"embedded", embeddedModeDoc, specDoc.ModeEmbedded},
		{"explicit freeform", "---\ncalcmark:\n  mode: freeform\n---\na = 1\n", specDoc.ModeFreeform},
		// A top-level mode belongs to some other tool, never to CalcMark.
		{"top-level mode is not ours", "---\nmode: embedded\n---\na = 1\n", specDoc.ModeFreeform},
		// Broken frontmatter is reported by the freeform parser, so a
		// source we can't read is freeform.
		{"broken frontmatter", "---\ncalcmark: [\n---\na = 1\n", specDoc.ModeFreeform},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ModeOf(tt.source); got != tt.want {
				t.Errorf("ModeOf = %q, want %q", got, tt.want)
			}
		})
	}
}

// calcSources lists the source of each calc block, in order.
func calcSources(doc *specDoc.Document) [][]string {
	var out [][]string
	for _, node := range doc.GetBlocks() {
		if cb, ok := node.Block.(*specDoc.CalcBlock); ok {
			out = append(out, cb.Source())
		}
	}
	return out
}

func TestParseDocument_EmbeddedModeReadsOnlyFences(t *testing.T) {
	doc, err := ParseDocument(embeddedModeDoc, -1)
	if err != nil {
		t.Fatal(err)
	}
	got := calcSources(doc)
	if len(got) != 1 || len(got[0]) != 2 || got[0][0] != "a = 2" {
		t.Fatalf("calc blocks = %q, want only the fence (rent = 100 is prose)", got)
	}
	if doc.GetFrontmatter() == nil || doc.GetFrontmatter().Mode != specDoc.ModeEmbedded {
		t.Errorf("frontmatter mode not kept on the document")
	}
}

func TestParseDocument_FreeformReadsBareLines(t *testing.T) {
	source := "# Budget\n\nrent = 100\n"
	doc, err := ParseDocument(source, -1)
	if err != nil {
		t.Fatal(err)
	}
	if got := calcSources(doc); len(got) != 1 || got[0][0] != "rent = 100" {
		t.Fatalf("calc blocks = %q, want rent = 100", got)
	}
}

func TestParseDocument_FreeformKeepsFrontmatterErrors(t *testing.T) {
	if _, err := ParseDocument("---\ncalcmark: [\n---\na = 1\n", -1); err == nil {
		t.Fatal("want a frontmatter error")
	}
}
