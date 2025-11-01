package cmd

import (
	"fmt"
	"log"

	"gitshek/internal/engine/keys"
	"github.com/spf13/cobra"
)

var profileUseCmd = &cobra.Command{
	Use:   "profile-use [profile-name]",
	Short: "Switch to a different SSH key profile",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		profileName := args[0]

		fmt.Printf("🔄 Switching to profile '%s'...\n", profileName)

		if err := keys.SwitchProfile(profileName); err != nil {
			log.Fatalf("❌ Failed to switch profile: %v", err)
		}

		fmt.Printf("✅ Switched to profile '%s'!\n", profileName)
		fmt.Println("\n📝 Your SSH config has been updated.")
		fmt.Println("💡 Don't forget to update your global git email manually if needed:")
		fmt.Printf("   git config --global user.email \"your-email@example.com\"\n")
	},
}

func init() {
	rootCmd.AddCommand(profileUseCmd)
}
