package cmd

import (
	"log"

	"gitshek/internal/adapter/mcp"
	"github.com/spf13/cobra"
)

var mcpServerCmd = &cobra.Command{
	Use:   "mcp-server",
	Short: "Start MCP (Model Context Protocol) server for AI assistants",
	Long: `Start a Model Context Protocol (MCP) server that allows Claude, ChatGPT, and other AI assistants to use GitShek commands.

Example Claude configuration:
  Add to your claude_desktop_config.json:
  {
    "mcpServers": {
      "gitshek": {
        "command": "gitshek",
        "args": ["mcp-server"]
      }
    }
  }`,
	Run: func(cmd *cobra.Command, args []string) {
		server := mcp.New()

		log.Println("🚀 Starting GitShek MCP server...")

		if err := server.Start(); err != nil {
			log.Fatalf("❌ MCP server failed: %v", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(mcpServerCmd)
}
