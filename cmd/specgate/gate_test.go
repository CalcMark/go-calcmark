package main

import (
	"strings"
	"testing"
)

func TestLinkedIssue(t *testing.T) {
	tests := []struct {
		body string
		want int
	}{
		{"Spec: #42", 42},
		{"Adds x.\n\nspec: https://github.com/CalcMark/go-calcmark/issues/7\n", 7},
		{"Spec: CalcMark/go-calcmark#9", 9},
		{"Fixes #42", 0},
		{"See the spec: #42 for more", 0},
		{"", 0},
	}
	for _, tt := range tests {
		if got := linkedIssue(tt.body); got != tt.want {
			t.Errorf("linkedIssue(%q) = %d, want %d", tt.body, got, tt.want)
		}
	}
}

func TestVerdict(t *testing.T) {
	approve := comment{Author: "dvhthomas", Body: "/approve\n\nLooks right."}
	revise := comment{Author: "dvhthomas", Body: "/revise the examples are vague"}
	otherApprove := comment{Author: "someone-else", Body: "/approve"}
	language := []string{"impl/interpreter/units.go"}

	tests := []struct {
		name     string
		changed  []string
		body     string
		comments []comment
		wantOK   bool
	}{
		{"tests and docs only", []string{"impl/interpreter/units_test.go", "site/content/docs/x.md"}, "", nil, true},
		{"tooling only", []string{"cmd/docsgate/gate.go", "lsp/hover.go", "cmd/calcmark/cmd/convert.go"}, "", nil, true},
		{"language change with an approved spec", language, "Spec: #42", []comment{approve}, true},
		{"engine change with no spec", language, "Adds moles.", nil, false},
		{"syntax change with no spec", []string{"spec/parser/parser.go"}, "", nil, false},
		{"result formatting change with no spec", []string{"format/display/number.go"}, "", nil, false},
		{"public Go API change with no spec", []string{"convert.go"}, "", nil, false},
		{"linked spec not approved yet", language, "Spec: #42", nil, false},
		{"approved, then sent back", language, "Spec: #42", []comment{approve, revise}, false},
		{"sent back, then approved", language, "Spec: #42", []comment{revise, approve}, true},
		{"approval by someone other than the person", language, "Spec: #42", []comment{otherApprove}, false},
		{"approve on its own line after a note", language, "Spec: #42", []comment{{Author: "dvhthomas", Body: "This is a locale question as well.\n\n/approve"}}, true},
		{"revise on its own line after a note", language, "Spec: #42", []comment{approve, {Author: "dvhthomas", Body: "Close.\n/revise the examples are vague"}}, false},
		{"approve quoted mid-comment does not count", language, "Spec: #42", []comment{{Author: "dvhthomas", Body: "I will /approve later"}}, false},
		{"opt-out with a reason", language, "No spec needed: internal rename, results unchanged.", nil, true},
		{"opt-out without a reason", language, "No spec needed:", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, msg := verdict(tt.changed, tt.body, "dvhthomas", tt.comments)
			if ok != tt.wantOK {
				t.Fatalf("verdict = %v (%s), want %v", ok, msg, tt.wantOK)
			}
			if !ok && !strings.Contains(msg, "Spec: #<issue>") {
				t.Errorf("a failure must say how to link a spec; got:\n%s", msg)
			}
		})
	}
}
