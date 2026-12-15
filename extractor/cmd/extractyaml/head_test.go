package main

import (
	"testing"

	configuration "github.com/treporting/connector/configuration"
)

// A column takes its views from the configuration where it names them, and
// keeps the key's where it does not. Since 2026-12-03.
//
// @verifies SR_41@1.1.1
func Test_ColumnsOfHeadTakeTheViewsOfTheConfiguration(t *testing.T) {

	columns, err := columnsOfHead([]configuration.Column{
		{Key: "r2", Name: "TOOL", Prefix: "TOOL", Views: "swe"},
		{Key: "r5", Name: "SR", Prefix: "SR"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []struct{ key, views, prefix string }{
		{"r2", "swe", "TOOL"},
		{"r5", "swe", "SR"},
	} {
		if c := columns[i]; c.Key != want.key || c.Views != want.views || c.Prefix != want.prefix {
			t.Errorf("column %d: key %q views %q prefix %q, want %q %q %q",
				i, c.Key, c.Views, c.Prefix, want.key, want.views, want.prefix)
		}
	}
}
