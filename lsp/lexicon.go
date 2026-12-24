package lsp

import (
	"slices"

	"github.com/CalcMark/go-calcmark/v2/spec/highlight"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
)

// LexiconResult is the wire shape returned by `calcmark/lexicon`.
//
// The client uses these sets to color-code syntax in the calc-source
// preview — function names (`grow`, `throughput`, `accumulate`) and
// conversion keywords (`as`, `in`, `napkin`, `precise`) get a tertiary
// accent so the language vocabulary reads distinctly from user data.
//
// The sets are static per LSP version (the function registry and
// keyword list do not change at runtime), so the client can fetch
// once after `initialize` and cache for the session.
type LexiconResult struct {
	// Function names from the registry — both canonical (e.g. `grow`)
	// and synonyms (e.g. `average` for `avg`). Includes only function
	// suggestions reachable from FunctionSpecs / Registry, not lexer
	// pseudo-functions.
	Functions []string `json:"functions"`
	// Conversion-relevant keywords surfaced by the lexer's
	// ReservedKeywords map, plus contextual keywords used in NL forms
	// (`by`, `compounded`, `to`). Excludes control-flow words that
	// have no calcmark expression semantics yet (`if`, `else`, ...).
	ConversionKeywords []string `json:"conversionKeywords"`
	// Unit categories valid for `scale.unit_categories` and
	// `convert_to.unit_categories` in frontmatter. Mirrors
	// `units.Categories()` exactly — the canonical set the server-side
	// validator accepts. The TS frontmatter form pulls this list to
	// populate its category chip-list, so adding a category in
	// `spec/units` automatically lights it up in the UI without a
	// client-side mirror needing to follow.
	UnitCategories []string `json:"unitCategories"`
	// KeywordPhrases is the full set of keyword phrases the lexer
	// recognizes — single-word AND multi-word — so the client
	// tokenizer can render each as a single highlighted pill rather
	// than splitting `this fiscal quarter` across three segments. The
	// list is sorted longest-first so the client matches greedy
	// without ambiguity at the front of an identifier sequence.
	//
	// Sources: spec/lexer DateKeywords (today, tomorrow, weekdays),
	// RelativeDateKeywords (`this week`, `next month`, `end of`,
	// `length of`, `between`, …), ThreeWordDateKeywords
	// (`this fiscal quarter`, `last fiscal year`, …), plus the
	// hand-curated ConversionKeywords list above (the single-word
	// vocabulary like `as`, `in`, `napkin`).
	//
	// Synthetic parser phrases like `as a % of` are NOT in this list —
	// they're stitched from individual keyword tokens (`as`, `%`,
	// `of`) which each already appear here. Frontend rendering can
	// merge adjacent keyword spans visually if the styling calls for
	// it.
	KeywordPhrases []string `json:"keywordPhrases"`
}

// computeLexicon returns the static lexicon. Pure: no I/O, no document
// state. The vocabulary itself lives in spec/highlight, which colors the
// same words for tools that don't speak LSP.
func computeLexicon() LexiconResult {
	return LexiconResult{
		Functions:          highlight.Functions(),
		ConversionKeywords: highlight.ConversionKeywords(),
		// The canonical set from `units.Categories()`, sorted for stable
		// wire output.
		UnitCategories: slices.Sorted(slices.Values(units.Categories())),
		KeywordPhrases: highlight.KeywordPhrases(),
	}
}
