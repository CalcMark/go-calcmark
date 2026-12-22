package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// runCM runs the built binary with stdin and returns stdout, stderr and
// whether it exited zero.
func runCM(t *testing.T, input string, args ...string) (string, string, bool) {
	t.Helper()
	binary := buildCM(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err == nil
}

// --strict turns "this line looks like a calculation but became prose"
// into a failure, so an agent's check can rely on the exit code.
func TestStrict_FailsOnLineThatFellBackToProse(t *testing.T) {
	input := "a = 2\nb = a * 3 # comment\n"
	for _, args := range [][]string{
		{"eval", "--strict", "--format", "json"},
		{"--strict", "--format", "json"},
	} {
		stdout, stderr, ok := runCM(t, input, args...)
		if ok {
			t.Fatalf("%v: expected non-zero exit with --strict", args)
		}
		if !json.Valid([]byte(stdout)) {
			t.Errorf("%v: stdout should still be valid JSON, got %q", args, stdout)
		}
		if !strings.Contains(stderr, "not calculated") {
			t.Errorf("%v: stderr should explain the failure, got %q", args, stderr)
		}
	}
}

func TestStrict_PassesCleanDocument(t *testing.T) {
	_, stderr, ok := runCM(t, "# Budget\n\nRent this month:\n\nrent = $1500\n", "eval", "--strict")
	if !ok {
		t.Fatalf("clean document should pass --strict, stderr: %q", stderr)
	}
}

// Without --strict the same document still exits zero: the flag is opt-in.
func TestStrict_OffByDefault(t *testing.T) {
	_, _, ok := runCM(t, "a = 2\nb = a * 3 # comment\n", "eval")
	if !ok {
		t.Fatal("prose fallback must not fail without --strict")
	}
}

// Code samples in other languages are not CalcMark, so they carry no
// warnings in JSON and never fail --strict (go-calcmark#254 S1).
func TestStrictIgnoresCodeInOtherLanguages(t *testing.T) {
	const doc = "# Sample\n\n```go\nx = 5 thanks for this\nmy-var = 5\n```\n"
	stdout, stderr, ok := runCM(t, doc, "eval", "--strict", "--format", "json")
	if !ok {
		t.Fatalf("a code sample must not fail --strict, stderr: %q", stderr)
	}
	if strings.Contains(stdout, `"diagnostics"`) {
		t.Errorf("a code sample has diagnostics:\n%s", stdout)
	}
}
