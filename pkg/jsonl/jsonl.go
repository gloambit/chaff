package jsonl

import (
	"bufio"
	"iter"
	"os"

	"github.com/gloambit/chaff/pkg/flatten"
)

const maxLine = 10 * 1024 * 1024

// Reader reads events from a singular JSON-lines file and then keeps line and skip counts.
type Reader struct {
	Lines   int
	Skipped int
	path    string
	err     error
}

// Open grabs a file path then returns a reader for it without reading anything yet.
func Open(path string) *Reader {
	return &Reader{path: path}
}

// Events returns each valid event in one step for a range loop while bad lines get skipped and counted.
func (r *Reader) Events() iter.Seq[map[string]any] {
	return func(yield func(map[string]any) bool) {
		f, err := os.Open(r.path)
		if err != nil {
			r.err = err
			return
		}
		defer f.Close()

		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), maxLine)
		for sc.Scan() {
			r.Lines++
			ev, err := flatten.Decode(sc.Bytes())
			if err != nil {
				r.Skipped++
				continue
			}
			if !yield(ev) {
				return
			}
			r.err = sc.Err()
		}
	}
}

// Err just returns the error that stopped reading if any exist.
func (r *Reader) Err() error {
	return r.err
}
