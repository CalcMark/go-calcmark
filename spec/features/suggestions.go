package features

import (
	"strings"
	"unicode/utf8"
)

// Suggestion represents an autocompletion suggestion.
// This type is shared between the TUI editor and the LSP server.
type Suggestion struct {
	Name         string // Display name (may include synonyms for display)
	Category     string // Category (function, unit, variable, etc.)
	Description  string // Brief description
	Syntax       string // Syntax example
	InsertText   string // Actual text to insert (without synonyms/formatting)
	FunctionName string // Canonical function name for spec lookup (set only for function suggestions)
	SortCategory string // Override category for sorting (e.g., NL rows use parent fn category)
}

// SuggestionSource provides suggestions for a given prefix.
type SuggestionSource interface {
	// GetSuggestions returns suggestions matching the given prefix.
	GetSuggestions(prefix string) []Suggestion
}

// MatchesPrefix checks if s starts with prefix (case-insensitive).
func MatchesPrefix(s string, prefix string) bool {
	// Completion asks this of every known name on every key press, so the usual
	// all-ASCII case is compared in place instead of lowercasing two copies.
	for i := range len(prefix) {
		if i >= len(s) {
			return false
		}
		a, b := s[i], prefix[i]
		if a >= utf8.RuneSelf || b >= utf8.RuneSelf {
			return strings.HasPrefix(strings.ToLower(s), strings.ToLower(prefix))
		}
		if asciiLower(a) != asciiLower(b) {
			return false
		}
	}
	return true
}

func asciiLower(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

// FilterSuggestions returns suggestions that match the given prefix.
// This is a pure helper function for suggestion sources.
func FilterSuggestions(suggestions []Suggestion, prefix string) []Suggestion {
	if prefix == "" {
		return suggestions
	}

	prefix = strings.ToLower(prefix)
	var matches []Suggestion

	for _, s := range suggestions {
		if MatchesPrefix(s.Name, prefix) {
			matches = append(matches, s)
		}
	}

	return matches
}
