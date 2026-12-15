package cmd

import (
	"bytes"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// decodeFragmentText undoes the link encoding the way the web app does
// (decodeURIComponent, where "+" stays "+").
func decodeFragmentText(t *testing.T, link string) (text, title string) {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil {
		t.Fatalf("parse %q: %v", link, err)
	}
	for pair := range strings.SplitSeq(u.EscapedFragment(), "&") {
		key, raw, _ := strings.Cut(pair, "=")
		val, err := url.PathUnescape(raw)
		if err != nil {
			t.Fatalf("unescape %q: %v", raw, err)
		}
		switch key {
		case "text":
			text = val
		case "title":
			title = val
		}
	}
	return text, title
}

func TestOpenLinkRoundTripsEveryCharacter(t *testing.T) {
	source := "# Budget & plan\nrent = $1,200 + 5%\nnote = \"a=b\" #tag €12 × 3\n"
	link, err := openLink("https://calcmark.app", source, "Q3 plan & more")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(link, "https://calcmark.app/new#text=") {
		t.Fatalf("link = %q, want the /new#text= form", link)
	}
	text, title := decodeFragmentText(t, link)
	if text != source {
		t.Errorf("text = %q, want %q", text, source)
	}
	if title != "Q3 plan & more" {
		t.Errorf("title = %q, want %q", title, "Q3 plan & more")
	}
}

// The web app decodes with decodeURIComponent, so "+" must be escaped
// and spaces must be %20, never "+".
func TestOpenLinkEscapesPlusAndSpace(t *testing.T) {
	link, err := openLink("https://calcmark.app/", "a + b", "")
	if err != nil {
		t.Fatal(err)
	}
	if want := "https://calcmark.app/new#text=a%20%2B%20b"; link != want {
		t.Errorf("link = %q, want %q", link, want)
	}
}

func TestOpenLinkRejectsBinaryAndOversizeText(t *testing.T) {
	if _, err := openLink("https://calcmark.app", "a\x00b", ""); err == nil {
		t.Error("binary text: want an error")
	}
	big := strings.Repeat("€", maxOpenLinkChars/9+1) // each € escapes to 9 characters
	if _, err := openLink("https://calcmark.app", big, ""); err == nil || !strings.Contains(err.Error(), "Import") {
		t.Errorf("oversize text: err = %v, want one that points at Import", err)
	}
}

func TestOpenLinkRejectsAnAppURLThatIsNotHTTP(t *testing.T) {
	for _, base := range []string{"", "calcmark.app", "javascript:alert(1)", "file:///tmp"} {
		if _, err := openLink(base, "a = 1", ""); err == nil {
			t.Errorf("base %q: want an error", base)
		}
	}
}

func TestBrowserCommandPerOS(t *testing.T) {
	cases := map[string][]string{
		"darwin":  {"open", "https://x"},
		"linux":   {"xdg-open", "https://x"},
		"windows": {"rundll32", "url.dll,FileProtocolHandler", "https://x"},
	}
	for goos, want := range cases {
		name, args := browserCommand(goos, "https://x")
		got := append([]string{name}, args...)
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("%s: got %v, want %v", goos, got, want)
		}
	}
}

func TestCmOpenPrintsTheLinkForAFile(t *testing.T) {
	binary := buildCM(t)
	path := filepath.Join(t.TempDir(), "budget.cm")
	if err := os.WriteFile(path, []byte("rent = $1,200\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(binary, "open", "--print", path)
	cmd.Env = append(os.Environ(), "CALCMARK_APP_URL=http://localhost:8080")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("cm open --print: %v\nstderr: %s", err, stderr.String())
	}

	link := strings.TrimSpace(stdout.String())
	if !strings.HasPrefix(link, "http://localhost:8080/new#text=") {
		t.Fatalf("link = %q, want CALCMARK_APP_URL's /new#text= link", link)
	}
	if text, _ := decodeFragmentText(t, link); text != "rent = $1,200\n" {
		t.Errorf("text = %q", text)
	}
}

func TestCmOpenReadsStdin(t *testing.T) {
	binary := buildCM(t)

	cmd := exec.Command(binary, "open", "--print", "--title", "Piped", "-")
	cmd.Stdin = strings.NewReader("a = 1\n")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("cm open - : %v\nstderr: %s", err, stderr.String())
	}

	link := strings.TrimSpace(stdout.String())
	if !strings.HasPrefix(link, "https://calcmark.app/new#text=") {
		t.Fatalf("link = %q, want the calcmark.app default", link)
	}
	text, title := decodeFragmentText(t, link)
	if text != "a = 1\n" || title != "Piped" {
		t.Errorf("text, title = %q, %q", text, title)
	}
}
