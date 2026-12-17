package cli

import (
	"fmt"

	"github.com/gloambit/chaff/pkg/flatten"
	"github.com/gloambit/chaff/pkg/jsonl"
	"github.com/gloambit/chaff/pkg/stats"
	"github.com/spf13/cobra"
)

var fieldsCmd = &cobra.Command{
	Use:   "fields <file>",
	Short: "Show the most common values of each field in a JSON-lines log",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		r := jsonl.Open(args[0])
		c := stats.NewCounter()
		for ev := range r.Events() {
			flat, collided := flatten.Map(ev)
			c.Add(flat, collided)
		}
		if err := r.Err(); err != nil {
			return err
		}
		fmt.Printf("read %d lines: %d events, %d skipped\n", r.Lines, c.Events, r.Skipped)
		shown, skipped := 0, 0
		for _, f := range c.Fields {
			if !fieldsAll && f.AllUnique() && f.Seen >= fieldsMinSeen {
				skipped++
				continue
			}
			shown++
		}
		fmt.Printf("%d fields: %d shown, %d skipped as all-unique\n", len(c.Fields), shown, skipped)
		return nil
	},
}

var (
	fieldsTop     int
	fieldsMinSeen int
	fieldsAll     bool
)

func init() {
	fieldsCmd.Flags().IntVar(&fieldsTop, "top", 5, "how many top values to show per field")
	fieldsCmd.Flags().IntVar(&fieldsMinSeen, "min-seen", 10, "only stop an all-unique field if it was seen at least this many times")
	fieldsCmd.Flags().BoolVar(&fieldsAll, "all-fields", false, "show every field, including all-unique ones")
	rootCmd.AddCommand(fieldsCmd)
}
