// Package reference describes the language as data: its functions, units and
// frontmatter keys. cm help and the MCP server both print it.
package reference

import (
	"cmp"
	"slices"

	"github.com/CalcMark/go-calcmark/v2/impl/interpreter"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/features"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
)

// Reference holds the topics asked for; the others are left out.
type Reference struct {
	Functions   []Function `json:"functions,omitempty"`
	Constants   []Unit     `json:"constants,omitempty"`
	Frontmatter []Key      `json:"frontmatter,omitempty"`
}

// Function is one built-in function.
type Function struct {
	Name        string   `json:"name"`
	Synonyms    []string `json:"synonyms,omitempty"`
	Category    string   `json:"category"`
	Syntax      string   `json:"syntax"`
	Description string   `json:"description"`
	Example     string   `json:"example"`
	// Natural lists the same call written in words.
	Natural []string `json:"natural_language,omitempty"`
}

// Unit is one unit of measurement.
type Unit struct {
	Name        string   `json:"name"`
	Symbol      string   `json:"symbol"`
	Quantity    string   `json:"quantity"`
	Description string   `json:"description,omitempty"`
	Aliases     []string `json:"aliases,omitempty"`
}

// Key is one frontmatter setting, or a setting inside one.
type Key struct {
	Name        string   `json:"name"`
	Type        string   `json:"type,omitempty"`
	Description string   `json:"description"`
	Values      []Choice `json:"values,omitempty"`
	Required    bool     `json:"required,omitempty"`
	Fields      []Key    `json:"fields,omitempty"`
}

// Choice is one accepted value.
type Choice struct {
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
}

// Of returns the chosen topics.
func Of(functions, constants, frontmatter bool) Reference {
	var r Reference
	if functions {
		r.Functions = Functions()
	}
	if constants {
		for _, u := range Units() {
			r.Constants = append(r.Constants, Unit{u.Canonical, u.Symbol, u.Quantity, u.Description, OtherNames(u)})
		}
	}
	if frontmatter {
		r.Frontmatter = Keys()
	}
	return r
}

// Functions lists every function by category, then name.
func Functions() []Function {
	natural := NaturalForms()
	registry := features.DefaultRegistry()
	byCategory := interpreter.GetFunctionsByCategory()
	var out []Function
	for _, category := range interpreter.GetCategoryOrder() {
		for _, fn := range byCategory[category] {
			f := Function{
				Name:        fn.Name,
				Synonyms:    fn.Synonyms,
				Category:    category,
				Syntax:      fn.Signature,
				Description: fn.Description,
				Natural:     natural[fn.Name],
			}
			if feature := registry.GetByName(fn.Name); feature != nil {
				f.Example = feature.Example
			}
			out = append(out, f)
		}
	}
	return out
}

// Units lists every unit once, by quantity, then name.
func Units() []units.UnitMapping {
	seen := make(map[string]bool)
	var out []units.UnitMapping
	for _, u := range units.StandardUnits {
		if !seen[u.Canonical] {
			seen[u.Canonical] = true
			out = append(out, u)
		}
	}
	slices.SortFunc(out, func(a, b units.UnitMapping) int {
		return cmp.Or(cmp.Compare(a.Quantity, b.Quantity), cmp.Compare(a.Canonical, b.Canonical))
	})
	return out
}

// OtherNames returns u's aliases without its name and symbol.
func OtherNames(u units.UnitMapping) []string {
	return slices.DeleteFunc(slices.Clone(u.Aliases), func(a string) bool {
		return a == u.Canonical || a == u.Symbol
	})
}

// Keys lists the frontmatter settings that go under calcmark:.
func Keys() []Key {
	out := make([]Key, 0, len(document.Registry))
	for _, k := range document.Registry {
		key := Key{Name: k.Name, Type: keyTypes[k.Type], Description: k.Doc}
		for _, v := range k.EnumValues {
			key.Values = append(key.Values, Choice{Value: v})
		}
		for _, f := range k.Fields {
			field := Key{Name: f.Name, Description: f.Doc, Required: f.Required}
			for _, o := range f.Options {
				field.Values = append(field.Values, Choice{o.Value, o.Doc})
			}
			key.Fields = append(key.Fields, field)
		}
		out = append(out, key)
	}
	return out
}

// keyTypes names each value shape in words a reader of the JSON can use.
var keyTypes = map[document.FrontmatterKeyType]string{
	document.FrontmatterKeyMapStringDecimal: "map of name to number",
	document.FrontmatterKeyMapStringString:  "map of name to expression",
	document.FrontmatterKeyEnumString:       "one of the values",
	document.FrontmatterKeyStruct:           "value or map of fields",
}

// NaturalForms returns NL usage examples for each function name.
// Combines parseable aliases from the spec/features registry with
// keyword-based alternatives (over, at...per, per).
func NaturalForms() map[string][]string {
	registry := features.DefaultRegistry()
	result := make(map[string][]string)

	// NL examples for functions with parseable aliases in the registry
	for _, f := range registry.ByCategory(features.CategoryFunction) {
		for _, alias := range f.Aliases {
			if alias.Parseable {
				result[f.Name] = append(result[f.Name], nlExample(f.Name, alias.Name))
			}
		}
	}

	// Keyword-based NL forms not represented as aliases
	result["accumulate"] = append(result["accumulate"], "100 MB/s over 1 day")
	result["convert_rate"] = append(result["convert_rate"], "1000 req/s per minute")
	result["capacity"] = append(result["capacity"], "10 TB at 2 TB per disk")

	return result
}

// nlExample returns a concrete NL usage example for a function alias.
func nlExample(funcName, alias string) string {
	switch alias {
	case "average of":
		return "average of 10, 20, 30"
	case "square root of":
		return "square root of 16"
	case "read...from":
		return "read 100 MB from ssd"
	case "compress...using":
		return "compress 1 GB using gzip"
	case "transfer...across":
		return "transfer 1 GB across regional gigabit"
	default:
		return alias
	}
}
