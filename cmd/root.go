package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "reddit-scanner",
	Short: "🔍 Reddit Niche Pain Point Scanner",
	Long:  "Scan Reddit subreddits for pain points, tool complaints, and app opportunities.",
}

func Execute() error {
	return rootCmd.Execute()
}
