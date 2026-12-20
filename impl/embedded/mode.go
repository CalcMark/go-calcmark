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

// ParseDocument parses source in the mode it declares. Embedded
// sources read only cm fences (BuildDocument), leaving island fences
// out of the shared scope; freeform sources go
// through the flat detector, holding editingLine (0-based, -1 for
// none) steady for editors. Fence lines are always strict, so the
// editing hold has nothing to do in embedded mode.
func ParseDocument(source string, editingLine int) (*specDoc.Document, error) {
	if ModeOf(source) == specDoc.ModeEmbedded {
		return BuildDocument(BlankIslands(Scan(source)))
	}
	return specDoc.NewDocumentEditing(source, editingLine)
}
