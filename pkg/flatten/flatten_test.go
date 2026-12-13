package flatten

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
)

func TestScalar(t *testing.T) {
	tests := []struct {
		in     any
		want   string
		wantOK bool
	}{
		{in: "hi", want: "hi", wantOK: true},
		{in: json.Number("4688"), want: "4688", wantOK: true},
		{in: 1.5, want: "1.5", wantOK: true},
		{in: true, want: "true", wantOK: true},
		{in: nil, want: "", wantOK: true},
		{in: map[string]any{}, want: "", wantOK: false},
	}
	for _, tc := range tests {
		got, ok := scalar(tc.in)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("scalar(%v) = %q, %v; want %q, %v", tc.in, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestQuoteIfNeeded(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: `abc`, want: `abc`},
		{in: ``, want: `""`},
		{in: `a b`, want: `"a b"`},
		{in: `say "hi"`, want: `"say \"hi\""`},
		{in: `C:\Program Files\x`, want: `"C:\Program Files\x"`},
		{in: `C:\My Dir\`, want: `"C:\My Dir\\"`},
	}
	for _, tc := range tests {
		got := quoteIfNeeded(tc.in)
		if got != tc.want {
			t.Errorf("quoteIfNeeded(%q) = %q; want %q", tc.in, got, tc.want)
		}
	}
}

func TestPut(t *testing.T) {
	out := map[string]string{}
	collided := map[string]bool{}
	put(out, collided, "a", "1")
	put(out, collided, "b", "x y")
	put(out, collided, "b", "z")
	put(out, collided, "b", "w v")
	if out["a"] != "1" {
		t.Errorf("out[a] = %q; want %q", out["a"], "1")
	}
	if collided["a"] {
		t.Errorf("a should not be collided")
	}
	if out["b"] != `"x y" z "w v"` {
		t.Errorf("out[b] = %q; want %q", out["b"], `"x y" z "w v"`)
	}
	if !collided["b"] {
		t.Errorf("b should be collided")
	}
}

func TestMap(t *testing.T) {
	tests := []struct {
		in       string
		want     map[string]string
		wantKeys []string
	}{
		{
			in:   `{"user": "bob", "process": {"pid": 42}}`,
			want: map[string]string{"user": "bob", "process.pid": "42"},
		},
		{
			in:   `{"args": ["-k", "a b"]}`,
			want: map[string]string{"args": `-k "a b"`, "args.0": "-k", "args.1": "a b"},
		},
		{
			in:   `{"tags": {}, "list": [], "user": null}`,
			want: map[string]string{"tags": "", "list": "", "user": ""},
		},
		{
			in:       `{"a.b": "1", "a": {"b": "2"}}`,
			want:     map[string]string{"a.b": "2 1"},
			wantKeys: []string{"a.b"},
		},
	}
	for _, tc := range tests {
		m, err := Decode([]byte(tc.in))
		if err != nil {
			t.Fatalf("Decode(%s): %v", tc.in, err)
		}
		got, keys := Map(m)
		if !maps.Equal(got, tc.want) {
			t.Errorf("Map(%s) = %v; want %v", tc.in, got, tc.want)
		}
		if !slices.Equal(keys, tc.wantKeys) {
			t.Errorf("Map(%s) keys = %v; want %v", tc.in, keys, tc.wantKeys)
		}
	}
}
