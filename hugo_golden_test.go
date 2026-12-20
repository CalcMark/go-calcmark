package calcmark

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The Hugo golden test checks that an ordinary Hugo page with CalcMark in it
// survives `cm convert --embedded`: only the cm fences and the {{ name }}
// interpolations change. Hugo's frontmatter, shortcodes, a python fence and
// a plain fence pass through. When hugo is installed (CI installs it and
// sets CALCMARK_REQUIRE_HUGO=1), the converted page is also built by Hugo.

const (
	hugoPost     = "testdata/hugo/post.md"
	hugoExpected = "testdata/hugo/post.expected.md"
	hugoSite     = "testdata/hugo/site"
)

func convertHugoPost(t *testing.T) string {
	t.Helper()
	source, err := os.ReadFile(hugoPost)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Convert(string(source), Options{Mode: Embedded, Format: "md"})
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	return out
}

func TestHugo_ConvertMatchesGolden(t *testing.T) {
	want, err := os.ReadFile(hugoExpected)
	if err != nil {
		t.Fatal(err)
	}
	if got := convertHugoPost(t); got != string(want) {
		t.Errorf("converted post differs from %s:\n%s", hugoExpected, got)
	}
}

// interpolation matches a {{ name }} tag; Hugo shortcodes ({{< >}}) don't.
var interpolation = regexp.MustCompile(`\{\{\s*[A-Za-z_]`)

func TestHugo_OnlyFencesAndInterpolationsChange(t *testing.T) {
	source, err := os.ReadFile(hugoPost)
	if err != nil {
		t.Fatal(err)
	}
	out := strings.Split(convertHugoPost(t), "\n")
	next := 0
	inCM := false
	for i, line := range strings.Split(string(source), "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "```cm":
			inCM = true
			continue
		case inCM && trimmed == "```":
			inCM = false
			continue
		case inCM || interpolation.MatchString(line):
			continue
		}
		// Every other line appears in the output, in order.
		found := false
		for ; next < len(out); next++ {
			if out[next] == line {
				found = true
				next++
				break
			}
		}
		if !found {
			t.Fatalf("source line %d %q is missing from the output (or out of order)", i+1, line)
		}
	}
}

func TestHugo_BuildsTheConvertedPage(t *testing.T) {
	hugo, err := exec.LookPath("hugo")
	if err != nil {
		if os.Getenv("CALCMARK_REQUIRE_HUGO") == "1" {
			t.Fatal("hugo is not installed but CALCMARK_REQUIRE_HUGO=1")
		}
		t.Skip("hugo is not installed")
	}
	site := t.TempDir()
	if err := os.CopyFS(site, os.DirFS(hugoSite)); err != nil {
		t.Fatal(err)
	}
	page := filepath.Join(site, "content", "posts", "trip.md")
	if err := os.WriteFile(page, []byte(convertHugoPost(t)), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(hugo, "build", "--source", site, "--quiet")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hugo build: %v\n%s", err, out)
	}
	html, err := os.ReadFile(filepath.Join(site, "public", "posts", "trip", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<title>Trip budget</title>",   // Hugo's frontmatter
		"travel, money",                // Hugo's tags
		`<aside class="note">`,         // the shortcode ran
		"stay costs $720.00",           // a forward {{ stay }}
		"trip = stay + food → $900.00", // the second fence used the first
		`class="language-python"`,      // the python fence is still python
		"the trip is $900.00",          // interpolation after both fences
	} {
		if !strings.Contains(string(html), want) {
			t.Errorf("built page is missing %q", want)
		}
	}
	if strings.Contains(string(html), "{{") {
		t.Error("built page still has a {{ tag")
	}
}
