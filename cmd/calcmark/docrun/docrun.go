// Package docrun works on a whole CalcMark document held in memory: evaluate
// it with some values replaced, pick out answers, check it and format it. The
// command line and the MCP server share it. Nothing here reads or writes files.
package docrun

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/format"
	"github.com/CalcMark/go-calcmark/v2/format/display"
	implDoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	"github.com/CalcMark/go-calcmark/v2/impl/embedded"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// Source is a document's text and how to read it.
type Source struct {
	Text string
	// Mode is ModeEmbedded for a markdown file; "" reads calcmark.mode.
	Mode document.Mode
}

// Embedded reports whether only cm fences calculate in s.
func (s Source) Embedded() bool {
	return s.Mode == document.ModeEmbedded || s.Mode == "" && embedded.ModeOf(s.Text) == document.ModeEmbedded
}

func (s Source) parse() (*document.Document, error) {
	return embedded.ParseDocumentInMode(s.Text, -1, s.Mode)
}

// Assignment is a value to use in place of the one the document gives a name.
type Assignment struct {
	Name, Value string
}

// ParseAssignment reads "name=value".
func ParseAssignment(text string) (Assignment, error) {
	if strings.ContainsAny(text, "\r\n") {
		return Assignment{}, errors.New("a value must be on one line")
	}
	name, value, ok := strings.Cut(text, "=")
	a := Assignment{Name: strings.TrimSpace(name), Value: strings.TrimSpace(value)}
	if !ok || a.Name == "" || a.Value == "" {
		return Assignment{}, fmt.Errorf("%q should be name=value, such as nights=6", text)
	}
	return a, nil
}

// Run is an evaluated document.
type Run struct {
	Doc *document.Document
	// Err is implDoc.ErrPartialEvaluation when some lines failed.
	Err error

	eval *implDoc.Evaluator
}

// ParseError is a document that could not be read at all.
type ParseError struct{ Err error }

func (e *ParseError) Error() string { return "parse error: " + e.Err.Error() }
func (e *ParseError) Unwrap() error { return e.Err }

// Evaluate runs s with each assignment replacing the document's own value.
// It stops with an error when ctx ends. A document whose lines partly failed is still returned, with Run.Err set.
func Evaluate(ctx context.Context, s Source, set []Assignment, df display.Formatter) (*Run, error) {
	doc, err := s.parse()
	if err != nil {
		return nil, &ParseError{err}
	}
	if len(set) > 0 {
		if doc, err = assign(s, doc, set); err != nil {
			return nil, err
		}
	}
	eval := implDoc.NewEvaluator()
	eval.SetDisplayFormatter(df)
	err = eval.EvaluateContext(ctx, doc)
	if err != nil && !errors.Is(err, implDoc.ErrPartialEvaluation) {
		return nil, fmt.Errorf("evaluation error: %w", err)
	}
	return &Run{Doc: doc, Err: err, eval: eval}, nil
}

// assign returns doc with the values in set. A variable's line is rewritten
// and the document read again, so a new value goes through the same rules as
// one typed there. A global is replaced in the parsed frontmatter.
func assign(s Source, doc *document.Document, set []Assignment) (*document.Document, error) {
	lines := strings.Split(s.Text, "\n")
	assigned := assignedLines(doc, lines)
	globals := map[string]string{}
	for _, a := range set {
		line, isVariable := assigned[a.Name]
		global, isGlobal := globalName(doc, a.Name)
		switch {
		case isVariable:
			eq := strings.Index(lines[line], "=")
			lines[line] = strings.TrimRight(lines[line][:eq], " \t") + " = " + a.Value
		case isGlobal:
			globals[global] = a.Value
		default:
			return nil, unknownName(a.Name, slices.Collect(maps.Keys(assigned)), doc)
		}
	}
	s.Text = strings.Join(lines, "\n")
	doc, err := s.parse()
	if err != nil {
		return nil, &ParseError{err}
	}
	for name, value := range globals {
		doc.GetFrontmatter().Globals[name] = value
	}
	return doc, nil
}

// assignment matches a line that gives a name a value, not a comparison.
var assignment = regexp.MustCompile(`^\s*([\p{L}_][\p{L}\p{M}\p{N}_]*)\s*=(?:[^=]|$)`)

// assignedLines maps each variable to the 0-based line that assigns it.
func assignedLines(doc *document.Document, lines []string) map[string]int {
	out := map[string]int{}
	for _, i := range calcLines(doc, len(lines)) {
		if m := assignment.FindStringSubmatch(lines[i]); m != nil {
			out[m[1]] = i
		}
	}
	return out
}

// calcLines lists the 0-based source lines that calculate.
func calcLines(doc *document.Document, count int) []int {
	line := 0
	if fm := doc.GetFrontmatter(); fm != nil {
		line = fm.LineCount()
	}
	var out []int
	for _, node := range doc.GetBlocks() {
		if node.HostLineOffset > 0 {
			line = node.HostLineOffset
		}
		_, calc := node.Block.(*document.CalcBlock)
		for range node.Block.Source() {
			if calc && line < count {
				out = append(out, line)
			}
			line++
		}
	}
	return out
}

// globalName resolves "fee", "@fee" and "@globals.fee" to a global in doc.
func globalName(doc *document.Document, name string) (string, bool) {
	name = strings.TrimPrefix(strings.TrimPrefix(name, "@"), "globals.")
	fm := doc.GetFrontmatter()
	return name, fm != nil && fm.HasGlobal(name)
}

func unknownName(name string, variables []string, doc *document.Document) error {
	if fm := doc.GetFrontmatter(); fm != nil {
		variables = append(variables, fm.GlobalKeys()...)
	}
	msg := fmt.Sprintf("nothing in the document is named %q", name)
	if near, ok := Closest(strings.TrimPrefix(name, "@"), variables); ok {
		msg += fmt.Sprintf("; did you mean %q?", near)
	}
	return errors.New(msg)
}

// DisplayFormatter is the formatter the document was evaluated with, including
// what its frontmatter set.
func (r *Run) DisplayFormatter() display.Formatter { return r.eval.GetDisplayFormatter() }

// Results lists the document's calculated lines in order, each with its value
// or the reason it has none.
func (r *Run) Results() []format.JSONResult {
	df := r.eval.GetDisplayFormatter()
	var out []format.JSONResult
	for _, node := range r.Doc.GetBlocks() {
		block, ok := node.Block.(*document.CalcBlock)
		if !ok {
			continue
		}
		reasons := map[int]string{}
		for _, d := range block.Diagnostics() {
			if _, seen := reasons[d.Line]; !seen && d.Severity != "warning" && d.Severity != "info" {
				reasons[d.Line] = d.Message
			}
		}
		for _, stmt := range format.AlignResults(block) {
			if stmt.IsBlank || stmt.IsResultLine {
				continue
			}
			var jr format.JSONResult
			if stmt.Result != nil {
				jr = format.NewJSONResult(stmt.Result, df)
			} else if jr.Error = reasons[stmt.Line]; jr.Error == "" {
				jr.Error = "not calculated"
			}
			jr.Source, jr.Variable = strings.TrimSpace(stmt.Source), stmt.Variable
			out = append(out, jr)
		}
	}
	return out
}

// Answers returns the value of each name, a variable or a global, in order.
// A name with no value is an error that says why.
func (r *Run) Answers(names []string) ([]format.JSONResult, error) {
	byName := map[string]format.JSONResult{}
	for _, res := range r.Results() {
		if res.Variable != "" {
			byName[res.Variable] = res
		}
	}
	out := make([]format.JSONResult, 0, len(names))
	for _, name := range names {
		res, ok := byName[name]
		if !ok {
			global, isGlobal := globalName(r.Doc, name)
			if !isGlobal {
				return nil, unknownName(name, slices.Collect(maps.Keys(byName)), r.Doc)
			}
			value, err := r.eval.EvalExpression(r.Doc, "@globals."+global)
			if err != nil {
				return nil, fmt.Errorf("%s has no value: %w", name, err)
			}
			res = format.NewJSONResult(value, r.eval.GetDisplayFormatter())
			res.Variable = name
		}
		if res.Error != "" {
			return nil, fmt.Errorf("%s has no value: %s", name, res.Error)
		}
		out = append(out, res)
	}
	return out, nil
}

// Closest returns the candidate a typo most likely meant: at most two edits
// away, and fewer edits than half the name.
func Closest(name string, candidates []string) (string, bool) {
	slices.Sort(candidates)
	best, bestEdits := "", 3
	for _, c := range candidates {
		if n := edits(strings.ToLower(name), strings.ToLower(c)); n < bestEdits && 2*n < max(len(name), len(c)) {
			best, bestEdits = c, n
		}
	}
	return best, best != ""
}

// edits counts the insertions, deletions, substitutions and swaps of
// neighbours that turn a into b. O(|a|·|b|).
func edits(a, b string) int {
	s, t := []rune(a), []rune(b)
	d := make([][]int, len(s)+1)
	for i := range d {
		d[i] = make([]int, len(t)+1)
		d[i][0] = i
	}
	for j := range t {
		d[0][j+1] = j + 1
	}
	for i := 1; i <= len(s); i++ {
		for j := 1; j <= len(t); j++ {
			cost := 1
			if s[i-1] == t[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && s[i-1] == t[j-2] && s[i-2] == t[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(s)][len(t)]
}
