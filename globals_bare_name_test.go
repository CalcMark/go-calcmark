package calcmark

import (
	"strings"
	"testing"
)

// Reproduces the calcmark.app report: a global added in frontmatter and then
// referenced by its bare name. Globals live under the @globals namespace, so
// `goal` alone is undefined, but the error must say how to reference it.
func TestBareGlobalNameErrorNamesDirective(t *testing.T) {
	src := "---\nglobals:\n  goal: $432\n---\nb = goal\n"

	result, _ := Eval(src)
	if result == nil {
		t.Fatal("expected a result carrying diagnostics, got nil")
	}

	var msgs []string
	for _, d := range result.Diagnostics {
		msgs = append(msgs, d.Message)
		if d.Severity == Error && strings.Contains(d.Message, `did you mean "@globals.goal"?`) {
			return
		}
	}
	t.Errorf("expected an error suggesting @globals.goal, got %q", msgs)
}

// The suggested form evaluates to the global's value.
func TestPrefixedGlobalEvaluates(t *testing.T) {
	src := "---\nglobals:\n  goal: $432\n---\nb = @globals.goal\n"

	result, err := Eval(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := result.Value.String(); got != "$432.00" {
		t.Errorf("value = %q, want %q", got, "$432.00")
	}
}
