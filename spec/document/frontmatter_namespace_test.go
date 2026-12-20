package document

import (
	"slices"
	"strings"
	"testing"
)

// The `calcmark:` namespace (2026-12-20): every CalcMark setting lives under
// one top-level key so a markdown file's frontmatter can be shared with Hugo,
// Jekyll or Obsidian without CalcMark's generic names (scale, globals, mode)
// colliding with theirs. The older top-level form keeps working, flagged as
// legacy so tooling can offer to move it.

func TestFrontmatterNamespace_ReadsSettingsUnderCalcmark(t *testing.T) {
	src := "---\ntitle: Budget\ncalcmark:\n  mode: embedded\n  globals:\n    rate: 0.1\n  exchange:\n    USD_EUR: 0.92\n  convert_to: si\n---\nbody\n"
	fm, body, err := ParseFrontmatter(src)
	if err != nil {
		t.Fatalf("ParseFrontmatter: %v", err)
	}
	if body != "body\n" {
		t.Errorf("body = %q", body)
	}
	if fm.Mode != ModeEmbedded {
		t.Errorf("Mode = %q, want %q", fm.Mode, ModeEmbedded)
	}
	if fm.Globals["rate"] != "0.1" {
		t.Errorf("globals[rate] = %q", fm.Globals["rate"])
	}
	if _, ok := fm.GetExchangeRate("USD", "EUR"); !ok {
		t.Error("USD_EUR exchange rate not read from calcmark:")
	}
	if fm.ConvertTo == nil || fm.ConvertTo.System != "si" {
		t.Errorf("convert_to not read from calcmark: %+v", fm.ConvertTo)
	}
	if len(fm.LegacyKeys) != 0 {
		t.Errorf("LegacyKeys = %v, want none", fm.LegacyKeys)
	}
	var extraKeys []string
	for _, e := range fm.Extra {
		extraKeys = append(extraKeys, e.Key)
	}
	if !slices.Equal(extraKeys, []string{"title"}) {
		t.Errorf("Extra keys = %v, want [title]", extraKeys)
	}
}

func TestFrontmatterNamespace_LegacyTopLevelKeysStillWork(t *testing.T) {
	src := "---\nglobals:\n  rate: 0.1\nscale: 2\n---\n"
	fm, _, err := ParseFrontmatter(src)
	if err != nil {
		t.Fatalf("ParseFrontmatter: %v", err)
	}
	if fm.Globals["rate"] != "0.1" || fm.Scale == nil {
		t.Fatalf("legacy keys not read: globals=%v scale=%v", fm.Globals, fm.Scale)
	}
	if !slices.Equal(fm.LegacyKeys, []string{"globals", "scale"}) {
		t.Errorf("LegacyKeys = %v, want [globals scale] in source order", fm.LegacyKeys)
	}
}

func TestFrontmatterNamespace_TopLevelModeBelongsToOtherTools(t *testing.T) {
	// `mode` is only a CalcMark key inside calcmark:. At the top level it is
	// some other tool's key and must pass through untouched.
	fm, _, err := ParseFrontmatter("---\nmode: draft\n---\n")
	if err != nil {
		t.Fatalf("ParseFrontmatter: %v", err)
	}
	if fm.Mode != "" {
		t.Errorf("Mode = %q, want empty", fm.Mode)
	}
	if len(fm.Extra) != 1 || fm.Extra[0].Key != "mode" || fm.Extra[0].Value != "draft" {
		t.Errorf("Extra = %+v, want mode: draft", fm.Extra)
	}
	if len(fm.LegacyKeys) != 0 {
		t.Errorf("LegacyKeys = %v, want none", fm.LegacyKeys)
	}
}

func TestFrontmatterNamespace_ModeValues(t *testing.T) {
	for _, mode := range []Mode{ModeEmbedded, ModeFreeform} {
		fm, _, err := ParseFrontmatter("---\ncalcmark:\n  mode: " + string(mode) + "\n---\n")
		if err != nil {
			t.Fatalf("mode %s: %v", mode, err)
		}
		if fm.Mode != mode {
			t.Errorf("Mode = %q, want %q", fm.Mode, mode)
		}
	}
	_, _, err := ParseFrontmatter("---\ncalcmark:\n  mode: strict\n---\n")
	if err == nil || !strings.Contains(err.Error(), "mode") {
		t.Errorf("invalid mode: err = %v, want an error naming mode", err)
	}
}

func TestFrontmatterNamespace_SameKeyInBothPlacesIsAnError(t *testing.T) {
	src := "---\nglobals:\n  a: 1\ncalcmark:\n  globals:\n    b: 2\n---\n"
	_, _, err := ParseFrontmatter(src)
	if err == nil || !strings.Contains(err.Error(), "globals") {
		t.Errorf("err = %v, want an error naming globals", err)
	}
}

func TestFrontmatterNamespace_MixedFormsCombineDifferentKeys(t *testing.T) {
	// Half-migrated docs keep working: different keys in the two places merge.
	src := "---\nglobals:\n  a: 1\ncalcmark:\n  scale: 3\n---\n"
	fm, _, err := ParseFrontmatter(src)
	if err != nil {
		t.Fatalf("ParseFrontmatter: %v", err)
	}
	if fm.Globals["a"] != "1" || fm.Scale == nil {
		t.Errorf("merge failed: globals=%v scale=%v", fm.Globals, fm.Scale)
	}
	if !slices.Equal(fm.LegacyKeys, []string{"globals"}) {
		t.Errorf("LegacyKeys = %v", fm.LegacyKeys)
	}
}

func TestFrontmatterNamespace_CalcmarkMustBeAMapping(t *testing.T) {
	_, _, err := ParseFrontmatter("---\ncalcmark: yes\n---\n")
	if err == nil || !strings.Contains(err.Error(), "calcmark") {
		t.Errorf("err = %v, want an error naming calcmark", err)
	}
}

func TestFrontmatterNamespace_UnknownKeysUnderCalcmarkAreRecorded(t *testing.T) {
	// A typo inside our own namespace is worth flagging; it can't be another
	// tool's key. Recorded (not fatal) so the doc still evaluates.
	fm, _, err := ParseFrontmatter("---\ncalcmark:\n  globls:\n    a: 1\n---\n")
	if err != nil {
		t.Fatalf("ParseFrontmatter: %v", err)
	}
	if !slices.Equal(fm.UnknownKeys, []string{"globls"}) {
		t.Errorf("UnknownKeys = %v, want [globls]", fm.UnknownKeys)
	}
}

func TestFrontmatterNamespace_KeyRangesPointIntoTheNamespace(t *testing.T) {
	src := "---\ntitle: x\ncalcmark:\n  globals:\n    rate: 0.1\n---\n"
	fm, _, err := ParseFrontmatter(src)
	if err != nil {
		t.Fatalf("ParseFrontmatter: %v", err)
	}
	ns, ok := fm.KeyRanges[NamespaceKey]
	if !ok || ns.Start.Line != 3 {
		t.Errorf("KeyRanges[calcmark] = %+v, ok=%v; want line 3", ns, ok)
	}
	g, ok := fm.KeyRanges["globals"]
	if !ok || g.Start.Line != 4 || g.Start.Column != 3 {
		t.Errorf("KeyRanges[globals] = %+v, ok=%v; want line 4 col 3", g, ok)
	}
}

func TestFrontmatterNamespace_SerializeWritesTheNamespacedForm(t *testing.T) {
	fm := &Frontmatter{}
	fm.SetGlobal("rate", "0.1")
	got := fm.Serialize()
	want := "---\ncalcmark:\n  globals:\n    rate: 0.1\n---\n\n"
	if got != want {
		t.Errorf("Serialize() =\n%q\nwant\n%q", got, want)
	}
}

func TestFrontmatterNamespace_SerializeRoundTrips(t *testing.T) {
	fm := &Frontmatter{Mode: ModeEmbedded}
	fm.SetGlobal("rate", "0.1")
	again, _, err := ParseFrontmatter(fm.Serialize())
	if err != nil {
		t.Fatalf("re-parse: %v", err)
	}
	if again.Mode != ModeEmbedded || again.Globals["rate"] != "0.1" {
		t.Errorf("round trip lost data: mode=%q globals=%v", again.Mode, again.Globals)
	}
}

func TestMoveLegacyKeys_MovesTopLevelKeysUnderTheNamespace(t *testing.T) {
	src := "---\ntitle: x\nglobals:\n  a: 1\nscale: 2\ntags: [t]\n---\nbody\n"
	got, ok := MoveLegacyKeys(src)
	if !ok {
		t.Fatal("MoveLegacyKeys reported nothing to move")
	}
	want := "---\ntitle: x\ncalcmark:\n  globals:\n    a: 1\n  scale: 2\ntags: [t]\n---\nbody\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestMoveLegacyKeys_AppendsToAnExistingNamespace(t *testing.T) {
	src := "---\ncalcmark:\n    mode: embedded\nexchange:\n  USD_EUR: 0.92\n---\n"
	got, ok := MoveLegacyKeys(src)
	if !ok {
		t.Fatal("MoveLegacyKeys reported nothing to move")
	}
	want := "---\ncalcmark:\n    mode: embedded\n    exchange:\n      USD_EUR: 0.92\n---\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestMoveLegacyKeys_ResultReadsTheSame(t *testing.T) {
	src := "---\nglobals:\n  rate: 0.1\nexchange:\n  USD_EUR: 0.92\nconvert_to:\n  system: si\n---\n"
	before, _, err := ParseFrontmatter(src)
	if err != nil {
		t.Fatal(err)
	}
	moved, ok := MoveLegacyKeys(src)
	if !ok {
		t.Fatal("nothing moved")
	}
	after, _, err := ParseFrontmatter(moved)
	if err != nil {
		t.Fatalf("moved frontmatter doesn't parse: %v\n%s", err, moved)
	}
	if len(after.LegacyKeys) != 0 {
		t.Errorf("LegacyKeys after move = %v", after.LegacyKeys)
	}
	if after.Globals["rate"] != before.Globals["rate"] || after.ConvertTo.System != before.ConvertTo.System {
		t.Errorf("values changed: before %+v after %+v", before, after)
	}
}

func TestMoveLegacyKeys_NothingToMove(t *testing.T) {
	for _, src := range []string{
		"no frontmatter\n",
		"---\ntitle: x\n---\n",
		"---\ncalcmark:\n  scale: 2\n---\n",
	} {
		if got, ok := MoveLegacyKeys(src); ok || got != src {
			t.Errorf("MoveLegacyKeys(%q) = %q, %v; want unchanged, false", src, got, ok)
		}
	}
}
