package document

import (
	"fmt"
	"slices"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"gopkg.in/yaml.v3"
)

// NamespaceKey is the top-level frontmatter key that holds every CalcMark
// setting. Everything else in the frontmatter belongs to other tools (Hugo,
// Jekyll, Obsidian) and passes through in Frontmatter.Extra.
const NamespaceKey = "calcmark"

// Mode says which lines of a document are calculations.
type Mode string

const (
	// ModeFreeform: bare calc lines and closed cm/calcmark fences are calc.
	// The default for .cm files.
	ModeFreeform Mode = "freeform"
	// ModeEmbedded: only closed cm/calcmark fences are calc; everything else
	// is markdown. The only mode for .md files.
	ModeEmbedded Mode = "embedded"
)

func parseMode(value string) (Mode, error) {
	switch Mode(value) {
	case ModeFreeform, ModeEmbedded:
		return Mode(value), nil
	}
	return "", fmt.Errorf("frontmatter: calcmark.mode: invalid value %q (expected %q or %q)",
		value, ModeEmbedded, ModeFreeform)
}

// calcMarkKeys is CalcMark's slice of a frontmatter mapping.
type calcMarkKeys struct {
	// effective maps each CalcMark key to its YAML value, wherever it was written.
	effective *yaml.Node
	legacy    []string             // keys found at the top level
	nested    []string             // registered keys found under calcmark:
	unknown   []string             // unrecognised keys under calcmark:
	ranges    map[string]ast.Range // ranges of every key found under calcmark:
}

// collectCalcMarkKeys gathers CalcMark's keys from under `calcmark:` and from
// the legacy top level into one mapping. A key set in both places is an error:
// the author has to pick one. lineOffset converts YAML-relative lines into
// document lines. root may be nil (empty frontmatter).
//
// Complexity: O(top-level keys + keys under calcmark:).
func collectCalcMarkKeys(root *yaml.Node, lineOffset int) (calcMarkKeys, error) {
	ck := calcMarkKeys{
		effective: &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"},
		ranges:    map[string]ast.Range{},
	}
	if root == nil {
		return ck, nil
	}
	seen := map[string]bool{}
	add := func(key, value *yaml.Node) error {
		if seen[key.Value] {
			return problemError(fmt.Sprintf("%q is set both at the top level and under %s; keep the one under %s",
				key.Value, NamespaceKey, NamespaceKey), scalarRange(key, lineOffset))
		}
		seen[key.Value] = true
		ck.effective.Content = append(ck.effective.Content, key, value)
		return nil
	}

	for i := 0; i+1 < len(root.Content); i += 2 {
		key, value := root.Content[i], root.Content[i+1]
		switch {
		case key.Value == NamespaceKey:
			if isNull(value) {
				continue // no settings yet
			}
			if value.Kind != yaml.MappingNode {
				return ck, problemError(NamespaceKey+" must be a mapping of CalcMark settings", scalarRange(value, lineOffset))
			}
			for j := 0; j+1 < len(value.Content); j += 2 {
				nk, nv := value.Content[j], value.Content[j+1]
				ck.ranges[nk.Value] = ast.Range{
					Start: ast.Position{Line: nk.Line + lineOffset, Column: nk.Column},
					End:   nodeEndPosition(nv, lineOffset),
				}
				if !IsRegisteredKey(nk.Value) {
					ck.unknown = append(ck.unknown, nk.Value)
					continue
				}
				if err := add(nk, nv); err != nil {
					return ck, err
				}
				ck.nested = append(ck.nested, nk.Value)
			}
		case IsLegacyKey(key.Value):
			if err := add(key, value); err != nil {
				return ck, err
			}
			ck.legacy = append(ck.legacy, key.Value)
		}
	}
	return ck, nil
}

// keyOrderIn returns the keys of the mapping stored under topKey, in source
// order. Returns nil when topKey is absent or not a mapping.
func keyOrderIn(mapping *yaml.Node, topKey string) []string {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value != topKey || mapping.Content[i+1].Kind != yaml.MappingNode {
			continue
		}
		value := mapping.Content[i+1]
		keys := make([]string, 0, len(value.Content)/2)
		for j := 0; j+1 < len(value.Content); j += 2 {
			keys = append(keys, value.Content[j].Value)
		}
		return keys
	}
	return nil
}

// MoveLegacyKeys rewrites source so that CalcMark keys written at the top
// level of the frontmatter move under `calcmark:`, keeping each key's text,
// comments and order. The namespace is created where the first legacy key
// was, or extended at its end when it already exists. Returns source
// unchanged and false when there is nothing to move or the frontmatter
// doesn't parse.
//
// Complexity: O(frontmatter lines).
func MoveLegacyKeys(source string) (string, bool) {
	fm, _, err := ParseFrontmatter(source)
	if err != nil || fm == nil || len(fm.LegacyKeys) == 0 {
		return source, false
	}
	lines := strings.Split(source, "\n")
	closeIdx := frontmatterCloseLine(lines)
	root := parseYAMLMapping(strings.Join(lines[1:closeIdx], "\n"))
	if root == nil {
		return source, false
	}

	// Each top-level key owns its line through the line before the next
	// top-level key (or the closing fence), minus trailing blank lines.
	type span struct {
		key      string
		from, to int
	} // to is exclusive
	var spans []span
	for i := 0; i+1 < len(root.Content); i += 2 {
		spans = append(spans, span{key: root.Content[i].Value, from: root.Content[i].Line})
	}
	for i := range spans {
		end := closeIdx
		if i+1 < len(spans) {
			end = spans[i+1].from
		}
		for end > spans[i].from+1 && strings.TrimSpace(lines[end-1]) == "" {
			end--
		}
		spans[i].to = end
	}

	indent := "  "
	var moved []string
	nsIdx, firstLegacy := -1, -1
	for i, sp := range spans {
		switch {
		case sp.key == NamespaceKey:
			nsIdx = i
			if child := firstChildIndent(lines[sp.from+1 : sp.to]); child != "" {
				indent = child
			}
		case IsLegacyKey(sp.key):
			if firstLegacy < 0 {
				firstLegacy = i
			}
		}
	}
	for _, sp := range spans {
		if sp.key == NamespaceKey || !IsLegacyKey(sp.key) {
			continue
		}
		for _, l := range lines[sp.from:sp.to] {
			if strings.TrimSpace(l) == "" {
				moved = append(moved, l)
				continue
			}
			moved = append(moved, indent+l)
		}
	}

	var out []string
	out = append(out, lines[0])
	for i, sp := range spans {
		if sp.key != NamespaceKey && IsLegacyKey(sp.key) {
			if nsIdx < 0 && i == firstLegacy {
				out = append(out, NamespaceKey+":")
				out = append(out, moved...)
			}
			continue
		}
		out = append(out, lines[sp.from:sp.to]...)
		if i == nsIdx {
			out = append(out, moved...)
		}
		// Keep blank lines that separated this key from the next one.
		next := closeIdx
		if i+1 < len(spans) {
			next = spans[i+1].from
		}
		out = append(out, lines[sp.to:next]...)
	}
	out = append(out, lines[closeIdx:]...)
	return strings.Join(out, "\n"), true
}

// frontmatterCloseLine returns the index of the closing `---` line. The
// caller has already parsed the frontmatter, so it exists.
func frontmatterCloseLine(lines []string) int {
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return i
		}
	}
	return len(lines)
}

// firstChildIndent returns the leading whitespace of the first non-blank
// line, or "" when there is none.
func firstChildIndent(lines []string) string {
	for _, l := range lines {
		if body := strings.TrimLeft(l, " \t"); body != "" {
			return l[:len(l)-len(body)]
		}
	}
	return ""
}

// IsCalcMarkKey reports whether name is a CalcMark setting in this
// frontmatter: present under `calcmark:`, or a legacy key at the top level.
// A top-level key that is CalcMark's only under the namespace (such as
// `mode`) belongs to another tool and reports false.
func (f *Frontmatter) IsCalcMarkKey(name string) bool {
	if f == nil {
		return false
	}
	return slices.Contains(f.namespacedKeys, name) || slices.Contains(f.LegacyKeys, name)
}

// SetMode rewrites source so that its frontmatter's `calcmark.mode` is mode,
// creating the frontmatter or the `calcmark:` key when needed. An empty mode
// removes the key, then an emptied `calcmark:` key, then an emptied
// frontmatter. Everything else is kept as written. Returns an error when the
// existing frontmatter doesn't parse.
//
// Complexity: O(frontmatter lines).
func SetMode(source string, mode Mode) (string, error) {
	fm, _, err := ParseFrontmatter(source)
	if err != nil {
		return source, err
	}
	if mode != "" {
		if _, err := parseMode(string(mode)); err != nil {
			return source, err
		}
	}
	if fm == nil {
		if mode == "" {
			return source, nil
		}
		return "---\n" + NamespaceKey + ":\n  mode: " + string(mode) + "\n---\n" + source, nil
	}

	lines := strings.Split(source, "\n")
	closeIdx := frontmatterCloseLine(lines)
	root := parseYAMLMapping(strings.Join(lines[1:closeIdx], "\n"))
	nsLine, modeLine, childIndent := -1, -1, ""
	nsEnd := closeIdx // exclusive end of the calcmark: block
	if root != nil {
		for i := 0; i+1 < len(root.Content); i += 2 {
			key, value := root.Content[i], root.Content[i+1]
			if key.Value == NamespaceKey {
				nsLine = key.Line // yaml line N is source line N (line 0 is ---)
				if i+2 < len(root.Content) {
					nsEnd = root.Content[i+2].Line
				}
				for j := 0; j+1 < len(value.Content); j += 2 {
					if childIndent == "" {
						childIndent = strings.Repeat(" ", value.Content[j].Column-1)
					}
					if value.Content[j].Value == "mode" {
						modeLine = value.Content[j].Line
					}
				}
			}
		}
	}
	if childIndent == "" {
		childIndent = "  "
	}
	modeText := childIndent + "mode: " + string(mode)

	switch {
	case mode != "" && modeLine >= 0:
		lines[modeLine] = modeText
	case mode != "" && nsLine >= 0:
		lines = slices.Insert(lines, nsLine+1, modeText)
	case mode != "":
		lines = slices.Insert(lines, closeIdx, NamespaceKey+":", modeText)
	case modeLine < 0:
		return source, nil
	default:
		lines = slices.Delete(lines, modeLine, modeLine+1)
		nsEnd--
		if namespaceIsEmpty(lines[nsLine+1 : nsEnd]) {
			lines = slices.Delete(lines, nsLine, nsEnd)
		}
	}
	out := strings.Join(lines, "\n")
	if mode == "" {
		out = dropEmptyFrontmatter(out)
	}
	return out, nil
}

// namespaceIsEmpty reports whether the lines under `calcmark:` hold no key.
func namespaceIsEmpty(lines []string) bool {
	for _, l := range lines {
		if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, "#") {
			return false
		}
	}
	return true
}

// dropEmptyFrontmatter removes a frontmatter block with nothing between its
// delimiters.
func dropEmptyFrontmatter(source string) string {
	lines := strings.Split(source, "\n")
	if len(lines) < 2 || strings.TrimSpace(lines[0]) != "---" {
		return source
	}
	closeIdx := frontmatterCloseLine(lines)
	if closeIdx >= len(lines) || !namespaceIsEmpty(lines[1:closeIdx]) {
		return source
	}
	return strings.Join(lines[closeIdx+1:], "\n")
}
