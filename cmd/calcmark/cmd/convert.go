package cmd

import (
	"fmt"
	"os"

	"github.com/CalcMark/go-calcmark/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/config"
	"github.com/CalcMark/go-calcmark/v2/format"
	"github.com/CalcMark/go-calcmark/v2/impl/embedded"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/spf13/cobra"
)

var (
	convertFormat       string
	convertOutput       string
	convertTemplate     string
	convertShowTemplate bool
	convertEmbedded     bool
	convertRaw          bool
	convertKeepFences   bool
)

var convertCmd = &cobra.Command{
	Use:   "convert <file.cm>",
	Short: "Convert CalcMark to another format",
	Long: `Convert a CalcMark file to HTML, Markdown, JSON, text, or CalcMark format.

Use --show-template to print the default HTML template. This is useful as a
starting point for custom templates passed via --template.

Use --embedded to process a standard Markdown file that contains cm/calcmark
fenced code blocks. The blocks are evaluated top to bottom as one document
and each is replaced with its formatted output. All other content passes
through unchanged. That rendered Markdown is a build artifact (for Hugo or a
static site), not a source file to edit or share.

Use --raw to switch a document between the two source forms instead of
rendering it. Results stay live; no answers are written into the file.
  .cm → .md   every run of calc lines is wrapped in a cm fence
  .md → .cm   cm fences are unwrapped (--keep-fences leaves them), and prose
              that would read as a calculation is put in a text block

Examples:
  cm convert doc.cm --to=html              Convert to HTML (stdout)
  cm convert doc.cm --to=md -o doc.md      Convert to Markdown file
  cm convert doc.cm --to=json              Convert to JSON
  cm convert doc.cm --to=html -T tpl.html  Use custom HTML template
  cm convert --show-template               Print default HTML template
  cm convert report.md --embedded          Process embedded CalcMark blocks
  cm convert report.md --embedded --to=html  Embedded CalcMark to HTML
  cm convert doc.cm --to=md --raw          Freeform .cm source as embedded .md source
  cm convert notes.md --embedded --to=cm --raw  Embedded .md source as freeform .cm`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if convertShowTemplate {
			fmt.Println("{{/* === CalcMark shared partials (parsed automatically) ===")
			fmt.Println("   Available: cm-content, cm-frontmatter, cm-blocks, cm-calc-block, cm-text-block")
			fmt.Println("   Call via {{template \"cm-content\" .}} or individual partials.")
			fmt.Println("   Data model: .Style (template.CSS), .Frontmatter, .Blocks []TemplateBlock")
			fmt.Println("*/}}")
			fmt.Println()
			fmt.Print(format.DefaultHTMLTemplate())
			return nil
		}
		if len(args) == 0 {
			return fmt.Errorf("missing file — usage: cm convert <file.cm> --to=<format>")
		}
		return runConvert(args[0])
	},
}

func init() {
	convertCmd.Flags().StringVarP(&convertFormat, "to", "t", "", "Output format: html, md, json, text, cm (required)")
	convertCmd.Flags().StringVarP(&convertOutput, "output", "o", "", "Write to file instead of stdout")
	convertCmd.Flags().StringVarP(&convertTemplate, "template", "T", "", "Custom Go template (html only)")
	convertCmd.Flags().BoolVar(&convertShowTemplate, "show-template", false, "Print the default HTML template and exit")
	convertCmd.Flags().BoolVar(&convertEmbedded, "embedded", false, "Process a Markdown file with embedded cm/calcmark blocks")
	convertCmd.Flags().BoolVar(&convertRaw, "raw", false, "Write live source in the target's mode (--to=md or --to=cm) instead of rendered output")
	convertCmd.Flags().BoolVar(&convertKeepFences, "keep-fences", false, "With --raw --to=cm, keep cm fences instead of unwrapping them")
	rootCmd.AddCommand(convertCmd)
}

// runConvert handles the convert subcommand for both cm and embedded modes.
func runConvert(filename string) error {
	// Determine mode and validate file path.
	mode := calcmark.CM
	if convertEmbedded {
		mode = calcmark.Embedded
		if err := validateReadFilePathEmbedded(filename); err != nil {
			return fmt.Errorf("invalid file: %w", err)
		}
	} else {
		if err := validateReadFilePath(filename); err != nil {
			return fmt.Errorf("invalid file: %w", err)
		}
	}

	// --to is required for cm mode; for embedded it defaults to "md".
	formatName := convertFormat
	if formatName == "" {
		if convertEmbedded {
			formatName = "md"
		} else {
			return fmt.Errorf("missing --to flag — usage: cm convert <file.cm> --to=<format> (valid: html, md, json, text, cm)")
		}
	}

	// Validate format name.
	validFormats := map[string]bool{
		"html": true, "md": true, "json": true, "text": true, "cm": true,
	}
	if !validFormats[formatName] {
		return fmt.Errorf("unknown format: %s (valid: html, md, json, text, cm)", formatName)
	}

	if err := validateRawFlags(formatName); err != nil {
		return err
	}

	// Embedded mode only supports md and html (cm only as --raw source).
	if convertEmbedded && formatName != "md" && formatName != "html" && !(convertRaw && formatName == "cm") {
		return fmt.Errorf("--embedded only supports md and html output; --to=%s is not valid with --embedded", formatName)
	}

	// Validate template option.
	if convertTemplate != "" && formatName != "html" {
		return fmt.Errorf("--template is only valid with --to=html")
	}

	// Read input file.
	content, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}

	// Security: Reject binary/non-text content.
	if err := validateFileContent(content); err != nil {
		return fmt.Errorf("invalid file: %w", err)
	}

	if convertRaw {
		return convertSource(string(content), formatName)
	}

	if mode == calcmark.Embedded || embedded.ModeOf(string(content)) == document.ModeEmbedded {
		warnIslandFences(os.Stderr, string(content))
	}

	// Resolve template content.
	templateContent, err := resolveTemplate(formatName)
	if err != nil {
		return err
	}

	// Build conversion options.
	cfg := config.Get()
	opts := calcmark.Options{
		Mode:             mode,
		Format:           formatName,
		Template:         templateContent,
		Locale:           cfg.Locale,
		DateFormat:       cfg.Formatter.DateFormat,
		PeriodDateFormat: cfg.Formatter.PeriodDateFormat,
	}

	// Convert.
	result, convErr := calcmark.Convert(string(content), opts)

	// Write output first — even if there were partial errors (e.g., some embedded
	// blocks failed), the result contains inline error blockquotes and should be written.
	if result != "" {
		if err := writeOutput(result); err != nil {
			return err
		}
	}

	return convErr
}

// validateRawFlags checks --raw and --keep-fences against the target format.
func validateRawFlags(formatName string) error {
	if convertKeepFences && (!convertRaw || formatName != "cm") {
		return fmt.Errorf("--keep-fences only applies with --raw --to=cm")
	}
	if convertRaw && formatName != "md" && formatName != "cm" {
		return fmt.Errorf("--raw writes source, so it needs --to=md or --to=cm (got --to=%s)", formatName)
	}
	if convertRaw && formatName == "md" && convertEmbedded {
		return fmt.Errorf("--raw --to=md converts a .cm file; this file is already embedded Markdown")
	}
	return nil
}

// convertSource rewrites content into the source form of formatName: md is
// embedded, cm is freeform. Lines that needed attention are reported on
// stderr; the source itself goes to the output.
func convertSource(content, formatName string) error {
	if formatName == "md" {
		out, err := calcmark.ToEmbedded(content)
		if err != nil {
			return err
		}
		return writeOutput(out)
	}
	out, report, err := calcmark.ToFreeform(content, calcmark.FreeformOptions{KeepFences: convertKeepFences})
	if err != nil {
		return err
	}
	for _, line := range report.ProtectedLines {
		fmt.Fprintf(os.Stderr, "line %d: prose that reads as a calculation; put in a text block to stay prose\n", line)
	}
	for _, line := range report.ErrorLines {
		fmt.Fprintf(os.Stderr, "line %d: not a valid calculation (an error before and after the switch)\n", line)
	}
	return writeOutput(out)
}

// resolveTemplate determines the template content for the conversion.
// For HTML format: uses custom template if provided, otherwise the default full template.
// For embedded mode: no default template (goldmark output is self-contained).
// For other formats: no template.
func resolveTemplate(formatName string) (string, error) {
	if formatName != "html" {
		return "", nil
	}
	if convertTemplate != "" {
		content, err := os.ReadFile(convertTemplate)
		if err != nil {
			return "", fmt.Errorf("read template: %w", err)
		}
		return string(content), nil
	}
	// Embedded mode: no default template — goldmark HTML is self-contained.
	if convertEmbedded {
		return "", nil
	}
	// CM mode: CLI uses the full default template (not fragment) for backwards compatibility.
	return format.DefaultHTMLTemplate(), nil
}

// writeOutput writes the conversion result to the output destination.
func writeOutput(result string) error {
	if convertOutput != "" {
		if err := os.WriteFile(convertOutput, []byte(result), 0o644); err != nil {
			return fmt.Errorf("write output file: %w", err)
		}
		return nil
	}
	fmt.Print(result)
	return nil
}
