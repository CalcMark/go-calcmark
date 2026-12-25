package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/docrun"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/filecheck"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/mattn/go-isatty"
)

// stdinName is the file name that means standard input.
const stdinName = "-"

// readSource reads a CalcMark or Markdown file, or stdin for "-". In a
// Markdown file only the cm fences calculate.
func readSource(name string) (docrun.Source, error) {
	if name == stdinName {
		text, err := readStdin()
		return docrun.Source{Text: text}, err
	}
	validate, mode := validateReadFilePath, document.Mode("")
	if filecheck.IsMarkdownExtension(name) {
		validate, mode = validateReadFilePathEmbedded, document.ModeEmbedded
	}
	if err := validate(name); err != nil {
		return docrun.Source{}, fmt.Errorf("invalid file: %w", err)
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return docrun.Source{}, fmt.Errorf("read file: %w", err)
	}
	if err := validateFileContent(data); err != nil {
		return docrun.Source{}, fmt.Errorf("invalid file: %w", err)
	}
	return docrun.Source{Text: string(data), Mode: mode}, nil
}

// readStdin reads at most filecheck.MaxFileSize bytes of text, so piped input
// can't exhaust memory.
func readStdin() (string, error) {
	data, err := io.ReadAll(io.LimitReader(os.Stdin, filecheck.MaxFileSize+1))
	if err != nil {
		return "", fmt.Errorf("read stdin: %w", err)
	}
	if len(data) > filecheck.MaxFileSize {
		return "", errors.New("stdin input too large (max 1MB)")
	}
	if err := validateStdinContent(data); err != nil {
		return "", fmt.Errorf("invalid input: %w", err)
	}
	return string(data), nil
}

// wantsJSON reads the --format of a command that prints text or JSON.
func wantsJSON(format string) (bool, error) {
	switch format {
	case "text":
		return false, nil
	case "json":
		return true, nil
	}
	return false, fmt.Errorf("unknown format %q (valid: text, json)", format)
}

func printJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func isTerminal(f *os.File) bool {
	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}

// needTerminal returns an error saying what to run instead when there is no
// terminal for the editor to draw in. The editor draws on stderr.
func needTerminal(file string) error {
	if isTerminal(os.Stderr) && isTerminal(os.Stdin) {
		return nil
	}
	if file == "" {
		return errors.New("the editor needs a terminal; to calculate without one, run cm eval <file> or pipe a document to cm")
	}
	return fmt.Errorf("the editor needs a terminal; to print the results, run cm eval %s", file)
}
