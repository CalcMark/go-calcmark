package lsp

import (
	"strings"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// fieldContext is a cursor inside the block of a setting that takes a map
// with known sub-keys, such as `volume` under `measurement`.
type fieldContext struct {
	key      specDoc.RegisteredKey
	name     string // sub-key on the cursor's line, or the list the line belongs to
	atValue  bool   // the cursor is where that sub-key's value goes
	taken    map[string]bool
	lineText string
	col      int
}

// fieldAt finds the sub-key position under the cursor. ok is false on a
// setting's own line, and in blocks whose sub-keys CalcMark doesn't define
// (`globals`, `exchange`, other tools' keys).
//
// Complexity: O(lines in the setting's block + lines above it).
func fieldAt(region FrontmatterRegion, position protocol.Position) (fieldContext, bool) {
	line, col := int(position.Line), int(position.Character)
	settings := region.KeyLines
	if region.inNamespace(line) {
		settings = region.NamespaceKeyLines
	}
	if _, own := settings[line]; own || line <= region.StartLine || line >= region.EndLine {
		return fieldContext{}, false
	}
	start := line - 1
	for start > region.StartLine && settings[start] == "" {
		start--
	}
	name := settings[start]
	if name == "" || (!region.inNamespace(line) && !specDoc.IsLegacyKey(name)) {
		return fieldContext{}, false
	}
	key, ok := specDoc.LookupKey(name)
	if !ok || len(key.Fields) == 0 {
		return fieldContext{}, false
	}

	text := strings.TrimRight(region.lines[line], "\r")
	indent := leadingSpace(text)
	if strings.TrimSpace(text) == "" {
		indent = min(col, len(text))
	}
	if indent <= leadingSpace(region.lines[start]) {
		return fieldContext{}, false
	}

	fc := fieldContext{key: key, taken: map[string]bool{}, lineText: text, col: col}
	above, aboveIndent := "", 0
	for i := start + 1; i < region.EndLine && settings[i] == ""; i++ {
		field, fieldIndent, ok := indentedKey(region.lines[i])
		if i == line || !ok {
			continue
		}
		fc.taken[field] = true
		if i < line {
			above, aboveIndent = field, fieldIndent
		}
	}

	if body := strings.TrimSpace(text); strings.HasPrefix(body, "-") || (above != "" && indent > aboveIndent) {
		fc.name, fc.atValue = above, true
		return fc, above != ""
	}
	if own, _, ok := indentedKey(text); ok {
		fc.name = own
		fc.atValue = col > strings.IndexByte(text, ':')
	}
	return fc, true
}

func leadingSpace(line string) int {
	return len(line) - len(strings.TrimLeft(line, " \t"))
}
