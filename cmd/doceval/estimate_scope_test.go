package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/format"
	"github.com/CalcMark/go-calcmark/v2/format/display"
	implDoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/features"
)

// `~` rounds one value before the calculation uses it; `as napkin` rounds the
// result. Every page that teaches either shows these lines with these results,
// and the engine has to agree.
var estimateScope = []struct{ line, want string }{
	{"$1234 * 128", "$157,952.00"},
	{"$1234 * 128 as napkin", "~$160K"},
	{"~($1234 * 128)", "~$160K"},
	{"~$1234 * 128", "$153,600.00"},
	{"$1234 * ~128", "$160,420.00"},
}

func TestEstimateScopeResults(t *testing.T) {
	for _, f := range estimateScope {
		if got := evalLine(t, f.line); got != f.want {
			t.Errorf("%s = %q, docs say %q", f.line, got, f.want)
		}
	}
}

func TestEstimateScopeIsDocumented(t *testing.T) {
	pages := []string{
		"site/content/docs/user-guide/formatting.md",
		"site/content/docs/language-reference.md",
		"site/content/docs/agent-integration.md",
		"site/content/docs/examples/napkin-math/_index.md",
	}
	for _, page := range pages {
		text := readRepoFile(t, page)
		for _, f := range estimateScope {
			if row := "| `" + f.line + "` | `" + f.want + "` |"; !strings.Contains(text, row) {
				t.Errorf("%s: missing the table row %s", page, row)
			}
		}
	}

	llms := readRepoFile(t, "site/static/llms.txt")
	for _, f := range estimateScope {
		if fact := "`" + f.line + "` is `" + f.want + "`"; !strings.Contains(llms, fact) {
			t.Errorf("llms.txt: missing the fact %s", fact)
		}
	}
}

// The registry entry feeds hover, in-app help and llms-full.txt.
func TestEstimateScopeInRegistry(t *testing.T) {
	for _, f := range features.NewRegistry().All() {
		if f.Name != "as napkin" {
			continue
		}
		for _, want := range []string{"whole calculation", "only the value it touches"} {
			if !strings.Contains(f.Description, want) {
				t.Errorf("as napkin description does not say %q: %s", want, f.Description)
			}
		}
		return
	}
	t.Fatal("no registry entry for as napkin")
}

func readRepoFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// evalLine returns the displayed result of a one-line document.
func evalLine(t *testing.T, line string) string {
	t.Helper()
	doc, err := document.NewDocument(line + "\n")
	if err != nil {
		t.Fatalf("%s: %v", line, err)
	}
	if err := implDoc.NewEvaluator().Evaluate(doc); err != nil {
		t.Fatalf("%s: %v", line, err)
	}
	for _, node := range doc.GetBlocks() {
		cb, ok := node.Block.(*document.CalcBlock)
		if !ok {
			continue
		}
		for _, stmt := range format.AlignResults(cb) {
			if stmt.Result != nil {
				return display.DefaultFormatter().Format(stmt.Result)
			}
		}
	}
	return ""
}
