package cmd

import (
	"fmt"
	"log"
	"gitshek/internal/engine/config"
	"gitshek/internal/engine/providers"
	"github.com/spf13/cobra"
)

var reposListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all your GitHub repositories",
	Run: func(cmd *cobra.Command, args []string) {
		token, err := config.LoadGitHubToken()
		if err != nil {
			log.Fatalf("❌ %v", err)
		}

		fmt.Println("📦 Fetching repositories...")
		repos, err := providers.ListRepositories(token)
		if err != nil {
			log.Fatalf("❌ Failed to fetch repositories: %v", err)
		}

		if len(repos) == 0 {
			fmt.Println("No repositories found.")
			return
		}

		fmt.Printf("\n✅ Found %d repositories:\n\n", len(repos))
		for _, repo := range repos {
			visibility := "public"
			if repo.Private {
				visibility = "private"
			}
			fmt.Printf("  • %s (%s)\n", repo.FullName, visibility)
			if repo.Description != "" {
				fmt.Printf("    %s\n", repo.Description)
			}
			fmt.Printf("    🔗 %s\n", repo.SSHURL)
			fmt.Println()
		}
	},
}

var reposCmd = &cobra.Command{
	Use:   "repos",
	Short: "Manage GitHub repositories",
}

func init() {
	reposCmd.AddCommand(reposListCmd)
	rootCmd.AddCommand(reposCmd)
}
