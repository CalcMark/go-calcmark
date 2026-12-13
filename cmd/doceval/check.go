package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	implDoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// Block is one ```calcmark fenced block in a docs page.
type Block struct {
	Source string
	Info   string // text after ```calcmark on the fence line, e.g. {expect="error"}
	Line   int    // 1-based line of the opening fence in the page
}

// expectsError reports whether the block is a deliberate error example.
// Mark one with ```calcmark {expect="error"}.
func (b Block) expectsError() bool {
	return strings.Contains(b.Info, `expect="error"`)
}

// extractBlocks returns every ```calcmark block in a markdown page with its
// fence info and position.
func extractBlocks(markdown string) []Block {
	var blocks []Block
	var current []string
	var open *Block
	for i, line := range strings.Split(markdown, "\n") {
		trimmed := strings.TrimSpace(line)
		if open == nil {
			rest, ok := strings.CutPrefix(trimmed, "```calcmark")
			if ok && (rest == "" || rest[0] == '{' || rest[0] == ' ') {
				open = &Block{Info: strings.TrimSpace(rest), Line: i + 1}
				current = nil
			}
			continue
		}
		if trimmed == "```" {
			open.Source = strings.Join(current, "\n")
			blocks = append(blocks, *open)
			open = nil
			continue
		}
		current = append(current, line)
	}
	return blocks
}

// checkPage returns the problems in every ```calcmark block of a page.
// Progressive pages are checked as one document, the way doceval
// evaluates them; standalone blocks are checked one at a time.
func checkPage(markdown string) []string {
	if isGenerated(markdown) {
		return nil
	}
	blocks := extractBlocks(markdown)
	if len(blocks) == 0 {
		return nil
	}
	if calcmarkBuildMode(markdown) == "progressive" {
		var sources []string
		for _, b := range blocks {
			sources = append(sources, b.Source)
		}
		combined := Block{
			Source: extractCMFrontmatter(markdown) + strings.Join(sources, "\n\n"),
			Line:   blocks[0].Line,
		}
		return checkBlock(combined)
	}
	var problems []string
	for _, b := range blocks {
		problems = append(problems, checkBlock(b)...)
	}
	return problems
}

// checkBlock evaluates one docs snippet and reports evaluation errors and
// lines that look like calculations but were treated as prose. Snippets are
// short, so a prose line that merely resembles a calculation is flagged too.
func checkBlock(b Block) []string {
	doc, err := document.NewDocument(b.Source)
	if err != nil {
		return []string{fmt.Sprintf("%d: parse: %v", b.Line, err)}
	}
	return checkDoc(doc, b, true)
}

// checkSourceFile checks a complete example document (a calcmark_source).
// Long documents have real prose, so only the engine's own diagnostics
// count, not the snippet heuristic.
func checkSourceFile(path, source string) []string {
	doc, err := newDocForSource(path, source)
	if err != nil {
		return []string{fmt.Sprintf("parse: %v", err)}
	}
	return checkDoc(doc, Block{Line: 1}, false)
}

func checkDoc(doc *document.Document, b Block, heuristic bool) []string {
	at := func(format string, args ...any) string {
		return fmt.Sprintf("%d: ", b.Line) + fmt.Sprintf(format, args...)
	}
	evalErr := implDoc.NewEvaluator().Evaluate(doc)
	if evalErr != nil && !errors.Is(evalErr, implDoc.ErrPartialEvaluation) {
		if b.expectsError() {
			return nil
		}
		return []string{at("eval: %v", evalErr)}
	}

	var errs, prose []string
	for _, node := range doc.GetBlocks() {
		switch blk := node.Block.(type) {
		case *document.CalcBlock:
			for _, d := range blk.Diagnostics() {
				if d.Severity == "error" {
					errs = append(errs, at("error %q: %s", lineOf(blk.Source(), d.Line), d.Message))
				}
			}
		case *document.TextBlock:
			if blk.IsFenceDelimiter() {
				continue
			}
			for _, line := range blk.Source() {
				if heuristic && looksLikeCalculation(line) {
					prose = append(prose, at("not calculated (rendered as prose): %q", line))
				}
			}
			for _, d := range blk.Diagnostics() {
				prose = append(prose, at("not calculated: %q: %s", lineOf(blk.Source(), d.Line), d.Message))
			}
		}
	}
	if b.expectsError() {
		if len(errs) == 0 {
			return append(prose, at("expected an error, but the block evaluated cleanly"))
		}
		return prose
	}
	return append(errs, prose...)
}

func lineOf(lines []string, n int) string {
	if n >= 1 && n <= len(lines) {
		return strings.TrimSpace(lines[n-1])
	}
	return ""
}

var (
	callLike    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*\(`)
	numberStart = regexp.MustCompile(`^[-+(]?[$€£¥]?[0-9]`)
)

// looksLikeCalculation flags prose lines inside a calcmark block that a
// reader would expect to calculate: annotations ("-> 8"), assignments,
// function calls, and lines that start with a number but are not a
// sentence. Markdown structure (headings, lists, quotes, tables) is prose.
func looksLikeCalculation(line string) bool {
	t := strings.TrimSpace(line)
	if t == "" || t == "---" {
		return false
	}
	switch t[0] {
	case '#', '-', '*', '>', '|':
		return false
	}
	if strings.Contains(t, "->") || strings.Contains(t, "→") || strings.Contains(t, " = ") {
		return true
	}
	if callLike.MatchString(t) {
		return true
	}
	sentence := strings.HasSuffix(t, ":") || strings.HasSuffix(t, ".") || strings.HasSuffix(t, "?")
	return numberStart.MatchString(t) && !sentence
}
