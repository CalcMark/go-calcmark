// Package mcpserver lets an AI agent calculate with CalcMark over the Model
// Context Protocol. Every tool takes the document's text and returns data:
// the server never reads or writes a file and never opens a connection.
package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/docrun"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/filecheck"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/reference"
	"github.com/CalcMark/go-calcmark/v2/format"
	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// callTimeout bounds one tool call, so a document that takes forever to
// calculate can't hold the server.
const callTimeout = 10 * time.Second

const instructions = `CalcMark is Markdown whose calculations are live. A line such as "rent = $1500" defines a value, and later lines use it: "yearly = rent * 12". It understands units (10 km in miles), currencies, percentages (20% of $80), dates (Jan 15, 2027 + 3 weeks), rates (100 MB/s over 1 day) and functions such as compound(...).

Rules that matter: one calculation per line, with no comment after it; names use letters, digits and _; a line uses only names defined above it; a line that doesn't read as a calculation is prose.

Use calculate for any arithmetic you would otherwise do yourself. To try another value, pass it in set and leave the document as it is. Use check before handing a document to someone, and reference to look up a function, unit or frontmatter setting. The full guide is https://calcmark.org/llms.txt.`

// Document is the input of check and format.
type Document struct {
	Document string `json:"document" jsonschema:"the text of the CalcMark document"`
	Markdown bool   `json:"markdown,omitempty" jsonschema:"true for a Markdown (.md) file, where only the cm code fences calculate"`
}

func (d Document) source() (docrun.Source, error) {
	if len(d.Document) > filecheck.MaxFileSize {
		return docrun.Source{}, errors.New("the document is larger than 1 MB")
	}
	if err := filecheck.ValidateContent([]byte(d.Document)); err != nil {
		return docrun.Source{}, err
	}
	src := docrun.Source{Text: d.Document}
	if d.Markdown {
		src.Mode = document.ModeEmbedded
	}
	return src, nil
}

// CalculateInput is the input of calculate.
type CalculateInput struct {
	Document string            `json:"document" jsonschema:"the text of the CalcMark document"`
	Markdown bool              `json:"markdown,omitempty" jsonschema:"true for a Markdown (.md) file, where only the cm code fences calculate"`
	Set      map[string]string `json:"set,omitempty" jsonschema:"values to use instead of the document's own, by variable or global name, such as {\"nights\": \"6\"}"`
	Get      []string          `json:"get,omitempty" jsonschema:"return only these variables or globals; leave out for every result"`
	Locale   string            `json:"locale,omitempty" jsonschema:"how value is written, such as de-DE; number is not affected"`
}

// CalculateOutput is what calculate returns.
type CalculateOutput struct {
	Results  []Result         `json:"results"`
	Problems []docrun.Problem `json:"problems,omitempty" jsonschema:"errors and warnings, with the line and, when known, the fix"`
}

// Result is one calculated line.
type Result struct {
	Name   string   `json:"name,omitempty" jsonschema:"the variable the line defines"`
	Source string   `json:"source,omitempty"`
	Value  string   `json:"value,omitempty" jsonschema:"the result as a person reads it"`
	Type   string   `json:"type,omitempty" jsonschema:"number, currency, quantity, rate, date, duration, percentage and so on"`
	Number *float64 `json:"number,omitempty"`
	Unit   string   `json:"unit,omitempty" jsonschema:"unit or currency code of number"`
	Date   string   `json:"date,omitempty" jsonschema:"YYYY-MM-DD, or the first day of a period"`
	End    string   `json:"end,omitempty" jsonschema:"the last day of a period"`
	Items  []Item   `json:"items,omitempty" jsonschema:"the entries of a list result"`
	Error  string   `json:"error,omitempty" jsonschema:"why there is no value"`
}

// Item is one entry of a list result.
type Item struct {
	Value  string   `json:"value"`
	Number *float64 `json:"number,omitempty"`
	Unit   string   `json:"unit,omitempty"`
}

func result(r format.JSONResult) Result {
	out := Result{
		Name: r.Variable, Source: r.Source, Value: r.Value, Type: r.Type,
		Number: r.NumericValue, Unit: r.Unit, Date: r.DateValue, Error: r.Error,
	}
	if r.PeriodStart != "" {
		out.Date, out.End = r.PeriodStart, r.PeriodEnd
	}
	for _, e := range r.Elements {
		out.Items = append(out.Items, Item{Value: e.Value, Number: e.NumericValue, Unit: e.Unit})
	}
	return out
}

func calculate(ctx context.Context, in CalculateInput) (CalculateOutput, error) {
	var out CalculateOutput
	src, err := Document{in.Document, in.Markdown}.source()
	if err != nil {
		return out, err
	}
	var set []docrun.Assignment
	for _, name := range slices.Sorted(maps.Keys(in.Set)) {
		a, err := docrun.ParseAssignment(name + "=" + in.Set[name])
		if err != nil {
			return out, err
		}
		set = append(set, a)
	}
	df := display.DefaultFormatter()
	if in.Locale != "" {
		cfg, err := display.NewConfig(in.Locale)
		if err != nil {
			return out, err
		}
		df = display.NewFormatter(cfg)
	}

	run, err := docrun.Evaluate(ctx, src, set, df)
	if err != nil {
		return out, err
	}
	results := run.Results()
	if len(in.Get) > 0 {
		if results, err = run.Answers(in.Get); err != nil {
			return out, err
		}
	}
	out.Results = make([]Result, len(results))
	for i, r := range results {
		out.Results[i] = result(r)
	}
	// Notes and style hints are for check. Here they would bury the answer.
	problems, err := docrun.Check(ctx, src)
	if err != nil {
		return out, err
	}
	for _, p := range problems {
		if p.Severity == "error" || p.Severity == "warning" {
			out.Problems = append(out.Problems, p)
		}
	}
	return out, nil
}

// CheckOutput is what check returns.
type CheckOutput struct {
	OK       bool             `json:"ok" jsonschema:"true when nothing is an error"`
	Problems []docrun.Problem `json:"problems"`
}

func check(ctx context.Context, in Document) (CheckOutput, error) {
	src, err := in.source()
	if err != nil {
		return CheckOutput{}, err
	}
	problems, err := docrun.Check(ctx, src)
	if err != nil {
		return CheckOutput{}, err
	}
	errs, _ := docrun.Count(problems)
	return CheckOutput{OK: errs == 0, Problems: problems}, nil
}

// FormatOutput is what format returns.
type FormatOutput struct {
	Document string `json:"document"`
	Changed  bool   `json:"changed"`
}

func tidy(ctx context.Context, in Document) (FormatOutput, error) {
	src, err := in.source()
	if err != nil {
		return FormatOutput{}, err
	}
	text, err := docrun.Format(ctx, src)
	if err != nil {
		return FormatOutput{}, err
	}
	return FormatOutput{Document: text, Changed: text != src.Text}, nil
}

// ReferenceInput is the input of reference.
type ReferenceInput struct {
	Topic  string `json:"topic" jsonschema:"functions, units or frontmatter"`
	Search string `json:"search,omitempty" jsonschema:"keep only entries whose name, category or description contains this"`
}

// ReferenceOutput is what reference returns: the topic asked for.
type ReferenceOutput struct {
	Functions   []reference.Function `json:"functions,omitempty"`
	Units       []reference.Unit     `json:"units,omitempty"`
	Frontmatter []Setting            `json:"frontmatter,omitempty"`
}

// Setting is a frontmatter key, which goes under calcmark:.
type Setting struct {
	Name        string             `json:"name"`
	Type        string             `json:"type,omitempty"`
	Description string             `json:"description"`
	Values      []reference.Choice `json:"values,omitempty"`
	Fields      []Field            `json:"fields,omitempty"`
}

// Field is a key inside a Setting.
type Field struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Values      []reference.Choice `json:"values,omitempty"`
	Required    bool               `json:"required,omitempty"`
}

func lookUp(_ context.Context, in ReferenceInput) (ReferenceOutput, error) {
	matches := func(fields ...string) bool {
		return strings.Contains(strings.ToLower(strings.Join(fields, "\n")), strings.ToLower(in.Search))
	}
	var out ReferenceOutput
	switch in.Topic {
	case "functions":
		for _, f := range reference.Functions() {
			if matches(append(f.Synonyms, f.Name, f.Category, f.Description)...) {
				out.Functions = append(out.Functions, f)
			}
		}
	case "units":
		for _, u := range reference.Of(false, true, false).Constants {
			if matches(append(u.Aliases, u.Name, u.Symbol, u.Quantity)...) {
				out.Units = append(out.Units, u)
			}
		}
	case "frontmatter":
		for _, k := range reference.Keys() {
			if matches(k.Name, k.Description) {
				out.Frontmatter = append(out.Frontmatter, setting(k))
			}
		}
	default:
		return out, fmt.Errorf("unknown topic %q (choose functions, units or frontmatter)", in.Topic)
	}
	if len(out.Functions)+len(out.Units)+len(out.Frontmatter) == 0 {
		return out, fmt.Errorf("nothing matches %q in %s; leave out search to list them all", in.Search, in.Topic)
	}
	return out, nil
}

func setting(k reference.Key) Setting {
	s := Setting{Name: k.Name, Type: k.Type, Description: k.Description, Values: k.Values}
	for _, f := range k.Fields {
		s.Fields = append(s.Fields, Field{f.Name, f.Description, f.Values, f.Required})
	}
	return s
}

// New returns the server with its tools. Run it over a transport.
func New(version string) *mcp.Server {
	server := mcp.NewServer(
		&mcp.Implementation{Name: "calcmark", Title: "CalcMark", Version: version},
		&mcp.ServerOptions{Instructions: instructions, Capabilities: &mcp.ServerCapabilities{}},
	)
	add(server, "calculate", "Calculate",
		"Evaluate a CalcMark document and return its results. Use set to try other values (what if nights were 6?) and get to return only some of them.", calculate)
	add(server, "check", "Check",
		"List the errors, warnings and hints in a CalcMark document, with line numbers and suggested fixes.", check)
	add(server, "format", "Format",
		"Return a CalcMark document with the spacing of its calculations tidied. Prose and results stay the same.", tidy)
	add(server, "reference", "Reference",
		"Look up CalcMark's functions, units or frontmatter settings, with syntax and examples.", lookUp)
	return server
}

// add registers a tool that only reads its input. A panic in one call is
// reported to the caller, so it can't end the session.
func add[In, Out any](server *mcp.Server, name, title, description string, run func(context.Context, In) (Out, error)) {
	closed := false
	tool := &mcp.Tool{
		Name:        name,
		Title:       title,
		Description: description,
		Annotations: &mcp.ToolAnnotations{Title: title, ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: &closed},
	}
	mcp.AddTool(server, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (_ *mcp.CallToolResult, out Out, err error) {
		ctx, cancel := context.WithTimeout(ctx, callTimeout)
		defer cancel()
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("internal error: %v", r)
			}
		}()
		out, err = run(ctx, in)
		return nil, out, err
	})
}
