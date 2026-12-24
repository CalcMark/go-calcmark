package calcmark

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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

` + "```cm\nyear = rent * 12\n\nbad = nope + 1\ntypical = avg(rent, deposit) as napkin\n```\n"

// hugoModuleExpected is the module's HTML for modulePost's fences. Sites
// style and script against it, so a change here is a change for them.
const hugoModuleExpected = "testdata/hugo/module.expected.html"

// buildModuleSite builds a site that uses the module, with files added to it,
// and returns its directory. It skips the test when hugo is not installed.
func buildModuleSite(t *testing.T, files map[string]string) string {
	t.Helper()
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

	for path, content := range files {
		writeFile(t, filepath.Join(site, filepath.FromSlash(path)), content)
	}
	cmd := exec.Command(hugo, "build", "--source", site)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hugo build: %v\n%s", err, out)
	}
	return site
}

func TestHugoModule_ShowsResultsBesideFences(t *testing.T) {
	site := buildModuleSite(t, nil)
	page := readFile(t, filepath.Join(site, "public", "posts", "rent", "index.html"))
	for _, want := range []string{
		"The flat costs <span class=\"calcmark-inline\">$1,000.00</span> a month",
		`<span class="calcmark-definition">deposit</span> = <span class="calcmark-variable">rent</span> * 2</code>`,
		`<span class="calcmark-function">avg</span>(`,
		`<span class="calcmark-keyword">napkin</span>`,
		`<span class="calcmark-value">$2,000.00</span>`,
		`<span class="calcmark-value">$12,000.00</span>`, // the second fence used the first
		`class="calcmark-error"`,                         // bad = nope + 1
		`class="language-python"`,                        // the python fence is still python
	} {
		if !strings.Contains(page, want) {
			t.Errorf("built page is missing %q", want)
		}
	}
	if got, want := moduleFences(page), readFile(t, hugoModuleExpected); got != want {
		t.Errorf("fence HTML differs from %s:\n%s", hugoModuleExpected, got)
	}
	// The stylesheet is a Hugo asset, linked once per page.
	links := regexp.MustCompile(`<link rel="stylesheet" href="([^"]*/calcmark\.[^"]*\.css)"`).FindAllStringSubmatch(page, -1)
	if len(links) != 1 {
		t.Fatalf("want one link to the module's stylesheet, got %v", links)
	}
	css := readFile(t, filepath.Join(site, "public", filepath.FromSlash(links[0][1])))
	// On a narrow column (a phone), each result moves under its line
	// instead of off the right edge, where a reader would have to scroll
	// sideways to find it.
	for _, want := range []string{"container-type:inline-size", "@container"} {
		if !strings.Contains(css, want) {
			t.Errorf("module style is missing %q, so results run off narrow screens", want)
		}
	}
	stale := readFile(t, filepath.Join(site, "public", "posts", "stale", "index.html"))
	if strings.Contains(stale, "1,500") || !strings.Contains(stale, "calcmark-no-results") {
		t.Errorf("stale data must not show; got:\n%s", stale)
	}
}

// Hugo looks for an asset in the site before its modules, so a site replaces
// the module's stylesheet with its own file at the same path.
func TestHugoModule_SiteStylesheetReplacesTheModules(t *testing.T) {
	site := buildModuleSite(t, map[string]string{
		"assets/css/calcmark.css": ".calcmark-value{color:teal}",
	})
	files, err := filepath.Glob(filepath.Join(site, "public", "css", "calcmark.*.css"))
	if err != nil || len(files) != 1 {
		t.Fatalf("want one published stylesheet, got %v (%v)", files, err)
	}
	if got := readFile(t, files[0]); strings.TrimSpace(got) != ".calcmark-value{color:teal}" {
		t.Errorf("the site's stylesheet was not used; got:\n%s", got)
	}
}

// Results made by a cm from before it wrote tokens still show, uncolored.
func TestHugoModule_ShowsResultsWithoutTokens(t *testing.T) {
	const post = "---\ntitle: Old\ntags: [home]\n---\n```cm\nrent = $1000\n```\n"
	site := buildModuleSite(t, map[string]string{
		"content/posts/old.md": post,
		"data/calcmark.json": `{"posts/old.md":{"0":{"index":0,"ordinal":0,"line":4,` +
			`"lines":[{"source":"rent = $1000","result":"$1,000.00","variable":"rent"}]}}}`,
		// Its shortcode needs data this site doesn't have.
		"content/posts/rent.md": "---\ntitle: Rent\ntags: [home]\n---\n",
	})
	page := readFile(t, filepath.Join(site, "public", "posts", "old", "index.html"))
	for _, want := range []string{"<code>rent = $1000</code>", `<span class="calcmark-value">$1,000.00</span>`} {
		if !strings.Contains(page, want) {
			t.Errorf("built page is missing %q:\n%s", want, page)
		}
	}
}

// moduleFences returns the page's fences as built, each ending in a newline.
func moduleFences(page string) string {
	var out strings.Builder
	for _, rest := range strings.Split(page, `<div class="calcmark-fence">`)[1:] {
		body, _, _ := strings.Cut(rest, "\n</div>\n</div>")
		out.WriteString(`<div class="calcmark-fence">` + body + "\n</div>\n</div>\n")
	}
	return out.String()
}

const (
	hugoModuleLayouts = "integrations/hugo-calcmark/layouts"
	hugoModuleCSS     = "integrations/hugo-calcmark/assets/css/calcmark.css"
	hugoModuleDocs    = "site/content/docs/hugo.md"
)

// moduleTemplates returns every template in the module, without comments.
func moduleTemplates(t *testing.T) string {
	t.Helper()
	var all strings.Builder
	err := filepath.WalkDir(hugoModuleLayouts, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			all.WriteString(readFile(t, path))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return regexp.MustCompile(`(?s)\{\{- /\*.*?\*/ -?\}\}`).ReplaceAllString(all.String(), "")
}

// A site's stylesheet can only hook into what the docs name, so every class
// and CSS variable the module uses is in the docs' reference tables.
func TestHugoModule_EveryStyleHookIsDocumented(t *testing.T) {
	docs := readFile(t, hugoModuleDocs)
	templates := moduleTemplates(t)
	hooks := map[string]bool{}
	for _, attr := range regexp.MustCompile(`class="([^"]*)"`).FindAllStringSubmatch(templates, -1) {
		for _, class := range regexp.MustCompile(`calcmark-[a-z-]+`).FindAllString(attr[1], -1) {
			hooks[class] = true
		}
	}
	css := readFile(t, hugoModuleCSS)
	for _, name := range regexp.MustCompile(`--calcmark-[a-z-]+`).FindAllString(css, -1) {
		hooks[name] = true
	}
	// Some classes are put together in the template, so read them here too.
	for _, class := range regexp.MustCompile(`\.(calcmark-[a-z-]+)`).FindAllStringSubmatch(css, -1) {
		hooks[class[1]] = true
	}
	if !hooks["calcmark-value"] || !hooks["--calcmark-result-color"] {
		t.Fatalf("expected classes and variables in the templates, found %v", hooks)
	}
	for hook := range hooks {
		if !strings.Contains(docs, "| `"+hook+"` |") {
			t.Errorf("%s has no table row for %s", hugoModuleDocs, hook)
		}
	}
}

// A theme's own rules for tables (borders, stripes, margins) must not reach
// the results, and any class rule in a site's stylesheet must beat the
// module's look. The look therefore has no specificity: every selector is
// inside :where(), except the one that clears a theme's inline-code style.
func TestHugoModule_StyleKeepsThemesOutAndLetsSitesIn(t *testing.T) {
	if regexp.MustCompile(`<(table|tr|td|th)\b`).MatchString(moduleTemplates(t)) {
		t.Error("the module renders a table, so a theme's table borders show around results")
	}
	const codeReset = ".calcmark-fence .calcmark-source code"
	css := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(readFile(t, hugoModuleCSS), "")
	for _, rule := range regexp.MustCompile(`([^{}]+)\{`).FindAllStringSubmatch(css, -1) {
		selector := strings.TrimSpace(rule[1])
		if strings.HasPrefix(selector, "@") || strings.HasPrefix(selector, codeReset) {
			continue
		}
		if !strings.HasPrefix(selector, ":where(") {
			t.Errorf("selector %q outranks a site's own class rules; wrap it in :where()", selector)
		}
	}
}

// Each part of a line the module marks has a look, set by its own variable,
// and mixed from the page's text color so it reads on light and dark pages.
func TestHugoModule_ColorsNamesFunctionsAndKeywords(t *testing.T) {
	css := readFile(t, hugoModuleCSS)
	for _, kind := range []string{"variable", "function", "keyword"} {
		rule := cssRule(t, css, ":where(.calcmark-"+kind+")")
		if !strings.Contains(rule, "color: var(--calcmark-"+kind+"-color, color-mix(in srgb, currentColor") {
			t.Errorf("%s has no color of its own mixed from the page's:%s", kind, rule)
		}
	}
	if rule := cssRule(t, css, ":where(.calcmark-definition)"); !strings.Contains(rule, "var(--calcmark-definition-color,") {
		t.Errorf("a definition has no tint of its own:%s", rule)
	}
}

// cssRule returns the declarations of the first rule with this selector.
func cssRule(t *testing.T, css, selector string) string {
	t.Helper()
	_, rest, found := strings.Cut(css, selector+" {")
	if !found {
		t.Fatalf("%s has no rule for %q", hugoModuleCSS, selector)
	}
	body, _, _ := strings.Cut(rest, "}")
	return body
}

// A result that doesn't fit beside its line moves under it whole. The row
// wraps by the result's content width, which counts a leader's min-width but
// not its flex-basis; without one, "37.5 gal" breaks into two lines instead.
func TestHugoModule_LeaderCountsTowardWrapping(t *testing.T) {
	leader := cssRule(t, readFile(t, hugoModuleCSS), ":where(.calcmark-result)::before")
	if !strings.Contains(leader, "min-width:") {
		t.Errorf("the leader has no min-width, so a value can break mid-way on a phone:%s", leader)
	}
}

// Lines use the site's own code font, like the other code on the page.
func TestHugoModule_KeepsTheSitesCodeFont(t *testing.T) {
	css := readFile(t, hugoModuleCSS)
	for _, selector := range []string{".calcmark-fence .calcmark-source code", ":where(.calcmark-source)"} {
		if rule := cssRule(t, css, selector); regexp.MustCompile(`\bfont(-family)?:`).MatchString(rule) {
			t.Errorf("%s sets the font, so the site's code font is lost:%s", selector, rule)
		}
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
