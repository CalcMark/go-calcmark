package main

import (
	"strings"
	"testing"
)

func TestVerdict(t *testing.T) {
	tests := []struct {
		name    string
		changed []string
		body    string
		wantOK  bool
	}{
		{"engine change with a docs page", []string{"impl/interpreter/units.go", "site/content/docs/user-guide/units.md"}, "", true},
		{"registry change with regenerated llms-full", []string{"spec/features/registry.go", "site/static/llms-full.txt"}, "", true},
		{"engine change alone", []string{"impl/interpreter/units.go"}, "", false},
		{"public Go API change alone", []string{"convert.go"}, "", false},
		{"CLI change alone", []string{"cmd/calcmark/cmd/convert.go"}, "", false},
		{"formatter change alone", []string{"format/display/number.go"}, "", false},
		{"language server change alone", []string{"lsp/hover.go"}, "", false},
		{"tests only", []string{"impl/interpreter/units_test.go", "testdata/eval/success/x.cm"}, "", true},
		{"test helper data under a package", []string{"cmd/calcmark/tui/editor/testdata/keys.go"}, "", true},
		{"tooling only", []string{"cmd/doceval/check.go", ".github/workflows/presubmit.yml", "Taskfile.yml"}, "", true},
		{"opt-out with a reason", []string{"impl/interpreter/units.go"}, "Refactor.\n\nNo docs needed: internal rename, results unchanged.", true},
		{"opt-out without a reason", []string{"impl/interpreter/units.go"}, "No docs needed:", false},
		{"opt-out mentioned mid-sentence does not count", []string{"impl/interpreter/units.go"}, "I think no docs needed: maybe", false},
		{"nothing changed", nil, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, msg := verdict(tt.changed, tt.body)
			if ok != tt.wantOK {
				t.Fatalf("verdict = %v (%s), want %v", ok, msg, tt.wantOK)
			}
			if !ok && !strings.Contains(msg, "No docs needed: <why>") {
				t.Errorf("a failure must say how to opt out; got:\n%s", msg)
			}
		})
	}
}
