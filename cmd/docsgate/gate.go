package main

import (
	"path"
	"regexp"
	"strings"
)

// behaviourDirs hold code whose changes users can see: the language, the
// engine, result formatting, the language server and the cm CLI.
var behaviourDirs = []string{"spec/", "impl/", "format/", "lsp/", "cmd/calcmark/"}

// docsDirs hold the published docs: calcmark.org pages, llms.txt and
// llms-full.txt.
var docsDirs = []string{"site/content/", "site/static/"}

// optOut is the PR-body line that says why a behaviour change needs no docs.
// It must give a reason after the colon.
var optOut = regexp.MustCompile(`(?im)^\s*no docs needed:\s*\S`)

// changesBehaviour reports whether a changed file is code users can see.
// Tests and test data are not.
func changesBehaviour(file string) bool {
	if !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") || strings.Contains(file, "/testdata/") {
		return false
	}
	if path.Dir(file) == "." {
		return true // the root calcmark package is the public Go API
	}
	for _, dir := range behaviourDirs {
		if strings.HasPrefix(file, dir) {
			return true
		}
	}
	return false
}

// changesDocs reports whether a changed file is published documentation.
func changesDocs(file string) bool {
	for _, dir := range docsDirs {
		if strings.HasPrefix(file, dir) {
			return true
		}
	}
	return false
}

// verdict decides whether a pull request may merge. A PR that changes
// behaviour must also change the docs, or say in its body why it needs none
// with a "No docs needed: <reason>" line. The message says what to do.
func verdict(changed []string, prBody string) (ok bool, message string) {
	var code []string
	for _, f := range changed {
		if changesDocs(f) {
			return true, "docs updated"
		}
		if changesBehaviour(f) {
			code = append(code, f)
		}
	}
	if len(code) == 0 {
		return true, "no behaviour change"
	}
	if optOut.MatchString(prBody) {
		return true, "PR body says no docs are needed"
	}
	return false, "This PR changes code users can see but no docs:\n  " + strings.Join(code, "\n  ") + `

Update calcmark.org in the same PR: a page under site/content/ with a runnable
` + "```calcmark" + ` example, llms.txt when agents need a new rule, and
` + "`go run ./cmd/docgen`" + ` when the feature registry changed. If nothing a user can
see changed (a refactor, a performance fix), add a line to the PR body:

  No docs needed: <why>
`
}
