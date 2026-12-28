package report

import (
	"fmt"
	"io"
	"strings"
)

// Markdown writes the report into w.
func Markdown(w io.Writer, r Report) error {
	shown := r.Fields - len(r.Skipped)
	_, err := fmt.Fprintf(w, "# chaff fields report\n\n- File: `%s`\n- Read %d lines: %d events, %d bad lines\n- Fields: %d (%d shown, %d skipped as all-unique)\n",
		r.File, r.Lines, r.Events, r.BadLines, r.Fields, shown, len(r.Skipped))
	if err != nil {
		return err
	}
	if len(r.Skipped) == 0 {
		return nil
	}
	_, err = fmt.Fprintf(w, "\n## Skipped fields (all-unique)\n\n`%s`\n\nUse --all-fields to show them.\n", strings.Join(r.Skipped, "`, `"))
	return err
}
