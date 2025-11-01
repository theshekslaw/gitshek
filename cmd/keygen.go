package cmd

import (
	"fmt"
	"log"
	"gitshek/internal/engine/keys"
	"github.com/spf13/cobra"
)

var keygenCmd = &cobra.Command{
	Use:   "keygen [key-name]",
	Short: "Generate a new SSH key pair",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		keyName := args[0]
		fmt.Printf("🔑 Generating SSH key: %s\n\n", keyName)

		_, err := keys.GenerateSSHKey(keyName)
		if err != nil {
			log.Fatalf("❌ Failed to generate SSH key: %v", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(keygenCmd)
}
