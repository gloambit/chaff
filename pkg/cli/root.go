package cli

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "chaff",
	Short: "Find out why detection rules fire on benign activity",
}

func Execute() error {
	return rootCmd.Execute()
}
