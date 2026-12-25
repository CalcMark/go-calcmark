package cmd

import (
	"context"
	"errors"
	"io"
	"os"
	"os/signal"

	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/mcpserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Let an AI agent calculate with CalcMark (MCP server)",
	Long: `Run a Model Context Protocol server on stdin and stdout, for AI agents such as
Claude. An agent starts this command itself; you add it to the agent's settings.

  Claude Code:  claude mcp add calcmark -- cm mcp
  Others:       {"mcpServers": {"calcmark": {"command": "cm", "args": ["mcp"]}}}

Its tools are calculate, check, format and reference. They work on the text the
agent sends: the server never opens a file or the network.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
		defer stop()
		err := mcpserver.New(Version).Run(ctx, &mcp.StdioTransport{})
		if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
			return nil
		}
		return err
	},
}

func init() {
	rootCmd.AddCommand(mcpCmd)
}
