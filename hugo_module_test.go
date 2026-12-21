package calcmark

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The Hugo module (integrations/hugo-calcmark) shows results beside a page's
// cm fences without changing the page: `cm fences --hugo` writes the results
// to the site's data directory and the module's render hook reads them.

const modulePost = `---
title: "Rent"
tags: [home]
---

# Rent

The flat costs {{< calcmark "rent" >}} a month.

` + "```cm\nrent = $1000\ndeposit = rent * 2\n```" + `

` + "```python\nprint(1)\n```" + `

` + "```cm\nyear = rent * 12\nbad = nope + 1\n```\n"

func TestHugoModule_ShowsResultsBesideFences(t *testing.T) {
	hugo, err := exec.LookPath("hugo")
	if err != nil {
		if os.Getenv("CALCMARK_REQUIRE_HUGO") == "1" {
			t.Fatal("hugo is not installed but CALCMARK_REQUIRE_HUGO=1")
		}
		t.Skip("hugo is not installed")
	}
	themes, err := filepath.Abs("integrations")
	if err != nil {
		t.Fatal(err)
	}
	site := t.TempDir()
	if err := os.CopyFS(site, os.DirFS(hugoSite)); err != nil {
		t.Fatal(err)
	}
	config := "theme = \"hugo-calcmark\"\nthemesDir = " + strconv.Quote(themes) + "\n"
	prependFile(t, filepath.Join(site, "hugo.toml"), config)
	writeFile(t, filepath.Join(site, "content", "posts", "rent.md"), modulePost)
	writeFile(t, filepath.Join(site, "content", "posts", "stale.md"),
		"---\ntitle: Stale\ntags: [home]\n---\n```cm\nrent = $2000\n```\n")
	writeFile(t, filepath.Join(site, "data", "calcmark.json"), hugoData(t, map[string]string{
		"posts/rent.md": modulePost,
		// Data from an older version of the page: its fence no longer matches.
		"posts/stale.md": "```cm\nrent = $1500\n```\n",
	}))

	cmd := exec.Command(hugo, "build", "--source", site)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hugo build: %v\n%s", err, out)
	}
	page := readFile(t, filepath.Join(site, "public", "posts", "rent", "index.html"))
	for _, want := range []string{
		"The flat costs <span class=\"calcmark-inline\">$1,000.00</span> a month",
		"<code>deposit = rent * 2</code>",
		`<span class="calcmark-value">$2,000.00</span>`,
		`<span class="calcmark-value">$12,000.00</span>`, // the second fence used the first
		`class="calcmark-error"`,                         // bad = nope + 1
		`class="language-python"`,                        // the python fence is still python
	} {
		if !strings.Contains(page, want) {
			t.Errorf("built page is missing %q", want)
		}
	}
	if n := strings.Count(page, "<style>"); n != 1 {
		t.Errorf("want the module's style once, got %d", n)
	}
	// On a narrow column (a phone), each result moves under its line
	// instead of off the right edge, where a reader would have to scroll
	// sideways to find it.
	for _, want := range []string{"container-type: inline-size", "@container"} {
		if !strings.Contains(page, want) {
			t.Errorf("module style is missing %q, so results run off narrow screens", want)
		}
	}
	stale := readFile(t, filepath.Join(site, "public", "posts", "stale", "index.html"))
	if strings.Contains(stale, "1,500") || !strings.Contains(stale, "calcmark-no-results") {
		t.Errorf("stale data must not show; got:\n%s", stale)
	}
}

// hugoData builds the data file `cm fences --hugo` writes.
func hugoData(t *testing.T, pages map[string]string) string {
	t.Helper()
	data := map[string]map[string]Fence{}
	for path, source := range pages {
		fences, err := FenceResults(source, FenceOptions{})
		if err != nil {
			t.Fatal(err)
		}
		data[path] = map[string]Fence{}
		for _, f := range fences {
			data[path][strconv.Itoa(f.Ordinal)] = f
		}
	}
	out, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// prependFile puts content first, so TOML keys land outside any table.
func prependFile(t *testing.T, path, content string) {
	t.Helper()
	writeFile(t, path, content+readFile(t, path))
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
