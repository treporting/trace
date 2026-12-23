//go:build unit

package main

import (
	"reflect"
	"testing"
)

// The columns of an answer at a head whose column r5 holds one prefix: r5 by
// its name and that one prefix.
//
// @implements TC_58@1.1.1
func Test_columnsOf_onePrefix(t *testing.T) {

	got := columnsOf([]column{{Name: "SR", Key: "r5", Prefix: "SR", Kind: "requirement"}})
	if want := (headColumn{Name: "SR", Prefixes: []string{"SR"}}); !reflect.DeepEqual(got["r5"], want) {
		t.Errorf("r5 = %+v, want %+v", got["r5"], want)
	}
}

// The columns of an answer at a head whose column r3 holds several prefixes:
// r3 by its name and every prefix, in the order of the head.
//
// @implements TC_59@1.1.1
func Test_columnsOf_severalPrefixesInTheOrderOfTheHead(t *testing.T) {

	got := columnsOf([]column{{Name: "ARC", Key: "r3", Prefix: "ARC,ARCR,ARCD", Kind: "requirement"}})
	if want := (headColumn{Name: "ARC", Prefixes: []string{"ARC", "ARCR", "ARCD"}}); !reflect.DeepEqual(got["r3"], want) {
		t.Errorf("r3 = %+v, want %+v", got["r3"], want)
	}
}

// The columns of an answer at a head whose column h1 names no prefix: h1 by
// its name and an empty list, which an answer sends as [], not as null.
//
// @implements TC_60@1.1.1
func Test_columnsOf_noPrefix(t *testing.T) {

	got := columnsOf([]column{{Name: "HAZ/THR", Key: "h1", Kind: "hazard"}})
	if got["h1"].Name != "HAZ/THR" || got["h1"].Prefixes == nil || len(got["h1"].Prefixes) != 0 {
		t.Errorf("h1 = %#v, want its name and an empty list", got["h1"])
	}
}

// An answer of a tool carries the prefixes the reporter hands with the head:
// one for r4, none for h1.
//
// @implements TC_58@1.1.1, TC_60@1.1.1
func Test_maturity_columnsCarryThePrefixes(t *testing.T) {

	var asked []string
	session := connect(t, fakeReporter(t, &asked).URL)
	a, failed := call(t, session, "maturity", map[string]any{"rproject": "rproject-1.1"})
	if failed != "" {
		t.Fatal(failed)
	}
	if got := a.Columns["r4"]; got.Name != "SYS.1" || !reflect.DeepEqual(got.Prefixes, []string{"SYS1"}) {
		t.Errorf("r4 = %+v", got)
	}
	if got := a.Columns["h1"]; got.Name != "HARA" || got.Prefixes == nil || len(got.Prefixes) != 0 {
		t.Errorf("h1 = %#v", got)
	}
}
