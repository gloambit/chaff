package flatten

import (
	"bytes"
	"encoding/json"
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
