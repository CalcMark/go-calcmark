package lsp

import (
	"slices"
	"strings"
	"testing"
)

// calcmark.app gets hints and diagnostics through this LSP, so every
// language change since v2.6.3 must reach it: mole units, ratios with any
// denominator, AVOGADRO and the `per <word>` hint. (The calcmark: key,
// embedded mode and island fences have their own LSP tests.)

func TestLSP_MoleUnitsAndAvogadroEvaluateCleanly(t *testing.T) {
	snap := NewServer().evaluate("n = 2 mol\nmass = 18 g per mol * n\natoms = n * AVOGADRO\n")
	for _, d := range snap.Diagnostics {
		if strings.EqualFold(d.Severity, "error") {
			t.Errorf("unexpected error on line %d: %s", d.DocLine, d.Message)
		}
	}
}

func TestLSP_PerTypoHintReachesTheEditor(t *testing.T) {
	snap := NewServer().evaluate("rate = 5 GB per dya\n")
	got := diagsWithCode(snap, "per_non_time_unit")
	if len(got) != 1 || !strings.Contains(got[0].Message, "day") {
		t.Fatalf("per hints = %+v, want one suggesting day", got)
	}
	params := diagnosticsParams("file:///t.cm", snap)
	found := false
	for _, d := range params.Diagnostics {
		if d.Code != nil && d.Code.Value == "per_non_time_unit" {
			found = true
		}
	}
	if !found {
		t.Error("hint missing from the published diagnostics")
	}
}

func TestLSP_LexiconListsTheAmountOfSubstanceCategory(t *testing.T) {
	cats := computeLexicon().UnitCategories
	if !slices.Contains(cats, "Amount") {
		t.Errorf("unit categories %v lack the mole's", cats)
	}
}

func TestLSP_UnitCompletionOffersMoles(t *testing.T) {
	found := false
	for _, item := range unitCompletionItems("mo") {
		if item.Label == "mol" || item.Label == "mole" || item.Label == "moles" {
			found = true
		}
	}
	if !found {
		t.Error("unit completion for \"mo\" doesn't offer moles")
	}
}
