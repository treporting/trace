//go:build unit

package extract

import (
	"testing"

	configuration "github.com/treporting/connector/configuration"
	process "github.com/treporting/connector/process"
)

// A column takes its views from the configuration where it names them, and
// keeps the key's where it does not. Since 2026-12-03. It keeps every prefix
// the configuration names for it.
//
// @implements TC_238@1.1.1, TC_239@1.1.1
func Test_ColumnsOfHeadTakeTheViewsOfTheConfiguration(t *testing.T) {

	columns, err := columnsOfHead([]configuration.Column{
		{Key: "r2", Name: "TOOL", Prefix: configuration.Prefixes{"TOOL"}, Views: "swe"},
		{Key: "r5", Name: "SR", Prefix: configuration.Prefixes{"SR"}},
		{Key: "r3", Name: "ARC", Prefix: configuration.Prefixes{"ARC", "ARCR", "ARCD"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []struct{ key, views, prefix string }{
		{"r2", "swe", "TOOL"},
		{"r5", "swe", "SR"},
		//	a column of several prefixes keeps every one
		{"r3", "sys", "ARC,ARCR,ARCD"},
	} {
		if c := columns[i]; c.Key != want.key || c.Views != want.views || c.Prefix != want.prefix {
			t.Errorf("column %d: key %q views %q prefix %q, want %q %q %q",
				i, c.Key, c.Views, c.Prefix, want.key, want.views, want.prefix)
		}
	}
}

// A column of several prefixes holds every object whose key begins with one
// of them: ARC, ARCR and ARCD of r3, as the hello of a run reads the head.
//
// @implements TC_240@1.1.1
func Test_ColumnOfPrefix_EveryPrefixOfAColumn(t *testing.T) {

	config := `organization: treporting
rproject:
  name: product
  repositories:
    - name: specs-and-deploy-product
      head:
        - {key: r3, name: ARC, prefix: [ARC, ARCR, ARCD]}
        - {key: r5, name: SR, prefix: SR}
releases:
  P1: {}
`
	e := &extractor{kept: map[string]*document{}}
	answer := e.handle(process.Request{Op: "hello", Project: "product", System: "GITHUB/treporting/specs-and-deploy-product",
		Repository: "specs-and-deploy-product", Configuration: []byte(config)})
	if answer.Error != "" {
		t.Fatal(answer.Error)
	}
	for prefix, want := range map[string]string{"ARC": "r3", "ARCR": "r3", "ARCD": "r3", "SR": "r5"} {
		if got := e.columnOfPrefix["GITHUB/treporting/specs-and-deploy-product"][prefix]; got != want {
			t.Errorf("%s stands in %q, want %s", prefix, got, want)
		}
	}
}
