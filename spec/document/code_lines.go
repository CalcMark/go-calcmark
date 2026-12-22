package document

import "strings"

// fenceKind says what kind of fenced code block a line belongs to.
type fenceKind int

const (
	noFence       fenceKind = iota
	calcMarkFence           // opened by ```cm or ```calcmark
	otherFence              // any other language, or none named
)

// fenceKinds gives the kind of fence each line is in. The fence markers
// count as part of the fence, and a fence that is never closed runs to the
// last line. O(n) in the number of lines.
func fenceKinds(lines []string) []fenceKind {
	kinds := make([]fenceKind, len(lines))
	marker, open := "", noFence
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if open != noFence {
			kinds[i] = open
			if isMatchingCloseFence(trimmed, marker) {
				open = noFence
			}
			continue
		}
		if marker = getFenceMarker(trimmed); marker == "" {
			continue
		}
		open = otherFence
		if _, isCalcMark := calcMarkFenceMarker(line); isCalcMark {
			open = calcMarkFence
		}
		kinds[i] = open
	}
	return kinds
}

// CodeLines marks the lines that are markdown code: inside a fence, the
// fence markers themselves, or indented by a tab or four spaces.
func CodeLines(lines []string) []bool {
	code := make([]bool, len(lines))
	for i, kind := range fenceKinds(lines) {
		code[i] = kind != noFence || hasIndentedCodePrefix(lines[i])
	}
	return code
}

// OtherLanguageLines marks the lines of fenced code blocks that are not
// CalcMark. They are samples, so nothing in them was meant to calculate. A
// cm fence that isn't closed yet is CalcMark being typed and isn't marked.
func OtherLanguageLines(lines []string) []bool {
	other := make([]bool, len(lines))
	for i, kind := range fenceKinds(lines) {
		other[i] = kind == otherFence
	}
	return other
}
