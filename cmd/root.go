package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gitshek",
	Short: "GitShek CLI",
	Long:  "GitShek helps manage SSH keys and profiles.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("GitShek CLI")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
