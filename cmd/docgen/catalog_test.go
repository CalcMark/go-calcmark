package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/features"
	"github.com/CalcMark/go-calcmark/v2/spec/semantic"
)

// knownBrokenUnitAliases are unit spellings the registry offers (to
// autocomplete and the docs) that do not parse after a number yet.
var knownBrokenUnitAliases = map[string]string{
	// "in" is the conversion keyword; "2 in" cannot also mean inches.
	"in": "by design",

	"°c": "https://github.com/CalcMark/go-calcmark/issues/216",
	"°f": "https://github.com/CalcMark/go-calcmark/issues/216",

	"cm/s²":  "https://github.com/CalcMark/go-calcmark/issues/216",
	"cm/s^2": "https://github.com/CalcMark/go-calcmark/issues/216",
	"m/s²":   "https://github.com/CalcMark/go-calcmark/issues/216",
	"m/s^2":  "https://github.com/CalcMark/go-calcmark/issues/216",
	"ft/s²":  "https://github.com/CalcMark/go-calcmark/issues/216",
	"ft/s^2": "https://github.com/CalcMark/go-calcmark/issues/216",
	"g₀":     "https://github.com/CalcMark/go-calcmark/issues/216",

	"centimeters per second squared": "https://github.com/CalcMark/go-calcmark/issues/216",
	"meters per second squared":      "https://github.com/CalcMark/go-calcmark/issues/216",
	"feet per second squared":        "https://github.com/CalcMark/go-calcmark/issues/216",
	"pounds per square inch":         "https://github.com/CalcMark/go-calcmark/issues/216",
	"inch of mercury":                "https://github.com/CalcMark/go-calcmark/issues/216",
	"inches of mercury":              "https://github.com/CalcMark/go-calcmark/issues/216",

	"us fl oz":              "https://github.com/CalcMark/go-calcmark/issues/216",
	"imp fl oz":             "https://github.com/CalcMark/go-calcmark/issues/216",
	"imperial fluid ounce":  "https://github.com/CalcMark/go-calcmark/issues/216",
	"imperial fluid ounces": "https://github.com/CalcMark/go-calcmark/issues/216",

	"N·s":   "https://github.com/CalcMark/go-calcmark/issues/216",
	"lbf·s": "https://github.com/CalcMark/go-calcmark/issues/216",

	"cm²":   "https://github.com/CalcMark/go-calcmark/issues/216",
	"ft²":   "https://github.com/CalcMark/go-calcmark/issues/216",
	"in²":   "https://github.com/CalcMark/go-calcmark/issues/216",
	"sq in": "https://github.com/CalcMark/go-calcmark/issues/216",
	"km²":   "https://github.com/CalcMark/go-calcmark/issues/216",
	"m²":    "https://github.com/CalcMark/go-calcmark/issues/216",
	"mi²":   "https://github.com/CalcMark/go-calcmark/issues/216",
	"yd²":   "https://github.com/CalcMark/go-calcmark/issues/216",
}

func TestSplitExample(t *testing.T) {
	tests := []struct {
		in   string
		want []exampleClaim
	}{
		{"", nil},
		{"today + 7 days", []exampleClaim{{Input: "today + 7 days"}}},
		{"sum of total_a, total_b", []exampleClaim{{Input: "sum of total_a, total_b"}}},
		{"sqrt(16) → 4", []exampleClaim{{"sqrt(16)", "4"}}},
		{"max(4, 9, 1) → 9", []exampleClaim{{"max(4, 9, 1)", "9"}}},
		{"10 % 3 → 1, 50% → 50%", []exampleClaim{{"10 % 3", "1"}, {"50%", "50%"}}},
	}
	for _, tt := range tests {
		if got := splitExample(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("splitExample(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

// Every example the registry shows people (autocomplete, hover, the site's
// feature tables, llms-full.txt) must calculate, and a stated result must be
// the result the engine gives.
func TestEveryRegistryExampleCalculates(t *testing.T) {
	for _, f := range features.DefaultRegistry().All() {
		for _, ex := range featureExamples(f) {
			for _, c := range splitExample(ex) {
				if _, broken := knownBrokenExamples[c.Input]; broken {
					continue
				}
				got, err := evalExample(c.Input)
				if err != nil {
					t.Errorf("%s (%s): %q does not calculate: %v", f.Name, f.Category, c.Input, err)
					continue
				}
				if c.Want != "" && got != c.Want {
					t.Errorf("%s (%s): %q gives %q; the registry says %q", f.Name, f.Category, c.Input, got, c.Want)
				}
			}
		}
	}
}

// Every unit spelling offered as input must parse after a number.
func TestEveryUnitSpellingParses(t *testing.T) {
	for _, f := range features.DefaultRegistry().ByCategory(features.CategoryUnit) {
		spellings := []string{f.Syntax}
		for _, a := range f.Aliases {
			if a.Parseable {
				spellings = append(spellings, a.Name)
			}
		}
		for _, s := range spellings {
			if _, broken := knownBrokenUnitAliases[s]; broken {
				continue
			}
			if _, err := evalExample("unit_check = 2 " + s); err != nil {
				t.Errorf("%s: %q does not parse as a unit: %v", f.Name, "2 "+s, err)
			}
		}
	}
}

// When the engine learns a known-broken example or spelling, its entry must
// leave the list so the docs start showing it.
func TestKnownBrokenStillBroken(t *testing.T) {
	for ex := range knownBrokenExamples {
		if _, err := evalExample(ex); err == nil {
			t.Errorf("%q now calculates: remove it from knownBrokenExamples", ex)
		}
	}
	for s, why := range knownBrokenUnitAliases {
		if why == "by design" {
			continue
		}
		if _, err := evalExample("unit_check = 2 " + s); err == nil {
			t.Errorf("%q now parses: remove it from knownBrokenUnitAliases", s)
		}
	}
}

// site/static/llms-full.txt is generated from the registry and the engine.
// When a feature, an example or a displayed result changes, regenerate it
// with `go run ./cmd/docgen` from the repository root.
func TestLLMsFullIsCurrent(t *testing.T) {
	want, errs := renderLLMsFull(features.DefaultRegistry(), knownBrokenExamples)
	for _, err := range errs {
		t.Error(err)
	}
	got, err := os.ReadFile(filepath.Join("..", "..", llmsFullPath))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s is out of date: run `go run ./cmd/docgen` from the repository root and commit the result", llmsFullPath)
	}
}

// Every CalcMark frontmatter key has a feature entry, so it reaches
// autocomplete, the site's tables and llms-full.txt.
func TestEveryFrontmatterKeyIsAFeature(t *testing.T) {
	reg := features.DefaultRegistry()
	for _, key := range document.Registry {
		f := reg.GetByName(key.Name)
		if f == nil || f.Category != features.CategoryFrontmatter {
			t.Errorf("frontmatter key %q has no frontmatter feature in spec/features/registry.go", key.Name)
		}
	}
}

// Every frontmatter example parses cleanly under the calcmark: key.
func TestFrontmatterExamplesParse(t *testing.T) {
	for _, f := range features.DefaultRegistry().ByCategory(features.CategoryFrontmatter) {
		indented := "  " + strings.ReplaceAll(f.Example, "\n", "\n  ")
		source := "---\ncalcmark:\n" + indented + "\n---\nx = 1\n"
		fm, _, err := document.ParseFrontmatter(source)
		if err != nil || fm == nil {
			t.Errorf("%s: example does not parse: %v\n%s", f.Name, err, source)
			continue
		}
		if !fm.IsCalcMarkKey(f.Name) {
			t.Errorf("%s: example is not read as the %s key:\n%s", f.Name, f.Name, source)
		}
		for _, d := range semantic.CheckFrontmatter(*fm) {
			t.Errorf("%s: %s", f.Name, d.Message)
		}
	}
}

// Every category in the registry has a section in llms-full.txt.
func TestEveryCategoryHasASection(t *testing.T) {
	for _, cat := range features.DefaultRegistry().Categories() {
		if !slices.ContainsFunc(categoryTitles, func(s categorySection) bool { return s.Category == cat }) {
			t.Errorf("category %q has no entry in categoryTitles", cat)
		}
	}
}
