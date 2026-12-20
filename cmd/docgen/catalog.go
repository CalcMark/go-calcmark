package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/format"
	"github.com/CalcMark/go-calcmark/v2/format/display"
	implDoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/features"
)

// exampleContext is the document every registry example is evaluated in.
// Some examples lean on frontmatter (fiscal quarters, @globals, @scale) or on
// names defined earlier in a document (income, total_cost, a named table).
// They are defined here once so each example can stay a one-liner.
const exampleContext = `---
calcmark:
  fiscal_year_starts: October 1
  exchange:
    USD_EUR: 0.92
  globals:
    tax_rate: 0.32
  scale: 2
---
<!-- table: rates (role, rate, hc) -->
| Role   | Rate | Headcount |
|--------|------|-----------|
| Senior | $250 | 2         |
| Junior | $150 | 5         |

income = $100000
total_cost = $20
total_a = $100
total_b = $200
total_c = $300
`

// knownBrokenExamples are registry examples the engine cannot calculate yet.
// They are left out of llms-full.txt. Each entry names the issue that tracks
// the fix; when the engine is fixed, TestKnownBrokenStillBroken fails and the
// entry must go.
var knownBrokenExamples = map[string]string{
	"100 cm/s^2":                  "https://github.com/CalcMark/go-calcmark/issues/216",
	"32.17 ft/s^2":                "https://github.com/CalcMark/go-calcmark/issues/216",
	"1 standard-gravity in m/s^2": "https://github.com/CalcMark/go-calcmark/issues/216",
	"1 imp fl oz in ml":           "https://github.com/CalcMark/go-calcmark/issues/216",
	"144 sq in":                   "https://github.com/CalcMark/go-calcmark/issues/216",
}

// exampleClaim is one example input, and the result the registry says it
// gives (empty when the registry does not say).
type exampleClaim struct {
	Input string
	Want  string
}

// resultArrow separates an example from the result the registry claims.
const resultArrow = " → "

// splitExample turns a registry example into its claims. An example can hold
// several, separated by ", " outside parentheses:
// "10 % 3 → 1, 50% → 50%" is two claims. An example with no arrow is one
// claim with no stated result, whatever commas it contains.
func splitExample(example string) []exampleClaim {
	example = strings.TrimSpace(example)
	if example == "" {
		return nil
	}
	if !strings.Contains(example, resultArrow) {
		return []exampleClaim{{Input: example}}
	}
	var claims []exampleClaim
	for _, part := range splitTopLevel(example, ", ") {
		input, want, _ := strings.Cut(part, resultArrow)
		claims = append(claims, exampleClaim{Input: strings.TrimSpace(input), Want: strings.TrimSpace(want)})
	}
	return claims
}

// splitTopLevel splits s on sep wherever sep is not inside parentheses.
func splitTopLevel(s, sep string) []string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 && strings.HasPrefix(s[i:], sep) {
			parts = append(parts, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}
	return append(parts, s[start:])
}

// evalExample evaluates one line after exampleContext and returns the result
// as the site and the CLI display it. A line that errors, or that the
// document reads as prose instead of a calculation, is an error.
func evalExample(line string) (string, error) {
	doc, err := document.NewDocument(exampleContext + "\n" + line + "\n")
	if err != nil {
		return "", err
	}
	_ = implDoc.NewEvaluator().Evaluate(doc)
	df := display.DefaultFormatter()
	for _, node := range doc.GetBlocks() {
		cb, ok := node.Block.(*document.CalcBlock)
		if !ok {
			continue
		}
		for _, stmt := range format.AlignResults(cb) {
			if strings.TrimSpace(stmt.Source) != line {
				continue
			}
			for _, d := range cb.Diagnostics() {
				if d.Severity == "error" && d.Line == stmt.Line {
					return "", errors.New(d.Message)
				}
			}
			if stmt.Result == nil {
				return "", errors.New("no result")
			}
			return df.Format(stmt.Result), nil
		}
	}
	return "", fmt.Errorf("not calculated: the line was read as prose")
}

// featureExamples lists every example a feature shows people: its main
// example, its natural-language example, and each alias's example.
// Frontmatter features hold YAML, not calculations, so they have none here.
func featureExamples(f features.Feature) []string {
	if f.Category == features.CategoryFrontmatter {
		return nil
	}
	if strings.Contains(f.Example, "{{") {
		return nil // a prose template, not a calculation
	}
	var out []string
	for _, ex := range []string{f.Example, f.NLExample} {
		if ex != "" {
			out = append(out, ex)
		}
	}
	for _, a := range f.Aliases {
		if a.Example != "" {
			out = append(out, a.Example)
		}
	}
	return out
}

// timeDependent reports whether an example's result changes from day to day,
// so a generated file would go stale. Those examples are shown without a
// result.
func timeDependent(f features.Feature) bool {
	return f.Category == features.CategoryDate
}

// categorySection names one section of the catalog.
type categorySection struct {
	Category features.Category
	Title    string
}

// categoryTitles orders and names the catalog's sections.
var categoryTitles = []categorySection{
	{features.CategoryOperator, "Operators"},
	{features.CategoryKeyword, "Keywords"},
	{features.CategoryFunction, "Functions"},
	{features.CategoryGrowth, "Growth"},
	{features.CategoryDate, "Dates"},
	{features.CategoryNetwork, "Network presets"},
	{features.CategoryStorage, "Storage presets"},
	{features.CategoryCompression, "Compression presets"},
	{features.CategoryUnit, "Units"},
	{features.CategoryFrontmatter, "Frontmatter keys (under `calcmark:`)"},
}

const llmsFullHeader = `# CalcMark: every feature, with results

> Generated from the CalcMark feature registry by ` + "`go run ./cmd/docgen`" + `. Do not edit by hand.
> Each example was evaluated by the CalcMark engine when this file was generated, and the result after → is what it printed.
> Read https://calcmark.org/llms.txt first: it has the rules that trip agents. Dated examples show no result because it depends on today's date.

Some examples use names defined earlier in a document. They were evaluated after this context:

` + "```text\n" + exampleContext + "```\n"

// renderLLMsFull renders every registry feature, grouped by category, with
// each example and the result the engine gives. It returns an error for each
// example that does not calculate, so a broken example cannot be published.
func renderLLMsFull(reg *features.Registry, skip map[string]string) (string, []error) {
	var b strings.Builder
	var errs []error
	b.WriteString(llmsFullHeader)
	for _, section := range categoryTitles {
		feats := reg.ByCategory(section.Category)
		if len(feats) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n## %s\n", section.Title)
		for _, f := range feats {
			writeFeature(&b, f)
			for _, ex := range featureExamples(f) {
				for _, c := range splitExample(ex) {
					if _, broken := skip[c.Input]; broken {
						continue
					}
					got, err := evalExample(c.Input)
					if err != nil {
						errs = append(errs, fmt.Errorf("%s: %q: %w", f.Name, c.Input, err))
						continue
					}
					if timeDependent(f) {
						fmt.Fprintf(&b, "    %s\n", c.Input)
						continue
					}
					fmt.Fprintf(&b, "    %s → %s\n", c.Input, got)
				}
			}
			if f.Category == features.CategoryFrontmatter || strings.Contains(f.Example, "{{") {
				for line := range strings.SplitSeq(f.Example, "\n") {
					fmt.Fprintf(&b, "    %s\n", line)
				}
			}
		}
	}
	return b.String(), errs
}

// writeFeature writes a feature's heading, description and input syntax.
func writeFeature(b *strings.Builder, f features.Feature) {
	fmt.Fprintf(b, "\n### %s\n", f.Name)
	if f.Quantity != "" {
		fmt.Fprintf(b, "%s. ", f.Quantity)
	}
	fmt.Fprintf(b, "%s\n", strings.TrimSpace(f.Description))
	if f.Syntax != "" && f.Syntax != f.Name && f.Category != features.CategoryFrontmatter {
		fmt.Fprintf(b, "Syntax: `%s`\n", f.Syntax)
	}
	var names []string
	for _, a := range f.Aliases {
		if a.Parseable {
			names = append(names, "`"+a.Name+"`")
		}
	}
	if len(names) > 0 {
		fmt.Fprintf(b, "Also written: %s\n", strings.Join(names, ", "))
	}
	b.WriteString("\n")
}
