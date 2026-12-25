package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// These tests run the built binary the way a script or an agent does:
// arguments and stdin in, stdout, stderr and an exit code out.

const trip = `---
calcmark:
  globals:
    fee: $25
---
# Trip

nights = 3
rate = $120
total = nights * rate + @fee
`

// inDir writes files into a new directory and returns a function naming them.
func inDir(t *testing.T, files map[string]string) func(name string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return func(name string) string { return filepath.Join(dir, name) }
}

func decode[T any](t *testing.T, out string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	return v
}

func TestEval_SetTriesAValueWithoutChangingTheFile(t *testing.T) {
	path := inDir(t, map[string]string{"trip.cm": trip})
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"as written", nil, "$385.00"},
		{"a variable", []string{"--set", "nights=6"}, "$745.00"},
		{"a global", []string{"--set", "fee=$0"}, "$360.00"},
		{"a global with its sign", []string{"--set", "@fee=$0"}, "$360.00"},
		{"several", []string{"--set", "nights=1", "--set", "rate = $100"}, "$125.00"},
		{"an expression", []string{"--set", "nights=2 + 2"}, "$505.00"},
		{"a calculated line", []string{"--set", "total=$1"}, "$1.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"eval", path("trip.cm"), "--get", "total"}, tc.args...)
			out, stderr, ok := runCM(t, "", args...)
			if !ok || out != tc.want+"\n" {
				t.Errorf("got %q (ok=%v), want %q\nstderr: %s", out, ok, tc.want, stderr)
			}
		})
	}
	after, _ := os.ReadFile(path("trip.cm"))
	if string(after) != trip {
		t.Error("--set changed the file")
	}
}

func TestEval_SetRefusesWhatItCannotDo(t *testing.T) {
	for _, tc := range []struct{ set, want string }{
		{"nigths=6", `did you mean "nights"?`},
		{"nights", "name=value"},
		{"nights=", "name=value"},
		{"nights=1\nrate = $1", "one line"},
	} {
		_, stderr, ok := runCM(t, trip, "eval", "--set", tc.set)
		if ok || !strings.Contains(stderr, tc.want) {
			t.Errorf("--set %q: ok=%v, stderr %q should contain %q", tc.set, ok, stderr, tc.want)
		}
	}
}

func TestEval_GetPrintsOnlyTheAnswersAskedFor(t *testing.T) {
	out, stderr, ok := runCM(t, trip, "eval", "--get", "total", "--get", "nights", "--get", "@fee")
	if !ok || out != "$385.00\n3\n$25.00\n" {
		t.Errorf("got %q (ok=%v), stderr %q", out, ok, stderr)
	}

	out, _, ok = runCM(t, trip, "eval", "--get", "total", "--format", "json")
	got := decode[map[string]struct {
		Value   string  `json:"value"`
		Type    string  `json:"type"`
		Numeric float64 `json:"numeric_value"`
		Unit    string  `json:"unit"`
	}](t, out)
	if total := got["total"]; !ok || total.Numeric != 385 || total.Type != "currency" || total.Unit != "USD" || total.Value != "$385.00" {
		t.Errorf("got %+v (ok=%v)", got, ok)
	}
}

func TestEval_GetSaysWhyThereIsNoAnswer(t *testing.T) {
	_, stderr, ok := runCM(t, trip, "eval", "--get", "totl")
	if ok || !strings.Contains(stderr, `did you mean "total"?`) {
		t.Errorf("unknown name: ok=%v, stderr %q", ok, stderr)
	}
	doc := "a = 2\nbad = a + missing\n"
	_, stderr, ok = runCM(t, doc, "eval", "--get", "bad")
	if ok || !strings.Contains(stderr, "missing") {
		t.Errorf("failed line: ok=%v, stderr %q", ok, stderr)
	}
	// An answer that doesn't depend on the broken line is still an answer.
	out, stderr, ok := runCM(t, doc, "eval", "--get", "a")
	if !ok || out != "2\n" || !strings.Contains(stderr, "cm check") {
		t.Errorf("unrelated error: ok=%v, out %q, stderr %q", ok, out, stderr)
	}
}

func TestEval_ReadsMarkdownFences(t *testing.T) {
	path := inDir(t, map[string]string{
		"notes.md": "# Notes\n\nx = 9 is prose here\n\n```cm\nnights = 3\ntotal = nights * 2\n```\n",
	})
	out, stderr, ok := runCM(t, "", "eval", path("notes.md"), "--set", "nights=5", "--get", "total")
	if !ok || out != "10\n" {
		t.Errorf("got %q (ok=%v), stderr %q", out, ok, stderr)
	}
}

func TestEval_NamesSitBesideValues(t *testing.T) {
	out, stderr, ok := runCM(t, "nights = 3\nrate = $120\nnights * rate\nx = nope\n", "eval", "--names")
	if ok {
		t.Error("a failing line still fails the command")
	}
	for _, want := range []string{"nights         3\n", "rate           $120.00\n", "nights * rate  $360.00\n", "x              undefined variable"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s\n%s", want, out, stderr)
		}
	}
	// Piped output keeps the bare values scripts already read.
	if out, _, _ := runCM(t, "nights = 3\nrate = $120\n", "eval"); out != "3\n$120.00\n" {
		t.Errorf("piped output changed: %q", out)
	}
}

func TestCheck_ReportsEachProblemWhereItIs(t *testing.T) {
	path := inDir(t, map[string]string{
		"good.cm":  trip,
		"bad.cm":   "# Title\n\na = 2\nb = a + nope\n",
		"warn.cm":  "a = 2\nb = a * 3 # comment\n",
		"front.cm": "---\ncalcmark:\n  scale: lots\n---\na = 1\n",
		"notes.md": "# Notes\n\n```cm\nz = nope2\n```\n",
	})

	out, stderr, ok := runCM(t, "", "check", path("good.cm"))
	if !ok || out != "" || !strings.Contains(stderr, "1 file checked, no problems") {
		t.Errorf("clean file: ok=%v out=%q stderr=%q", ok, out, stderr)
	}

	out, stderr, ok = runCM(t, "", "check", path("good.cm"), path("bad.cm"), path("notes.md"), path("front.cm"))
	if ok {
		t.Error("errors should exit non-zero")
	}
	for _, want := range []string{path("bad.cm") + ":4:9: error: undefined variable", path("notes.md") + ":4:", path("front.cm") + ":3:", "[undefined_variable]"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if !strings.Contains(stderr, "4 files checked: 3 errors") {
		t.Errorf("summary: %q", stderr)
	}

	if _, _, ok := runCM(t, "", "check", path("warn.cm")); !ok {
		t.Error("a warning alone passes")
	}
	if _, _, ok := runCM(t, "", "check", "--strict", path("warn.cm")); ok {
		t.Error("--strict fails on a warning")
	}
}

func TestCheck_JSONAndStdin(t *testing.T) {
	type report struct {
		Files []struct {
			File        string `json:"file"`
			OK          bool   `json:"ok"`
			Diagnostics []struct {
				Line     int    `json:"line"`
				Column   int    `json:"column"`
				Severity string `json:"severity"`
				Code     string `json:"code"`
				Message  string `json:"message"`
				Fix      string `json:"fix"`
			} `json:"diagnostics"`
		} `json:"files"`
		Errors   int `json:"errors"`
		Warnings int `json:"warnings"`
	}
	out, _, ok := runCM(t, "nights = 2\ntotal = night * 3\n", "check", "--format", "json", "-")
	got := decode[report](t, out)
	if ok || got.Errors != 1 || len(got.Files) != 1 || got.Files[0].OK || got.Files[0].File != "-" {
		t.Fatalf("ok=%v %+v", ok, got)
	}
	d := got.Files[0].Diagnostics[0]
	if d.Line != 2 || d.Column != 9 || d.Severity != "error" || d.Code != "undefined_variable" || d.Fix != "nights" {
		t.Errorf("got %+v", d)
	}
	out, _, ok = runCM(t, "", "check", "--format", "json", "no-such-file.cm")
	if ok || !strings.Contains(out, "no-such-file.cm") || !json.Valid([]byte(out)) {
		t.Errorf("a missing file is reported in JSON: ok=%v %s", ok, out)
	}
}

func TestFmt_SpacesCalculationsAndNothingElse(t *testing.T) {
	const messy = "# Budget  \n\nSome  prose = here, really.\n\na=1+2\nb  =  max( a,3 )*2   \nc = -a\nspeed = 100 MB/s\nd = Jan 3, 2026 +2 weeks\né=1/3\n"
	const tidy = "# Budget  \n\nSome  prose = here, really.\n\na = 1 + 2\nb = max(a, 3) * 2\nc = -a\nspeed = 100 MB/s\nd = Jan 3, 2026 + 2 weeks\né = 1/3\n"
	out, stderr, ok := runCM(t, messy, "fmt")
	if !ok || out != tidy {
		t.Errorf("ok=%v stderr=%q\ngot:\n%q\nwant:\n%q", ok, stderr, out, tidy)
	}
	if again, _, _ := runCM(t, tidy, "fmt"); again != tidy {
		t.Errorf("formatting twice changes it again:\n%s", again)
	}
}

func TestFmt_WriteAndCheckFiles(t *testing.T) {
	path := inDir(t, map[string]string{"a.cm": "a=1\n", "b.cm": "b = 1\n", "c.md": "x=1\n\n```cm\nc=1\n```\n"})
	out, _, ok := runCM(t, "", "fmt", "--check", path("a.cm"), path("b.cm"), path("c.md"))
	if ok || out != path("a.cm")+"\n"+path("c.md")+"\n" {
		t.Errorf("--check lists files to format and fails: ok=%v out=%q", ok, out)
	}
	if _, stderr, ok := runCM(t, "", "fmt", "-w", path("a.cm"), path("b.cm"), path("c.md")); !ok {
		t.Fatal(stderr)
	}
	for name, want := range map[string]string{"a.cm": "a = 1\n", "b.cm": "b = 1\n", "c.md": "x=1\n\n```cm\nc = 1\n```\n"} {
		if got, _ := os.ReadFile(path(name)); string(got) != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	if _, stderr, ok := runCM(t, "", "fmt", path("a.cm"), path("b.cm")); ok || !strings.Contains(stderr, "-w") {
		t.Errorf("several files need -w or --check: ok=%v %q", ok, stderr)
	}
}

func TestHelp_JSON(t *testing.T) {
	type entry struct {
		Name, Syntax, Description, Example string
	}
	type reference struct {
		Functions   []entry
		Constants   []struct{ Name, Symbol, Quantity string }
		Frontmatter []struct {
			Name, Type, Description string
		}
	}
	for topic, count := range map[string]func(reference) int{
		"functions":   func(r reference) int { return len(r.Functions) },
		"constants":   func(r reference) int { return len(r.Constants) },
		"frontmatter": func(r reference) int { return len(r.Frontmatter) },
	} {
		for _, args := range [][]string{{"help", topic, "--format", "json"}, {"help", "--" + topic, "--format", "json"}, {"help", "--all", "--format", "json"}} {
			out, stderr, ok := runCM(t, "", args...)
			if !ok || count(decode[reference](t, out)) < 5 {
				t.Errorf("%v: ok=%v stderr=%q out=%.200s", args, ok, stderr, out)
			}
		}
	}
	out, _, _ := runCM(t, "", "help", "functions", "--format", "json")
	for _, f := range decode[reference](t, out).Functions {
		if f.Syntax == "" || f.Description == "" || f.Example == "" {
			t.Errorf("%s: incomplete %+v", f.Name, f)
		}
	}
}

func TestHelp_FrontmatterCoversEveryKey(t *testing.T) {
	out, _, _ := runCM(t, "", "help", "frontmatter")
	for _, key := range document.Registry {
		if !strings.Contains(out, "\n"+key.Name+"\n") {
			t.Errorf("cm help frontmatter leaves out %q", key.Name)
		}
	}
}

func TestVersion_JSON(t *testing.T) {
	out, _, ok := runCM(t, "", "version", "--format", "json")
	if got := decode[map[string]string](t, out); !ok || got["version"] == "" {
		t.Errorf("ok=%v got %v", ok, got)
	}
}

func TestUnknownCommandSuggestsTheRightOne(t *testing.T) {
	for _, args := range [][]string{{"evla", "ok.cm"}, {"evla"}} {
		_, stderr, ok := runCM(t, "", args...)
		if ok || !strings.Contains(stderr, `unknown command "evla"`) || !strings.Contains(stderr, "eval") {
			t.Errorf("%v: ok=%v stderr=%q", args, ok, stderr)
		}
	}
	_, stderr, ok := runCM(t, "", "a.cm", "b.cm")
	if ok || !strings.Contains(stderr, "one file at a time") {
		t.Errorf("two files: ok=%v stderr=%q", ok, stderr)
	}
}

func TestEditorWithoutATerminalPointsToEval(t *testing.T) {
	path := inDir(t, map[string]string{"trip.cm": trip})
	_, stderr, ok := runCM(t, "", path("trip.cm"))
	if ok || !strings.Contains(stderr, "cm eval "+path("trip.cm")) {
		t.Errorf("ok=%v stderr=%q", ok, stderr)
	}
}
