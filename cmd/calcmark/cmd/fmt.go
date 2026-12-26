package cmd

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/docfile"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/docrun"
	"github.com/spf13/cobra"
)

var (
	fmtWrite bool
	fmtCheck bool
)

var fmtCmd = &cobra.Command{
	Use:   "fmt [file]...",
	Short: "Tidy the spacing of calculations",
	Long: `Even out the spacing of the calculations in CalcMark (.cm) and Markdown (.md)
files: one space around operators, none inside parentheses, one after a comma.
Prose, frontmatter and other code stay exactly as they are, and a line whose
result would change is left alone.

With no file, or "-", it reads stdin. The result goes to stdout unless you
pass -w.

Examples:
  cm fmt budget.cm             Print the tidied document
  cm fmt -w *.cm               Rewrite the files that need it
  cm fmt --check *.cm          List the files that need it, and exit 1 if any do`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runFmt(args)
	},
}

func init() {
	fmtCmd.Flags().BoolVarP(&fmtWrite, "write", "w", false, "Write the result back to each file")
	fmtCmd.Flags().BoolVar(&fmtCheck, "check", false, "List the files that aren't tidy and exit 1, without changing them")
	fmtCmd.MarkFlagsMutuallyExclusive("write", "check")
	rootCmd.AddCommand(fmtCmd)
}

// fmtTimeout bounds the calculations that show a document still means the same.
const fmtTimeout = 30 * time.Second

func formatInTime(src docrun.Source) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), fmtTimeout)
	defer cancel()
	return docrun.Format(ctx, src)
}

func runFmt(names []string) error {
	if len(names) == 0 {
		names = []string{stdinName}
	}
	if len(names) > 1 && !fmtWrite && !fmtCheck {
		return errors.New("several files need -w to rewrite them or --check to list the untidy ones")
	}
	untidy := 0
	for _, name := range names {
		src, err := readSource(name)
		if err != nil {
			return err
		}
		tidy, err := formatInTime(src)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		switch {
		case !fmtWrite && !fmtCheck, fmtWrite && name == stdinName:
			fmt.Print(tidy)
		case tidy == src.Text:
		case fmtCheck:
			untidy++
			fmt.Println(name)
		default:
			if err := docfile.Write(name, []byte(tidy)); err != nil {
				return err
			}
		}
	}
	if untidy > 0 {
		return fmt.Errorf("%s to tidy; run cm fmt -w", plural(untidy, "file"))
	}
	return nil
}
