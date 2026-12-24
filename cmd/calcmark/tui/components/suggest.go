package components

import (
	"github.com/CalcMark/go-calcmark/v2/spec/features"
)

// Suggestion is an alias for the shared suggestion type in spec/features.
type Suggestion = features.Suggestion

// SuggestionSource is an alias for the shared interface in spec/features.
type SuggestionSource = features.SuggestionSource

// AutosuggestState holds the state for the autosuggestion component.
type AutosuggestState struct {
	Suggestions []Suggestion
	Selected    int    // Currently selected index (-1 for none)
	Visible     bool   // Whether the suggestions are visible
	Prefix      string // The prefix being completed

	// Popup positioning (computed when triggered)
	PopupWidth  int // Width of popup
	PopupHeight int // Height of popup (number of visible items)
	ScrollTop   int // First visible suggestion index (for scrolling long lists)
}

// FilterSuggestions delegates to the shared implementation in spec/features.
var FilterSuggestions = features.FilterSuggestions
