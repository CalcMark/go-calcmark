package cmd

import (
	"fmt"
	"io"

	"github.com/CalcMark/go-calcmark/v2/impl/embedded"
)

// warnIslandFences writes one line to w for every island fence in an
// embedded source: a cm fence with its own frontmatter. They still
// evaluate on their own when converted, but are being retired.
func warnIslandFences(w io.Writer, source string) {
	for _, line := range embedded.IslandFences(source) {
		fmt.Fprintf(w, "warning: line %d: settings inside a fence are going away; move them to the frontmatter at the top of the document\n", line)
	}
}
