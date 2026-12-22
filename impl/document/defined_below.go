package document

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/semantic"
)

// assignmentLine matches `name = ...` (not `==`) at the start of a line.
var assignmentLine = regexp.MustCompile(`^\s*([\p{L}_][\p{L}\p{N}_]*)\s*=(?:[^=]|$)`)

// undefinedName pulls the name out of the checker's plain
// `undefined variable "x"` message (no did-you-mean suffix).
// redefinedName pulls the name out of `cannot reassign 'x' — ...`.
var redefinedName = regexp.MustCompile(`^cannot reassign '([^']+)'`)

var undefinedName = regexp.MustCompile(`^undefined variable "([^"]+)"$`)

// firstAssignmentLines maps each assigned name to the 1-based document
// line of its first assignment, scanning calc block sources in order.
// O(total lines).
func firstAssignmentLines(doc *document.Document) map[string]int {
	defs := map[string]int{}
	line := 0
	if fm := doc.GetFrontmatter(); fm != nil {
		line = fm.LineCount()
	}
	for _, node := range doc.GetBlocks() {
		src := node.Block.Source()
		if _, isCalc := node.Block.(*document.CalcBlock); isCalc {
			for i, text := range src {
				if m := assignmentLine.FindStringSubmatch(text); m != nil {
					if _, seen := defs[m[1]]; !seen {
						defs[m[1]] = line + i + 1
					}
				}
			}
		}
		line += len(src)
	}
	return defs
}

// explainDefinedBelowWithCache names the line a diagnostic is about. It adds the
// first definition's line to a cross-block reassignment error, and it adds "— it is defined below, on line N" to an
// undefined-variable error when a later line assigns the name, so the
// message points at reordering instead of reading like a typo
// (UI fix plan, decision A1). The definitions are scanned only when such
// an error exists, and cached in cache when non-nil.
func explainDefinedBelowWithCache(diags []semantic.Diagnostic, doc *document.Document, lineOff int, cache *map[string]int) {
	var localDefs map[string]int
	getDefs := func() map[string]int {
		if cache != nil {
			if *cache == nil {
				*cache = firstAssignmentLines(doc)
			}
			return *cache
		}
		if localDefs == nil {
			localDefs = firstAssignmentLines(doc)
		}
		return localDefs
	}
	for i := range diags {
		d := &diags[i]
		if d.Range == nil {
			continue
		}
		if d.Code == semantic.DiagVariableRedefinition && !strings.Contains(d.Message, "first defined at line") {
			// A first definition in an earlier block reaches the checker
			// without a position, so its line comes from the scan.
			defs := getDefs()
			if m := redefinedName.FindStringSubmatch(d.Message); m != nil {
				if def, ok := defs[m[1]]; ok && def < d.Range.Start.Line+lineOff {
					d.Message += " (first defined at line " + strconv.Itoa(def) + ")"
				}
			}
			continue
		}
		if d.Code != semantic.DiagUndefinedVariable {
			continue
		}
		m := undefinedName.FindStringSubmatch(d.Message)
		if m == nil {
			continue
		}
		defs := getDefs()
		useLine := d.Range.Start.Line + lineOff
		if def, ok := defs[m[1]]; ok && def > useLine {
			d.Message += " — it is defined below, on line " + strconv.Itoa(def)
			d.Detailed = strings.TrimSpace("Names must be defined before they are used. Move this line below line " + strconv.Itoa(def) + ", or move that definition up. " + d.Detailed)
		}
	}
}
