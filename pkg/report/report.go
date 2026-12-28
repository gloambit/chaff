package report

import (
	"slices"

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
	MinSeen   int
	RareUnder int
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

// Report holds the header + skipped list so that build can fill it in from the counter.
type Report struct {
	File     string
	Lines    int
	Events   int
	BadLines int
	Fields   int
	Skipped  []string
}

// Build takes reading num + settings + counter then turns it into a report.
func Build(file string, lines, badLines int, c *stats.Counter, opt Options) Report {
	r := Report{File: file, Lines: lines, Events: c.Events, BadLines: badLines, Fields: len(c.Fields)}
	for name, f := range c.Fields {
		if place(f, opt) == Skipped {
			r.Skipped = append(r.Skipped, name)
		}
	}
	slices.Sort(r.Skipped)
	return r
}
