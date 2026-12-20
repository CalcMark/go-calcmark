package calcmark

import (
	"strings"
	"testing"
)

// A .cm whose frontmatter says calcmark.mode: embedded reads only its cm
// fences, whatever pipeline the caller picked.
const embeddedModeSource = "---\ncalcmark:\n  mode: embedded\n---\n# Budget\n\nrent = 40 * 25\n\n```cm\na = 2\nb = a * 3\n```\n\nTotal is {{ b }}.\n"

func TestConvert_HonoursEmbeddedModeKey(t *testing.T) {
	for _, format := range []string{"text", "json", "md", "html"} {
		t.Run(format, func(t *testing.T) {
			out, err := Convert(embeddedModeSource, Options{Format: format})
			if err != nil {
				t.Fatalf("Convert: %v", err)
			}
			if strings.Contains(out, "1000") || strings.Contains(out, "1,000") {
				t.Errorf("rent = 40 * 25 was evaluated as calc:\n%s", out)
			}
			if !strings.Contains(out, "6") {
				t.Errorf("fence result 6 missing:\n%s", out)
			}
		})
	}
}

func TestConvert_EmbeddedModeInterpolatesInMarkdown(t *testing.T) {
	out, err := Convert(embeddedModeSource, Options{Format: "md"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Total is 6.") {
		t.Errorf("{{ b }} not interpolated:\n%s", out)
	}
	if !strings.Contains(out, "rent = 40 * 25") {
		t.Errorf("prose line lost:\n%s", out)
	}
}
