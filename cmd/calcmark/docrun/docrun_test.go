package docrun

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

func TestFormat_Lines(t *testing.T) {
	for in, want := range map[string]string{
		"a=1+2*3":                         "a = 1 + 2 * 3",
		"a = 5 -2":                        "a = 5 - 2",
		"a = -5":                          "a = -5",
		"a = 2 * -5":                      "a = 2 * -5",
		"a = max( 1,2 ,3 )":               "a = max(1, 2, 3)",
		"a = 1/3":                         "a = 1/3",
		"a = 1 / 3":                       "a = 1 / 3",
		"a = 10 GB/day   over 1 year":     "a = 10 GB/day over 1 year",
		"a = 10 newton-seconds":           "a = 10 newton-seconds",
		"a = 10 newtons in pound-force":   "a = 10 newtons in pound-force",
		"a = 2026-01-02+1 week":           "a = 2026-01-02 + 1 week",
		"a = 3>2":                         "a = 3 > 2",
		"é=1+1":                           "é = 1 + 1",
		"a = 1,000+1\r\nb = 2":            "a = 1,000 + 1\r\nb = 2",
		"Prose  with = signs, not maths.": "Prose  with = signs, not maths.",
	} {
		got, err := Format(t.Context(), Source{Text: in})
		if err != nil || got != want {
			t.Errorf("%q\n got %q\nwant %q (%v)", in, got, want, err)
		}
	}
}

// Formatting never changes an answer in any document of this repo.
func TestFormat_KeepsEveryResult(t *testing.T) {
	files, err := filepath.Glob("../../../testdata/examples/*.cm")
	if err != nil || len(files) < 10 {
		t.Fatalf("found %d examples: %v", len(files), err)
	}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		// Take the spaces out around operators, so there is work to do.
		tight := Source{Text: strings.NewReplacer(" = ", "=", " + ", "+", " * ", "  *  ").Replace(string(text))}
		tidy, err := Format(t.Context(), tight)
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if !slices.Equal(meaning(t.Context(), tight), meaning(t.Context(), Source{Text: tidy})) {
			t.Errorf("%s: a result changed", file)
		}
		if again, _ := Format(t.Context(), Source{Text: tidy}); again != tidy {
			t.Errorf("%s: formatting twice changes it again", file)
		}
	}
}

func TestEvaluate_SetInsideAFenceLeavesProseAlone(t *testing.T) {
	src := Source{
		Text: "nights = 1 is prose\n\n```cm\nnights = 3\ntotal = nights * 2\n```\n",
		Mode: document.ModeEmbedded,
	}
	run, err := Evaluate(t.Context(), src, []Assignment{{"nights", "10"}}, display.DefaultFormatter())
	if err != nil {
		t.Fatal(err)
	}
	got, err := run.Answers([]string{"total"})
	if err != nil || got[0].Value != "20" {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestClosest(t *testing.T) {
	names := []string{"total", "nights", "a"}
	for typo, want := range map[string]string{"totl": "total", "ngihts": "nights", "b": "", "quite_different": ""} {
		if got, _ := Closest(typo, names); got != want {
			t.Errorf("%q: got %q, want %q", typo, got, want)
		}
	}
}

// Check and Format give up when their caller's time is over, rather than
// answer from an unfinished calculation.
func TestCheckAndFormat_StopWithTheirCaller(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	s := Source{Text: "a=1+2\nb=a*3\n"}
	if _, err := Check(ctx, s); !errors.Is(err, context.Canceled) {
		t.Errorf("Check: %v, want context.Canceled", err)
	}
	if text, err := Format(ctx, s); !errors.Is(err, context.Canceled) {
		t.Errorf("Format = %q, %v, want context.Canceled", text, err)
	}
}
