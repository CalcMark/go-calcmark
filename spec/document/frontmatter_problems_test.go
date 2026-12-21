package document

import (
	"errors"
	"strings"
	"testing"
)

// problemsIn parses the settings under `calcmark:` (first one on line 3).
func problemsIn(t *testing.T, settings string) (*Frontmatter, *FrontmatterError) {
	t.Helper()
	fm, _, err := ParseFrontmatter("---\ncalcmark:\n" + settings + "---\n")
	if err == nil {
		return fm, nil
	}
	var fe *FrontmatterError
	if !errors.As(err, &fe) {
		t.Fatalf("err = %v, want a *FrontmatterError", err)
	}
	return nil, fe
}

// go-calcmark#238 S1 and S2: an entry with no value counts as not set and
// is reported on its own name.
func TestFrontmatter_EntryWithNoValueCountsAsNotSet(t *testing.T) {
	cases := map[string]struct {
		settings, message string
		line, col, endCol int
	}{
		"volume":   {"  measurement:\n    volume: \n    ton: long\n", "volume has no value. Choose us or imperial. Until then it is us.", 4, 5, 11},
		"ton":      {"  measurement:\n    ton:\n", "ton has no value. Choose short, long or metric. Until then it is short.", 4, 5, 8},
		"strict":   {"  measurement:\n    strict:\n", "strict has no value. Choose true or false. Until then it is true.", 4, 5, 11},
		"null":     {"  measurement:\n    volume: ~\n", "volume has no value. Choose us or imperial. Until then it is us.", 4, 5, 11},
		"rate":     {"  exchange:\n    GBP_USD:\n    USD_EUR: 0.9\n", "GBP_USD has no rate. Type how many USD one GBP buys, such as 1.25.", 4, 5, 12},
		"factor":   {"  scale:\n    factor:\n", "factor has no value. Type a positive number, such as 2.", 4, 5, 11},
		"system":   {"  convert_to:\n    system:\n    unit_categories: [Mass]\n", "system has no value. Choose si or imperial.", 4, 5, 11},
		"category": {"  scale:\n    factor: 2\n    unit_categories:\n", "unit_categories has no value. List categories, such as [Mass, Volume]. Until then it covers all of them.", 5, 5, 20},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			fm, fe := problemsIn(t, tc.settings)
			if fe != nil {
				t.Fatalf("doesn't parse: %v", fe)
			}
			if len(fm.Missing) != 1 {
				t.Fatalf("Missing = %+v, want one", fm.Missing)
			}
			p := fm.Missing[0]
			if p.Message != tc.message {
				t.Errorf("message = %q\n want %q", p.Message, tc.message)
			}
			if p.Range.Start.Line != tc.line || p.Range.Start.Column != tc.col || p.Range.End.Column != tc.endCol {
				t.Errorf("range = %+v, want line %d col %d-%d", p.Range, tc.line, tc.col, tc.endCol)
			}
		})
	}
}

func TestFrontmatter_EntryWithNoValueUsesTheDefault(t *testing.T) {
	fm, _ := problemsIn(t, "  measurement:\n    volume:\n    ton: long\n  scale:\n    factor:\n    unit_categories: [Mass]\n  convert_to:\n    system:\n  exchange:\n    GBP_USD:\n    USD_EUR: 0.9\n")
	if fm == nil {
		t.Fatal("doesn't parse")
	}
	if fm.Measurement.Volume != "us" || fm.Measurement.Ton != "long" {
		t.Errorf("measurement = %+v, want us and long", fm.Measurement)
	}
	if fm.Scale != nil || fm.ConvertTo != nil {
		t.Errorf("scale = %+v, convert_to = %+v, want both unset", fm.Scale, fm.ConvertTo)
	}
	if fm.HasExchangeRate("GBP_USD") || !fm.HasExchangeRate("USD_EUR") {
		t.Errorf("exchange = %v, want only USD_EUR", fm.Exchange)
	}
}

func TestFrontmatter_EmptySettingsAreSilent(t *testing.T) {
	for _, s := range []string{"", "  measurement:\n", "  scale:\n", "  convert_to:\n", "  mode:\n", "  exchange:\n", "  globals:\n", "  globals:\n    a:\n"} {
		fm, fe := problemsIn(t, s)
		if fe != nil {
			t.Errorf("%q doesn't parse: %v", s, fe)
		} else if len(fm.Missing) != 0 {
			t.Errorf("%q: Missing = %+v, want none", s, fm.Missing)
		}
	}
}

// go-calcmark#238 S3: the error is on what was typed, in plain words.
func TestFrontmatter_WrongEntryIsAnErrorWhereItWasTyped(t *testing.T) {
	cases := map[string]struct {
		settings, message string
		line, col, endCol int
	}{
		"value":          {"  measurement:\n    volume: pints\n", `volume can't be "pints". Choose us or imperial.`, 4, 13, 18},
		"quoted value":   {"  measurement:\n    volume: \"pints\"\n", `volume can't be "pints". Choose us or imperial.`, 4, 13, 20},
		"number":         {"  measurement:\n    ton: 3\n", `ton can't be "3". Choose short, long or metric.`, 4, 10, 11},
		"strict":         {"  measurement:\n    strict: maybe\n", `strict can't be "maybe". Choose true or false.`, 4, 13, 18},
		"name":           {"  measurement:\n    vol: us\n", `measurement has no "vol". It takes volume, mass, ton and strict.`, 4, 5, 8},
		"empty bad name": {"  measurement:\n    vol:\n", `measurement has no "vol". It takes volume, mass, ton and strict.`, 4, 5, 8},
		"scale name":     {"  scale:\n    factor: 2\n    by: 3\n", `scale has no "by". It takes factor and unit_categories.`, 5, 5, 7},
		"system":         {"  convert_to: metric\n", `convert_to can't be "metric". Choose si or imperial.`, 3, 15, 21},
		"nested system":  {"  convert_to:\n    system: metric\n", `system can't be "metric". Choose si or imperial.`, 4, 13, 19},
		"mode":           {"  mode: strict\n", `mode can't be "strict". Choose embedded or freeform.`, 3, 9, 15},
		"offset":         {"  calendar_year_offset: later\n", `calendar_year_offset can't be "later". Choose before or after.`, 3, 25, 30},
		"rate":           {"  exchange:\n    GBP_USD: abc\n", `GBP_USD can't be "abc". Type how many USD one GBP buys, such as 1.25.`, 4, 14, 17},
		"negative rate":  {"  exchange:\n    GBP_USD: -1\n", `GBP_USD can't be "-1". Type how many USD one GBP buys, such as 1.25.`, 4, 14, 16},
		"factor":         {"  scale:\n    factor: big\n", `factor can't be "big". Type a positive number, such as 2.`, 4, 13, 16},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, fe := problemsIn(t, tc.settings)
			if fe == nil || len(fe.Problems) != 1 {
				t.Fatalf("problems = %+v, want one", fe)
			}
			p := fe.Problems[0]
			if p.Message != tc.message {
				t.Errorf("message = %q\n want %q", p.Message, tc.message)
			}
			if p.Range.Start.Line != tc.line || p.Range.Start.Column != tc.col || p.Range.End.Column != tc.endCol {
				t.Errorf("range = %+v, want line %d col %d-%d", p.Range, tc.line, tc.col, tc.endCol)
			}
		})
	}
}

// go-calcmark#238 S4, and entries with no value are still listed beside them.
func TestFrontmatter_EveryWrongEntryIsReportedInOrder(t *testing.T) {
	_, fe := problemsIn(t, "  measurement:\n    volume: pints\n    mass:\n    ton: heavy\n    b: 1\n    a: 1\n  convert_to: metric\n")
	if fe == nil {
		t.Fatal("no error")
	}
	var lines []int
	for _, p := range fe.Problems {
		lines = append(lines, p.Range.Start.Line)
	}
	want := []int{4, 6, 7, 8, 9}
	if len(lines) != len(want) {
		t.Fatalf("lines = %v, want %v", lines, want)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("lines = %v, want %v", lines, want)
		}
	}
	if len(fe.Missing) != 1 || fe.Missing[0].Range.Start.Line != 5 {
		t.Errorf("Missing = %+v, want mass on line 5", fe.Missing)
	}
	if !strings.Contains(fe.Error(), `line 4: volume can't be "pints"`) || !strings.Contains(fe.Error(), "line 6: ton") {
		t.Errorf("Error() = %q, want each problem with its line", fe.Error())
	}
}

func TestFrontmatter_LegacyKeysAreCheckedTheSameWay(t *testing.T) {
	_, _, err := ParseFrontmatter("---\ntitle: x\nmeasurement:\n  volume: pints\n---\n")
	var fe *FrontmatterError
	if !errors.As(err, &fe) || fe.Problems[0].Range.Start.Line != 4 {
		t.Errorf("err = %v, want volume's problem on line 4", err)
	}
}

// Broken YAML names the document's line: the opening --- is line 1.
func TestFrontmatter_BrokenYAMLNamesTheDocumentLine(t *testing.T) {
	_, _, err := ParseFrontmatter("---\nglobals:\n  a: 1\n  b: x: y\n---\n")
	var fe *FrontmatterError
	if !errors.As(err, &fe) || len(fe.Problems) != 1 || fe.Problems[0].Range.Start.Line != 4 {
		t.Fatalf("err = %#v, want one problem on line 4", err)
	}
	if !strings.Contains(err.Error(), "line 4") {
		t.Errorf("err = %q, want line 4", err)
	}
}

// YAML's own sharing still works: aliases and merges are not entries.
func TestFrontmatter_AliasesAndMergesStillParse(t *testing.T) {
	for _, src := range []string{
		"---\nv: &v imperial\ncalcmark:\n  measurement:\n    volume: *v\n---\n",
		"---\nbase: &b\n  volume: imperial\ncalcmark:\n  measurement:\n    <<: *b\n---\n",
	} {
		fm, _, err := ParseFrontmatter(src)
		if err != nil || fm.Measurement == nil || fm.Measurement.Volume != "imperial" {
			t.Errorf("%q: fm = %+v, err = %v, want imperial", src, fm, err)
		}
	}
}
