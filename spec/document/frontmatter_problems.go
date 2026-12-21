package document

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"gopkg.in/yaml.v3"
)

// FrontmatterProblem is one frontmatter entry CalcMark can't use, in plain
// words, and where it was typed.
type FrontmatterProblem struct {
	Message string
	// Range covers the entry's name when the name is wrong or has no value,
	// and the value when the value is wrong. 1-based document lines and
	// columns; End.Column is exclusive, or 0 for "to the end of the line".
	Range ast.Range
}

// FrontmatterError is returned by ParseFrontmatter when entries are wrong.
type FrontmatterError struct {
	// Problems are the wrong entries, in document order. Never empty.
	Problems []FrontmatterProblem
	// Missing are the entries with no value, as Frontmatter.Missing.
	Missing []FrontmatterProblem

	prefix string // set for broken YAML
}

func (e *FrontmatterError) Error() string {
	lines := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		lines[i] = fmt.Sprintf("line %d: %s", p.Range.Start.Line, p.Message)
	}
	return e.prefix + strings.Join(lines, "\n")
}

func problemError(message string, at ast.Range) error {
	return &FrontmatterError{Problems: []FrontmatterProblem{{Message: message, Range: at}}}
}

// settingsCheck validates CalcMark's settings entry by entry, so every
// problem is found and each knows where it was typed.
type settingsCheck struct {
	lineOffset int
	problems   []FrontmatterProblem
	missing    []FrontmatterProblem
}

// check returns settings without the entries that have no value, which count
// as not set, and collects what is wrong or missing in c. Complexity: O(entries).
func (c *settingsCheck) check(settings *yaml.Node) *yaml.Node {
	out := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for name, value := range entries(settings) {
		kept := c.checkSetting(name, value)
		if kept != nil {
			out.Content = append(out.Content, name, kept)
		}
	}
	for _, list := range [][]FrontmatterProblem{c.problems, c.missing} {
		sort.SliceStable(list, func(i, j int) bool {
			return list[i].Range.Start.Line < list[j].Range.Start.Line
		})
	}
	return out
}

// checkSetting returns the setting's value without empty entries, or nil
// when the setting counts as not set.
func (c *settingsCheck) checkSetting(name, value *yaml.Node) *yaml.Node {
	target := resolveAlias(value)
	if isNull(target) || hasMerge(target) {
		return value // not set, or shared YAML that the setting's parser checks whole
	}
	key, _ := LookupKey(name.Value)
	switch {
	case key.Name == "exchange" && target.Kind == yaml.MappingNode:
		return c.checkExchange(target)
	case key.Name == "globals" && target.Kind == yaml.MappingNode:
		c.checkGlobals(target)
	case len(key.Fields) > 0 && target.Kind == yaml.MappingNode:
		return c.checkFields(key, name, target)
	case key.Type == FrontmatterKeyEnumString:
		if !slices.Contains(key.EnumValues, normalizeOption(target)) || target.Kind != yaml.ScalarNode {
			c.wrongValue(name.Value, "Choose "+orList(key.EnumValues)+".", value)
		}
	default:
		c.checkWhole(key, value)
	}
	return value
}

// checkWhole runs a setting's own parser over a value that isn't a map of
// known entries.
func (c *settingsCheck) checkWhole(key RegisteredKey, value *yaml.Node) {
	var raw any
	if err := value.Decode(&raw); err != nil {
		return // the typed decode reports it
	}
	var err error
	switch key.Name {
	case "scale":
		_, err = parseScaleConfig(raw)
	case "measurement":
		_, err = parseMeasurementConfig(raw)
	case "fiscal_year_starts":
		var text string
		if err = value.Decode(&text); err == nil && text != "" {
			_, err = parseFiscalYearStarts(text)
		}
	case "exchange", "globals":
		err = fmt.Errorf("%s must be a list of names and values, one per line", key.Name)
	}
	if err != nil {
		c.problem(err.Error(), c.nodeRange(value))
	}
}

func (c *settingsCheck) checkFields(key RegisteredKey, setting, value *yaml.Node) *yaml.Node {
	out := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: value.Line, Column: value.Column}
	names := make([]string, len(key.Fields))
	for i, f := range key.Fields {
		names[i] = f.Name
	}
	written := map[string]bool{}
	wrongBefore := len(c.problems)
	for name, v := range entries(value) {
		field, ok := key.LookupField(name.Value)
		switch {
		case !ok:
			c.problem(fmt.Sprintf("%s has no %q. It takes %s.", key.Name, name.Value, andList(names)), c.nodeRange(name))
			continue
		case isNull(resolveAlias(v)):
			c.noValue(name, "has no value. "+field.hint()+field.untilThen())
		default:
			c.checkField(key.Name, field, v)
			out.Content = append(out.Content, name, v)
		}
		written[field.Name] = true
	}
	for _, field := range key.Fields {
		if !field.Required || holds(out, field.Name) {
			continue
		}
		if !written[field.Name] && len(c.problems) == wrongBefore {
			c.problem(fmt.Sprintf("%s map form requires '%s' key", key.Name, field.Name), c.nodeRange(setting))
		}
		return nil // nothing to apply without it
	}
	return out
}

func (c *settingsCheck) checkField(setting string, field RegisteredField, value *yaml.Node) {
	target := resolveAlias(value)
	if field.List {
		var list any
		if err := value.Decode(&list); err != nil {
			return
		}
		if _, err := parseUnitCategories(map[string]any{field.Name: list}, setting); err != nil {
			c.problem(err.Error(), c.nodeRange(value))
		}
		return
	}
	if len(field.Options) == 0 { // scale.factor, the one free number
		var factor any
		if err := value.Decode(&factor); err != nil {
			return
		}
		if _, err := parseScaleConfig(map[string]any{field.Name: factor}); err != nil {
			if strings.Contains(err.Error(), "finite") {
				c.problem(err.Error(), c.nodeRange(value))
				return
			}
			c.wrongValue(field.Name, field.hint(), value)
		}
		return
	}
	ok := slices.ContainsFunc(field.Options, func(o FieldOption) bool { return o.Value == normalizeOption(target) })
	// `strict` takes YAML's booleans; the other options are words.
	wantTag := "!!str"
	if field.Options[0].Value == "true" {
		wantTag = "!!bool"
	}
	if target.Kind != yaml.ScalarNode || target.ShortTag() != wantTag || !ok {
		c.wrongValue(field.Name, field.hint(), value)
	}
}

func (c *settingsCheck) checkExchange(value *yaml.Node) *yaml.Node {
	out := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: value.Line, Column: value.Column}
	for name, v := range entries(value) {
		from, to, err := ParseExchangeRateKey(name.Value)
		if err != nil {
			c.problem(err.Error(), c.nodeRange(name))
			continue
		}
		hint := fmt.Sprintf("Type how many %s one %s buys, such as 1.25.", to, from)
		if isNull(resolveAlias(v)) {
			c.noValue(name, "has no rate. "+hint)
			continue
		}
		var rate float64
		if v.Decode(&rate) != nil {
			c.wrongValue(name.Value, hint, v)
			continue
		}
		if err := validateExchangeRate(name.Value, rate); err != nil {
			c.problem(err.Error(), c.nodeRange(v))
			continue
		}
		out.Content = append(out.Content, name, v)
	}
	return out
}

// checkGlobals checks names and shape only. Whether a value reads as a
// CalcMark value is semantic.CheckFrontmatter's job.
func (c *settingsCheck) checkGlobals(value *yaml.Node) {
	for name, v := range entries(value) {
		if !isValidIdentifier(name.Value) {
			c.problem(fmt.Sprintf("invalid global variable name '%s': must be a valid identifier", name.Value), c.nodeRange(name))
		} else if resolveAlias(v).Kind != yaml.ScalarNode {
			c.problem(name.Value+" must be a single value, not a list or a map", c.nodeRange(v))
		}
	}
}

func (c *settingsCheck) problem(message string, at ast.Range) {
	c.problems = append(c.problems, FrontmatterProblem{Message: message, Range: at})
}

func (c *settingsCheck) wrongValue(name, hint string, value *yaml.Node) {
	message := name + " can't be a list or a map. " + hint
	if target := resolveAlias(value); target.Kind == yaml.ScalarNode {
		message = fmt.Sprintf("%s can't be %q. %s", name, target.Value, hint)
	}
	c.problem(message, c.nodeRange(value))
}

func (c *settingsCheck) noValue(name *yaml.Node, rest string) {
	c.missing = append(c.missing, FrontmatterProblem{Message: name.Value + " " + rest, Range: c.nodeRange(name)})
}

// nodeRange covers a one-line scalar as typed, quotes included. Anything
// longer is covered to the end of its first line.
func (c *settingsCheck) nodeRange(n *yaml.Node) ast.Range {
	return scalarRange(n, c.lineOffset)
}

func scalarRange(n *yaml.Node, lineOffset int) ast.Range {
	start := ast.Position{Line: n.Line + lineOffset, Column: n.Column}
	end := ast.Position{Line: start.Line}
	if n.Kind == yaml.ScalarNode && n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) == 0 {
		end.Column = n.Column + len([]rune(n.Value))
		if n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0 {
			end.Column += 2
		}
	}
	return ast.Range{Start: start, End: end}
}

// hint says what to type for the field.
func (f RegisteredField) hint() string {
	if f.Hint != "" {
		return f.Hint
	}
	values := make([]string, len(f.Options))
	for i, o := range f.Options {
		values[i] = o.Value
	}
	return "Choose " + orList(values) + "."
}

// untilThen says what applies while the field has no value, if anything does.
func (f RegisteredField) untilThen() string {
	if f.WhenUnset == "" {
		return ""
	}
	return " Until then it " + f.WhenUnset + "."
}

// entries iterates a mapping node's key and value nodes in document order.
func entries(mapping *yaml.Node) func(yield func(name, value *yaml.Node) bool) {
	return func(yield func(name, value *yaml.Node) bool) {
		for i := 0; i+1 < len(mapping.Content); i += 2 {
			if !yield(mapping.Content[i], mapping.Content[i+1]) {
				return
			}
		}
	}
}

func holds(mapping *yaml.Node, key string) bool {
	for name := range entries(mapping) {
		if name.Value == key {
			return true
		}
	}
	return false
}

func hasMerge(n *yaml.Node) bool {
	return n.Kind == yaml.MappingNode && holds(n, "<<")
}

func resolveAlias(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.AliasNode {
		return n.Alias
	}
	return n
}

func isNull(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null"
}

func normalizeOption(n *yaml.Node) string {
	return strings.ToLower(strings.TrimSpace(n.Value))
}

func orList(items []string) string  { return wordList(items, "or") }
func andList(items []string) string { return wordList(items, "and") }

func wordList(items []string, last string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	n := len(items) - 1
	return strings.Join(items[:n], ", ") + " " + last + " " + items[n]
}

// yamlLine reads the line number out of a yaml.v3 message ("line 3: ...")
// and returns it with the rest of the message.
func yamlLine(message string) (int, string, bool) {
	rest, ok := strings.CutPrefix(message, "line ")
	if !ok {
		return 0, "", false
	}
	number, text, ok := strings.Cut(rest, ": ")
	line, err := strconv.Atoi(number)
	return line, text, ok && err == nil
}
