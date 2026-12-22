package units

import "strings"

var (
	multiWordUnits        map[string]struct{}
	hyphenatedUnits       map[string]struct{}
	hyphenatedTripleUnits map[string]struct{}
)

func init() {
	multiWordUnits = make(map[string]struct{})
	hyphenatedUnits = make(map[string]struct{})
	hyphenatedTripleUnits = make(map[string]struct{})

	indexName := func(name string, includeMultiWord bool) {
		norm := normalized(name)
		if includeMultiWord && strings.Contains(norm, " ") {
			multiWordUnits[norm] = struct{}{}
		}
		if hyphens := strings.Count(norm, "-"); hyphens >= 1 {
			hyphenatedUnits[norm] = struct{}{}
			if hyphens >= 2 {
				hyphenatedTripleUnits[norm] = struct{}{}
			}
		}
	}

	for key, unit := range StandardUnits {
		indexName(key, true)
		for _, alias := range unit.Aliases {
			indexName(alias, true)
		}
	}
	for key := range conversionRegistry {
		indexName(key, false)
	}
}

// IsMultiWordUnit checks if the combination of two words is a known multi-word unit.
// Returns the combined form if found (preserving user's spelling), empty string otherwise.
// Examples: ("nautical", "mile") -> "nautical mile"
//
//	("nautical", "miles") -> "nautical miles"
//	("metric", "ton") -> "metric ton"
func IsMultiWordUnit(word1, word2 string) string {
	// Combine (preserving case for output)
	combined := word1 + " " + word2
	if _, exists := multiWordUnits[normalized(combined)]; exists {
		return combined // Return user's input, not canonical
	}
	return ""
}

// IsHyphenatedUnit checks if a word followed by a hyphen and another word
// forms a known hyphenated unit. Returns the combined form if found.
// Examples: ("pound", "force") -> "pound-force"
//
//	("newton", "second") -> "newton-second"
//	("kilowatt", "hour") -> "kilowatt-hour"
func IsHyphenatedUnit(word1, word2 string) string {
	combined := word1 + "-" + word2
	if _, exists := hyphenatedUnits[normalized(combined)]; exists {
		return combined
	}
	return ""
}

// IsHyphenatedTripleUnit checks for 3-part hyphenated units.
// Examples: ("pound-force", "second") -> "pound-force-second"
func IsHyphenatedTripleUnit(prefix, word3 string) string {
	combined := prefix + "-" + word3
	if _, exists := hyphenatedTripleUnits[normalized(combined)]; exists {
		return combined
	}
	return ""
}

// Helper to normalize unit names for lookup
func normalized(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
