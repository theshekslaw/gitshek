package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"gitshek/internal/engine/keys"
	"github.com/spf13/cobra"
)

var (
	profileEmail string
	profileHost  string
)

var profileAddCmd = &cobra.Command{
	Use:   "profile-add [profile-name] [ssh-key-name]",
	Short: "Add a new SSH key profile (e.g., work, personal)",
	Long:  `Add a new SSH key profile with a name, SSH key, email, and host.`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		profileName := args[0]
		sshKeyName := args[1]

		home, err := os.UserHomeDir()
		if err != nil {
			log.Fatalf("❌ Failed to get home directory: %v", err)
		}

		sshKeyPath := filepath.Join(home, ".ssh", sshKeyName)

		if profileEmail == "" {
			log.Fatal("❌ Email is required. Use --email flag")
		}

		if profileHost == "" {
			profileHost = "github.com" // Default to GitHub
		}

		fmt.Printf("➕ Adding profile '%s'...\n", profileName)

		if err := keys.AddProfile(profileName, sshKeyPath, profileEmail, profileHost); err != nil {
			log.Fatalf("❌ Failed to add profile: %v", err)
		}

		fmt.Printf("✅ Profile '%s' added successfully!\n", profileName)
		fmt.Printf("   SSH Key: %s\n", sshKeyPath)
		fmt.Printf("   Email: %s\n", profileEmail)
		fmt.Printf("   Host: %s\n", profileHost)
		fmt.Printf("\n💡 Use 'gitshek profile-use %s' to switch to this profile\n", profileName)
	},
}

func init() {
	profileAddCmd.Flags().StringVarP(&profileEmail, "email", "e", "", "Git email for this profile (required)")
	profileAddCmd.Flags().StringVar(&profileHost, "host", "github.com", "Git host (default: github.com)")
	profileAddCmd.MarkFlagRequired("email")
	rootCmd.AddCommand(profileAddCmd)
}
