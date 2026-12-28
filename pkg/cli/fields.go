package cli

import (
	"fmt"

	"github.com/gloambit/chaff/pkg/flatten"
	"github.com/gloambit/chaff/pkg/jsonl"
	"github.com/gloambit/chaff/pkg/report"
	"github.com/gloambit/chaff/pkg/stats"
	"github.com/spf13/cobra"
)

var fieldsCmd = &cobra.Command{
	Use:   "fields <file>",
	Short: "Show the most common values of each field in a JSON-lines log",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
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
		opt := report.Options{MinSeen: fieldsMinSeen, RareUnder: fieldsRareUnder, AllFields: fieldsAll}
		rep := report.Build(args[0], r.Lines, r.Skipped, c, opt)
		path := fieldsOut
		if path == "" {
			path = report.DefaultName()
		}
		if err := report.Write(path, rep, fieldsForce); err != nil {
			return err
		}
		fmt.Printf("%d fields: %d shown, %d skipped as all-unique\n", rep.Fields, rep.Fields-len(rep.Skipped), len(rep.Skipped))
		fmt.Printf("report written to %s\n", path)
		return nil
	},
}

var (
	fieldsTop       int
	fieldsMinSeen   int
	fieldsAll       bool
	fieldsOut       string
	fieldsForce     bool
	fieldsRareUnder int
)

func init() {
	fieldsCmd.Flags().IntVar(&fieldsTop, "top", 5, "how many top values to show per field")
	fieldsCmd.Flags().IntVar(&fieldsMinSeen, "min-seen", 10, "only skip an all-unique field if it was seen at least this many times")
	fieldsCmd.Flags().BoolVar(&fieldsAll, "all-fields", false, "show every field, including all-unique ones")
	fieldsCmd.Flags().StringVarP(&fieldsOut, "output", "o", "", "output fields to a file")
	fieldsCmd.Flags().BoolVar(&fieldsForce, "force", false, "overwrites an existing file")
	fieldsCmd.Flags().IntVar(&fieldsRareUnder, "rare-under", 5, "show fields that appear in fewer events and sort into compact rare table.")
	rootCmd.AddCommand(fieldsCmd)
}
