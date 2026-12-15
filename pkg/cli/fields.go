package cli

import (
	"fmt"

	"github.com/gloambit/chaff/pkg/jsonl"
	"github.com/spf13/cobra"
)

var fieldsCmd = &cobra.Command{
	Use:   "fields <file>",
	Short: "Show the most common values of each field in a JSON-lines log",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		r := jsonl.Open(args[0])
		events := 0
		for range r.Events() {
			events++
		}
		if err := r.Err(); err != nil {
			return err
		}
		fmt.Printf("read %d lines: %d events, %d skipped\n", r.Lines, events, r.Skipped)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(fieldsCmd)
}
