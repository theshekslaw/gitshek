package cmd

import (
	"fmt"
	"log"

	"gitshek/internal/engine/keys"
	"github.com/spf13/cobra"
)

var profileListCmd = &cobra.Command{
	Use:   "profile-list",
	Short: "List all SSH key profiles",
	Run: func(cmd *cobra.Command, args []string) {
		profiles, activeProfile, err := keys.ListProfiles()
		if err != nil {
			log.Fatalf("❌ Failed to list profiles: %v", err)
		}

		if len(profiles) == 0 {
			fmt.Println("⚠️  No profiles found.")
			fmt.Println("\n💡 Create a profile with: gitshek profile-add <name> <ssh-key-name> --email <email>")
			return
		}

		fmt.Printf("📚 Found %d profile(s):\n\n", len(profiles))

		for _, profile := range profiles {
			marker := " "
			if profile.Name == activeProfile {
				marker = "✅"
			}

			fmt.Printf("%s %s\n", marker, profile.Name)
			fmt.Printf("   SSH Key: %s\n", profile.SSHKeyPath)
			fmt.Printf("   Email: %s\n", profile.Email)
			fmt.Printf("   Host: %s\n\n", profile.Host)
		}

		if activeProfile != "" {
			fmt.Printf("👉 Active profile: %s\n", activeProfile)
		} else {
			fmt.Println("💡 Use 'gitshek profile-use <name>' to activate a profile")
		}
	},
}

func init() {
	rootCmd.AddCommand(profileListCmd)
}
