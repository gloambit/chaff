package report

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// DefaultName defines report naming format.
func DefaultName() string {
	return "chaff-report-" + time.Now().Format("2006-01-02T15-04-05") + ".md"
}

// Write creates report file and calls markdown to write into it.
func Write(path string, r Report, force bool) error {
	if filepath.Ext(path) != ".md" {
		return fmt.Errorf("report file must end in .md: %s", path)
	}
	if !force {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("%s already exists (use --force to overwrite)", path)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := Markdown(f, r); err != nil {
		f.Close()
		return err
	}
	return f.Close()

}
