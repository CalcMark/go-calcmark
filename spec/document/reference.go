package document

import (
	"strings"
	"unicode"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
)

// WithGlobals tells the detector which names are frontmatter globals, so a
// line that starts with `@tax_rate` calculates and one that starts with
// `@sam` is text. Without it no short form is known, and both are text.
func (d *Detector) WithGlobals(isGlobal func(name string) bool) *Detector {
	d.isGlobal = isGlobal
	return d
}

// startsWithMention reports whether a tokenized line opens with `@name`
// (or `~@name`) that is not to be read as a calculation. parsed says
// whether the whole line parses; unfinished, whether it is being typed and
// so far could still become a calculation.
//
// `@globals` always means the globals, so its lines are never mentions.
func (d *Detector) startsWithMention(tokens []lexer.Token, parsed, unfinished bool) bool {
	if len(tokens) > 0 && tokens[0].Type == lexer.TILDE {
		tokens = tokens[1:]
	}
	if len(tokens) < 2 || tokens[0].Type != lexer.AT_SIGN || tokens[1].Value == "globals" {
		return false
	}
	name := tokens[1].Value
	if !ast.IsReservedDirective(name) && (d.isGlobal == nil || !d.isGlobal(name)) {
		return true
	}
	assigns := len(tokens) > 2 && tokens[2].Type == lexer.ASSIGN
	return !parsed && !unfinished && !assigns
}

// LeadingReference splits a line that starts with "@name" into the name and
// the rest of the line. ok is false when "@" is not followed by a name.
func LeadingReference(line string) (name, rest string, ok bool) {
	after, found := strings.CutPrefix(line, "@")
	if !found {
		return "", "", false
	}
	end := strings.IndexFunc(after, func(r rune) bool {
		return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if end < 0 {
		end = len(after)
	}
	name = after[:end]
	if name == "" || unicode.IsDigit([]rune(name)[0]) {
		return "", "", false
	}
	return name, strings.TrimSpace(after[end:]), true
}

// CodeLines marks the lines that are markdown code: inside a fence, the
// fence markers themselves, or indented by a tab or four spaces.
func CodeLines(lines []string) []bool {
	code := make([]bool, len(lines))
	marker := ""
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case marker != "":
			code[i] = true
			if isMatchingCloseFence(trimmed, marker) {
				marker = ""
			}
		case getFenceMarker(trimmed) != "":
			code[i] = true
			marker = getFenceMarker(trimmed)
		default:
			code[i] = hasIndentedCodePrefix(line)
		}
	}
	return code
}
