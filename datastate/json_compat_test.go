package datastate

import (
	jsonv1 "encoding/json"
	"testing"
)

func TestRowSortKeyLegacyCompatibility(t *testing.T) {
	row := Row{
		"z":    []string(nil),
		"html": "<tag>&val",
		"a":    map[string]any{"y": 2, "x": 1},
	}
	want, err := jsonv1.Marshal(row)
	if err != nil {
		t.Fatalf("legacy marshal row: %v", err)
	}
	if got := rowSortKey(row, nil); got != string(want) {
		t.Fatalf("rowSortKey = %q, want legacy %q", got, string(want))
	}
}
