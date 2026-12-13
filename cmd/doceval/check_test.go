package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckBlockCatchesBrokenSnippets(t *testing.T) {
	tests := []struct {
		name    string
		block   Block
		wantErr string // substring of the reported problem; "" means clean
	}{
		{"clean assignments", Block{Source: "a = 2\nb = a * 3"}, ""},
		{"headings and prose are fine", Block{Source: "# Budget\nRent this month:\nrent = $1500"}, ""},
		{"evaluation error", Block{Source: "x = 1\nx = 2"}, "cannot reassign"},
		{"arrow annotation", Block{Source: "5 + 3   -> 8"}, "error"},
		{"inline hash comment falls back to prose", Block{Source: "x = 20 # note"}, "not calculated"},
		{"annotated function call falls back to prose", Block{Source: "avg(1, 2)   -> 1.5"}, "not calculated"},
		{"expected error that errors", Block{Source: "x = 1\nx = 2", Info: `{expect="error"}`}, ""},
		{"expected error that does not error", Block{Source: "x = 1", Info: `{expect="error"}`}, "expected an error"},
		{"frontmatter inside the block", Block{Source: "---\nfiscal_year_starts: July\n---\nq = FQ1"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			problems := checkBlock(tt.block)
			got := strings.Join(problems, "\n")
			if tt.wantErr == "" && got != "" {
				t.Fatalf("expected no problems, got:\n%s", got)
			}
			if tt.wantErr != "" && !strings.Contains(got, tt.wantErr) {
				t.Fatalf("expected a problem containing %q, got:\n%s", tt.wantErr, got)
			}
		})
	}
}

func TestExtractBlocksKeepsInfoAndLine(t *testing.T) {
	md := "intro\n\n```calcmark {expect=\"error\"}\nx = 1\n```\n\n```calcmark\ny = 2\n```\n"
	blocks := extractBlocks(md)
	if len(blocks) != 2 {
		t.Fatalf("got %d blocks, want 2", len(blocks))
	}
	if blocks[0].Info != `{expect="error"}` || blocks[0].Line != 3 {
		t.Errorf("block 0 = %+v", blocks[0])
	}
	if blocks[1].Info != "" || blocks[1].Source != "y = 2" {
		t.Errorf("block 1 = %+v", blocks[1])
	}
}

// Every ```calcmark snippet on calcmark.org must calculate as written.
// The site shows each snippet's results inline, and agents copy these
// snippets verbatim, so a snippet that errors or silently becomes prose
// teaches the wrong thing.
func TestSiteSnippetsCalculate(t *testing.T) {
	root := filepath.Join("..", "..", "site", "content")
	var all []string
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		for _, problem := range checkPage(string(data)) {
			all = append(all, rel+":"+problem)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) > 0 {
		t.Fatalf("%d doc snippet problem(s):\n%s", len(all), strings.Join(all, "\n"))
	}
}

// Progressive pages show frontmatter in a ```yaml block. Every key in the
// frontmatter registry must be picked up, not just a hand-kept subset.
func TestExtractCMFrontmatterUsesRegistry(t *testing.T) {
	for _, key := range []string{"fiscal_year_starts", "calendar_year_offset", "measurement", "exchange", "globals"} {
		md := "```yaml\n---\n" + key + ": x\n---\n```\n"
		if got := extractCMFrontmatter(md); !strings.Contains(got, key+": x") {
			t.Errorf("%s: frontmatter not extracted, got %q", key, got)
		}
	}
	if got := extractCMFrontmatter("```yaml\ntitle: not calcmark\n```\n"); got != "" {
		t.Errorf("non-CalcMark yaml should be ignored, got %q", got)
	}
}

// Example pages render a full document from calcmark_source. Those files
// must evaluate cleanly too, or the "Full Document" page shows errors.
func TestCalcmarkSourceFilesCalculate(t *testing.T) {
	root := filepath.Join("..", "..")
	content := filepath.Join(root, "site", "content")
	err := filepath.Walk(content, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		src := calcmarkSource(string(data))
		if src == "" {
			return nil
		}
		cm, err := os.ReadFile(filepath.Join(root, src))
		if err != nil {
			t.Errorf("%s: %v", p, err)
			return nil
		}
		for _, problem := range checkSourceFile(src, string(cm)) {
			t.Errorf("%s: %s", src, problem)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
