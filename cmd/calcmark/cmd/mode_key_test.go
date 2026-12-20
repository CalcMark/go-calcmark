package cmd

import (
	"strings"
	"testing"
)

// A .cm whose frontmatter declares calcmark.mode: embedded reads only its
// cm fences: a bare line that parses as calc is prose there.
const embeddedModeCM = "---\ncalcmark:\n  mode: embedded\n---\n# Budget\n\nrent = 40 * 25\n\n```cm\na = 2\nb = a * 3\n```\n"

func TestEval_HonoursEmbeddedModeKey(t *testing.T) {
	path := writeTempFile(t, "doc.cm", embeddedModeCM)
	out, stderr, err := runCMRaw(t, "eval", path)
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if strings.Contains(out, "1000") || strings.Contains(out, "1,000") {
		t.Errorf("rent = 40 * 25 was evaluated:\n%s", out)
	}
	if !strings.Contains(out, "6") {
		t.Errorf("fence result missing:\n%s", out)
	}
}

// Island fences still work for one release, but every reader says they are
// going away and where their settings belong.
func TestConvert_WarnsOnIslandFences(t *testing.T) {
	path := writeTempFile(t, "doc.md", "# Trip\n\n```cm\n---\nscale: 2\n---\nb = 5\n```\n")
	_, stderr, err := runCMRaw(t, "convert", path, "--embedded")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if !strings.Contains(stderr, "line 3") || !strings.Contains(stderr, "top") {
		t.Errorf("stderr = %q, want an island warning for line 3", stderr)
	}
}

func TestEval_WarnsOnIslandFencesInEmbeddedMode(t *testing.T) {
	path := writeTempFile(t, "doc.cm", "---\ncalcmark:\n  mode: embedded\n---\n```cm\n---\nscale: 2\n---\nb = 5\n```\n")
	_, stderr, _ := runCMRaw(t, "eval", path)
	if !strings.Contains(stderr, "line 5") {
		t.Errorf("stderr = %q, want an island warning for line 5", stderr)
	}
}
