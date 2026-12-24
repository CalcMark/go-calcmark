package calcmark

import (
	"slices"
	"strings"
	"testing"
)

// spec: embedded and freeform modes — tools that show results beside a
// markdown file's fences (a Hugo render hook, an Obsidian plugin) need the
// results fence by fence, evaluated in one shared top-down scope.

const fencePost = "---\ntitle: Budget\ncalcmark:\n  globals:\n    rate: 0.1\n---\n" +
	"# Budget\n\n```cm\nrent = 1000\n\ntax = rent * @globals.rate\n```\n\n" +
	"```python\nprint(1)\n```\n\n" +
	"Prose with rent = 5 is not calc.\n\n```calcmark\ntotal = rent + tax\n```\n"

func TestFenceResults_OneEntryPerCalcFenceInSharedScope(t *testing.T) {
	fences, err := FenceResults(fencePost, FenceOptions{})
	if err != nil {
		t.Fatalf("FenceResults: %v", err)
	}
	if len(fences) != 2 {
		t.Fatalf("got %d fences, want 2: %+v", len(fences), fences)
	}
	first, second := fences[0], fences[1]
	if first.Index != 0 || second.Index != 1 {
		t.Errorf("indexes %d, %d", first.Index, second.Index)
	}
	// Hugo numbers every code block on the page; the python fence is ordinal 1.
	if first.Ordinal != 0 || second.Ordinal != 2 {
		t.Errorf("ordinals %d, %d, want 0, 2", first.Ordinal, second.Ordinal)
	}
	if first.Line != 9 || second.Line != 21 {
		t.Errorf("opener lines %d, %d, want 9, 21", first.Line, second.Line)
	}
	want := []FenceLine{
		{Source: "rent = 1000", Variable: "rent", Result: "1,000"},
		{Source: "", Blank: true},
		{Source: "tax = rent * @globals.rate", Variable: "tax", Result: "100"},
	}
	if !sameLines(first.Lines, want) {
		t.Errorf("first fence:\n got %+v\nwant %+v", first.Lines, want)
	}
	if got := second.Lines[0]; got.Result != "1,100" || got.Variable != "total" {
		t.Errorf("second fence sees the first's names: %+v", got)
	}
}

func TestFenceResults_ErrorStaysOnItsLine(t *testing.T) {
	fences, err := FenceResults("```cm\na = 1\nb = nope * 2\nc = a + 1\n```\n", FenceOptions{})
	if err != nil {
		t.Fatalf("FenceResults: %v", err)
	}
	lines := fences[0].Lines
	if lines[0].Result != "1" || lines[1].Error == "" || lines[1].Result != "" {
		t.Errorf("got %+v", lines)
	}
	if !strings.Contains(lines[1].Error, "nope") {
		t.Errorf("error should name the unknown name: %q", lines[1].Error)
	}
}

func TestFenceResults_NoFencesNoResults(t *testing.T) {
	fences, err := FenceResults("# Just prose\n\nx = 1 is text here.\n", FenceOptions{})
	if err != nil || len(fences) != 0 {
		t.Errorf("got %+v, %v", fences, err)
	}
}

func TestFenceResults_LocaleFormatsNumbers(t *testing.T) {
	fences, err := FenceResults("```cm\nx = 1234.5\n```\n", FenceOptions{Locale: "de-DE"})
	if err != nil {
		t.Fatal(err)
	}
	if got := fences[0].Lines[0].Result; got != "1.234,5" {
		t.Errorf("got %q, want 1.234,5", got)
	}
}

func sameLines(a, b []FenceLine) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Tools colour a line's source from its tokens. A name is a variable only
// where it already has a value, in this fence or one above it.
func TestFenceResults_TokensNameThePartsOfEachLine(t *testing.T) {
	fences, err := FenceResults("```cm\nrent = 1000\n\nbad = nope + rent\n```\n\n"+
		"```cm\nyear = avg(rent, 2) as napkin\nbad * 2\n```\n", FenceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range fences {
		if len(f.Tokens) != len(f.Lines) {
			t.Fatalf("got tokens for %d lines, want %d", len(f.Tokens), len(f.Lines))
		}
		for i, tokens := range f.Tokens {
			source := ""
			for _, tok := range tokens {
				source += tok.Text
				if tok.Kind != "" {
					got = append(got, string(tok.Kind)+" "+tok.Text)
				}
			}
			if source != f.Lines[i].Source {
				t.Errorf("tokens join to %q, want %q", source, f.Lines[i].Source)
			}
		}
	}
	want := []string{
		"definition rent",
		"variable rent", // bad failed, so it defines nothing
		"definition year", "function avg", "variable rent", "keyword as", "keyword napkin",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// A named table in the page's prose is a name its fences can use.
func TestFenceResults_TokensKnowNamedTables(t *testing.T) {
	src := "<!-- table: rates (role, rate) -->\n| Role | Rate |\n|------|------|\n| Senior | $250 |\n\n```cm\ncosts = rates.rate * 2\n```\n"
	fences, err := FenceResults(src, FenceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tok := range fences[0].Tokens[0] {
		if tok.Text == "rates.rate" && tok.Kind == "variable" {
			return
		}
	}
	t.Errorf("rates.rate is not a variable: %+v", fences[0].Tokens[0])
}
