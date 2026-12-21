package report

import (
	"testing"

	"github.com/gloambit/chaff/pkg/stats"
)

func TestPlace(t *testing.T) {
	def := Options{MinSeen: 3, RareUnder: 5}
	tests := []struct {
		f    *stats.Field
		opt  Options
		want Place
	}{
		{f: &stats.Field{Seen: 3, Values: map[string]int{"x": 3}}, opt: def, want: Constant},
		{f: &stats.Field{Seen: 3, Values: map[string]int{"a": 1, "b": 1, "c": 1}}, opt: def, want: Skipped},
		{f: &stats.Field{Seen: 3, Values: map[string]int{"a": 2, "b": 1}}, opt: def, want: Rare},
		{f: &stats.Field{Seen: 6, Values: map[string]int{"a": 4, "b": 2}}, opt: def, want: Section},
		{f: &stats.Field{Seen: 3, Values: map[string]int{"a": 1, "b": 1, "c": 1}}, opt: Options{MinSeen: 3, RareUnder: 5, AllFields: true}, want: Rare}}
	for _, tc := range tests {
		got := place(tc.f, tc.opt)
		if got != tc.want {
			t.Errorf("place(%v) = %v; want %v", tc.f, got, tc.want)
		}
	}
}
