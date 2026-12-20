package document

import "testing"

// A document whose frontmatter sets calcmark.mode: embedded reads only its
// closed cm fences: a bare line that parses as calc is prose there. Blocks
// stay contiguous (fence delimiters are one-line text blocks), so editors
// that walk blocks line by line need no special case.

func calcSourcesOf(doc *Document) [][]string {
	var out [][]string
	for _, node := range doc.GetBlocks() {
		if cb, ok := node.Block.(*CalcBlock); ok {
			out = append(out, cb.Source())
		}
	}
	return out
}

func TestNewDocument_EmbeddedModeReadsOnlyFences(t *testing.T) {
	src := "---\ncalcmark:\n  mode: embedded\n---\n# Budget\n\nrent = 40 * 25\n\n```cm\na = 2\n```\n"
	doc, err := NewDocument(src)
	if err != nil {
		t.Fatal(err)
	}
	got := calcSourcesOf(doc)
	if len(got) != 1 || got[0][0] != "a = 2" {
		t.Fatalf("calc blocks = %q, want only the fence", got)
	}
	lines := 0
	for _, node := range doc.GetBlocks() {
		lines += len(node.Block.Source())
	}
	if want := 7; lines != want { // every body line, frontmatter excluded
		t.Errorf("blocks cover %d lines, want %d", lines, want)
	}
}

func TestNewDocument_FreeformStillReadsBareLines(t *testing.T) {
	doc, err := NewDocument("---\ncalcmark:\n  mode: freeform\n---\nrent = 40 * 25\n")
	if err != nil {
		t.Fatal(err)
	}
	if got := calcSourcesOf(doc); len(got) != 1 {
		t.Fatalf("calc blocks = %q, want rent", got)
	}
}

func TestDetector_FencesOnlyKeepsBareCalcAsText(t *testing.T) {
	blocks, err := NewDetector().WithFencesOnly().DetectBlocks("x = 1\n\n```cm\ny = 2\n```\n")
	if err != nil {
		t.Fatal(err)
	}
	if cb, ok := blocks[0].(*CalcBlock); ok {
		t.Errorf("first block is calc %q, want text", cb.Source())
	}
}

// A markdown file is always embedded, whether or not its frontmatter says
// so: NewDocumentInMode lets the caller, who knows the file type, decide.
func TestNewDocumentInMode_EmbeddedWithoutTheKey(t *testing.T) {
	doc, err := NewDocumentInMode("# Notes\n\nrent = 40 * 25\n\n```cm\na = 2\n```\n", ModeEmbedded)
	if err != nil {
		t.Fatal(err)
	}
	if got := calcSourcesOf(doc); len(got) != 1 || got[0][0] != "a = 2" {
		t.Fatalf("calc blocks = %q, want only the fence", got)
	}
}

func TestNewDocumentInMode_EmptyModeUsesTheKey(t *testing.T) {
	doc, err := NewDocumentInMode("rent = 40 * 25\n", "")
	if err != nil {
		t.Fatal(err)
	}
	if got := calcSourcesOf(doc); len(got) != 1 {
		t.Fatalf("calc blocks = %q, want rent (freeform)", got)
	}
}
