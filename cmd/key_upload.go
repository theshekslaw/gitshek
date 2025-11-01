package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gitshek/internal/engine/config"
	"gitshek/internal/engine/providers"
	"github.com/spf13/cobra"
)

var keyUploadCmd = &cobra.Command{
	Use:   "key-upload [key-name]",
	Short: "Upload SSH public key to GitHub",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		keyName := args[0]
		
		token, err := config.LoadGitHubToken()
		if err != nil {
			log.Fatalf("❌ %v", err)
		}

		home, err := os.UserHomeDir()
		if err != nil {
			log.Fatalf("❌ Failed to get home directory: %v", err)
		}

		publicKeyPath := filepath.Join(home, ".ssh", keyName+".pub")
		publicKeyBytes, err := os.ReadFile(publicKeyPath)
		if err != nil {
			log.Fatalf("❌ Failed to read public key from %s: %v", publicKeyPath, err)
		}

		publicKey := strings.TrimSpace(string(publicKeyBytes))

		fmt.Printf("🚀 Uploading SSH key '%s' to GitHub...\n", keyName)

		if err := providers.UploadSSHKey(token, keyName, publicKey); err != nil {
			log.Fatalf("❌ Failed to upload SSH key: %v", err)
		}

		fmt.Println("✅ SSH key uploaded successfully to GitHub!")
	},
}

func init() {
	rootCmd.AddCommand(keyUploadCmd)
}
