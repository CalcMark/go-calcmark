package semantic

import (
	"fmt"
	"slices"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
)

// timeSpan is a span of time CalcMark has no unit for, as a count of a
// unit it does have: a fortnight is 2 weeks.
type timeSpan struct {
	count int
	unit  string
}

// timeSpansWithoutUnits maps such spans to their nearest supported unit.
var timeSpansWithoutUnits = map[string]timeSpan{
	"fortnight":  {2, "week"},
	"fortnights": {2, "week"},
	"decade":     {10, "year"},
	"decades":    {10, "year"},
	"century":    {100, "year"},
	"centuries":  {100, "year"},
}

// perNonTimeUnitHint returns a hint when "per <word>" makes a ratio although
// the word looks like a time unit. "per" accepts any word so that
// "8 people per table" works, which means "100 MB per fortnight" or a typo
// like "5 GB per dya" quietly gives an amount per one fortnight (or dya)
// instead of a time rate. Returns nil when no hint applies.
func perNonTimeUnitHint(r *ast.RateLiteral) *Diagnostic {
	if !r.ViaPer || types.IsTimeUnit(r.PerUnit) || units.CategoryForUnit(r.PerUnit) != units.CategoryCustom {
		return nil
	}
	word := r.PerUnit
	lower := strings.ToLower(word)

	var message string
	if span, ok := timeSpansWithoutUnits[lower]; ok {
		message = fmt.Sprintf(
			"%q isn't a time unit, so this is an amount per one %q, like 8 people per table. A %s is %d %ss: for a time rate, write (amount per %s) / %d.",
			word, word, lower, span.count, span.unit, span.unit, span.count)
	} else if suggestion := closestTimeUnitWord(lower); suggestion != "" {
		message = fmt.Sprintf(
			"%q isn't a time unit, so this is an amount per one %q, like 8 people per table. Did you mean per %s?",
			word, word, suggestion)
	} else {
		return nil
	}
	return &Diagnostic{
		Severity: Hint,
		Code:     DiagPerNonTimeUnit,
		Message:  message,
		Range:    r.Range,
	}
}

// closestTimeUnitWord returns the time-unit spelling within a small edit
// distance of word ("dya" → "day"), or "" when none is close. Words under
// three letters are skipped: too many short words are near "s" or "h".
func closestTimeUnitWord(word string) string {
	if len(word) < 3 {
		return ""
	}
	maxDist := 1
	if len(word) >= 5 {
		maxDist = 2
	}
	candidates := types.TimeUnitWords()
	slices.Sort(candidates) // deterministic pick when several are close
	best, bestDist := "", maxDist+1
	for _, c := range candidates {
		if len(c) < 3 {
			continue
		}
		if d := editDistance(word, c); d < bestDist {
			best, bestDist = c, d
		}
	}
	return best
}

// editDistance is the edit distance between a and b, counting a swap of two
// neighbouring letters as one edit ("dya" → "day"), since that is the most
// common typo (optimal string alignment distance).
func editDistance(a, b string) int {
	d := make([][]int, len(a)+1)
	for i := range d {
		d[i] = make([]int, len(b)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(a)][len(b)]
}
