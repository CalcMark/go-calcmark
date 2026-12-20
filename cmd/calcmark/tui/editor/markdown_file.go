package editor

import (
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/filecheck"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// parseFor parses content in the mode of the file it belongs to. A
// markdown file is always embedded (only cm fences are calc); any other
// file reads calcmark.mode from its frontmatter.
func parseFor(path, content string) (*document.Document, error) {
	if filecheck.IsMarkdownExtension(path) {
		return document.NewDocumentInMode(content, document.ModeEmbedded)
	}
	return document.NewDocument(content)
}

// parse parses content in the mode of the open file.
func (m Model) parse(content string) (*document.Document, error) {
	return parseFor(m.filepath, content)
}

// hasDocumentExtension reports whether path already names a file the
// editor saves as is: a CalcMark or markdown file.
func hasDocumentExtension(path string) bool {
	return filecheck.IsCalcMarkExtension(path) || filecheck.IsMarkdownExtension(path)
}
