package document

import (
	"strings"

	"github.com/CalcMark/go-calcmark/v2/spec/units"
)

// FrontmatterKeyType describes the value shape a registered CalcMark
// frontmatter key accepts. It exists so tooling (LSP completion, hover,
// semantic diagnostics) can describe and validate keys uniformly without
// special-casing each one.
type FrontmatterKeyType int

const (
	// FrontmatterKeyMapStringDecimal: map of string -> decimal.Decimal.
	// Used by `exchange` (e.g., "USD_EUR" -> 0.92).
	FrontmatterKeyMapStringDecimal FrontmatterKeyType = iota

	// FrontmatterKeyMapStringString: map of string -> string.
	// Used by `globals` (variable name -> CalcMark expression source).
	FrontmatterKeyMapStringString

	// FrontmatterKeyEnumString: a string drawn from a fixed set of values.
	// EnumValues lists the accepted values in canonical order.
	FrontmatterKeyEnumString

	// FrontmatterKeyStruct: a structured value (typically a YAML map with
	// known sub-keys). Sub-key shape is documented in the registered key's
	// Doc string and enforced by the key's parser.
	FrontmatterKeyStruct
)

// String returns a stable, human-readable label for the key type.
// Useful for diagnostics and tooling output.
func (t FrontmatterKeyType) String() string {
	switch t {
	case FrontmatterKeyMapStringDecimal:
		return "MapStringDecimal"
	case FrontmatterKeyMapStringString:
		return "MapStringString"
	case FrontmatterKeyEnumString:
		return "EnumString"
	case FrontmatterKeyStruct:
		return "Struct"
	default:
		return "Unknown"
	}
}

// RegisteredKey describes a single CalcMark-specific frontmatter key.
// All CalcMark grammar keys (those that ParseFrontmatter recognizes and
// validates beyond YAML decoding) are listed in the Registry.
type RegisteredKey struct {
	// Name is the YAML key as it appears in document frontmatter.
	// Comparison is case-sensitive.
	Name string

	// Type describes the accepted value shape.
	Type FrontmatterKeyType

	// Doc is a 1-2 sentence description of what the key configures.
	// It is the source of truth for hover text in tooling (LSP).
	Doc string

	// EnumValues lists accepted values when Type == FrontmatterKeyEnumString.
	// Empty for all other types. Order is canonical (preferred form first).
	EnumValues []string

	// NamespacedOnly marks keys that are CalcMark's only under `calcmark:`.
	// At the top level such a key (for example `mode`) belongs to other
	// tools and passes through in Frontmatter.Extra. Keys without the flag
	// are also read at the top level, the legacy form.
	NamespacedOnly bool

	// Fields lists the sub-keys of a key that takes a map, in the order
	// tooling should offer them. Empty when the sub-keys are the author's
	// own names (`globals`, `exchange`) or there are none.
	Fields []RegisteredField
}

// RegisteredField describes one sub-key of a RegisteredKey, such as
// `volume` under `measurement`. The key's parser enforces it; this is what
// tooling shows.
type RegisteredField struct {
	Name string
	Doc  string
	// Options lists the accepted values, preferred first. Empty when any
	// value of the right type is accepted.
	Options []FieldOption
	// List is true when the value is a YAML list of Options.
	List bool
	// Required is true when the key's map form does nothing without it.
	Required bool
	// Hint says what to type. Empty: "Choose <options>".
	Hint string
	// WhenUnset completes "Until then it ...", such as "is us". Empty when
	// nothing applies until the field has a value.
	WhenUnset string
}

// FieldOption is one accepted value of a RegisteredField and what it means.
type FieldOption struct {
	Value string
	Doc   string
}

// LookupField returns the sub-key of k with the given name, if any.
// Comparison is case-sensitive. Runs in O(|Fields|).
func (k RegisteredKey) LookupField(name string) (RegisteredField, bool) {
	for _, f := range k.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return RegisteredField{}, false
}

// unitCategoriesField describes the `unit_categories` list that `scale` and
// `convert_to` share.
func unitCategoriesField() RegisteredField {
	options := []FieldOption{{Value: "All", Doc: "every unit category"}}
	for _, category := range units.Categories() {
		options = append(options, FieldOption{Value: category, Doc: "only " + strings.ToLower(category) + " units"})
	}
	return RegisteredField{
		Name:    "unit_categories",
		Doc:     "The unit categories this applies to, as a list. Leave it out to apply to every category.",
		Options: options,
		List:    true,
		Hint:    "List categories, such as [Mass, Volume].",

		WhenUnset: "covers all of them",
	}
}

// Registry lists every CalcMark-grammar frontmatter key recognized by
// ParseFrontmatter. Non-registered top-level keys are preserved verbatim
// in Frontmatter.Extra and carry no CalcMark semantics.
//
// Complexity note: lookup helpers walk this slice linearly. With ~6
// entries this is faster than a map and keeps the data trivially
// inspectable. If the registry grows past ~50 entries, consider an
// auxiliary map index.
var Registry = []RegisteredKey{
	{
		Name: "exchange",
		Type: FrontmatterKeyMapStringDecimal,
		Doc:  "Currency exchange rates as 'FROM_TO' -> rate (e.g., 'USD_EUR': 0.92 means 1 USD = 0.92 EUR). Used by currency conversion expressions in the document.",
	},
	{
		Name: "globals",
		Type: FrontmatterKeyMapStringString,
		Doc:  "User-defined variables as name -> CalcMark expression string. Each value is parsed as a CalcMark expression and made available throughout the document.",
	},
	{
		Name: "scale",
		Type: FrontmatterKeyStruct,
		Doc:  "Document-level scale transform. Either a positive number (factor only) or a map with 'factor' and optional 'unit_categories' to restrict which categories scale.",
		Fields: []RegisteredField{
			{
				Name:     "factor",
				Doc:      "The positive number every matching quantity is multiplied by.",
				Required: true,
				Hint:     "Type a positive number, such as 2.",
			},
			unitCategoriesField(),
		},
	},
	{
		Name:       "convert_to",
		Type:       FrontmatterKeyEnumString,
		Doc:        "Document-level unit system conversion. Either the string 'si' or 'imperial', or a map with 'system' and optional 'unit_categories' to restrict which categories convert.",
		EnumValues: []string{"si", "imperial"},
		Fields: []RegisteredField{
			{
				Name:     "system",
				Doc:      "The unit system results are converted to.",
				Required: true,
				Options: []FieldOption{
					{Value: "si", Doc: "metric units"},
					{Value: "imperial", Doc: "US customary units"},
				},
			},
			unitCategoriesField(),
		},
	},
	{
		Name: "measurement",
		Type: FrontmatterKeyStruct,
		Doc:  "Disambiguates ambiguous unit names. Map with axis keys 'volume' (us|imperial), 'mass' (standard|troy), 'ton' (short|long|metric), and optional 'strict' boolean controlling formatter annotation.",
		Fields: []RegisteredField{
			{
				Name:      "volume",
				Doc:       "What gallon, quart, pint, cup and fl oz mean.",
				WhenUnset: "is us",
				Options: []FieldOption{
					{Value: "us", Doc: "US customary (default): 1 gallon = 3.79 l"},
					{Value: "imperial", Doc: "Imperial (UK): 1 gallon = 4.55 l"},
				},
			},
			{
				Name:      "mass",
				Doc:       "What ounce and pound mean.",
				WhenUnset: "is standard",
				Options: []FieldOption{
					{Value: "standard", Doc: "everyday weight (default): 1 oz = 28.35 g"},
					{Value: "troy", Doc: "precious metals: 1 troy oz = 31.10 g"},
				},
			},
			{
				Name:      "ton",
				Doc:       "What ton means.",
				WhenUnset: "is short",
				Options: []FieldOption{
					{Value: "short", Doc: "US (default): 2,000 lb"},
					{Value: "long", Doc: "Imperial (UK): 2,240 lb"},
					{Value: "metric", Doc: "metric tonne: 1,000 kg"},
				},
			},
			{
				Name:      "strict",
				Doc:       "Whether results name the convention behind an ambiguous unit.",
				WhenUnset: "is true",
				Options: []FieldOption{
					{Value: "true", Doc: "name the convention (default): 2 oz shows as 2 us oz"},
					{Value: "false", Doc: "show units as typed: 2 oz stays 2 oz"},
				},
			},
		},
	},
	{
		Name: "fiscal_year_starts",
		Type: FrontmatterKeyStruct,
		Doc:  "Anchors fiscal-period expressions (FQ1, FY26, 'this fiscal quarter') to a calendar start. String value naming a month, optionally with a day (e.g., 'July', 'October 1').",
	},
	{
		Name:       "calendar_year_offset",
		Type:       FrontmatterKeyEnumString,
		Doc:        "Selects which calendar year a fiscal-year label refers to. 'before' (default) — FY label = year FY ends in (Australian government year, US tax year, most companies). 'after' — FY label = year FY starts in (some companies). Has no effect when fiscal_year_starts is January.",
		EnumValues: []string{"before", "after"},
	},
	{
		Name:           "mode",
		Type:           FrontmatterKeyEnumString,
		Doc:            "Who decides which lines are calculations. 'freeform' (default for .cm) — CalcMark calculates any line that parses, prose included. 'embedded' (always for .md) — only closed cm fences are calculated; everything else is markdown. Use embedded for prose-heavy documents or files a Markdown tool also renders.",
		EnumValues:     []string{string(ModeEmbedded), string(ModeFreeform)},
		NamespacedOnly: true,
	},
}

// IsLegacyKey reports whether name is a CalcMark key that is also read at
// the top level of the frontmatter, outside `calcmark:`. Runs in O(|Registry|).
func IsLegacyKey(name string) bool {
	key, ok := LookupKey(name)
	return ok && !key.NamespacedOnly
}

// IsRegisteredKey reports whether name is a CalcMark-grammar frontmatter key.
// Comparison is case-sensitive. Runs in O(|Registry|).
func IsRegisteredKey(name string) bool {
	for i := range Registry {
		if Registry[i].Name == name {
			return true
		}
	}
	return false
}

// LookupKey returns the RegisteredKey with the given name, if any.
// Comparison is case-sensitive. Runs in O(|Registry|).
func LookupKey(name string) (RegisteredKey, bool) {
	for i := range Registry {
		if Registry[i].Name == name {
			return Registry[i], true
		}
	}
	return RegisteredKey{}, false
}
