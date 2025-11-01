package mcp

import (
	"fmt"
	"os/exec"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type GitShekMCPServer struct {
	server *server.MCPServer
}

// New creates a new GitShek MCP server
func New() *GitShekMCPServer {
	mcpServer := server.NewMCPServer(
		"gitshek",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	gs := &GitShekMCPServer{
		server: mcpServer,
	}

	// Register tools
	gs.registerTools()

	return gs
}

func (g *GitShekMCPServer) registerTools() {
	tools := []mcp.Tool{
		mcp.NewTool("gitshek-profile-list", "List all SSH key profiles", map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
		}),
		mcp.NewTool("gitshek-profile-use", "Switch to a different SSH key profile", map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"profile_name": map[string]interface{}{
					"type": "string",
				},
			},
		}),
		mcp.NewTool("gitshek-profile-add", "Add a new SSH key profile", map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"profile_name": map[string]interface{}{"type": "string"},
				"ssh_key_name": map[string]interface{}{"type": "string"},
				"email":        map[string]interface{}{"type": "string"},
			},
		}),
		mcp.NewTool("gitshek-keygen", "Generate a new SSH key pair", map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"key_name": map[string]interface{}{"type": "string"},
			},
		}),
		mcp.NewTool("gitshek-login", "Authenticate with GitHub", map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
		}),
		mcp.NewTool("gitshek-key-upload", "Upload SSH public key to GitHub", map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"key_name": map[string]interface{}{"type": "string"},
			},
		}),
		mcp.NewTool("gitshek-key-verify", "List SSH keys on GitHub", map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
		}),
		mcp.NewTool("gitshek-repos-list", "List GitHub repositories", map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
		}),
	}

	// Create individual handlers for each tool
	g.server.AddTool(tools[0], func(args map[string]interface{}) (*mcp.CallToolResult, error) {
		return g.runGitshekCommand([]string{"profile-list"})
	})
	g.server.AddTool(tools[1], func(args map[string]interface{}) (*mcp.CallToolResult, error) {
		profileName, _ := args["profile_name"].(string)
		return g.runGitshekCommand([]string{"profile-use", profileName})
	})
	g.server.AddTool(tools[2], func(args map[string]interface{}) (*mcp.CallToolResult, error) {
		profileName, _ := args["profile_name"].(string)
		sshKeyName, _ := args["ssh_key_name"].(string)
		email, _ := args["email"].(string)
		host := "github.com"
		if h, ok := args["host"].(string); ok && h != "" {
			host = h
		}
		return g.runGitshekCommand([]string{"profile-add", profileName, sshKeyName, "--email", email, "--host", host})
	})
	g.server.AddTool(tools[3], func(args map[string]interface{}) (*mcp.CallToolResult, error) {
		keyName, _ := args["key_name"].(string)
		return g.runGitshekCommand([]string{"keygen", keyName})
	})
	g.server.AddTool(tools[4], func(args map[string]interface{}) (*mcp.CallToolResult, error) {
		return g.runGitshekCommand([]string{"login"})
	})
	g.server.AddTool(tools[5], func(args map[string]interface{}) (*mcp.CallToolResult, error) {
		keyName, _ := args["key_name"].(string)
		return g.runGitshekCommand([]string{"key-upload", keyName})
	})
	g.server.AddTool(tools[6], func(args map[string]interface{}) (*mcp.CallToolResult, error) {
		return g.runGitshekCommand([]string{"key-verify"})
	})
	g.server.AddTool(tools[7], func(args map[string]interface{}) (*mcp.CallToolResult, error) {
		return g.runGitshekCommand([]string{"repos", "list"})
	})
}

func (g *GitShekMCPServer) runGitshekCommand(args []string) (*mcp.CallToolResult, error) {
	cmd := exec.Command("gitshek", args...)
	output, err := cmd.CombinedOutput()

	if err != nil {
		return &mcp.CallToolResult{
			Content: []interface{}{
				map[string]interface{}{
					"type": "text",
					"text": fmt.Sprintf("Error: %v\nOutput: %s", err, string(output)),
				},
			},
			IsError: true,
		}, nil
	}

	return &mcp.CallToolResult{
		Content: []interface{}{
			map[string]interface{}{
				"type": "text",
				"text": string(output),
			},
		},
	}, nil
}

// Start begins listening for MCP connections
func (g *GitShekMCPServer) Start() error {
	return server.ServeStdio(g.server)
}
