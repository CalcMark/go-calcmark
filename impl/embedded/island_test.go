package embedded

import (
	"slices"
	"strings"
	"testing"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
)

// Island fences (a cm fence that opens with its own ---…--- frontmatter)
// are being retired: one frontmatter block, at the top of the document,
// sets everything. Until they are removed, readers blank them out of the
// shared scope and editors warn and offer to hoist their settings.

const islandDoc = "---\ncalcmark:\n  mode: embedded\n---\n# Trip\n\n```cm\na = 2\n```\n\n```cm\n---\nscale: 2\n---\nb = 5\n```\n"

func TestIslandFences_ListsOpeningLines(t *testing.T) {
	// 1-based host lines of the opening ``` of each island.
	if got := IslandFences(islandDoc); !slices.Equal(got, []int{11}) {
		t.Errorf("IslandFences = %v, want [11]", got)
	}
	if got := IslandFences("```cm\na = 1\n```\n"); len(got) != 0 {
		t.Errorf("plain fence reported as island: %v", got)
	}
}

func TestParseDocument_LeavesIslandsOutOfTheSharedScope(t *testing.T) {
	doc, err := ParseDocument(islandDoc, -1)
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range calcSources(doc) {
		if slices.Contains(src, "---") || slices.Contains(src, "b = 5") {
			t.Errorf("island lines reached the shared document: %q", src)
		}
	}
}

func TestHoistIsland_MovesSettingsUnderTopCalcmarkKey(t *testing.T) {
	got, ok := HoistIsland(islandDoc, 11)
	if !ok {
		t.Fatal("HoistIsland refused")
	}
	want := "---\ncalcmark:\n  mode: embedded\n  scale: 2\n---\n# Trip\n\n```cm\na = 2\n```\n\n```cm\nb = 5\n```\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestHoistIsland_CreatesFrontmatterWhenThereIsNone(t *testing.T) {
	source := "# Trip\n\n```cm\n---\nscale: 2\n---\nb = 5\n```\n"
	got, ok := HoistIsland(source, 3)
	if !ok {
		t.Fatal("HoistIsland refused")
	}
	want := "---\ncalcmark:\n  scale: 2\n---\n# Trip\n\n```cm\nb = 5\n```\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestHoistIsland_RefusesAConflict(t *testing.T) {
	// The top frontmatter already sets scale: hoisting would need a choice.
	source := "---\ncalcmark:\n  scale: 3\n---\n```cm\n---\nscale: 2\n---\nb = 5\n```\n"
	if got, ok := HoistIsland(source, 5); ok {
		t.Errorf("want refusal, got\n%s", got)
	}
}

func TestHoistIsland_RefusesALineThatIsNoIsland(t *testing.T) {
	if _, ok := HoistIsland(islandDoc, 7); ok {
		t.Error("hoisted a plain fence")
	}
}

func TestHoistIsland_ResultParses(t *testing.T) {
	got, _ := HoistIsland(islandDoc, 11)
	fm, _, err := specDoc.ParseFrontmatter(got)
	if err != nil {
		t.Fatal(err)
	}
	if fm.Mode != specDoc.ModeEmbedded || !strings.Contains(got, "scale: 2") {
		t.Errorf("settings lost:\n%s", got)
	}
}
