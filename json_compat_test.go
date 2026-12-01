package cliformat_test

import (
	"bytes"
	jsonv1 "encoding/json"
	"testing"

	"github.com/datatug/cliformat"
)

func TestWriteListJSONPreservesLegacyWireFormat(t *testing.T) {
	type row struct {
		Disabled bool           `json:"disabled,omitempty"`
		Count    int            `json:"count,omitempty"`
		Tags     []string       `json:"tags"`
		Value    any            `json:"value,omitempty"`
		Nested   map[string]any `json:"nested,omitempty"`
	}
	for name, items := range map[string][]row{
		"nil list":                      nil,
		"empty list":                    {},
		"zero fields and nested values": {{Value: "", Nested: map[string]any{"z": "<html>", "a": []string{}}}},
	} {
		t.Run(name, func(t *testing.T) {
			want, err := jsonv1.MarshalIndent(items, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			var got bytes.Buffer
			if err := cliformat.WriteList(&got, "json", items, func(row) string { return "" }); err != nil {
				t.Fatal(err)
			}
			if got.String() != string(want)+"\n" {
				t.Fatalf("JSON output changed: got %q, want %q", got.String(), string(want)+"\n")
			}
		})
	}
}
