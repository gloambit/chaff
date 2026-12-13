package flatten

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Decode transforms JSON data into a map, keeping numbers exact.
func Decode(data []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var m map[string]any
	err := dec.Decode(&m)
	return m, err
}

// scalar takes a value from Decode, and turns it into text. The bool is for reporting false for maps and arrays.
func scalar(v any) (string, bool) {
	switch x := v.(type) {
	case string:
		return x, true
	case json.Number:
		return x.String(), true
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), true
	case bool:
		return strconv.FormatBool(x), true
	case nil:
		return "", true
	default:
		return "", false
	}
}

// quoteIfNeeded keeps different command lines from appearing identical when grouping.
func quoteIfNeeded(s string) string {
	if s != "" && !strings.ContainsAny(s, " \"") {
		return s
	}
	var b strings.Builder
	b.WriteByte('"')
	slashes := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\':
			slashes++
		case '"':
			b.WriteString(strings.Repeat(`\`, slashes))
			b.WriteByte('\\')
			slashes = 0
		default:
			slashes = 0
		}
		b.WriteByte(c)
	}
	b.WriteString(strings.Repeat(`\`, slashes))
	b.WriteByte('"')
	return b.String()

}

// put adds one key to the output map and records collisions.
func put(out map[string]string, collided map[string]bool, key, val string) {
	old, exists := out[key]
	if !exists {
		out[key] = val
		return
	}
	if !collided[key] {
		old = quoteIfNeeded(old)
	}
	out[key] = old + " " + quoteIfNeeded(val)
	collided[key] = true
}

// walk meets every value in a nested event then builds a flat key for every value along the way.
func walk(prefix string, v any, out map[string]string, collided map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		if prefix != "" && len(x) == 0 {
			put(out, collided, prefix, "")
			return
		}
		for _, k := range slices.Sorted(maps.Keys(x)) {
			key := k
			if prefix != "" {
				key = prefix + "." + key
			}
			walk(key, x[k], out, collided)
		}
	case []any:
		if len(x) == 0 {
			put(out, collided, prefix, "")
			return
		}
		parts := make([]string, 0, len(x))
		allScalar := true
		for i, el := range x {
			walk(prefix+"."+strconv.Itoa(i), el, out, collided)
			s, ok := scalar(el)
			if !ok {
				allScalar = false
				continue
			}
			parts = append(parts, quoteIfNeeded(s))
		}
		if allScalar {
			put(out, collided, prefix, strings.Join(parts, " "))
		}
	default:
		s, _ := scalar(v)
		put(out, collided, prefix, s)
	}
}

// Map takes a decoded event then flattens it and returns flat key value pairs, in addition to a sorted list of keys that collided.
func Map(m map[string]any) (map[string]string, []string) {
	out := map[string]string{}
	collided := map[string]bool{}
	walk("", m, out, collided)
	keys := slices.Sorted(maps.Keys(collided))
	return out, keys
}
