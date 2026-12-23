//go:build unit

package generator

import (
	"testing"

	"github.com/treporting/trace/storage"
)

// allRevisions is every revision of the configuration, release 1 first.
func allRevisions() []storage.Revision {
	all := make([]storage.Revision, len(configured().Revisions))
	for i := range all {
		all[i] = RevisionAt(i + 1)
	}
	return all
}

// Test_TheSharesOfARevisionAddToOne holds the table itself: a revision that
// does not hand out all of its items leaves the rest to the settled state by
// accident rather than by the table saying so.
// @implements TC_102@1.1.1
func Test_TheSharesOfARevisionAddToOne(t *testing.T) {
	for i, rev := range allRevisions() {
		sum := rev.DraftShare + rev.ReviewShare + rev.SettledShare
		if sum < 0.999 || sum > 1.001 {
			t.Errorf("revision %d: draft %.2f + review %.2f + settled %.2f = %.3f, want 1",
				i+1, rev.DraftShare, rev.ReviewShare, rev.SettledShare, sum)
		}
		if rev.FailedShare < 0 || rev.FailedShare > 1 {
			t.Errorf("revision %d: failed share %.2f is outside 0 to 1", i+1, rev.FailedShare)
		}
	}
}

// Test_TheStatesComeOutAtTheirShare holds what stateRun is for: over a
// run the counts land on the share exactly, not near it. The rule it
// replaced gave 40/31.9/28.1 where the table asked for 40/30/30.
// @implements TC_103@1.1.1
func Test_TheStatesComeOutAtTheirShare(t *testing.T) {
	for i, rev := range allRevisions() {
		for _, walk := range []int{10, 100, 7650} {
			var run stateRun
			counted := [3]int{}
			for n := 0; n < walk; n++ {
				counted[run.next([3]fraction{
					shareBetween(rev.DraftShare, 0, 0, 1),
					shareBetween(rev.ReviewShare, 0, 0, 1),
					shareBetween(rev.SettledShare, 0, 0, 1),
				})]++
			}
			shares := [3]float64{rev.DraftShare, rev.ReviewShare, rev.SettledShare}
			for k, soll := range shares {
				expected := soll * float64(walk)
				if float64(counted[k]) < expected-1 || float64(counted[k]) > expected+1 {
					t.Errorf("revision %d over %d items: state %d came out %d, want %.1f",
						i+1, walk, k, counted[k], expected)
				}
			}
		}
	}
}

// Test_AShareBetweenRevisionsIsExact: the last library
// of a release carries the share of the next revision exactly, and n times a
// share reaches the whole number it should.
//
//	In floating point the last library of release 3 failed at 0.0999...
//	where the next revision asks for 0.1, so the tenth result of it passed.
//
// @implements TC_99@1.1.1
func Test_AShareBetweenRevisionsIsExact(t *testing.T) {
	for _, c := range []struct {
		from, to float64
		i, n     int
		want     fraction
	}{
		{0.5, 0.1, 2, 3, fraction{1, 10}},
		{0.05, 0.02, 5, 6, fraction{1, 50}},
		{0.5, 0.1, 0, 3, fraction{1, 2}},
		{0.5, 0.1, 1, 3, fraction{3, 10}},
		{0.4, 0.2, 0, 1, fraction{2, 5}},
	} {
		if got := shareBetween(c.from, c.to, c.i, c.n); got != c.want {
			t.Errorf("library %d of %d between %v and %v: %v, want %v", c.i, c.n, c.from, c.to, got, c.want)
		}
	}
	if got := floorOf(fraction{1, 10}, 10); got != 1 {
		t.Errorf("ten times a tenth rounded down is %d, want 1", got)
	}
}
