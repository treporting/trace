//go:build unit

package storage

import "testing"

// A column stands in the views its head says, since 2026-12-03, and in the
// key's where the head has no such column or names none.
func Test_HeadStandsInItsOwnViews(t *testing.T) {

	head := Head{{Key: "r2", Views: "swe"}, {Key: "r3"}}
	for _, c := range []struct {
		key, view string
		want      bool
	}{
		{"r2", "swe", true},  // the head's
		{"r2", "sys", false}, // the key's sys is not asked
		{"r3", "sys", true},  // none in the head: the key's
		{"r5", "swe", true},  // not in the head: the key's
		{"r5", "sys", false},
		{"zz", "sys", false}, // no such key
	} {
		if got := head.StandsIn(c.key, c.view); got != c.want {
			t.Errorf("StandsIn(%s, %s) = %v, want %v", c.key, c.view, got, c.want)
		}
	}
}

// A head that names d1 and no view for it: d1 stands in none of the views.
//
// @implements TC_125@1.1.1
func Test_TheDocumentsStandInNoView(t *testing.T) {

	head, err := ColumnsOfHeader([]NamedColumn{{Key: "d1", Name: "DOC"}, {Key: "r5", Name: "SWE.1"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, view := range []string{"sys", "swe", "risk"} {
		if Head(head).StandsIn("d1", view) {
			t.Errorf("d1 stands in %s", view)
		}
	}
	if !Head(head).StandsIn("r5", "swe") {
		t.Errorf("r5 stands in no swe; the check would pass on nothing")
	}
}
