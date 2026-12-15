package cmd

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/filecheck"
	"github.com/spf13/cobra"
)

// defaultAppURL is the CalcMark web app that `cm open` hands documents to.
const defaultAppURL = "https://calcmark.app"

// openLinkPath is the web app's route that turns a link into a document.
const openLinkPath = "/new"

// maxOpenLinkChars keeps links under Chromium's 2 MB URL limit. Larger
// documents go through the web app's Import button instead.
const maxOpenLinkChars = 2_000_000

var (
	openPrint bool
	openTitle string
	openApp   string
)

var openCmd = &cobra.Command{
	Use:   "open [file | -]",
	Short: "Open a document in the CalcMark web app",
	Long: `Open a CalcMark or Markdown file in the CalcMark web app.

cm open builds a link of the form
  https://calcmark.app/new#text=<percent-encoded text>&title=<title>
and opens it in your browser. The web app shows the text and creates a
document only when you click Create. The text travels in the URL fragment,
which browsers never send to a server.

Read from standard input with "-" or by piping:
  cm open budget.cm
  cat notes.md | cm open --title "Trip notes" -

Use --print to print the link instead of opening a browser (for agents
and scripts). Set --app or CALCMARK_APP_URL to use another server, such
as a self-hosted cmw: cm open --app http://localhost:8080 budget.cm`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := "-"
		if len(args) == 1 {
			path = args[0]
		}
		return runOpen(cmd.InOrStdin(), cmd.OutOrStdout(), path)
	},
}

func init() {
	openCmd.Flags().BoolVar(&openPrint, "print", false, "print the link instead of opening a browser")
	openCmd.Flags().StringVar(&openTitle, "title", "", "document title (default: the first heading)")
	openCmd.Flags().StringVar(&openApp, "app", "", "web app URL (default: $CALCMARK_APP_URL or "+defaultAppURL+")")
	rootCmd.AddCommand(openCmd)
}

func runOpen(stdin io.Reader, stdout io.Writer, path string) error {
	data, err := readOpenSource(stdin, path)
	if err != nil {
		return err
	}
	link, err := openLink(appURL(), string(data), openTitle)
	if err != nil {
		return err
	}
	if openPrint {
		_, err := fmt.Fprintln(stdout, link)
		return err
	}
	name, args := browserCommand(runtime.GOOS, link)
	if err := exec.Command(name, args...).Start(); err != nil {
		return fmt.Errorf("could not open a browser (%v); run with --print to get the link", err)
	}
	return nil
}

func readOpenSource(stdin io.Reader, path string) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(io.LimitReader(stdin, maxOpenLinkChars+1))
	}
	validate := validateReadFilePath
	if filecheck.IsMarkdownExtension(path) {
		validate = validateReadFilePathEmbedded
	}
	if err := validate(path); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// appURL picks the web app: --app, then CALCMARK_APP_URL, then calcmark.app.
func appURL() string {
	if openApp != "" {
		return openApp
	}
	if env := os.Getenv("CALCMARK_APP_URL"); env != "" {
		return env
	}
	return defaultAppURL
}

// openLink builds <base>/new#text=…&title=… for source. It rejects
// binary text, links too long for a browser, and non-HTTP(S) bases.
func openLink(base, source, title string) (string, error) {
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("app URL %q must be an http or https URL", base)
	}
	if err := filecheck.ValidateContent([]byte(source)); err != nil {
		return "", err
	}
	link := strings.TrimRight(base, "/") + openLinkPath + "#text=" + encodeURIComponent(source)
	if title != "" {
		link += "&title=" + encodeURIComponent(title)
	}
	if len(link) > maxOpenLinkChars {
		return "", fmt.Errorf("document is too large for a link; use Import files on the web app's Files page instead")
	}
	return link, nil
}

// encodeURIComponent escapes s like JavaScript's encodeURIComponent, so
// the web app's decodeURIComponent restores it exactly ("+" stays "+").
func encodeURIComponent(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isURIUnreserved(c) {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}

func isURIUnreserved(c byte) bool {
	switch {
	case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9':
		return true
	}
	return strings.IndexByte("-_.!~*'()", c) >= 0
}

// browserCommand is the OS command that opens link in the default browser.
func browserCommand(goos, link string) (string, []string) {
	switch goos {
	case "darwin":
		return "open", []string{link}
	case "windows":
		return "rundll32", []string{"url.dll,FileProtocolHandler", link}
	default:
		return "xdg-open", []string{link}
	}
}
