package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/docrun"
	"github.com/CalcMark/go-calcmark/v2/format"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"
)

var (
	evalVerbose bool
	evalFormat  string
	evalStrict  bool
	evalNames   bool
	evalSet     []string
	evalGet     []string
)

var evalCmd = &cobra.Command{
	Use:   "eval [file]",
	Short: "Evaluate CalcMark and print the result",
	Long: `Evaluate a CalcMark file (.cm), the cm fences of a Markdown file (.md), or
stdin, and print the results.

In a terminal each value has its name beside it. Piped output is the bare
values, one per line; --names adds the names there too.

--set tries another value without changing the file. It replaces a variable or
a global, even one the document calculates. --get prints only the values you
name. Repeat either one as often as you need.

Examples:
  cm eval calc.cm                Evaluate file and print result
  cm eval -v calc.cm             Evaluate with verbose output (all values)
  cm eval --format json calc.cm  Evaluate and output as JSON
  cm eval trip.cm --set nights=6 --get total   What if? Just the answer
  cm eval notes.md               Evaluate the cm fences of a Markdown file
  echo "x = 10" | cm eval       Evaluate from stdin`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runEval(cmd.Context(), args)
	},
}

func init() {
	evalCmd.Flags().BoolVarP(&evalVerbose, "verbose", "v", false, "Show all intermediate values")
	evalCmd.Flags().StringVar(&evalFormat, "format", "text", "Output format: text, json, html, md, cm")
	evalCmd.Flags().BoolVar(&evalNames, "names", false, "Print each value's name beside it (text format; the default in a terminal)")
	evalCmd.Flags().StringArrayVar(&evalSet, "set", nil, "Use this value instead of the document's, as name=value (repeatable; the file doesn't change)")
	evalCmd.Flags().StringArrayVar(&evalGet, "get", nil, "Print only this variable or global (repeatable)")
	evalCmd.Flags().BoolVar(&evalStrict, "strict", false, "Exit non-zero when a line looks like a calculation but was treated as prose")
	rootCmd.AddCommand(evalCmd)
}

// runEval evaluates a file or stdin and prints the results.
func runEval(ctx context.Context, args []string) error {
	set := make([]docrun.Assignment, 0, len(evalSet))
	for _, text := range evalSet {
		a, err := docrun.ParseAssignment(text)
		if err != nil {
			return returnError("--set: %w", err)
		}
		set = append(set, a)
	}

	name := stdinName
	if len(args) > 0 {
		name = args[0]
	}
	src, err := readSource(name)
	if err != nil {
		return returnError("%w", err)
	}
	if name == stdinName && strings.TrimSpace(src.Text) == "" {
		return returnErrorMsg("no input — pipe a document or pass a filename (run 'cm eval --help' for details)")
	}
	if src.Embedded() {
		warnIslandFences(os.Stderr, src.Text)
	}

	run, err := docrun.Evaluate(ctx, src, set, localeFormatter())
	if err != nil {
		return returnError("%w", err)
	}
	if len(evalGet) > 0 {
		return printAnswers(run, evalGet)
	}

	if err := printRun(run); err != nil {
		return returnError("format error: %w", err)
	}

	// If partial evaluation, output was formatted with partial results + diagnostics.
	// Return error for non-zero exit code, but don't write JSON error envelope
	// (the formatted output already contains diagnostic information).
	if run.Err != nil {
		return fmt.Errorf("evaluation error: %w", run.Err)
	}

	if evalStrict {
		if err := strictProseCheck(run.Doc); err != nil {
			return err
		}
	}

	return nil
}

// printRun writes the whole document in the format asked for.
func printRun(run *docrun.Run) error {
	if evalFormat == "text" && !evalVerbose {
		results := run.Results()
		if evalNames || isTerminal(os.Stdout) && len(results) > 1 {
			printNamed(os.Stdout, results)
			return nil
		}
	}
	return format.GetFormatter(evalFormat, "").Format(os.Stdout, run.Doc, format.Options{
		Verbose:          evalVerbose,
		DisplayFormatter: run.DisplayFormatter(),
	})
}

// maxNameWidth keeps one long expression from pushing every value to the right.
const maxNameWidth = 40

// printNamed writes each result beside its name, or beside the calculation
// itself when it has no name.
func printNamed(w io.Writer, results []format.JSONResult) {
	names := make([]string, len(results))
	width := 0
	for i, r := range results {
		if names[i] = r.Variable; names[i] == "" {
			names[i] = r.Source
		}
		if n := ansi.StringWidth(names[i]); n <= maxNameWidth {
			width = max(width, n)
		}
	}
	for i, r := range results {
		value := r.Value
		if r.Error != "" {
			value = r.Error
		}
		pad := strings.Repeat(" ", max(width-ansi.StringWidth(names[i]), 0))
		fmt.Fprintf(w, "%s%s  %s\n", names[i], pad, value)
	}
}

// printAnswers writes only the values asked for: one per line, or as one JSON
// object keyed by name.
func printAnswers(run *docrun.Run, names []string) error {
	answers, err := run.Answers(names)
	if err != nil {
		return returnError("evaluation error: %w", err)
	}
	if run.Err != nil {
		fmt.Fprintln(os.Stderr, "Other lines have errors; run cm check to list them.")
	}
	if evalFormat == "json" {
		byName := make(map[string]format.JSONResult, len(answers))
		for i, name := range names {
			byName[name] = answers[i]
		}
		return printJSON(os.Stdout, byName)
	}
	for _, a := range answers {
		fmt.Println(a.Value)
	}
	return nil
}

// strictProseCheck returns an error listing every prose line that carries a
// warning (a line that looks like a calculation but did not parse).
func strictProseCheck(doc *document.Document) error {
	var lines []string
	for _, node := range doc.GetBlocks() {
		tb, ok := node.Block.(*document.TextBlock)
		if !ok {
			continue
		}
		for _, d := range tb.Diagnostics() {
			lines = append(lines, fmt.Sprintf("line %d: %s", d.DocLine, d.Message))
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return fmt.Errorf("strict: %d line(s) not calculated (treated as prose):\n  %s", len(lines), strings.Join(lines, "\n  "))
}

// returnError wraps an error and, when JSON format is active, writes a JSON
// error envelope to stdout so that agents and pipelines always receive valid
// JSON. The error is still returned for Cobra to print on stderr and set
// exit code 1.
func returnError(wrapFmt string, inner error) error {
	wrapped := fmt.Errorf(wrapFmt, inner)
	if evalFormat == "json" {
		writeJSONError(os.Stdout, wrapped)
	}
	return wrapped
}

// returnErrorMsg is like returnError but for errors without a wrapped inner error.
func returnErrorMsg(msg string) error {
	err := fmt.Errorf("%s", msg)
	if evalFormat == "json" {
		writeJSONError(os.Stdout, err)
	}
	return err
}

// jsonErrorEnvelope wraps an error for JSON output on stdout.
type jsonErrorEnvelope struct {
	Error jsonError `json:"error"`
}

// jsonError represents a structured error in JSON output.
type jsonError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Line    int    `json:"line,omitempty"`
	Code    string `json:"code,omitempty"`
}

// lineCodeMessageRe matches "line N: code: message" patterns in error messages.
var lineCodeMessageRe = regexp.MustCompile(`^line (\d+): (\w+): (.+)$`)

// parseEvalError extracts structured fields from an error message.
// Error messages follow patterns like:
//
//	"evaluation error: line 2: variable_redefinition: cannot reassign 'x'"
//	"parse error: <details>"
//	"frontmatter error: <details>"
func parseEvalError(err error) jsonError {
	msg := err.Error()

	// Extract error type from prefix
	errType := "unknown_error"
	remainder := msg
	for _, prefix := range []string{"evaluation error: ", "parse error: ", "frontmatter error: ", "format error: "} {
		if strings.HasPrefix(msg, prefix) {
			// "evaluation error: " → "evaluation_error"
			errType = strings.ReplaceAll(strings.TrimSuffix(prefix, ": "), " ", "_")
			remainder = msg[len(prefix):]
			break
		}
	}

	je := jsonError{
		Type:    errType,
		Message: remainder,
	}

	// Try to extract "line N: code: message" from remainder
	if m := lineCodeMessageRe.FindStringSubmatch(remainder); m != nil {
		je.Line, _ = strconv.Atoi(m[1])
		je.Code = m[2]
		je.Message = m[3]
	}

	return je
}

// writeJSONError writes a JSON error envelope to w.
func writeJSONError(w io.Writer, err error) {
	envelope := jsonErrorEnvelope{Error: parseEvalError(err)}
	_ = printJSON(w, envelope)
}
