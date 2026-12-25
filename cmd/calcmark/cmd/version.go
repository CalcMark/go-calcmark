package cmd

import (
	"fmt"
	"os"
	"runtime"

	"github.com/spf13/cobra"
)

// Version information - set by main package from ldflags
var (
	Version   = "dev"
	BuildTime = "unknown"
)

var versionFormat string

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if ok, err := wantsJSON(versionFormat); err != nil {
			return err
		} else if ok {
			return printJSON(os.Stdout, map[string]string{
				"version": Version,
				"built":   BuildTime,
				"go":      runtime.Version(),
				"os":      runtime.GOOS,
				"arch":    runtime.GOARCH,
			})
		}
		fmt.Printf("  ♪\n")
		fmt.Printf(" ('>    CalcMark %s\n", Version)
		if BuildTime != "unknown" {
			fmt.Printf(" /V\\      built: %s\n", BuildTime)
		} else {
			fmt.Printf(" /V\\\n")
		}
		fmt.Printf("(| |)\n")
		return nil
	},
}

func init() {
	versionCmd.Flags().StringVar(&versionFormat, "format", "text", "Output format: text, json")
	rootCmd.AddCommand(versionCmd)
}
