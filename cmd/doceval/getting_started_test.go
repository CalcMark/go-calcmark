package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Getting Started is also the first Help page in the web app, so a reader
// there must meet the web app before any install steps (WP-D.6). Homebrew
// and the other install steps live under "Command line".
func TestGettingStartedLeadsWithWebApp(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "site", "content", "docs", "getting-started.md"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(data)
	headings := regexp.MustCompile(`(?m)^## (.+)$`).FindAllStringSubmatchIndex(src, -1)
	if len(headings) == 0 {
		t.Fatal("no ## headings")
	}
	first := src[headings[0][2]:headings[0][3]]
	if !strings.Contains(strings.ToLower(first), "browser") {
		t.Errorf("first section is %q; want the web app (in your browser) first", first)
	}
	firstBody := src[headings[0][1]:]
	if len(headings) > 1 {
		firstBody = src[headings[0][1]:headings[1][0]]
	}
	if !strings.Contains(firstBody, "https://calcmark.app") {
		t.Error("first section does not link https://calcmark.app")
	}

	cli := strings.Index(strings.ToLower(src), "\n## command line")
	if cli < 0 {
		t.Fatal(`no "## Command line" section`)
	}
	if brew := strings.Index(src, "brew install"); brew >= 0 && brew < cli {
		t.Error("Homebrew install appears before the Command line section")
	}
}
