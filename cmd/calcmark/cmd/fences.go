package cmd

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/CalcMark/go-calcmark/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/config"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/filecheck"
	"github.com/spf13/cobra"
)

var (
	fencesHugo   bool
	fencesOutput string
)

var fencesCmd = &cobra.Command{
	Use:   "fences <file.md | content-dir>",
	Short: "Print the results of a markdown file's cm fences as JSON",
	Long: `Evaluate a markdown file's ` + "```cm" + ` fences top to bottom in one shared scope
and print each fence's lines with their results, as JSON. The file is not
changed. This is for tools that show results beside the fences: an editor
plugin, or a Hugo render hook.

Each fence has:
  index    its position among cm fences, from 0
  ordinal  its position among all fenced code blocks, from 0 (Hugo's .Ordinal)
  line     the line of its opening fence, from 1
  lines    one entry per line: source, result, variable, error, blank
  tokens   one list per line: its source in pieces, each with a text and,
           for coloring, a kind: definition, variable, function or keyword

With --hugo, the argument is a Hugo content directory. Every .md file in it
with a cm fence goes into one JSON object keyed by its path relative to the
directory, then by ordinal, ready to save under the site's data directory.

Examples:
  cm fences post.md
  cm fences --hugo content -o data/calcmark.json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var out any
		var err error
		if fencesHugo {
			out, err = hugoFenceData(args[0])
		} else {
			out, err = fileFences(args[0])
		}
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			return err
		}
		data = append(data, '\n')
		if fencesOutput == "" {
			_, err = os.Stdout.Write(data)
			return err
		}
		if err := validateJSONOutputPath(fencesOutput); err != nil {
			return fmt.Errorf("invalid output file: %w", err)
		}
		path := filepath.Clean(fencesOutput)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return os.WriteFile(path, data, 0o644)
	},
}

func init() {
	fencesCmd.Flags().BoolVar(&fencesHugo, "hugo", false, "Read a Hugo content directory and write one data file for it")
	fencesCmd.Flags().StringVarP(&fencesOutput, "output", "o", "", "Write to file instead of stdout")
	rootCmd.AddCommand(fencesCmd)
}

func fenceOptions() calcmark.FenceOptions {
	cfg := config.Get()
	return calcmark.FenceOptions{
		Locale:           cfg.Locale,
		DateFormat:       cfg.Formatter.DateFormat,
		PeriodDateFormat: cfg.Formatter.PeriodDateFormat,
	}
}

// fileFences reads one markdown file and returns its fences.
func fileFences(path string) ([]calcmark.Fence, error) {
	if err := validateReadFilePathEmbedded(path); err != nil {
		return nil, fmt.Errorf("invalid file: %w", err)
	}
	content, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if err := validateFileContent(content); err != nil {
		return nil, fmt.Errorf("invalid file: %w", err)
	}
	return calcmark.FenceResults(string(content), fenceOptions())
}

// hugoFenceData walks a content directory and returns
// page path → ordinal → fence for every page with a cm fence. Symlinks are
// not followed. A file that fails the usual checks stops the run.
func hugoFenceData(dir string) (map[string]map[string]calcmark.Fence, error) {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("invalid content directory: %s", dir)
	}
	data := map[string]map[string]calcmark.Fence{}
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() || !filecheck.IsMarkdownExtension(path) {
			return nil
		}
		fences, err := fileFences(path)
		if err != nil {
			return err
		}
		if len(fences) == 0 {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		page := map[string]calcmark.Fence{}
		for _, f := range fences {
			page[strconv.Itoa(f.Ordinal)] = f
		}
		data[filepath.ToSlash(rel)] = page
		return nil
	})
	return data, err
}

// validateJSONOutputPath accepts a .json path with no ".." in it.
func validateJSONOutputPath(path string) error {
	clean := filepath.Clean(path)
	if strings.Contains(clean, "..") {
		return fmt.Errorf("invalid path: path traversal detected")
	}
	if !strings.EqualFold(filepath.Ext(clean), ".json") {
		return fmt.Errorf("invalid file extension: expected .json")
	}
	return nil
}
