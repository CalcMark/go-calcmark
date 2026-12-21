package main

import (
	"path"
	"regexp"
	"strconv"
	"strings"
)

// languageDirs hold the language itself: its syntax and meaning (spec/), the
// engine that computes results (impl/) and how results are written out
// (format/). The language server and the cm CLI are tools around it.
var languageDirs = []string{"spec/", "impl/", "format/"}

// specLink is the PR-body line naming the issue whose spec the person
// approved: "Spec: #42", "Spec: OWNER/REPO#42" or the issue's URL.
var specLink = regexp.MustCompile(`(?im)^\s*spec:\s*(?:https://github\.com/[\w.-]+/[\w.-]+/issues/|[\w.-]+/[\w.-]+#|#)(\d+)\s*$`)

// optOut is the PR-body line that says why a language change needs no spec.
// It must give a reason after the colon.
var optOut = regexp.MustCompile(`(?im)^\s*no spec needed:\s*\S`)

// comment is one issue comment: who wrote it and what it says.
type comment struct {
	Author string
	Body   string
}

// changesLanguage reports whether a changed file is part of the language.
// Tests and test data are not.
func changesLanguage(file string) bool {
	if !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") || strings.Contains(file, "/testdata/") {
		return false
	}
	if path.Dir(file) == "." {
		return true // the root calcmark package is the public Go API
	}
	for _, dir := range languageDirs {
		if strings.HasPrefix(file, dir) {
			return true
		}
	}
	return false
}

// languageFiles are the changed files that are part of the language.
func languageFiles(changed []string) []string {
	var files []string
	for _, f := range changed {
		if changesLanguage(f) {
			files = append(files, f)
		}
	}
	return files
}

// linkedIssue is the issue number the PR body's "Spec:" line names, or 0.
func linkedIssue(body string) int {
	m := specLink.FindStringSubmatch(body)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// approved reports whether the person's latest /approve or /revise is
// /approve. A command counts when it opens a line of the comment, so a note
// followed by /approve on its own line approves, while "I will /approve
// later" does not. Within one comment the last command wins.
func approved(person string, comments []comment) bool {
	ok := false
	for _, c := range comments {
		if !strings.EqualFold(c.Author, person) {
			continue
		}
		for line := range strings.SplitSeq(c.Body, "\n") {
			line = strings.TrimSpace(line)
			switch {
			case strings.HasPrefix(line, "/approve"):
				ok = true
			case strings.HasPrefix(line, "/revise"):
				ok = false
			}
		}
	}
	return ok
}

// verdict decides whether a pull request may merge. A PR that changes the
// language must name, on a "Spec: #<issue>" line, an issue whose spec the
// person approved with an /approve comment, or say why it needs no spec
// with a "No spec needed: <reason>" line. comments are the linked issue's,
// oldest first. The message says what to do.
func verdict(changed []string, body, person string, comments []comment) (ok bool, message string) {
	files := languageFiles(changed)
	if len(files) == 0 {
		return true, "no language change"
	}
	if optOut.MatchString(body) {
		return true, "PR body says no spec is needed"
	}
	issue := linkedIssue(body)
	if issue > 0 && approved(person, comments) {
		return true, "spec approved on #" + strconv.Itoa(issue)
	}
	why := "This PR changes the language but names no spec:"
	if issue > 0 {
		why = "This PR changes the language, but " + person + " has not approved the spec on #" + strconv.Itoa(issue) + " (their latest /approve or /revise comment there must be /approve):"
	}
	return false, why + "\n  " + strings.Join(files, "\n  ") + `

A change to syntax, results or frontmatter needs a spec the person approved
first: an issue with the behaviour, exact examples and how each is proven,
approved with an /approve comment. Name it on its own line in the PR body:

  Spec: #<issue>

If no result, syntax, diagnostic or frontmatter changes (a refactor, a
speed-up), say so instead:

  No spec needed: <why>
`
}
