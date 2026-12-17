package stats

import (
	"slices"
	"testing"
)

func TestTop(t *testing.T) {
	f := &Field{Seen: 6, Values: map[string]int{"b": 2, "a": 2, "c": 1, "d": 1}}
	got := f.Top(3)
	want := []ValueCount{{"a", 2}, {"b", 2}, {"c", 1}}
	if !slices.Equal(got, want) {
		t.Errorf("Top(3) = %v; want %v", got, want)
	}
	if got := f.Top(10); len(got) != 4 {
		t.Errorf("Top(10) returned %d values; want 4", len(got))
	}
}

func TestAllUnique(t *testing.T) {
	if !(&Field{Seen: 2, Values: map[string]int{"x": 1, "y": 1}}).AllUnique() {
		t.Errorf("x,y should be all unique")
	}
	if (&Field{Seen: 2, Values: map[string]int{"x": 2}}).AllUnique() {
		t.Errorf("x,x should not be all unique")
	}
}
