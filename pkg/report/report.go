package report

import (
	"github.com/gloambit/chaff/pkg/stats"
)

// Place is the position in the report.
type Place int

const (
	Section Place = iota
	Rare
	Constant
	Skipped
)

// Options holds settings that control how the report is built.
type Options struct {
	Top       int
	MinSeen   int
	RareUnder int
	Dominant  int
	AllFields bool
}

// place decides where a field goes in the report.
func place(f *stats.Field, opt Options) Place {
	if !opt.AllFields && f.AllUnique() && f.Seen >= opt.MinSeen {
		return Skipped
	}
	if len(f.Values) == 1 {
		return Constant
	}
	if f.Seen < opt.RareUnder {
		return Rare
	}
	return Section
}
