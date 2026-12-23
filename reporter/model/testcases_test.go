//go:build unit

package model

import (
	"testing"

	model "github.com/treporting/trace/storage"
)

// the testcase columns of HeaderASPICE, by key
//
//	What the tests tab sends. It was TestcaseLevels, a list of the six names
//	in the package itself, until 2026-10-15 - the route reads the kind off the
//	key now, and the list is only the tests' own.
var testcaseKeys = []string{"r7tc", "r6tc", "r5tc", "r3tc", "r2tc", "r1tc"}

func testcaseFilter() model.FilterTrace {
	return model.FilterTrace{
		Organization: "organization-1",
		RProject:     "rproject-1.1",
		Release:      "release-1.1.1",
		LProject:     "lproject-1.1.1",
		Library:      "library-1.1.1.1",
		Level:        "r7tc",
		Header:       model.SyntheticHead(),
	}
}

// the first release has testcases but no results
//
//	Every testcase of r-1 is without a result, and every one of r-2 and r-3
//	has one. That matters for the view: r-1 is the first release the gui
//	offers, so the column of results is empty until another release is
//	picked. Written down here so a change to the generator says so rather
//	than letting the view look broken.
func Test_TheFirstReleaseWasNotRunYet(t *testing.T) {

	readOnlyData(t, "small")

	for _, tt := range []struct {
		release string
		mitTR   bool
	}{
		{release: "release-1.1.1", mitTR: false},
		{release: "release-1.1.2", mitTR: true},
		{release: "release-1.1.3", mitTR: true},
	} {
		summe, mit := 0, 0
		for _, level := range testcaseKeys {
			filterTrace := testcaseFilter()
			filterTrace.Release = tt.release
			filterTrace.Level = level
			filterTrace.Library = ""

			requirements, err := GetRequirements(filterTrace)
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range requirements {
				for _, tc := range r.TestedBy {
					if model.SyntheticHead().KeyOf(tc.Level) != level {
						continue
					}
					summe++
					if len(tc.ResultOf) > 0 {
						mit++
					}
				}
			}
		}
		if summe == 0 {
			t.Fatalf("%s has no testcase at all", tt.release)
		}
		if tt.mitTR && mit != summe {
			t.Errorf("%s: %d of %d testcases have a result, expected all", tt.release, mit, summe)
		}
		if !tt.mitTR && mit != 0 {
			t.Errorf("%s: %d of %d testcases have a result, expected none", tt.release, mit, summe)
		}
		t.Logf("%s %5d testcases, %5d with a result", tt.release, summe, mit)
	}
}

// a testcase level selects what has such a test, not what is one
//
//	createSubTree looks for objects at the level it is given, and a testcase
//	is not in the requirement tree - it hangs from a requirement. So the
//	maturity table came back with nineteen columns and no rows at all, which
//	reads like a release without tests.
func Test_GetRequirements_ATestcaseLevelSelectsWhatHasOne(t *testing.T) {

	readOnlyData(t, "small")

	for _, level := range testcaseKeys {
		filterTrace := testcaseFilter()
		//	the release and the library have to belong together
		//
		//	r-2 with l-1 selected the SYS levels and nothing of SWE: a SWE
		//	object carries a library and l-1 is of r-1, so the filter dropped
		//	every one of them, while the SYS levels have no library to be
		//	dropped by. Zero rows and no word about it.
		filterTrace.Release = "release-1.1.2"
		filterTrace.Library = "library-1.1.1.3"
		filterTrace.Level = level

		requirements, err := GetRequirements(filterTrace)
		if err != nil {
			t.Fatal(err)
		}
		if len(requirements) == 0 {
			t.Errorf("level %q selected no requirement; the table would have no rows", level)
			continue
		}

		//	every one of them carries such a test
		ohne := 0
		tiefen := map[string]int{}
		for _, r := range requirements {
			hat := false
			for _, tc := range r.TestedBy {
				if model.SyntheticHead().KeyOf(tc.Level) == level {
					hat = true
				}
			}
			if !hat {
				ohne++
			}
			tiefen[r.Level]++
		}
		if ohne != 0 {
			t.Errorf("level %q: %d of %d selected requirements carry no such test", level, ohne, len(requirements))
		}
		t.Logf("%-12s %5d requirements, at %v", level, len(requirements), tiefen)
	}
}

// one requirement is one row, however many paths reach it
//
//	The tree is a graph: three in ten SYS.2 hang from two to four SYS.1, so
//	walking down reaches the same requirement more than once. Without the
//	dedup it would be one row per path, and the table would count the same
//	work several times.
func Test_GetRequirements_ATestcaseLevelAnswersEachRequirementOnce(t *testing.T) {

	readOnlyData(t, "small")

	for _, level := range testcaseKeys {
		filterTrace := testcaseFilter()
		//	the release and the library have to belong together
		//
		//	r-2 with l-1 selected the SYS levels and nothing of SWE: a SWE
		//	object carries a library and l-1 is of r-1, so the filter dropped
		//	every one of them, while the SYS levels have no library to be
		//	dropped by. Zero rows and no word about it.
		filterTrace.Release = "release-1.1.2"
		filterTrace.Library = "library-1.1.1.3"
		filterTrace.Level = level

		requirements, err := GetRequirements(filterTrace)
		if err != nil {
			t.Fatal(err)
		}

		gesehen := map[string]int{}
		for _, r := range requirements {
			gesehen[r.Function+"_"+r.ObjectKey]++
		}
		for key, n := range gesehen {
			if n > 1 {
				t.Errorf("level %q: %s is %d rows", level, key, n)
			}
		}
		if len(gesehen) != len(requirements) {
			t.Errorf("level %q: %d rows for %d requirements", level, len(requirements), len(gesehen))
		}
	}
}

// a requirement level is still answered the way it was
//
//	The branch for a testcase level returns early, so this asks that the one
//	beside it is untouched: the seven levels the requirements tab offers have
//	to select objects at that level, as createSubTree always did.
func Test_GetRequirements_ARequirementLevelIsUnchanged(t *testing.T) {

	readOnlyData(t, "small")

	for _, level := range []string{"r1", "r2", "r3", "r4", "r5", "r6", "r7"} {
		filterTrace := testcaseFilter()
		//	the release and the library have to belong together
		//
		//	r-2 with l-1 selected the SYS levels and nothing of SWE: a SWE
		//	object carries a library and l-1 is of r-1, so the filter dropped
		//	every one of them, while the SYS levels have no library to be
		//	dropped by. Zero rows and no word about it.
		filterTrace.Release = "release-1.1.2"
		filterTrace.Library = "library-1.1.1.3"
		filterTrace.Level = level

		requirements, err := GetRequirements(filterTrace)
		if err != nil {
			t.Fatal(err)
		}
		if len(requirements) == 0 {
			t.Errorf("level %q selected nothing", level)
			continue
		}
		for _, r := range requirements {
			if model.SyntheticHead().KeyOf(r.Level) != level {
				t.Fatalf("level %q selected a requirement of %q", level, r.Level)
			}
		}
	}
}
