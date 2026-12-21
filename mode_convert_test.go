package calcmark

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	impldoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// Switching between freeform and embedded is a source rewrite that leaves
// every result the same (spec "embedded and freeform modes", 2026-12-20).

func TestToEmbedded_WrapsRunsOfCalcLines(t *testing.T) {
	src := "# Budget\n\nprice = 100\n\ntax = price * 0.1\nSome prose.\ntotal = price + tax\n"
	got, err := ToEmbedded(src)
	if err != nil {
		t.Fatal(err)
	}
	want := "# Budget\n\n```cm\nprice = 100\n\ntax = price * 0.1\n```\nSome prose.\n```cm\ntotal = price + tax\n```\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestToEmbedded_BlankLineBeforeProseStaysOutsideTheFence(t *testing.T) {
	source := "# Budget\n\nprice = 100\ntax = price * 0.1\n\nSome prose.\n"
	got, err := ToEmbedded(source)
	if err != nil {
		t.Fatal(err)
	}
	want := "# Budget\n\n```cm\nprice = 100\ntax = price * 0.1\n```\n\nSome prose.\n"
	if got != want {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestToEmbedded_LeavesFencesAndOtherCodeAlone(t *testing.T) {
	src := "```cm\na = 1\n```\n\n```python\nx = 1 + 1\n```\n\n```\ny = 2\n```\n"
	got, err := ToEmbedded(src)
	if err != nil {
		t.Fatal(err)
	}
	if got != src {
		t.Errorf("got\n%s\nwant unchanged", got)
	}
}

func TestToFreeform_UnwrapsCalcFencesByDefault(t *testing.T) {
	src := "# Budget\n\n```cm\nprice = 100\ntax = price * 0.1\n```\n\nDone.\n"
	got, report, err := ToFreeform(src, FreeformOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := "# Budget\n\nprice = 100\ntax = price * 0.1\n\nDone.\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if len(report.ProtectedLines) != 0 || len(report.ErrorLines) != 0 {
		t.Errorf("report = %+v, want empty", report)
	}
}

func TestToFreeform_KeepFencesOption(t *testing.T) {
	src := "```cm\na = 1\n```\n"
	got, _, err := ToFreeform(src, FreeformOptions{KeepFences: true})
	if err != nil {
		t.Fatal(err)
	}
	if got != src {
		t.Errorf("got %q, want unchanged", got)
	}
}

func TestToFreeform_ProtectsProseThatWouldReadAsCalc(t *testing.T) {
	// In embedded mode "2 + 2" is prose; bare in a freeform doc it would be
	// a calculation, so it goes into a text block.
	src := "Intro.\n\n2 + 2\n\n```cm\na = 1\n```\n"
	got, report, err := ToFreeform(src, FreeformOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := "Intro.\n\n```text\n2 + 2\n```\n\na = 1\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if !slices.Equal(report.ProtectedLines, []int{3}) {
		t.Errorf("ProtectedLines = %v, want [3]", report.ProtectedLines)
	}
}

func TestToFreeform_ReportsFenceLinesThatDontParse(t *testing.T) {
	src := "```cm\na = 1\nthis is not calc\n```\n"
	_, report, err := ToFreeform(src, FreeformOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(report.ErrorLines, []int{3}) {
		t.Errorf("ErrorLines = %v, want [3]", report.ErrorLines)
	}
}

func TestToFreeform_OtherFencesPassThrough(t *testing.T) {
	src := "```python\nx = 1 + 1\n```\n\n```\ny = 2\n```\n\n```cm\nz = 3\n```\n"
	got, _, err := ToFreeform(src, FreeformOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := "```python\nx = 1 + 1\n```\n\n```\ny = 2\n```\n\nz = 3\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestToFreeform_RemovesTheModeKey(t *testing.T) {
	src := "---\ntitle: x\ncalcmark:\n  mode: embedded\n---\n```cm\na = 1\n```\n"
	got, _, err := ToFreeform(src, FreeformOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := "---\ntitle: x\n---\na = 1\n"
	if got != want {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

// A .cm file that declares calcmark.mode: embedded (what calcmark.app
// stores) must convert exactly like a .md file: the mode key in the source
// must not make the freeform check read every bare line as prose.
func TestToFreeform_SourceDeclaringEmbeddedMode(t *testing.T) {
	src := "---\ncalcmark:\n  mode: embedded\n---\nWe hike for\n3 hours\n\n```cm\nrent = 1200\nfood = 400\n```\n"
	got, report, err := ToFreeform(src, FreeformOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := "We hike for\n```text\n3 hours\n```\n\nrent = 1200\nfood = 400\n"
	if got != want {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
	if len(report.ErrorLines) != 0 {
		t.Errorf("ErrorLines = %v, want none", report.ErrorLines)
	}
	if !slices.Equal(report.ProtectedLines, []int{6}) {
		t.Errorf("ProtectedLines = %v, want [6]", report.ProtectedLines)
	}
}

// Round trips over every golden .cm example: freeform → embedded and back
// must evaluate to the same results as the original.
func TestModeConversion_RoundTripsKeepResults(t *testing.T) {
	paths, _ := filepath.Glob("testdata/examples/*.cm")
	more, _ := filepath.Glob("testdata/spec/valid/features/*.cm")
	paths = append(paths, more...)
	if len(paths) == 0 {
		t.Fatal("no golden examples found")
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			src := string(raw)
			want, err := freeformResults(src)
			if err != nil {
				t.Skipf("original doesn't evaluate: %v", err)
			}

			emb, err := ToEmbedded(src)
			if err != nil {
				t.Fatalf("ToEmbedded: %v", err)
			}
			got, err := embeddedResults(emb)
			if err != nil {
				t.Fatalf("embedded doesn't evaluate: %v", err)
			}
			if !slices.Equal(got, want) {
				t.Fatalf("embedded results differ\nwant %v\ngot  %v\n--- embedded source ---\n%s", want, got, emb)
			}

			back, _, err := ToFreeform(emb, FreeformOptions{})
			if err != nil {
				t.Fatalf("ToFreeform: %v", err)
			}
			again, err := freeformResults(back)
			if err != nil {
				t.Fatalf("round trip doesn't evaluate: %v", err)
			}
			if !slices.Equal(again, want) {
				t.Fatalf("round-trip results differ\nwant %v\ngot  %v\n--- source ---\n%s", want, again, back)
			}
		})
	}
}

func freeformResults(src string) ([]string, error) {
	doc, err := document.NewDocument(src)
	if err != nil {
		return nil, err
	}
	return calcResults(doc), nil
}

func embeddedResults(src string) ([]string, error) {
	doc, err := NewDocumentEmbedded(src)
	if err != nil {
		return nil, err
	}
	return calcResults(doc), nil
}

// calcResults evaluates doc and lists every calculation's result, in
// document order. Block boundaries differ between the modes, so only the
// sequence of results is compared.
func calcResults(doc *document.Document) []string {
	_ = impldoc.NewEvaluator().Evaluate(doc)
	var out []string
	for _, node := range doc.GetBlocks() {
		cb, ok := node.Block.(*document.CalcBlock)
		if !ok {
			continue
		}
		for _, r := range cb.Results() {
			if r == nil {
				out = append(out, "<nil>")
				continue
			}
			out = append(out, r.String())
		}
	}
	return out
}
