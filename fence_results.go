package calcmark

import (
	"errors"
	"fmt"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/format"
	"github.com/CalcMark/go-calcmark/v2/format/display"
	impldoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	"github.com/CalcMark/go-calcmark/v2/impl/embedded"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// FenceOptions controls how FenceResults formats values.
type FenceOptions struct {
	Locale           string // BCP 47 locale for number formatting (default: "en-US")
	DateFormat       string // overrides the locale's date layout, as in Options
	PeriodDateFormat string // overrides the date layout inside periods, as in Options
}

// Fence is one closed ```cm or ```calcmark fence of a markdown document
// and the results of its lines.
type Fence struct {
	// Index counts cm fences only, from 0.
	Index int `json:"index"`
	// Ordinal counts every fenced code block on the page, from 0, the way
	// Hugo's render hooks number them (.Ordinal).
	Ordinal int `json:"ordinal"`
	// Line is the 1-based line of the opening fence.
	Line int `json:"line"`
	// Lines holds one entry per line inside the fence.
	Lines []FenceLine `json:"lines"`
	// Error is set when the fence can't be evaluated as a whole.
	Error string `json:"error,omitempty"`
}

// FenceLine is one line inside a fence and its formatted result.
type FenceLine struct {
	Source   string `json:"source"`
	Result   string `json:"result,omitempty"`
	Variable string `json:"variable,omitempty"`
	Error    string `json:"error,omitempty"`
	Blank    bool   `json:"blank,omitempty"`
}

// islandFenceError explains why a fence with its own frontmatter has no results.
const islandFenceError = "this fence has its own frontmatter; move those settings to the document's frontmatter"

// FenceResults evaluates source as an embedded document: only closed
// ```cm / ```calcmark fences are calc, they share one top-down scope, and
// the document's frontmatter applies to all of them. It returns the fences
// in order with a result or error for each line, for tools that show
// results beside a markdown file's fences without rewriting it. Lines that
// fail evaluation carry their error; the call itself fails only when the
// source can't be parsed at all.
func FenceResults(source string, opts FenceOptions) ([]Fence, error) {
	segments := embedded.Scan(source)
	df := localeFormatterWithFormats(opts.Locale, opts.DateFormat, opts.PeriodDateFormat)

	doc, err := embedded.BuildDocument(embedded.BlankIslands(segments))
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}
	eval := impldoc.NewEvaluator()
	eval.SetDisplayFormatter(df)
	if err := eval.Evaluate(doc); err != nil && !errors.Is(err, impldoc.ErrPartialEvaluation) {
		return nil, fmt.Errorf("evaluation error: %w", err)
	}
	df = eval.GetDisplayFormatter()

	var calcBlocks []*document.CalcBlock
	for _, node := range doc.GetBlocks() {
		if cb, ok := node.Block.(*document.CalcBlock); ok {
			calcBlocks = append(calcBlocks, cb)
		}
	}
	ordinals := fenceOrdinals(source)

	fences := []Fence{}
	for _, seg := range segments {
		if seg.Kind != embedded.CalcMarkBlock {
			continue
		}
		f := Fence{Index: len(fences), Ordinal: ordinals[seg.OpenLine], Line: seg.OpenLine}
		if len(fences) >= len(calcBlocks) {
			f.Error = "internal: fence has no block"
			fences = append(fences, f)
			continue
		}
		cb := calcBlocks[len(fences)]
		if embedded.IsIsland(seg.Text) {
			f.Error = islandFenceError
			for _, line := range splitFenceLines(seg.Text) {
				f.Lines = append(f.Lines, FenceLine{Source: line, Blank: strings.TrimSpace(line) == ""})
			}
		} else {
			f.Lines = fenceLines(cb, df)
		}
		fences = append(fences, f)
	}
	return fences, nil
}

// fenceLines pairs each line of an evaluated calc block with its result
// or the first error reported against it.
func fenceLines(cb *document.CalcBlock, df display.Formatter) []FenceLine {
	errByLine := map[int]string{}
	for _, d := range cb.Diagnostics() {
		if d.Severity == "error" && d.Line > 0 && errByLine[d.Line] == "" {
			errByLine[d.Line] = d.Message
		}
	}
	var lines []FenceLine
	for _, stmt := range format.AlignResults(cb) {
		fl := FenceLine{Source: stmt.Source, Blank: stmt.IsBlank, Variable: stmt.Variable}
		if stmt.Result != nil {
			fl.Result = df.Format(stmt.Result)
		} else if msg := errByLine[stmt.Line]; msg != "" {
			fl.Error = msg
			fl.Variable = ""
		}
		lines = append(lines, fl)
	}
	return lines
}

// splitFenceLines splits a fence body into lines without a trailing empty one.
func splitFenceLines(text string) []string {
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

// fenceOrdinals maps the 1-based opening line of every fenced code block
// (``` or ~~~, any info string) to its 0-based position on the page.
// Complexity: O(lines).
func fenceOrdinals(source string) map[int]int {
	out := map[int]int{}
	var closer string // the fence run that closes the open block; "" when none is open
	for i, line := range strings.Split(source, "\n") {
		trimmed := strings.TrimLeft(line, " ")
		if len(line)-len(trimmed) > 3 {
			continue
		}
		run := fenceRun(trimmed)
		if closer == "" {
			if run != "" {
				out[i+1] = len(out)
				closer = run
			}
			continue
		}
		if run != "" && run[0] == closer[0] && len(run) >= len(closer) && strings.TrimSpace(trimmed[len(run):]) == "" {
			closer = ""
		}
	}
	return out
}

// fenceRun returns the leading run of three or more ` or ~ characters, or "".
func fenceRun(line string) string {
	if line == "" || (line[0] != '`' && line[0] != '~') {
		return ""
	}
	n := 0
	for n < len(line) && line[n] == line[0] {
		n++
	}
	if n < 3 {
		return ""
	}
	return line[:n]
}
