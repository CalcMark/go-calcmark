package units_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/units"
	"github.com/shopspring/decimal"
)

// TestNormalizeUnitName_Comprehensive tests all unit mappings
func TestNormalizeUnitName_Comprehensive(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		canonical string
		found     bool
	}{
		// Length - SI
		{"meter canonical", "meter", "meter", true},
		{"meter plural", "meters", "meter", true},
		{"meter symbol", "m", "meter", true},
		{"metre british", "metre", "meter", true},
		{"metres plural", "metres", "meter", true},

		{"kilometer canonical", "kilometer", "kilometer", true},
		{"km symbol", "km", "kilometer", true},

		// Length - US Customary
		{"foot canonical", "foot", "foot", true},
		{"feet plural", "feet", "foot", true},
		{"ft symbol", "ft", "foot", true},

		{"mile canonical", "mile", "mile", true},
		{"miles plural", "miles", "mile", true},
		{"mi symbol", "mi", "mile", true},

		// Mass - SI
		{"kilogram canonical", "kilogram", "kilogram", true},
		{"kg symbol", "kg", "kilogram", true},
		{"kilograms plural", "kilograms", "kilogram", true},

		// Mass - US
		{"pound canonical", "pound", "pound", true},
		{"pounds plural", "pounds", "pound", true},
		{"lb symbol", "lb", "pound", true},
		{"lbs common", "lbs", "pound", true},

		// Volume - US
		{"cup canonical", "cup", "cup", true},
		{"cups plural", "cups", "cup", true},

		// Case insensitive
		{"METER uppercase", "METER", "meter", true},
		{"MeTeR mixed", "MeTeR", "meter", true},

		// Whitespace handling
		{"meter with spaces", "  meter  ", "meter", true},

		// Not found
		{"invalid unit", "foobar", "", false},
		{"empty string", "", "", false},
		{"unknown abbr", "xyz", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			canonical, found := units.NormalizeUnitName(tt.input)

			if found != tt.found {
				t.Errorf("NormalizeUnitName(%q) found = %v, want %v",
					tt.input, found, tt.found)
			}

			if canonical != tt.canonical {
				t.Errorf("NormalizeUnitName(%q) = %q, want %q",
					tt.input, canonical, tt.canonical)
			}
		})
	}
}

// TestGetUnitSymbol_AllUnits ensures all units have valid symbols
func TestGetUnitSymbol_AllUnits(t *testing.T) {
	tests := []struct {
		unitName string
		symbol   string
	}{
		{"meter", "m"},
		{"meters", "m"},
		{"foot", "ft"},
		{"feet", "ft"},
		{"mile", "mi"},
		{"kilogram", "kg"},
		{"pound", "lb"},
		{"cup", "cup"},
	}

	for _, tt := range tests {
		t.Run(tt.unitName, func(t *testing.T) {
			symbol, found := units.GetUnitSymbol(tt.unitName)

			if !found {
				t.Errorf("GetUnitSymbol(%q) not found", tt.unitName)
			}

			if symbol != tt.symbol {
				t.Errorf("GetUnitSymbol(%q) = %q, want %q",
					tt.unitName, symbol, tt.symbol)
			}
		})
	}
}

// TestUnitSystem verifies units are categorized correctly
func TestUnitSystem(t *testing.T) {
	siUnits := []string{"meter", "kilogram"}
	usUnits := []string{"foot", "pound", "mile", "cup"}

	for _, unit := range siUnits {
		mapping, ok := units.StandardUnits[unit]
		if !ok {
			t.Errorf("Unit %q not found in StandardUnits", unit)
			continue
		}
		if mapping.System != "SI" {
			t.Errorf("Unit %q has system %q, want SI", unit, mapping.System)
		}
	}

	for _, unit := range usUnits {
		mapping, ok := units.StandardUnits[unit]
		if !ok {
			t.Errorf("Unit %q not found in StandardUnits", unit)
			continue
		}
		if mapping.System != "US_Customary" {
			t.Errorf("Unit %q has system %q, want US_Customary", unit, mapping.System)
		}
	}
}

// TestUnitQuantityTypes ensures units have correct quantity types
func TestUnitQuantityTypes(t *testing.T) {
	lengthUnits := []string{"meter", "foot", "mile"}
	massUnits := []string{"kilogram", "pound"}
	volumeUnits := []string{"cup"}

	for _, unit := range lengthUnits {
		mapping := units.StandardUnits[unit]
		if mapping.Quantity != "Length" {
			t.Errorf("Unit %q has quantity %q, want Length", unit, mapping.Quantity)
		}
	}

	for _, unit := range massUnits {
		mapping := units.StandardUnits[unit]
		if mapping.Quantity != "Mass" {
			t.Errorf("Unit %q has quantity %q, want Mass", unit, mapping.Quantity)
		}
	}

	for _, unit := range volumeUnits {
		mapping := units.StandardUnits[unit]
		if mapping.Quantity != "Volume" {
			t.Errorf("Unit %q has quantity %q, want Volume", unit, mapping.Quantity)
		}
	}
}

// TestAllUnitsHaveAliases ensures every unit has at least one alias
func TestAllUnitsHaveAliases(t *testing.T) {
	for canonical, mapping := range units.StandardUnits {
		if len(mapping.Aliases) == 0 {
			t.Errorf("Unit %q has no aliases", canonical)
		}

		// Canonical name should be in aliases
		if !slices.Contains(mapping.Aliases, canonical) {
			t.Errorf("Unit %q canonical name not in aliases: %v", canonical, mapping.Aliases)
		}
	}
}

// TestStandardUnits_ExhaustiveAliasAndLookupRoundTrip verifies every key and
// alias in StandardUnits resolves cleanly via NormalizeUnitName (including
// mixed case and surrounding whitespace) and that every 2-word, 2-part
// hyphenated, and 3-part hyphenated alias is recognized by the indexed helpers.
func TestStandardUnits_ExhaustiveAliasAndLookupRoundTrip(t *testing.T) {
	for key, mapping := range units.StandardUnits {
		// Direct key lookup must always return mapping.Canonical
		got, found := units.NormalizeUnitName(key)
		if !found || got != mapping.Canonical {
			t.Errorf("NormalizeUnitName(%q) = (%q, %v), want (%q, true)", key, got, found, mapping.Canonical)
		}

		// Uppercase + trimmed lookup
		gotUpper, foundUpper := units.NormalizeUnitName("  " + strings.ToUpper(key) + "  ")
		if !foundUpper || gotUpper != mapping.Canonical {
			t.Errorf("NormalizeUnitName(upper %q) = (%q, %v), want (%q, true)", key, gotUpper, foundUpper, mapping.Canonical)
		}

		for _, alias := range mapping.Aliases {
			aliasGot, aliasFound := units.NormalizeUnitName(alias)
			if !aliasFound {
				t.Errorf("NormalizeUnitName(alias %q for %q) not found", alias, key)
			}
			// If alias is itself a direct StandardUnits key, direct key takes precedence.
			if direct, isDirect := units.StandardUnits[strings.ToLower(alias)]; isDirect {
				if aliasGot != direct.Canonical {
					t.Errorf("NormalizeUnitName(direct alias %q) = %q, want %q", alias, aliasGot, direct.Canonical)
				}
			}

			// Verify multi-word (2-word) units
			if parts := strings.Split(alias, " "); len(parts) == 2 {
				want := parts[0] + " " + parts[1]
				if res := units.IsMultiWordUnit(parts[0], parts[1]); res != want {
					t.Errorf("IsMultiWordUnit(%q, %q) = %q, want %q", parts[0], parts[1], res, want)
				}
				upperWant := strings.ToUpper(parts[0]) + " " + strings.ToUpper(parts[1])
				if res := units.IsMultiWordUnit(strings.ToUpper(parts[0]), strings.ToUpper(parts[1])); res != upperWant {
					t.Errorf("IsMultiWordUnit(upper %q, %q) = %q, want %q", parts[0], parts[1], res, upperWant)
				}
			}

			// Verify 2-part and 3-part hyphenated units
			if parts := strings.Split(alias, "-"); len(parts) == 2 {
				want := parts[0] + "-" + parts[1]
				if res := units.IsHyphenatedUnit(parts[0], parts[1]); res != want {
					t.Errorf("IsHyphenatedUnit(%q, %q) = %q, want %q", parts[0], parts[1], res, want)
				}
			} else if len(parts) == 3 {
				prefix := parts[0] + "-" + parts[1]
				want := prefix + "-" + parts[2]
				if res := units.IsHyphenatedTripleUnit(prefix, parts[2]); res != want {
					t.Errorf("IsHyphenatedTripleUnit(%q, %q) = %q, want %q", prefix, parts[2], res, want)
				}
			}
		}
	}

	// Conversion-registry hyphenated aliases not in StandardUnits keys (e.g. kilowatt-hour)
	if got := units.IsHyphenatedUnit("kilowatt", "hour"); got != "kilowatt-hour" {
		t.Errorf("IsHyphenatedUnit(kilowatt, hour) = %q, want kilowatt-hour", got)
	}
	if got := units.IsHyphenatedUnit("not", "aunit"); got != "" {
		t.Errorf("IsHyphenatedUnit(not, aunit) = %q, want empty", got)
	}
	if got := units.IsMultiWordUnit("not", "aunit"); got != "" {
		t.Errorf("IsMultiWordUnit(not, aunit) = %q, want empty", got)
	}
	if got := units.IsHyphenatedTripleUnit("not-a", "unit"); got != "" {
		t.Errorf("IsHyphenatedTripleUnit(not-a, unit) = %q, want empty", got)
	}
}

// TestStandardUnits_ConversionRoundTrip verifies identity conversion and
// canonical category consistency across every convertible unit in StandardUnits.
func TestStandardUnits_ConversionRoundTrip(t *testing.T) {
	val := decimal.NewFromInt(10)
	for key, mapping := range units.StandardUnits {
		cat := units.CategoryForUnit(key)
		if cat == units.CategoryCustom {
			continue
		}
		got, err := units.Convert(val, key, mapping.Canonical)
		if err != nil {
			t.Errorf("Convert(10, %q, %q) unexpected error: %v", key, mapping.Canonical, err)
			continue
		}
		if !got.Equal(val) {
			t.Errorf("Convert(10, %q, %q) = %s, want 10", key, mapping.Canonical, got)
		}
	}
}
