package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var fieldsCmd = &cobra.Command{
	Use:   "fields <file>",
	Short: "Show the most common values of each field in a JSON-lines log",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("reading", args[0])
		return nil
	},
}

func init() {
	rootCmd.AddCommand(fieldsCmd)
}
