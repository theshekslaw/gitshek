package cmd

import (
	"fmt"
	"log"

	"gitshek/internal/engine/config"
	"gitshek/internal/engine/providers"
	"github.com/spf13/cobra"
)

var keyVerifyCmd = &cobra.Command{
	Use:   "key-verify",
	Short: "List all SSH keys on your GitHub account",
	Run: func(cmd *cobra.Command, args []string) {
		token, err := config.LoadGitHubToken()
		if err != nil {
			log.Fatalf("❌ %v", err)
		}

		fmt.Println("🔍 Fetching SSH keys from GitHub...")

		keys, err := providers.ListSSHKeys(token)
		if err != nil {
			log.Fatalf("❌ Failed to fetch SSH keys: %v", err)
		}

		if len(keys) == 0 {
			fmt.Println("\n⚠️  No SSH keys found on your GitHub account.")
			return
		}

		fmt.Printf("\n✅ Found %d SSH key(s):\n\n", len(keys))
		for _, key := range keys {
			fmt.Printf("● %s (ID: %d)\n", key.Title, key.ID)
			fmt.Printf("  %s\n\n", key.Key[:50]+"...") // Show first 50 chars
		}
	},
}

func init() {
	rootCmd.AddCommand(keyVerifyCmd)
}
