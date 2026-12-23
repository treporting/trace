//go:build unit

package model

import (
	"testing"
)

// the thresholds a component's colour hangs on
//
// Written out as cases rather than as the formula again, so a change to the
// shares has to be made here too and cannot slip through as a typo.
func Test_TheSharesDecideTheState(t *testing.T) {

	cases := []struct {
		name                   string
		draft, approved, total int
		want                   string
	}{
		{"nothing at all", 0, 0, 0, ""},
		{"all draft", 100, 0, 100, "draft"},
		{"a tenth in draft", 10, 90, 100, "draft"},
		{"just over a twentieth", 6, 94, 100, "draft"},
		{"exactly a twentieth is not over it", 5, 90, 100, "review"},
		{"under the threshold, not yet approved", 4, 90, 100, "review"},
		{"nineteen of twenty approved is not over it", 5, 95, 100, "review"},
		{"just over nineteen of twenty", 4, 96, 100, "approved"},
		{"every one approved", 0, 100, 100, "approved"},
		{"one requirement, in draft", 1, 0, 1, "draft"},
		{"one requirement, approved", 0, 1, 1, "approved"},
	}

	for _, c := range cases {
		if got := stateOfShares(c.draft, c.approved, c.total); got != c.want {
			t.Errorf("%s: draft=%d approved=%d of %d gives %q, want %q",
				c.name, c.draft, c.approved, c.total, got, c.want)
		}
	}
}
