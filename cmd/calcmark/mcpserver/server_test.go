package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// connect returns a client talking to the server over an in-memory pipe, the
// way an agent does over stdio.
func connect(t *testing.T) *mcp.ClientSession {
	t.Helper()
	serverEnd, clientEnd := mcp.NewInMemoryTransports()
	server, err := New("test").Connect(t.Context(), serverEnd, nil)
	if err != nil {
		t.Fatal(err)
	}
	client, err := mcp.NewClient(&mcp.Implementation{Name: "agent", Version: "1"}, nil).Connect(t.Context(), clientEnd, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = client.Close()
		_ = server.Wait()
	})
	return client
}

// call runs a tool and decodes its structured result, or returns its error.
func call[T any](t *testing.T, client *mcp.ClientSession, tool string, args map[string]any) (T, string) {
	t.Helper()
	var out T
	res, err := client.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", tool, err)
	}
	if res.IsError {
		return out, res.Content[0].(*mcp.TextContent).Text
	}
	raw, _ := json.Marshal(res.StructuredContent)
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("%s: %v in %s", tool, err, raw)
	}
	return out, ""
}

const trip = "# Trip\n\nnights = 3\nrate = $120\ntotal = nights * rate\n"

func TestServer_DescribesItself(t *testing.T) {
	client := connect(t)
	if text := client.InitializeResult().Instructions; !strings.Contains(text, "calculate") {
		t.Errorf("instructions should say where to start: %q", text)
	}
	tools, err := client.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, tool := range tools.Tools {
		names[tool.Name] = true
		if tool.Description == "" || tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s needs a description and must be marked read-only", tool.Name)
		}
	}
	for _, want := range []string{"calculate", "check", "format", "reference"} {
		if !names[want] {
			t.Errorf("no %s tool", want)
		}
	}
}

func TestCalculate(t *testing.T) {
	client := connect(t)

	out, _ := call[CalculateOutput](t, client, "calculate", map[string]any{"document": trip})
	if len(out.Results) != 3 || out.Results[2].Value != "$360.00" || *out.Results[2].Number != 360 || out.Results[2].Unit != "USD" {
		t.Errorf("all results: %+v", out)
	}

	out, _ = call[CalculateOutput](t, client, "calculate", map[string]any{
		"document": trip, "set": map[string]string{"nights": "6"}, "get": []string{"total"},
	})
	if len(out.Results) != 1 || out.Results[0].Name != "total" || out.Results[0].Value != "$720.00" {
		t.Errorf("what if: %+v", out)
	}

	out, _ = call[CalculateOutput](t, client, "calculate", map[string]any{
		"document": "Text.\n\n```cm\na = 2\n```\nb = 3\n", "markdown": true,
	})
	if len(out.Results) != 1 || out.Results[0].Name != "a" {
		t.Errorf("only fences calculate in markdown: %+v", out)
	}
}

func TestCalculate_FailuresSayWhatToDo(t *testing.T) {
	client := connect(t)
	// A failing line is reported with the results that do work.
	out, _ := call[CalculateOutput](t, client, "calculate", map[string]any{"document": "nights = 2\nb = night * 2\n"})
	if len(out.Results) != 2 || out.Results[1].Error == "" || len(out.Problems) != 1 || out.Problems[0].Fix != "nights" || out.Problems[0].Line != 2 {
		t.Errorf("got %+v", out)
	}
	for _, tc := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"document": trip, "get": []string{"totl"}}, `did you mean "total"?`},
		{map[string]any{"document": trip, "set": map[string]string{"nigths": "1"}}, `did you mean "nights"?`},
		{map[string]any{"document": strings.Repeat("a", 1<<20+1)}, "1 MB"},
	} {
		if _, msg := call[CalculateOutput](t, client, "calculate", tc.args); !strings.Contains(msg, tc.want) {
			t.Errorf("got %q, want %q", msg, tc.want)
		}
	}
}

func TestCheckAndFormat(t *testing.T) {
	client := connect(t)
	checked, _ := call[CheckOutput](t, client, "check", map[string]any{"document": trip})
	if !checked.OK || len(checked.Problems) != 0 {
		t.Errorf("clean: %+v", checked)
	}
	checked, _ = call[CheckOutput](t, client, "check", map[string]any{"document": "a = nope\n"})
	if checked.OK || len(checked.Problems) != 1 {
		t.Errorf("broken: %+v", checked)
	}
	formatted, _ := call[FormatOutput](t, client, "format", map[string]any{"document": "a=1+2\n"})
	if formatted.Document != "a = 1 + 2\n" || !formatted.Changed {
		t.Errorf("got %+v", formatted)
	}
}

func TestReference(t *testing.T) {
	client := connect(t)
	out, _ := call[ReferenceOutput](t, client, "reference", map[string]any{"topic": "functions", "search": "compound"})
	if len(out.Functions) == 0 || len(out.Functions) > 5 || out.Functions[0].Name != "compound" {
		t.Errorf("functions: %+v", out.Functions)
	}
	out, _ = call[ReferenceOutput](t, client, "reference", map[string]any{"topic": "units", "search": "pound"})
	if len(out.Units) == 0 {
		t.Error("no unit matches pound")
	}
	out, _ = call[ReferenceOutput](t, client, "reference", map[string]any{"topic": "frontmatter"})
	if len(out.Frontmatter) < 5 {
		t.Errorf("frontmatter: %+v", out.Frontmatter)
	}
	if _, msg := call[ReferenceOutput](t, client, "reference", map[string]any{"topic": "functions", "search": "zzzz"}); !strings.Contains(msg, "nothing matches") {
		t.Errorf("no match: %q", msg)
	}
}

// check and format end with the call's time limit, as calculate does.
func TestEveryToolThatCalculatesStopsWithTheCall(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	doc := Document{Document: "a=1+2\nb=a*3\n"}
	if _, err := calculate(ctx, CalculateInput{Document: doc.Document}); !errors.Is(err, context.Canceled) {
		t.Errorf("calculate: %v, want context.Canceled", err)
	}
	if _, err := check(ctx, doc); !errors.Is(err, context.Canceled) {
		t.Errorf("check: %v, want context.Canceled", err)
	}
	if _, err := tidy(ctx, doc); !errors.Is(err, context.Canceled) {
		t.Errorf("format: %v, want context.Canceled", err)
	}
}

// A value too large for a JSON number keeps its text, and the other results
// come back too.
func TestCalculate_ValueTooLargeForAJSONNumber(t *testing.T) {
	out, msg := call[CalculateOutput](t, connect(t), "calculate", map[string]any{"document": "x = 1e400\ny = 2\n"})
	if msg != "" || len(out.Results) != 2 {
		t.Fatalf("%d results, error %q, want 2 results", len(out.Results), msg)
	}
	if x := out.Results[0]; x.Value != "1e400" || x.Number != nil {
		t.Errorf("x = %q with number %v, want the text 1e400 alone", x.Value, x.Number)
	}
	if y := out.Results[1]; y.Number == nil || *y.Number != 2 {
		t.Errorf("y = %+v, want the number 2", y)
	}
}
