package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/docrun"
	"github.com/spf13/cobra"
)

var (
	checkFormat string
	checkStrict bool
)

var checkCmd = &cobra.Command{
	Use:   "check <file>...",
	Short: "List the problems in documents",
	Long: `List the problems in CalcMark (.cm) and Markdown (.md) files, or stdin with
"-": the same errors, warnings and hints the editor underlines.

Each line reads file:line:column: severity: message [code]. The exit code is 1
when there is an error, so it works in a script or a pre-commit hook. A line
that looks like a calculation but reads as text is a warning; --strict makes
warnings fail too.

Examples:
  cm check budget.cm                   One document
  cm check docs/*.cm notes.md          Several at once
  cm check --format json budget.cm     For scripts and agents, with fixes
  cat draft.cm | cm check -            From stdin`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runCheck(args)
	},
}

func init() {
	checkCmd.Flags().StringVar(&checkFormat, "format", "text", "Output format: text, json")
	checkCmd.Flags().BoolVar(&checkStrict, "strict", false, "Fail on warnings too, such as a calculation read as text")
	rootCmd.AddCommand(checkCmd)
}

// checkedFile is one document's entry in the JSON report.
type checkedFile struct {
	File        string           `json:"file"`
	OK          bool             `json:"ok"` // no errors
	Diagnostics []docrun.Problem `json:"diagnostics"`
}

type checkReport struct {
	Files    []checkedFile `json:"files"`
	Errors   int           `json:"errors"`
	Warnings int           `json:"warnings"`
}

func runCheck(names []string) error {
	asJSON, err := wantsJSON(checkFormat)
	if err != nil {
		return err
	}
	report := checkFiles(names)
	if asJSON {
		if err := printJSON(os.Stdout, report); err != nil {
			return err
		}
	} else {
		printProblems(report)
	}
	if report.Errors > 0 || checkStrict && report.Warnings > 0 {
		return errors.New(report.summary())
	}
	if !asJSON {
		fmt.Fprintln(os.Stderr, report.summary())
	}
	return nil
}

// checkFiles checks each file. One that can't be read is an error on its
// first line, so the others are still checked.
func checkFiles(names []string) checkReport {
	report := checkReport{Files: make([]checkedFile, 0, len(names))}
	for _, name := range names {
		var problems []docrun.Problem
		if src, err := readSource(name); err != nil {
			problems = []docrun.Problem{{Line: 1, Severity: "error", Code: "unreadable", Message: err.Error()}}
		} else if found, err := docrun.Check(context.Background(), src); err != nil {
			problems = []docrun.Problem{{Line: 1, Severity: "error", Code: "timeout", Message: err.Error()}}
		} else {
			problems = found
		}
		errs, warnings := docrun.Count(problems)
		report.Errors += errs
		report.Warnings += warnings
		report.Files = append(report.Files, checkedFile{File: name, OK: errs == 0, Diagnostics: problems})
	}
	return report
}

func printProblems(report checkReport) {
	for _, f := range report.Files {
		for _, p := range f.Diagnostics {
			at := fmt.Sprintf("%s:%d", f.File, p.Line)
			if p.Column > 0 {
				at += fmt.Sprintf(":%d", p.Column)
			}
			fmt.Printf("%s: %s: %s", at, p.Severity, p.Message)
			if p.Code != "" {
				fmt.Printf(" [%s]", p.Code)
			}
			fmt.Println()
		}
	}
}

func (r checkReport) summary() string {
	checked := plural(len(r.Files), "file") + " checked"
	switch {
	case r.Errors == 0 && r.Warnings == 0:
		return checked + ", no problems"
	case r.Warnings == 0:
		return checked + ": " + plural(r.Errors, "error")
	case r.Errors == 0:
		return checked + ": " + plural(r.Warnings, "warning")
	}
	return fmt.Sprintf("%s: %s, %s", checked, plural(r.Errors, "error"), plural(r.Warnings, "warning"))
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
