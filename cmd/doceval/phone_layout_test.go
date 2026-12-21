package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// calcmark.org docs pages must fit a phone screen. On a 390px phone, 14 docs
// pages were up to 824px wide: the docs column grew to fit its widest code
// block or table. These are the CSS rules that keep every page inside the
// screen; each was checked by rendering every page at 320–1280px.
func TestDocsPagesFitAPhoneScreen(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "site", "assets", "css", "components.css"))
	if err != nil {
		t.Fatal(err)
	}
	css := string(data)
	phone := mediaBlocks(t, css, "(max-width: 768px)")

	cases := []struct {
		why, where, selector, decl string
	}{
		{"the docs column must not grow to fit its widest child", css, ".docs-content", "min-width: 0"},
		{"long inline commands must wrap", css, ".docs-content :not(pre) > code", "overflow-wrap: anywhere"},
		{"the install command must not be wider than the screen", css, ".install-cmd", "max-width: 100%"},
		{"wide tables must scroll inside the page on a phone", phone, ".docs-content table", "overflow-x: auto"},
		{"home page cards must not grow to fit a wide snippet on a phone", phone, ".feature-grid", "grid-template-columns: minmax(0, 1fr)"},
	}
	for _, c := range cases {
		body, ok := ruleBody(c.where, c.selector)
		if !ok {
			t.Errorf("%s: no %q rule", c.why, c.selector)
			continue
		}
		if !strings.Contains(body, c.decl) {
			t.Errorf("%s: %q needs %q", c.why, c.selector, c.decl)
		}
	}
}

// mediaBlocks returns the bodies of every @media block for query, joined.
func mediaBlocks(t *testing.T, css, query string) string {
	t.Helper()
	opening := "@media " + query + " {"
	var blocks []string
	for rest := css; ; {
		start := strings.Index(rest, opening)
		if start < 0 {
			break
		}
		body, n := blockAt(rest[start:])
		blocks = append(blocks, body)
		rest = rest[start+n:]
	}
	if len(blocks) == 0 {
		t.Fatalf("no @media %s block", query)
	}
	return strings.Join(blocks, "\n")
}

// blockAt returns the {...} block that s opens and its length in s.
func blockAt(s string) (string, int) {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[:i+1], i + 1
			}
		}
	}
	return s, len(s)
}

// ruleBody returns the declarations of the first rule whose selector is
// exactly selector.
func ruleBody(css, selector string) (string, bool) {
	re := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(selector) + `\s*\{([^}]*)\}`)
	m := re.FindStringSubmatch(css)
	if m == nil {
		return "", false
	}
	return m[1], true
}
