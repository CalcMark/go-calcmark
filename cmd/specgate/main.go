// Command specgate fails a pull request that changes the CalcMark language
// without a spec the person approved. CI runs it as:
//
//	PR_BODY="$body" GITHUB_TOKEN=... GITHUB_REPOSITORY=CalcMark/go-calcmark \
//	  go run ./cmd/specgate -base origin/main -person dvhthomas
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

func main() {
	base := flag.String("base", "origin/main", "git ref the pull request merges into")
	person := flag.String("person", "dvhthomas", "GitHub login of the person who approves specs")
	flag.Parse()

	out, err := exec.Command("git", "diff", "--name-only", *base+"...HEAD").Output()
	if err != nil {
		fail("git diff against %s: %v", *base, err)
	}
	changed := strings.Fields(string(out))
	body := os.Getenv("PR_BODY")

	var comments []comment
	if issue := linkedIssue(body); issue > 0 && len(languageFiles(changed)) > 0 {
		comments, err = issueComments(os.Getenv("GITHUB_REPOSITORY"), issue, os.Getenv("GITHUB_TOKEN"))
		if err != nil {
			fail("reading the comments on #%d: %v", issue, err)
		}
	}

	ok, message := verdict(changed, body, *person, comments)
	fmt.Println(message)
	if !ok {
		os.Exit(1)
	}
}

// issueComments fetches every comment on one issue, oldest first.
func issueComments(repo string, issue int, token string) ([]comment, error) {
	var all []comment
	for page := 1; ; page++ {
		url := fmt.Sprintf("https://api.github.com/repos/%s/issues/%d/comments?per_page=100&page=%d", repo, issue, page)
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		var batch []struct {
			User struct {
				Login string `json:"login"`
			} `json:"user"`
			Body string `json:"body"`
		}
		err = json.NewDecoder(resp.Body).Decode(&batch)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("GitHub answered %s", resp.Status)
		}
		if err != nil {
			return nil, err
		}
		for _, c := range batch {
			all = append(all, comment{Author: c.User.Login, Body: c.Body})
		}
		if len(batch) < 100 {
			return all, nil
		}
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "specgate: "+format+"\n", args...)
	os.Exit(2)
}
