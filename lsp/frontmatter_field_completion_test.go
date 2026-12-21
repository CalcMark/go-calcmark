package lsp

import (
	"slices"
	"strings"
	"testing"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// completeAt returns the completion items at the `|` in src.
func completeAt(t *testing.T, src string) []protocol.CompletionItem {
	t.Helper()
	before, after, ok := strings.Cut(src, "|")
	if !ok {
		t.Fatal("src has no | for the cursor")
	}
	line := strings.Count(before, "\n")
	col := len(before) - (strings.LastIndex(before, "\n") + 1)
	return buildFrontmatterCompletions(before+after,
		protocol.Position{Line: protocol.UInteger(line), Character: protocol.UInteger(col)})
}

// Dylan, 2026-12-21: with the cursor after `volume:` the editor should say
// what the options are.
func TestFrontmatterCompletion_NestedSettings(t *testing.T) {
	cases := map[string]struct {
		body string
		want []string
	}{
		"volume options":             {"calcmark:\n  measurement:\n    volume: |\n    mass: standard\n", []string{"us", "imperial"}},
		"mass options":               {"calcmark:\n  measurement:\n    mass: |\n", []string{"standard", "troy"}},
		"ton options, half typed":    {"calcmark:\n  measurement:\n    ton: sh|\n", []string{"short", "long", "metric"}},
		"strict options":             {"calcmark:\n  measurement:\n    strict: |\n", []string{"true", "false"}},
		"top-level measurement":      {"measurement:\n  volume: |\n", []string{"us", "imperial"}},
		"keys left to set":           {"calcmark:\n  measurement:\n    mass: troy\n    |\n", []string{"volume", "ton", "strict"}},
		"keys on the first line":     {"calcmark:\n  measurement:\n    |\n", []string{"volume", "mass", "ton", "strict"}},
		"half-typed key":             {"calcmark:\n  measurement:\n    vo|\n    ton: short\n", []string{"volume", "mass", "strict"}},
		"convert_to map":             {"calcmark:\n  convert_to:\n    system: |\n", []string{"si", "imperial"}},
		"scale map keys":             {"calcmark:\n  scale:\n    |\n", []string{"factor", "unit_categories"}},
		"nothing to say for factor":  {"calcmark:\n  scale:\n    factor: |\n", nil},
		"nothing to say for globals": {"calcmark:\n  globals:\n    volume: |\n", nil},
		"another tool's key":         {"params:\n  volume: |\n", nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := itemLabelList(completeAt(t, "---\n"+tc.body+"---\n"))
			if !slices.Equal(got, tc.want) && len(got)+len(tc.want) > 0 {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// Offering a setting that is already there would only write it twice, which
// is an error.
func TestFrontmatterCompletion_SettingsAlreadyThere(t *testing.T) {
	cases := map[string]struct{ body, gone, kept string }{
		"another setting under calcmark:": {"calcmark:\n  mode: freeform\n  m|\n", "mode", "measurement"},
		"a setting further down":          {"calcmark:\n  m|\n  measurement:\n    ton: short\n", "measurement", "mode"},
		"the older top-level form":        {"scale: 2\ncalcmark:\n  s|\n", "scale", "mode"},
		"the setting being renamed":       {"calcmark:\n  mode|: freeform\n", "", "mode"},
		"calcmark: itself":                {"calcmark:\n  mode: freeform\nca|\n", "calcmark", ""},
		"a setting at the margin":         {"calcmark:\n  mode: freeform\nca|\n", "calendar_year_offset", ""},
		"the first calcmark:":             {"title: a\nca|\n", "", "calcmark"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := itemLabelList(completeAt(t, "---\n"+tc.body+"---\n"))
			if tc.gone != "" && slices.Contains(got, tc.gone) {
				t.Errorf("offers %q again: %v", tc.gone, got)
			}
			if tc.kept != "" && !slices.Contains(got, tc.kept) {
				t.Errorf("doesn't offer %q: %v", tc.kept, got)
			}
		})
	}
}

func TestFrontmatterCompletion_UnitCategories(t *testing.T) {
	for _, body := range []string{
		"calcmark:\n  scale:\n    factor: 2\n    unit_categories: [|]\n",
		"calcmark:\n  scale:\n    factor: 2\n    unit_categories: [Mass, |]\n",
		"calcmark:\n  scale:\n    factor: 2\n    unit_categories:\n      - |\n",
	} {
		got := itemLabelList(completeAt(t, "---\n"+body+"---\n"))
		if !slices.Contains(got, "Mass") || !slices.Contains(got, "Volume") {
			t.Errorf("%q: got %v, want the unit categories", body, got)
		}
	}
}

// Each option says what it means, so the list answers "which one do I want?".
func TestFrontmatterCompletion_OptionsSayWhatTheyMean(t *testing.T) {
	for _, it := range completeAt(t, "---\ncalcmark:\n  measurement:\n    volume: |\n---\n") {
		if it.Detail == nil || !strings.Contains(*it.Detail, "gallon") {
			t.Errorf("%s detail = %v, want what a gallon is", it.Label, it.Detail)
		}
	}
}

// Accepting an item must leave valid YAML.
func TestFrontmatterCompletion_AcceptedTextIsValidYAML(t *testing.T) {
	cases := map[string]struct{ body, label, want string }{
		"value right after the colon": {"calcmark:\n  measurement:\n    volume:|\n", "us", " us"},
		"value after a space":         {"calcmark:\n  measurement:\n    volume: |\n", "us", "us"},
		"new nested key":              {"calcmark:\n  measurement:\n    vo|\n", "volume", "volume: "},
		"nested key being renamed":    {"calcmark:\n  measurement:\n    vo|: us\n", "volume", "volume"},
		"new setting":                 {"calcmark:\n  globals:\n    a: 1\n  mo|\n", "mode", "mode: "},
		"new setting holding a map":   {"calcmark:\n  mea|\n", "measurement", "measurement:"},
		"setting being renamed":       {"calcmark:\n  mo|: freeform\n", "mode", "mode"},
		"mode right after the colon":  {"calcmark:\n  mode:|\n", "embedded", " embedded"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			items := completeAt(t, "---\n"+tc.body+"---\n")
			i := slices.IndexFunc(items, func(it protocol.CompletionItem) bool { return it.Label == tc.label })
			if i < 0 {
				t.Fatalf("%q not offered: %v", tc.label, itemLabelList(items))
			}
			if got := *items[i].InsertText; got != tc.want {
				t.Errorf("inserts %q, want %q", got, tc.want)
			}
		})
	}
}

// The list and the parser must agree: every value offered is accepted.
func TestFrontmatterCompletion_EveryOfferedValueParses(t *testing.T) {
	for _, key := range specDoc.Registry {
		for _, field := range key.Fields {
			for _, opt := range field.Options {
				value := opt.Value
				if field.List {
					value = "[" + value + "]"
				}
				body := "    " + field.Name + ": " + value + "\n"
				if key.Name == "scale" {
					body = "    factor: 2\n" + body
				}
				if key.Name == "convert_to" && field.Name != "system" {
					body = "    system: si\n" + body
				}
				src := "---\ncalcmark:\n  " + key.Name + ":\n" + body + "---\n"
				if _, _, err := specDoc.ParseFrontmatter(src); err != nil {
					t.Errorf("%s.%s: offered %q but the parser says: %v", key.Name, field.Name, opt.Value, err)
				}
			}
		}
	}
}

func TestFrontmatterHover_NestedSetting(t *testing.T) {
	src := "---\ncalcmark:\n  measurement:\n    volume: us\n---\n"
	h := buildFrontmatterHover(src, protocol.Position{Line: 3, Character: 6})
	if h == nil {
		t.Fatal("no hover on volume")
	}
	body := h.Contents.(protocol.MarkupContent).Value
	for _, want := range []string{"measurement.volume", "us", "imperial"} {
		if !strings.Contains(body, want) {
			t.Errorf("hover %q doesn't mention %q", body, want)
		}
	}
}
