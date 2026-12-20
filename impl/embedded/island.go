package embedded

import (
	"slices"
	"strings"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
)

// Island fences are cm fences that open with their own ---…--- frontmatter.
// They predate the one-frontmatter rule and are being retired: readers
// leave them out of the shared scope, and editors warn and offer
// HoistIsland.

// IsIsland reports whether a fence's inner text opens with frontmatter.
func IsIsland(inner string) bool {
	return strings.HasPrefix(inner, "---\n") || strings.HasPrefix(inner, "---\r\n")
}

// IslandFences returns the 1-based host line of each island fence's
// opening ```, in document order.
func IslandFences(source string) []int {
	var out []int
	for _, seg := range Scan(source) {
		if seg.Kind == CalcMarkBlock && IsIsland(seg.Text) {
			out = append(out, seg.OpenLine)
		}
	}
	return out
}

// BlankIslands rebuilds the host source from segments with every island
// fence's inner lines blanked, so the shared document neither evaluates
// them nor shifts any later line number.
func BlankIslands(segments []Segment) string {
	var b strings.Builder
	for _, seg := range segments {
		if seg.Kind == Passthrough {
			b.WriteString(seg.Text)
			continue
		}
		inner := seg.Text
		if IsIsland(inner) {
			inner = strings.Repeat("\n", strings.Count(inner, "\n"))
		}
		b.WriteString("```cm\n")
		b.WriteString(inner)
		if inner != "" && !strings.HasSuffix(inner, "\n") {
			b.WriteString("\n")
		}
		b.WriteString("```\n")
	}
	return b.String()
}

// blankIslandLines blanks the inner lines of every island fence in
// source, keeping its delimiter lines and every line number.
func blankIslandLines(source string) string {
	islands := IslandFences(source)
	if len(islands) == 0 {
		return source
	}
	lines := strings.Split(source, "\n")
	for _, open := range islands {
		// The opening ``` is on 0-based line open-1; blank up to the close.
		for i := open; i < len(lines) && !isFenceClose(lines[i]); i++ {
			lines[i] = ""
		}
	}
	return strings.Join(lines, "\n")
}

// isFenceClose reports whether line closes a backtick or tilde fence.
func isFenceClose(line string) bool {
	t := strings.TrimSpace(line)
	return len(t) >= 3 && (strings.Trim(t, "`") == "" || strings.Trim(t, "~") == "")
}

// HoistIsland moves the settings of the island fence that opens on
// openLine (1-based) into the document's top frontmatter, under
// `calcmark:`, creating the frontmatter if there is none. The settings
// then apply to the whole document. Returns false when openLine is no
// island, or when the merged frontmatter doesn't parse (for example
// because the top already sets the same key), since that needs a choice.
//
// Complexity: O(lines).
func HoistIsland(source string, openLine int) (string, bool) {
	var island *Segment
	for _, seg := range Scan(source) {
		if seg.Kind == CalcMarkBlock && seg.OpenLine == openLine && IsIsland(seg.Text) {
			island = &seg
			break
		}
	}
	if island == nil {
		return source, false
	}
	inner := strings.Split(island.Text, "\n")
	closeIdx := slices.IndexFunc(inner[1:], isDelimiter)
	if closeIdx < 0 {
		return source, false
	}
	closeIdx++ // index into inner, not inner[1:]
	settings := inner[1:closeIdx]

	lines := strings.Split(source, "\n")
	// Inner line 0 sits on the 0-based host line openLine.
	lines = slices.Delete(lines, openLine, openLine+closeIdx+1)

	if topClose := topFrontmatterClose(lines); topClose > 0 {
		lines = slices.Insert(lines, topClose, settings...)
	} else {
		head := append(append([]string{"---"}, settings...), "---")
		lines = slices.Insert(lines, 0, head...)
	}

	out := strings.Join(lines, "\n")
	if moved, ok := specDoc.MoveLegacyKeys(out); ok {
		out = moved
	}
	if _, _, err := specDoc.ParseFrontmatter(out); err != nil {
		return source, false
	}
	return out, true
}

// topFrontmatterClose returns the index of the closing --- of a leading
// frontmatter block, or -1 when the document doesn't open with one.
func topFrontmatterClose(lines []string) int {
	if len(lines) == 0 || !isDelimiter(lines[0]) {
		return -1
	}
	for i := 1; i < len(lines); i++ {
		if isDelimiter(lines[i]) {
			return i
		}
	}
	return -1
}

func isDelimiter(line string) bool {
	return strings.TrimRight(line, "\r") == "---"
}
