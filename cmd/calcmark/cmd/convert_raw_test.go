package cmd

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// `cm convert --raw` writes live CalcMark source in the target's mode instead
// of rendered output: .cm → .md wraps calc lines in fences, .md → .cm unwraps
// them. Answers are never baked into either source file.

func runCMRaw(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	cmd := exec.Command(buildCM(t), args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func writeTempFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConvertRaw_FreeformToEmbeddedMarkdown(t *testing.T) {
	path := writeTempFile(t, "doc.cm", "# Plan\n\nprice = 100\ntax = price * 0.1\n")
	out, stderr, err := runCMRaw(t, "convert", path, "--to=md", "--raw")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	want := "# Plan\n\n```cm\nprice = 100\ntax = price * 0.1\n```\n"
	if out != want {
		t.Errorf("got\n%q\nwant\n%q", out, want)
	}
}

func TestConvertRaw_EmbeddedMarkdownToFreeform(t *testing.T) {
	path := writeTempFile(t, "doc.md", "# Plan\n\n```cm\nprice = 100\n```\n\n```python\nx = 1\n```\n")
	out, stderr, err := runCMRaw(t, "convert", path, "--embedded", "--to=cm", "--raw")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	want := "# Plan\n\nprice = 100\n\n```python\nx = 1\n```\n"
	if out != want {
		t.Errorf("got\n%q\nwant\n%q", out, want)
	}
}

func TestConvertRaw_KeepFences(t *testing.T) {
	src := "```cm\nprice = 100\n```\n"
	path := writeTempFile(t, "doc.md", src)
	out, stderr, err := runCMRaw(t, "convert", path, "--embedded", "--to=cm", "--raw", "--keep-fences")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if out != src {
		t.Errorf("got %q, want unchanged", out)
	}
}

func TestConvertRaw_ReportsProtectedProseOnStderr(t *testing.T) {
	path := writeTempFile(t, "doc.md", "Intro.\n\n2 + 2\n")
	out, stderr, err := runCMRaw(t, "convert", path, "--embedded", "--to=cm", "--raw")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if !strings.Contains(out, "```text\n2 + 2\n```") {
		t.Errorf("prose not protected: %q", out)
	}
	if !strings.Contains(stderr, "line 3") {
		t.Errorf("stderr = %q, want it to name line 3", stderr)
	}
}

func TestConvertRaw_RejectsRenderedFormats(t *testing.T) {
	path := writeTempFile(t, "doc.cm", "a = 1\n")
	_, stderr, err := runCMRaw(t, "convert", path, "--to=html", "--raw")
	if err == nil || !strings.Contains(stderr, "--raw") {
		t.Errorf("err = %v, stderr = %q; want a --raw error", err, stderr)
	}
}

func TestConvertRaw_KeepFencesNeedsRawFreeformOutput(t *testing.T) {
	path := writeTempFile(t, "doc.cm", "a = 1\n")
	_, stderr, err := runCMRaw(t, "convert", path, "--to=md", "--keep-fences")
	if err == nil || !strings.Contains(stderr, "--keep-fences") {
		t.Errorf("err = %v, stderr = %q; want a --keep-fences error", err, stderr)
	}
}
