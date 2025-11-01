package cmd

import (
	"fmt"
	"log"
	"gitshek/internal/engine/providers"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with GitHub to manage SSH keys automatically",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(" Starting GitHub login...")

		if err := providers.StartGitHubDeviceLogin(); err != nil {
			log.Fatalf("Login failed: %v", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(loginCmd)
}
