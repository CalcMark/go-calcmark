package calcmark

import (
	"strings"

	"github.com/CalcMark/go-calcmark/v2/impl/embedded"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// FreeformOptions configures ToFreeform.
type FreeformOptions struct {
	// KeepFences leaves cm/calcmark fences in place instead of unwrapping
	// them. A freeform document accepts fences, so both forms evaluate the
	// same; unwrapping gives the cleaner source most people want.
	KeepFences bool
}

// FreeformReport lists what ToFreeform did beyond moving fences. Line
// numbers are 1-based lines of the input.
type FreeformReport struct {
	// ProtectedLines are prose lines that a freeform document would read as
	// calculations; they were wrapped in ```text blocks to stay prose.
	ProtectedLines []int
	// ErrorLines are lines inside cm fences that don't parse. They are
	// errors in the embedded document and stay errors after the switch.
	ErrorLines []int
}

// lineKind is how a freeform document reads one source line.
type lineKind int

const (
	lineText   lineKind = iota
	lineCalc            // a bare calculation line
	lineFenced          // a line inside a cm fence, or one of its delimiters
)

// ToEmbedded rewrites a freeform source as an embedded one: every run of
// bare calculation lines is wrapped in a ```cm fence. Blank lines between
// two calc lines stay in the run; prose ends it. Existing fences, other code
// blocks, prose and frontmatter are untouched, so results stay the same. The
// mode key is not touched: a .md file is embedded by type, and callers that
// write a .cm set `calcmark.mode` with document.SetMode.
//
// Complexity: O(n) in source lines plus one freeform parse.
func ToEmbedded(source string) (string, error) {
	kinds, err := freeformLineKinds(source)
	if err != nil {
		return source, err
	}
	lines := strings.Split(source, "\n")
	out := make([]string, 0, len(lines)+8)
	for i := 0; i < len(lines); {
		if kinds[i] != lineCalc || isBlank(lines[i]) {
			out = append(out, lines[i])
			i++
			continue
		}
		last := i
		for j := i; j < len(lines) && (kinds[j] == lineCalc || isBlank(lines[j])); j++ {
			// A blank line ends up inside the fence only between two calc
			// lines; the detector counts a trailing one as calc, too.
			if kinds[j] == lineCalc && !isBlank(lines[j]) {
				last = j
			}
		}
		out = append(out, "```cm")
		out = append(out, lines[i:last+1]...)
		out = append(out, "```")
		i = last + 1
	}
	return strings.Join(out, "\n"), nil
}

// fromEntry is one output line of ToFreeform and where it came from.
type fromEntry struct {
	text      string
	inputLine int  // 1-based; 0 for lines ToFreeform adds
	fenced    bool // content of a cm fence that was unwrapped
	prose     bool // prose in the embedded document
	protect   bool // prose that must be wrapped in ```text
}

// maxProtectPasses bounds ToFreeform's fixpoint loop. Each pass only turns
// calc lines into text, so a pass that finds nothing new ends it; real
// documents settle in one or two.
const maxProtectPasses = 4

// ToFreeform rewrites an embedded source as a freeform one. By default each
// cm/calcmark fence is unwrapped, leaving its lines as bare calculations.
// Prose lines that a freeform document would read as calculations are
// wrapped in ```text blocks so they stay prose. Other code fences, island
// fences (a fence with its own frontmatter) and everything else pass through
// untouched, and `calcmark.mode` is removed from the frontmatter.
//
// Complexity: O(n · passes) in source lines, at most maxProtectPasses
// freeform parses.
func ToFreeform(source string, opts FreeformOptions) (string, FreeformReport, error) {
	var report FreeformReport
	entries := fromEmbedded(source, opts.KeepFences)

	for range maxProtectPasses {
		candidate, origin := renderEntries(entries)
		kinds, err := freeformLineKinds(candidate)
		if err != nil {
			return source, report, err
		}
		found := false
		for outLine, idx := range origin {
			if idx >= 0 && entries[idx].prose && !entries[idx].protect && !isBlank(entries[idx].text) && kinds[outLine] == lineCalc {
				entries[idx].protect = true
				found = true
			}
		}
		if found {
			continue
		}
		for outLine, idx := range origin {
			e := entries[max(idx, 0)]
			if idx >= 0 && e.fenced && !isBlank(e.text) && kinds[outLine] == lineText {
				report.ErrorLines = append(report.ErrorLines, e.inputLine)
			}
		}
		break
	}
	for _, e := range entries {
		if e.protect {
			report.ProtectedLines = append(report.ProtectedLines, e.inputLine)
		}
	}

	out, _ := renderEntries(entries)
	out, err := document.SetMode(out, "")
	if err != nil {
		return source, report, err
	}
	return out, report, nil
}

// fromEmbedded lists source's lines, marking cm fence content (dropping the
// fence lines unless keepFences) and prose.
func fromEmbedded(source string, keepFences bool) []fromEntry {
	lines := strings.Split(source, "\n")
	fenceOf := make([]int, len(lines)) // 0 prose, 1 delimiter, 2 content, 3 kept
	for _, seg := range embedded.Scan(source) {
		if seg.Kind != embedded.CalcMarkBlock {
			continue
		}
		open := seg.OpenLine - 1
		n := strings.Count(seg.Text, "\n")
		keep := keepFences || embedded.IsIsland(seg.Text)
		for i := open; i <= open+n+1 && i < len(lines); i++ {
			switch {
			case keep:
				fenceOf[i] = 3
			case i == open || i == open+n+1:
				fenceOf[i] = 1
			default:
				fenceOf[i] = 2
			}
		}
	}
	entries := make([]fromEntry, 0, len(lines))
	for i, l := range lines {
		switch fenceOf[i] {
		case 1:
			continue
		case 2:
			entries = append(entries, fromEntry{text: l, inputLine: i + 1, fenced: true})
		case 3:
			entries = append(entries, fromEntry{text: l, inputLine: i + 1})
		default:
			entries = append(entries, fromEntry{text: l, inputLine: i + 1, prose: true})
		}
	}
	return entries
}

// renderEntries joins entries into source, wrapping each run of protected
// lines in a ```text block. origin maps each output line to its entry index
// (-1 for added fence lines).
func renderEntries(entries []fromEntry) (string, []int) {
	var out []string
	var origin []int
	for i, e := range entries {
		startsRun := e.protect && (i == 0 || !entries[i-1].protect)
		if startsRun {
			out, origin = append(out, "```text"), append(origin, -1)
		}
		out, origin = append(out, e.text), append(origin, i)
		endsRun := e.protect && (i == len(entries)-1 || !entries[i+1].protect)
		if endsRun {
			out, origin = append(out, "```"), append(origin, -1)
		}
	}
	return strings.Join(out, "\n"), origin
}

// freeformLineKinds parses source as a freeform document and returns how it
// reads each line (indexed like strings.Split(source, "\n")).
func freeformLineKinds(source string) ([]lineKind, error) {
	// Force freeform: source may still carry calcmark.mode: embedded, which
	// SetMode only removes after the last pass.
	doc, err := document.NewDocumentInMode(source, document.ModeFreeform)
	if err != nil {
		return nil, err
	}
	kinds := make([]lineKind, strings.Count(source, "\n")+1)
	line := doc.GetFrontmatter().LineCount()
	for _, node := range doc.GetBlocks() {
		kind := lineText
		switch b := node.Block.(type) {
		case *document.CalcBlock:
			kind = lineCalc
			if b.IsFenced() {
				kind = lineFenced
			}
		case *document.TextBlock:
			if b.IsFenceDelimiter() {
				kind = lineFenced
			}
		}
		for range node.Block.Source() {
			if line < len(kinds) {
				kinds[line] = kind
			}
			line++
		}
	}
	return kinds, nil
}

func isBlank(line string) bool { return strings.TrimSpace(line) == "" }
