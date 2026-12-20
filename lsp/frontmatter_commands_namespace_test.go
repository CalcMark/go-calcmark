package lsp

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// The frontmatter panel edits settings through these commands, so
// they decide which form a document ends up in. Every CalcMark key
// belongs under one `calcmark:` key (spec: embedded and freeform
// modes), so a command writes there, and moves any legacy top-level
// keys it finds under it in the same edit.

func commandResult(t *testing.T, source string, mutate mutation) string {
	t.Helper()
	got, err := applyCommandMutation(source, mutate)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	return got
}

func TestCommand_SetGlobalWritesUnderCalcmark(t *testing.T) {
	got := commandResult(t, "x = 1\n", fmSetGlobal(&commandArgs{
		Map: map[string]any{"name": "rate", "value": "0.08"},
	}))
	want := "---\ncalcmark:\n  globals:\n    rate: 0.08\n---\n"
	if !strings.HasPrefix(got, want) {
		t.Errorf("got:\n%s\nwant it to start with:\n%s", got, want)
	}
}

func TestCommand_MovesLegacyKeysBeforeEditing(t *testing.T) {
	source := "---\ntitle: Budget\nexchange:\n  USD_EUR: 0.92\n---\nx = 1\n"
	got := commandResult(t, source, fmSetGlobal(&commandArgs{
		Map: map[string]any{"name": "rate", "value": "0.08"},
	}))
	fm, _, err := document.ParseFrontmatter(got)
	if err != nil {
		t.Fatalf("result doesn't parse: %v\n%s", err, got)
	}
	if len(fm.LegacyKeys) != 0 {
		t.Errorf("legacy keys left at the top level: %v\n%s", fm.LegacyKeys, got)
	}
	if _, ok := fm.Exchange["USD_EUR"]; !ok {
		t.Errorf("exchange rate lost:\n%s", got)
	}
	if _, ok := fm.Globals["rate"]; !ok {
		t.Errorf("new global missing:\n%s", got)
	}
	if !strings.Contains(got, "title: Budget") {
		t.Errorf("non-CalcMark key changed:\n%s", got)
	}
}

func TestCommand_RemovingLastSettingDropsTheNamespace(t *testing.T) {
	source := "---\ntitle: Budget\ncalcmark:\n  globals:\n    tax: 0.07\n---\nx = 1\n"
	got := commandResult(t, source, fmRemoveGlobal(&commandArgs{
		Map: map[string]any{"name": "tax"},
	}))
	want := "---\ntitle: Budget\n---\nx = 1\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestCommand_ClearRemovesTheNamespacedKey(t *testing.T) {
	source := "---\ncalcmark:\n  scale: 2\n  mode: embedded\n---\nx = 1\n"
	got := commandResult(t, source, fmRemoveKey("scale"))
	want := "---\ncalcmark:\n  mode: embedded\n---\nx = 1\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestCommand_ClearRemovesALegacyKey(t *testing.T) {
	source := "---\nfiscal_year_starts: July\n---\nx = 1\n"
	got := commandResult(t, source, fmRemoveKey("fiscal_year_starts"))
	if strings.Contains(got, "fiscal_year_starts") || strings.Contains(got, "---") {
		t.Errorf("legacy key not cleared:\n%s", got)
	}
}
