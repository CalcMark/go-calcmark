package document

import (
	"reflect"
	"testing"
)

// blockShape is what an observer sees of a detected block: its kind,
// its source lines, and whether it is a cm fence or its delimiter.
type blockShape struct {
	Kind      BlockType
	Source    []string
	Fenced    bool // calc block that came from a ```cm fence
	Delimiter bool // text block that is a ```cm / ``` delimiter line
}

func shapesOf(blocks []Block) []blockShape {
	out := make([]blockShape, 0, len(blocks))
	for _, b := range blocks {
		s := blockShape{Kind: b.Type(), Source: b.Source()}
		switch v := b.(type) {
		case *CalcBlock:
			s.Fenced = v.IsFenced()
		case *TextBlock:
			s.Delimiter = v.IsFenceDelimiter()
		}
		out = append(out, s)
	}
	return out
}

func TestDetectBlocks_CalcMarkFences(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []blockShape
	}{
		{
			name:   "flat calc line then a cm fence",
			source: "days = 365\n\n```cm\nweeks = days / 7\n```",
			want: []blockShape{
				{Kind: BlockCalculation, Source: []string{"days = 365", ""}},
				{Kind: BlockText, Source: []string{"```cm"}, Delimiter: true},
				{Kind: BlockCalculation, Source: []string{"weeks = days / 7"}, Fenced: true},
				{Kind: BlockText, Source: []string{"```"}, Delimiter: true},
			},
		},
		{
			name:   "calcmark info string and tilde fences",
			source: "~~~calcmark\na = 1\n~~~",
			want: []blockShape{
				{Kind: BlockText, Source: []string{"~~~calcmark"}, Delimiter: true},
				{Kind: BlockCalculation, Source: []string{"a = 1"}, Fenced: true},
				{Kind: BlockText, Source: []string{"~~~"}, Delimiter: true},
			},
		},
		{
			name: "every line inside the fence is calc, even prose",
			// Prose inside a fence must stay in the calc block so the
			// evaluator reports it, instead of quietly becoming text.
			source: "```cm\n\nhello there\n```",
			want: []blockShape{
				{Kind: BlockText, Source: []string{"```cm"}, Delimiter: true},
				{Kind: BlockCalculation, Source: []string{"", "hello there"}, Fenced: true},
				{Kind: BlockText, Source: []string{"```"}, Delimiter: true},
			},
		},
		{
			name:   "two blank lines inside a fence do not split it",
			source: "```cm\na = 1\n\n\nb = 2\n```",
			want: []blockShape{
				{Kind: BlockText, Source: []string{"```cm"}, Delimiter: true},
				{Kind: BlockCalculation, Source: []string{"a = 1", "", "", "b = 2"}, Fenced: true},
				{Kind: BlockText, Source: []string{"```"}, Delimiter: true},
			},
		},
		{
			name:   "empty fence has no calc block",
			source: "```cm\n```",
			want: []blockShape{
				{Kind: BlockText, Source: []string{"```cm"}, Delimiter: true},
				{Kind: BlockText, Source: []string{"```"}, Delimiter: true},
			},
		},
		{
			name:   "prose after the fence is detected as usual",
			source: "```cm\na = 1\n```\nSome prose.\nb = a + 1",
			want: []blockShape{
				{Kind: BlockText, Source: []string{"```cm"}, Delimiter: true},
				{Kind: BlockCalculation, Source: []string{"a = 1"}, Fenced: true},
				{Kind: BlockText, Source: []string{"```"}, Delimiter: true},
				{Kind: BlockText, Source: []string{"Some prose."}},
				{Kind: BlockCalculation, Source: []string{"b = a + 1"}},
			},
		},
		{
			name: "names from a fence make later flat lines calc",
			// `a * 2` is only calc when `a` is a known name.
			source: "```cm\na = 1\n```\na * 2",
			want: []blockShape{
				{Kind: BlockText, Source: []string{"```cm"}, Delimiter: true},
				{Kind: BlockCalculation, Source: []string{"a = 1"}, Fenced: true},
				{Kind: BlockText, Source: []string{"```"}, Delimiter: true},
				{Kind: BlockCalculation, Source: []string{"a * 2"}},
			},
		},
		{
			name: "an unclosed cm fence stays markdown",
			// Mid-typing: until the close exists, nothing below the
			// opener is swallowed into calc.
			source: "```cm\na = 1",
			want: []blockShape{
				{Kind: BlockText, Source: []string{"```cm", "a = 1"}},
			},
		},
		{
			name:   "other info strings stay markdown code",
			source: "```text\na = 1\n```",
			want: []blockShape{
				{Kind: BlockText, Source: []string{"```text", "a = 1", "```"}},
			},
		},
		{
			name:   "cm-prefixed info strings are not cm fences",
			source: "```cmx\na = 1\n```",
			want: []blockShape{
				{Kind: BlockText, Source: []string{"```cmx", "a = 1", "```"}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blocks, err := NewDetector().DetectBlocks(tt.source)
			if err != nil {
				t.Fatalf("DetectBlocks: %v", err)
			}
			got := shapesOf(blocks)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("blocks:\n got %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

// Blocks stay contiguous: every source line lands in exactly one block,
// so consumers that sum block lengths to find host lines keep working.
func TestDetectBlocks_CalcMarkFencesKeepEveryLine(t *testing.T) {
	source := "# Title\n\nx = 1\n\n```cm\ny = x + 1\n\nz = y * 2\n```\n\nThe end."
	blocks, err := NewDetector().DetectBlocks(source)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, b := range blocks {
		lines = append(lines, b.Source()...)
	}
	want := splitLines(source)
	if !reflect.DeepEqual(lines, want) {
		t.Errorf("lines:\n got %q\nwant %q", lines, want)
	}
}
