package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// `cm fences` prints the results of a markdown file's cm fences as JSON, so a
// site generator or editor plugin can show them beside the fences without
// rewriting the file. `--hugo` writes one data file for a Hugo content dir.

type fenceJSON struct {
	Index   int `json:"index"`
	Ordinal int `json:"ordinal"`
	Line    int `json:"line"`
	Lines   []struct {
		Source string `json:"source"`
		Result string `json:"result"`
		Error  string `json:"error"`
	} `json:"lines"`
}

const fencesPost = "# Rent\n\n```cm\nrent = 1000\n```\n\n```go\nx := 1\n```\n\n```cm\ntax = rent * 0.1\n```\n"

func TestFences_PrintsEachFenceWithItsResults(t *testing.T) {
	path := writeTempFile(t, "post.md", fencesPost)
	out, stderr, err := runCMRaw(t, "fences", path)
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	var fences []fenceJSON
	if err := json.Unmarshal([]byte(out), &fences); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if len(fences) != 2 || fences[1].Ordinal != 2 || fences[1].Lines[0].Result != "100" {
		t.Errorf("got %+v", fences)
	}
}

func TestFences_HugoWritesOneDataFileKeyedByPageAndOrdinal(t *testing.T) {
	content := t.TempDir()
	if err := os.MkdirAll(filepath.Join(content, "posts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(content, "posts", "rent.md"), []byte(fencesPost), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(content, "about.md"), []byte("# No calc here\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	site := t.TempDir()
	run := exec.Command(buildCM(t), "fences", "--hugo", content, "-o", "calcmark.json")
	run.Dir = site
	if out, err := run.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	raw, err := os.ReadFile(filepath.Join(site, "calcmark.json"))
	if err != nil {
		t.Fatal(err)
	}
	var data map[string]map[string]fenceJSON
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, raw)
	}
	page, ok := data["posts/rent.md"]
	if !ok || len(data) != 1 {
		t.Fatalf("want only posts/rent.md, got %v", data)
	}
	if page["0"].Lines[0].Result != "1,000" || page["2"].Lines[0].Result != "100" {
		t.Errorf("got %+v", page)
	}
}

// A new Hugo site has no data directory yet; -o makes it.
func TestFences_OutputMakesItsDirectory(t *testing.T) {
	post := writeTempFile(t, "rent.md", fencesPost)
	site := t.TempDir()
	run := exec.Command(buildCM(t), "fences", post, "-o", filepath.Join("data", "calcmark.json"))
	run.Dir = site
	if out, err := run.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(site, "data", "calcmark.json")); err != nil {
		t.Error(err)
	}
}

func TestFences_RejectsOtherFileTypes(t *testing.T) {
	path := writeTempFile(t, "notes.txt", "```cm\na = 1\n```\n")
	if _, _, err := runCMRaw(t, "fences", path); err == nil {
		t.Error("a .txt file should be refused")
	}
}

func TestFences_OutputMustBeJSON(t *testing.T) {
	path := writeTempFile(t, "post.md", fencesPost)
	if _, _, err := runCMRaw(t, "fences", path, "-o", filepath.Join(t.TempDir(), "out.md")); err == nil {
		t.Error("-o with a non-.json file should be refused")
	}
}
