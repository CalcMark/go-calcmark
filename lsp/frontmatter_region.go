package lsp

import (
	"strings"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// CursorPosition classifies where in the frontmatter region a cursor sits.
// String-typed for diagnostic readability per D1 (pragmatism).
type CursorPosition string

const (
	CursorOutside CursorPosition = "outside"
	CursorFence   CursorPosition = "fence"
	CursorKey     CursorPosition = "key"
	CursorValue   CursorPosition = "value"
)

// FrontmatterRegion describes the YAML frontmatter region delimited by `---`
// fences at the top of a CalcMark source. Lines are 0-based to match LSP.
type FrontmatterRegion struct {
	StartLine int            // line of opening `---`
	EndLine   int            // line of closing `---`
	KeyLines  map[int]string // line index → top-level key name
	// NamespaceKeyLines maps line index → key name for keys one level
	// under the top-level `calcmark:` key.
	NamespaceKeyLines map[int]string
	// namespaceStart and namespaceEnd bound the `calcmark:` block: its key
	// line through the line before the next top-level key (or the closing
	// fence). Both are 0 when there is no such block.
	namespaceStart, namespaceEnd int
	// lines is the verbatim content of the region (StartLine..EndLine inclusive)
	// indexed by absolute line number. Used by ClassifyCursor; unexported because
	// callers should treat the region as opaque.
	lines map[int]string
}

// CursorContext is the result of classifying a cursor against a region.
type CursorContext struct {
	InRegion bool
	Position CursorPosition
	Key      string // name of the key the cursor relates to ("" when unknown)
	// Namespaced is true when the cursor sits inside the `calcmark:` block,
	// where every registered key is CalcMark's.
	Namespaced bool
}

// DetectRegion finds the YAML frontmatter region in source. It is mid-edit
// robust: it does NOT parse YAML — it only locates the fences and extracts
// top-level key names from `key:` patterns. Returns ok=false when the source
// does not begin with a `---\n` fence or when no closing fence is present.
//
// Complexity: O(n) over the bytes up to (and including) the closing fence.
func DetectRegion(source string) (FrontmatterRegion, bool) {
	if !strings.HasPrefix(source, "---\n") && source != "---\r\n" && !strings.HasPrefix(source, "---\r\n") {
		return FrontmatterRegion{}, false
	}

	firstNL := strings.IndexByte(source, '\n')
	if firstNL < 0 {
		return FrontmatterRegion{}, false
	}
	line0 := source[:firstNL]
	// Confirm line 0 is exactly `---` (allow trailing CR).
	if strings.TrimRight(line0, "\r") != "---" {
		return FrontmatterRegion{}, false
	}

	regionLines := []string{line0}
	endLine := -1
	pos := firstNL + 1
	for lineIdx := 1; pos <= len(source); lineIdx++ {
		nl := strings.IndexByte(source[pos:], '\n')
		var line string
		if nl < 0 {
			line = source[pos:]
			pos = len(source) + 1
		} else {
			line = source[pos : pos+nl]
			pos += nl + 1
		}
		regionLines = append(regionLines, line)
		if strings.TrimRight(line, "\r") == "---" {
			endLine = lineIdx
			break
		}
	}
	if endLine == -1 {
		return FrontmatterRegion{}, false
	}

	region := FrontmatterRegion{
		StartLine:         0,
		EndLine:           endLine,
		KeyLines:          make(map[int]string),
		NamespaceKeyLines: make(map[int]string),
		lines:             make(map[int]string, endLine+1),
	}
	for i, l := range regionLines {
		region.lines[i] = l
	}
	for i := 1; i < endLine; i++ {
		if name, ok := topLevelKey(regionLines[i]); ok {
			region.KeyLines[i] = name
		}
	}
	region.findNamespace()
	return region, true
}

// findNamespace locates the `calcmark:` block and the keys one level inside
// it. The first indented key line sets that level's indentation; deeper lines
// are values of the key above them.
func (r *FrontmatterRegion) findNamespace() {
	start := -1
	for i := r.StartLine + 1; i < r.EndLine; i++ {
		if r.KeyLines[i] == specDoc.NamespaceKey {
			start = i
			break
		}
	}
	if start < 0 {
		return
	}
	end := r.EndLine - 1
	for i := start + 1; i < r.EndLine; i++ {
		if _, ok := r.KeyLines[i]; ok {
			end = i - 1
			break
		}
	}
	r.namespaceStart, r.namespaceEnd = start, end

	indent := -1
	for i := start + 1; i <= end; i++ {
		name, lineIndent, ok := indentedKey(r.lines[i])
		if !ok {
			continue
		}
		if indent < 0 {
			indent = lineIndent
		}
		if lineIndent == indent {
			r.NamespaceKeyLines[i] = name
		}
	}
}

// settingsBeside returns the CalcMark settings on lines other than line, in
// the `calcmark:` block or in the older top-level form.
func (r FrontmatterRegion) settingsBeside(line int) map[string]bool {
	taken := map[string]bool{}
	for i, name := range r.NamespaceKeyLines {
		taken[name] = taken[name] || i != line
	}
	for _, name := range r.KeyLines {
		taken[name] = taken[name] || specDoc.IsLegacyKey(name)
	}
	return taken
}

// inNamespace reports whether line falls inside the `calcmark:` block, below
// its key line.
func (r FrontmatterRegion) inNamespace(line int) bool {
	return r.namespaceStart > 0 && line > r.namespaceStart && line <= r.namespaceEnd
}

// indentedKey extracts `name` and its indentation from an indented
// `name: ...` line. Returns ok=false for unindented, comment or blank lines.
func indentedKey(line string) (string, int, bool) {
	trimmed := strings.TrimRight(line, "\r")
	body := strings.TrimLeft(trimmed, " \t")
	indent := len(trimmed) - len(body)
	if indent == 0 || body == "" || body[0] == '#' {
		return "", 0, false
	}
	name, ok := topLevelKey(body)
	return name, indent, ok
}

// topLevelKey extracts the key name from a `key: ...` line at zero indentation.
// Returns ok=false for indented lines, comments, blank lines, or lines without
// a `:` separator.
func topLevelKey(line string) (string, bool) {
	trimmedRight := strings.TrimRight(line, "\r")
	if trimmedRight == "" {
		return "", false
	}
	// Top-level keys have NO leading whitespace.
	if trimmedRight[0] == ' ' || trimmedRight[0] == '\t' {
		return "", false
	}
	if trimmedRight[0] == '#' {
		return "", false
	}
	colon := strings.IndexByte(trimmedRight, ':')
	if colon <= 0 {
		return "", false
	}
	name := trimmedRight[:colon]
	// Reject names with internal whitespace — not a valid YAML mapping key shape we recognize.
	if strings.ContainsAny(name, " \t") {
		return "", false
	}
	return name, true
}

// ClassifyCursor determines where the cursor at position sits relative to the
// region: outside, on a fence, on a key, or in a value (including indented
// continuations of the most recent top-level key).
//
// Edge case: if the cursor sits exactly on the `:` separator column, it is
// classified as "key" — the user has not yet stepped into the value.
//
// Complexity: O(EndLine) worst case when scanning back for a parent key; for
// well-formed frontmatter this is bounded by the region size.
func ClassifyCursor(region FrontmatterRegion, position protocol.Position) CursorContext {
	line := int(position.Line)
	if line < region.StartLine || line > region.EndLine {
		return CursorContext{InRegion: false, Position: CursorOutside}
	}
	if line == region.StartLine || line == region.EndLine {
		return CursorContext{InRegion: true, Position: CursorFence}
	}

	col := int(position.Character)
	text := region.lines[line]

	// Top-level key line: cursor at-or-before colon → key; after colon → value.
	if name, ok := region.KeyLines[line]; ok {
		colon := strings.IndexByte(strings.TrimRight(text, "\r"), ':')
		if colon < 0 || col <= colon {
			return CursorContext{InRegion: true, Position: CursorKey, Key: name}
		}
		return CursorContext{InRegion: true, Position: CursorValue, Key: name}
	}

	if region.inNamespace(line) {
		return classifyInNamespace(region, line, col, text)
	}

	// Blank line → key-position with no name (author about to type a key).
	if strings.TrimSpace(text) == "" {
		return CursorContext{InRegion: true, Position: CursorKey, Key: ""}
	}

	// Indented continuation → value of the most recent top-level key above.
	if len(text) > 0 && (text[0] == ' ' || text[0] == '\t') {
		return CursorContext{InRegion: true, Position: CursorValue, Key: parentKey(region, line)}
	}

	// Fallback: a non-blank, non-indented line we didn't classify as a top-level
	// key (e.g., garbled mid-edit input). Treat as key-position with no name.
	return CursorContext{InRegion: true, Position: CursorKey, Key: ""}
}

// classifyInNamespace classifies a line inside the `calcmark:` block: a key
// one level in, a blank line (about to type a key), or a deeper value line
// belonging to the nearest namespaced key above.
func classifyInNamespace(region FrontmatterRegion, line, col int, text string) CursorContext {
	if name, ok := region.NamespaceKeyLines[line]; ok {
		colon := strings.IndexByte(strings.TrimRight(text, "\r"), ':')
		if colon < 0 || col <= colon {
			return CursorContext{InRegion: true, Position: CursorKey, Key: name, Namespaced: true}
		}
		return CursorContext{InRegion: true, Position: CursorValue, Key: name, Namespaced: true}
	}
	if strings.TrimSpace(text) == "" {
		return CursorContext{InRegion: true, Position: CursorKey, Namespaced: true}
	}
	// `  mea`: a key being typed, at the level of its siblings.
	if settingIndent, ok := region.namespaceIndent(); ok && leadingSpace(text) <= settingIndent {
		return CursorContext{InRegion: true, Position: CursorKey, Namespaced: true}
	}
	for i := line - 1; i > region.namespaceStart; i-- {
		if name, ok := region.NamespaceKeyLines[i]; ok {
			return CursorContext{InRegion: true, Position: CursorValue, Key: name, Namespaced: true}
		}
	}
	return CursorContext{InRegion: true, Position: CursorKey, Namespaced: true}
}

// namespaceIndent returns the indentation of the settings under `calcmark:`,
// or false when there are none yet.
func (r FrontmatterRegion) namespaceIndent() (int, bool) {
	for i := range r.NamespaceKeyLines {
		return leadingSpace(r.lines[i]), true
	}
	return 0, false
}

// parentKey scans backward from line-1 to find the nearest top-level key in
// region.KeyLines. Returns "" if none found.
func parentKey(region FrontmatterRegion, line int) string {
	for i := line - 1; i > region.StartLine; i-- {
		if name, ok := region.KeyLines[i]; ok {
			return name
		}
	}
	return ""
}
