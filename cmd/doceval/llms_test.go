package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/CalcMark/go-calcmark/v2/format"
	"github.com/CalcMark/go-calcmark/v2/format/display"
	implDoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// Every page llms.txt points at must exist, under the URL it claims.
func TestLLMsTxtLinksExist(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "site", "static", "llms.txt"))
	if err != nil {
		t.Fatal(err)
	}
	entry := regexp.MustCompile(`\(https://calcmark\.org/([^)]*)\):.*Source: (\S+\.md)`)
	matches := entry.FindAllStringSubmatch(string(data), -1)
	if len(matches) < 10 {
		t.Fatalf("expected the docs index, found %d entries", len(matches))
	}
	for _, m := range matches {
		urlPath, source := strings.TrimSuffix(m[1], "/"), m[2]
		if _, err := os.Stat(filepath.Join("..", "..", "site", "content", source)); err != nil {
			t.Errorf("%s: source %s does not exist", urlPath, source)
		}
		want := strings.TrimSuffix(strings.TrimSuffix(source, ".md"), "/_index")
		if urlPath != want {
			t.Errorf("URL path %q does not match source %q", urlPath, source)
		}
	}
}

// The short facts quoted in llms.txt and the Agents page "Rules That Trip
// Agents" table. If the engine changes, this fails and the prose must change
// with it.
func TestQuotedAgentFactsHold(t *testing.T) {
	facts := []struct{ line, want string }{
		{"1 GB in MB", "1,000 MB"},
		{"1 GiB in MiB", "1,024 MiB"},
		{"100 MB/s over 1 day", "8.64 TB"},
		{"8000 Mb", "8,000 Mb"},
		{"1 cup in mL", "240 mL"},
		{"$389/month * 12", "$4,668.00/month"},
		{"$389/month over 1 year", "$4,668.00"},
		{"5024.97", "5,024.97"},
		{"1234567.891", "1.235M"},
		{"1234567.891 as precise", "1,234,567.891"},
		{"-3^2", "-9"},
		{"(-3)^2", "9"},
		{"-(3^2)", "-9"},
		{"1 / 3", "0.3333"},
		{"compound $1000 by 5% over 10", "$1,628.89"},
		{"depreciate $50000 by 15% over 5 to $5000", "$22,185.27"},
		{"$300 / $100", "3"},
		{"3 x 4", "12"},
		{"10% off $200", "$180.00"},
		{"~432000 MB", "~430 GB"},
	}
	df := display.DefaultFormatter()
	for _, f := range facts {
		doc, err := document.NewDocument(f.line + "\n")
		if err != nil {
			t.Fatalf("%s: %v", f.line, err)
		}
		_ = implDoc.NewEvaluator().Evaluate(doc)
		got := ""
		for _, node := range doc.GetBlocks() {
			if cb, ok := node.Block.(*document.CalcBlock); ok {
				for _, stmt := range format.AlignResults(cb) {
					if stmt.Result != nil {
						got = df.Format(stmt.Result)
					}
				}
			}
		}
		if got != f.want {
			t.Errorf("%s = %q, docs say %q", f.line, got, f.want)
		}
	}

	errorsWanted := []string{"x = 20 # note", "$100 + €50", "compound $1000 by 5% over 10 years", "monthly cost = 4", "$100 budget"}
	for _, line := range errorsWanted {
		if problems := checkBlock(Block{Source: line}); len(problems) == 0 {
			t.Errorf("%q should error or fall back to prose, but calculated cleanly", line)
		}
	}
}

// pagesNotForAgents are site pages llms.txt deliberately leaves out: section
// landing pages that only link elsewhere, and pages about the project rather
// than the language.
var pagesNotForAgents = map[string]bool{
	"_index.md":                 true,
	"larky.md":                  true,
	"docs/_index.md":            true,
	"docs/contributing.md":      true,
	"docs/user-guide/_index.md": true,
	"guides/_index.md":          true,
}

// Every docs page, guide and worked example is listed in llms.txt, so a new
// page cannot ship without agents being able to find it.
func TestLLMsTxtListsEveryPage(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "site", "static", "llms.txt"))
	if err != nil {
		t.Fatal(err)
	}
	llms := string(data)
	content := filepath.Join("..", "..", "site", "content")
	err = filepath.WalkDir(content, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		rel, _ := filepath.Rel(content, path)
		rel = filepath.ToSlash(rel)
		if pagesNotForAgents[rel] || strings.HasSuffix(rel, "/full.md") {
			return nil
		}
		if !strings.Contains(llms, "Source: "+rel+"\n") {
			t.Errorf("site/content/%s is not listed in site/static/llms.txt; add it under the section that fits", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(llms, "https://calcmark.org/llms-full.txt") {
		t.Error("llms.txt must point at llms-full.txt")
	}
}

// Every top-level docs page is reachable from the docs sidebar, which lists
// only what hugo.yaml's docs menu names. A page left out is live but nobody
// finds it (docs/plugins.md shipped that way).
func TestEveryDocsPageIsInTheSidebar(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "site", "hugo.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Menus struct {
			Docs []struct {
				URL string `yaml:"url"`
			} `yaml:"docs"`
		} `yaml:"menus"`
	}
	if err := yaml.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	inMenu := map[string]bool{}
	for _, item := range config.Menus.Docs {
		inMenu[item.URL] = true
	}
	pages, err := filepath.Glob(filepath.Join("..", "..", "site", "content", "docs", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range pages {
		name := strings.TrimSuffix(filepath.Base(page), ".md")
		if name == "_index" {
			continue
		}
		if url := "/docs/" + name + "/"; !inMenu[url] {
			t.Errorf("%s is not in the docs menu in site/hugo.yaml (want url: %s)", filepath.Base(page), url)
		}
	}
}
