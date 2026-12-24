package geometry

import "github.com/mattn/go-runewidth"

// WrapText wraps text to fit within maxWidth, preferring word boundaries.
// Returns a slice of strings, each fitting within maxWidth.
// Uses runewidth.StringWidth for correct unicode width handling (CJK, emoji, etc).
// This is a pure function suitable for unit testing.
func WrapText(text string, maxWidth int) []string {
	if maxWidth <= 0 {
		return []string{text}
	}

	if len(text) == 0 {
		return []string{""}
	}

	// No character is wider than its UTF-8 encoding is long, so short text fits.
	if len(text) <= maxWidth || runewidth.StringWidth(text) <= maxWidth {
		return []string{text}
	}

	var result []string
	runes := []rune(text)
	start := 0

	for start < len(runes) {
		// Find how many runes fit within maxWidth
		end := start
		currentWidth := 0
		lastSpaceIdx := -1

		for end < len(runes) {
			rw := runewidth.RuneWidth(runes[end])
			if currentWidth+rw > maxWidth {
				break
			}
			if runes[end] == ' ' {
				lastSpaceIdx = end
			}
			currentWidth += rw
			end++
		}

		// If we've consumed all remaining runes, we're done
		if end >= len(runes) {
			result = append(result, string(runes[start:]))
			break
		}

		// Prefer breaking at word boundary
		if lastSpaceIdx > start {
			// Break after the space
			result = append(result, string(runes[start:lastSpaceIdx+1]))
			start = lastSpaceIdx + 1
		} else if end > start {
			// No space found, hard break
			result = append(result, string(runes[start:end]))
			start = end
		} else {
			// Single character wider than maxWidth - include it anyway
			result = append(result, string(runes[start:start+1]))
			start++
		}
	}

	if len(result) == 0 {
		return []string{text}
	}

	return result
}
