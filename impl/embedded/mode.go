package embedded

import specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"

// ModeOf returns the mode a source declares with calcmark.mode in its
// frontmatter. A source with no mode, or with frontmatter that doesn't
// parse, is freeform: the freeform parser is the one that reports the
// frontmatter error.
func ModeOf(source string) specDoc.Mode {
	fm, _, err := specDoc.ParseFrontmatter(source)
	if err != nil || fm == nil || fm.Mode == "" {
		return specDoc.ModeFreeform
	}
	return fm.Mode
}

// ParseDocument parses source in the mode it declares, holding
// editingLine (0-based, -1 for none) steady for editors. The flat
// detector reads the mode itself (specDoc.NewDocumentEditing); what this
// adds is that an embedded source's island fences are left out of the
// shared scope while they are being retired.
func ParseDocument(source string, editingLine int) (*specDoc.Document, error) {
	if ModeOf(source) == specDoc.ModeEmbedded {
		source = blankIslandLines(source)
	}
	return specDoc.NewDocumentEditing(source, editingLine)
}
