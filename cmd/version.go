package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show TAI version information",
	Long: `Display the current version of TAI (TerminalAI) and build information.

This command shows the version number that was set during the build process.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("TAI (TerminalAI) v%s\n", getVersion())
		fmt.Println("A cross-platform CLI tool for AI-powered terminal assistance")
		fmt.Println("Repository: https://github.com/ahur-system/tai")
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
