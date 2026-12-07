package flatten

import (
	"bytes"
	"encoding/json"
)

// Decode transforms JSON data into a map, keeping numbers exact.
func Decode(data []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var m map[string]any
	err := dec.Decode(&m)
	return m, err
}
