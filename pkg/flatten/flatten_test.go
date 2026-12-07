package flatten

import (
	"encoding/json"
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
