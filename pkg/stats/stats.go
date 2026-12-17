package stats

import (
	"slices"
	"strings"
)

// Field stores the counts for one field.
type Field struct {
	Seen     int
	Collided int
	Values   map[string]int
}

// Counter is the counts for entire file with field per field name.
type Counter struct {
	Events int
	Fields map[string]*Field
}

// NewCounter just returns a empty Counter.
func NewCounter() *Counter {
	return &Counter{Fields: map[string]*Field{}}
}

// Add counts a flattened event.
func (c *Counter) Add(flat map[string]string, collided []string) {
	c.Events++
	for key, val := range flat {
		f, ok := c.Fields[key]
		if !ok {
			f = &Field{Values: map[string]int{}}
			c.Fields[key] = f
		}
		f.Seen++
		f.Values[val]++
	}
	for _, key := range collided {
		c.Fields[key].Collided++
	}
}

// ValueCount is one value that a field had, and the number of events it appeared in.
type ValueCount struct {
	Value string
	Count int
}

// Top copies map entries into an empty list, sorting biggest count to smallest (alphabetical order to settle ties), and culls by the n most common values.
func (f *Field) Top(n int) []ValueCount {
	list := make([]ValueCount, 0, len(f.Values))
	for v, c := range f.Values {
		list = append(list, ValueCount{Value: v, Count: c})
	}
	slices.SortFunc(list, func(a, b ValueCount) int {
		if a.Count != b.Count {
			return b.Count - a.Count
		}
		return strings.Compare(a.Value, b.Value)
	})
	if len(list) > n {
		list = list[:n]
	}
	return list
}

// AllUnique compares amount of entries with Seen.
func (f *Field) AllUnique() bool {
	return len(f.Values) == f.Seen
}
