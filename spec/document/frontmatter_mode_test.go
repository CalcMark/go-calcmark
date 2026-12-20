package document

import "testing"

func TestSetMode(t *testing.T) {
	cases := []struct {
		name string
		src  string
		mode Mode
		want string
	}{
		{"adds frontmatter when there is none", "a = 1\n", ModeEmbedded,
			"---\ncalcmark:\n  mode: embedded\n---\na = 1\n"},
		{"adds the namespace at the end of existing frontmatter", "---\ntitle: x\n---\nbody\n", ModeEmbedded,
			"---\ntitle: x\ncalcmark:\n  mode: embedded\n---\nbody\n"},
		{"adds mode first inside an existing namespace", "---\ncalcmark:\n    scale: 2\n---\n", ModeEmbedded,
			"---\ncalcmark:\n    mode: embedded\n    scale: 2\n---\n"},
		{"replaces an existing mode", "---\ncalcmark:\n  mode: freeform\n---\n", ModeEmbedded,
			"---\ncalcmark:\n  mode: embedded\n---\n"},
		{"removing mode keeps the other settings", "---\ncalcmark:\n  mode: embedded\n  scale: 2\n---\n", "",
			"---\ncalcmark:\n  scale: 2\n---\n"},
		{"removing the only setting removes the namespace", "---\ntitle: x\ncalcmark:\n  mode: embedded\n---\n", "",
			"---\ntitle: x\n---\n"},
		{"removing the only key removes the frontmatter", "---\ncalcmark:\n  mode: embedded\n---\nbody\n", "",
			"body\n"},
		{"removing when absent changes nothing", "---\ntitle: x\n---\n", "", "---\ntitle: x\n---\n"},
		{"a top-level mode belongs to another tool", "---\nmode: draft\n---\n", ModeEmbedded,
			"---\nmode: draft\ncalcmark:\n  mode: embedded\n---\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SetMode(tc.src, tc.mode)
			if err != nil {
				t.Fatalf("SetMode: %v", err)
			}
			if got != tc.want {
				t.Errorf("got\n%q\nwant\n%q", got, tc.want)
			}
			if tc.mode == "" {
				return
			}
			fm, _, err := ParseFrontmatter(got)
			if err != nil || fm.Mode != tc.mode {
				t.Errorf("result reads mode %v (err %v), want %q", fm, err, tc.mode)
			}
		})
	}
}

func TestSetMode_RejectsBrokenFrontmatter(t *testing.T) {
	if _, err := SetMode("---\nglobals: [\n---\n", ModeEmbedded); err == nil {
		t.Error("expected an error for frontmatter that doesn't parse")
	}
}
