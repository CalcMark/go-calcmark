// Command docsgate fails a pull request that changes CalcMark's behaviour
// without changing its docs. CI runs it as:
//
//	PR_BODY="$body" go run ./cmd/docsgate -base origin/main
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	base := flag.String("base", "origin/main", "git ref the pull request merges into")
	flag.Parse()

	out, err := exec.Command("git", "diff", "--name-only", *base+"...HEAD").Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "docsgate: git diff against %s: %v\n", *base, err)
		os.Exit(2)
	}
	changed := strings.Fields(string(out))

	ok, message := verdict(changed, os.Getenv("PR_BODY"))
	fmt.Println(message)
	if !ok {
		os.Exit(1)
	}
}
