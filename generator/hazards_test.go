//go:build unit

package generator

import (
	"regexp"
	"slices"
	"strconv"
	"testing"

	"github.com/treporting/trace/storage"
)

// the hazards of a release, its measures and what they control, read off
// small: three functions, five releases

// hazardNumbers is f, h and, for a measure, m of Hazard Ff.h and Measure
// Ff.h.m.
var hazardNumbers = regexp.MustCompile(`^(?:Hazard|Measure) F([0-9]+)\.([0-9]+)(?:\.([0-9]+))?$`)

func numbersOfHazard(t *testing.T, h *storage.EdgedbHazard) (f, hazard, measure int) {
	t.Helper()
	m := hazardNumbers.FindStringSubmatch(h.ObjectText)
	if m == nil {
		t.Fatalf("%s: %q is no hazard and no measure", h.Release, h.ObjectText)
	}
	f, _ = strconv.Atoi(m[1])
	hazard, _ = strconv.Atoi(m[2])
	if m[3] != "" {
		measure, _ = strconv.Atoi(m[3])
	}
	return f, hazard, measure
}

// hazardsByRelease is the hazards of each release, h1 alone, in the order of
// their HL number.
func hazardsByRelease(t *testing.T) map[string][]*storage.EdgedbHazard {
	t.Helper()
	byRelease := map[string][]*storage.EdgedbHazard{}
	for _, h := range storage.SyntheticData.Hazards {
		if h.Level == "h1" {
			byRelease[h.Release] = append(byRelease[h.Release], h)
		}
	}
	for _, hs := range byRelease {
		slices.SortFunc(hs, func(a, b *storage.EdgedbHazard) int { return numberOf(t, a.ObjectKey) - numberOf(t, b.ObjectKey) })
	}
	if len(byRelease) == 0 {
		t.Fatal("no hazard in the data")
	}
	return byRelease
}

// function n of a release: 1 + n mod 2 hazards, hazard h 1 + (n+h) mod 2
// measures, measure m 1 + (n+h+m) mod 2 SYS.1 of its function, each SYS.1
// controlled by one measure at most and staying a root
//
//	The example of the test case is function 1: two hazards, hazard 1 one
//	measure and hazard 2 two.
//
// @implements TC_110@1.1.1
func Test_AFunctionHasItsHazardsMeasuresAndControlledSys1(t *testing.T) {
	readOnlyData(t, "small")

	for release, hazards := range hazardsByRelease(t) {
		perFunction := map[int]int{}
		measuresOf := map[[2]int]int{} //	function, hazard -> measures
		controlledBy := map[*storage.EdgedbRequirement]string{}
		for _, h := range hazards {
			n, hn, _ := numbersOfHazard(t, h)
			perFunction[n]++
			measuresOf[[2]int{n, hn}] = len(h.ParentOf)
			if want := 1 + (n+hn)%2; len(h.ParentOf) != want {
				t.Errorf("%s: %s has %d measures, want 1 + (%d+%d) mod 2 = %d", release, h.ObjectText, len(h.ParentOf), n, hn, want)
			}
			for _, measure := range h.ParentOf {
				_, _, m := numbersOfHazard(t, measure)
				if want := 1 + (n+hn+m)%2; len(measure.Controls) != want {
					t.Errorf("%s: %s controls %d SYS.1, want 1 + (%d+%d+%d) mod 2 = %d", release, measure.ObjectText, len(measure.Controls), n, hn, m, want)
				}
				for _, r := range measure.Controls {
					if nameOf(r.Level) != "SYS.1" || r.Function != "function-"+strconv.Itoa(n) {
						t.Errorf("%s: %s controls %s %s of %s", release, measure.ObjectText, nameOf(r.Level), r.ObjectText, r.Function)
					}
					if !r.IsRoot {
						t.Errorf("%s: %s, controlled by %s, is no root", release, r.ObjectText, measure.ObjectText)
					}
					if other, twice := controlledBy[r]; twice {
						t.Errorf("%s: %s is controlled by %s and by %s", release, r.ObjectText, other, measure.ObjectText)
					}
					controlledBy[r] = measure.ObjectText
				}
			}
		}
		for n := 1; n <= storage.SyntheticData.Sizes.Functions; n++ {
			if want := 1 + n%2; perFunction[n] != want {
				t.Errorf("%s: function-%d has %d hazards, want 1 + %d mod 2 = %d", release, n, perFunction[n], n, want)
			}
		}
		//	the example
		if perFunction[1] != 2 || measuresOf[[2]int{1, 1}] != 1 || measuresOf[[2]int{1, 2}] != 2 {
			t.Errorf("%s: function-1 has %d hazards, with %d and %d measures, want two, with one and two",
				release, perFunction[1], measuresOf[[2]int{1, 1}], measuresOf[[2]int{1, 2}])
		}
	}
}

// the classes B, QM, D, A and C and the ranking QM, A, B, C, D: the hazards
// those classes in turn, a measure that of its hazard, every SYS.1 a measure
// controls and everything below at least that class
//
// @implements TC_111@1.1.1
func Test_TheHazardsTakeTheClassesInTurn(t *testing.T) {
	readOnlyData(t, "small")
	classes, ranking := configured().SafetyClasses, configured().SafetyRanking
	if !slices.Equal(classes, []string{"B", "QM", "D", "A", "C"}) || !slices.Equal(ranking, []string{"QM", "A", "B", "C", "D"}) {
		t.Fatalf("the file gives the classes %v and the ranking %v, the example is written for B, QM, D, A, C and QM, A, B, C, D", classes, ranking)
	}
	rank := func(class string) int { return slices.Index(ranking, class) }

	raised := 0
	for release, hazards := range hazardsByRelease(t) {
		for i, h := range hazards {
			want := classes[i%len(classes)]
			if h.MSafety != want {
				t.Errorf("%s: %s, hazard %d of the release, is of class %q, want %q", release, h.ObjectText, i+1, h.MSafety, want)
			}
			for _, measure := range h.ParentOf {
				if measure.MSafety != h.MSafety {
					t.Errorf("%s: %s is of class %q, its hazard %q", release, measure.ObjectText, measure.MSafety, h.MSafety)
				}
				for _, r := range measure.Controls {
					//	the SYS.1 and its whole tree, test cases with it
					seen := map[*storage.EdgedbRequirement]bool{}
					var walk func(r *storage.EdgedbRequirement)
					walk = func(r *storage.EdgedbRequirement) {
						if seen[r] {
							return
						}
						seen[r] = true
						raised++
						if rank(r.MSafety) < rank(want) {
							t.Errorf("%s: %s, below %s, is of class %q, want at least %q", release, r.ObjectText, measure.ObjectText, r.MSafety, want)
						}
						for _, tc := range r.TestedBy {
							if rank(tc.MSafety) < rank(want) {
								t.Errorf("%s: %s, below %s, is of class %q, want at least %q", release, tc.ObjectText, measure.ObjectText, tc.MSafety, want)
							}
						}
						for _, c := range r.ParentOf {
							walk(c)
						}
					}
					walk(r)
				}
			}
		}
	}
	if raised == 0 {
		t.Fatal("no measure controls a requirement")
	}
}

// a SYS.1 no measure controls: no class
//
// @implements TC_112@1.1.1
func Test_ASys1NoMeasureControlsHasNoClass(t *testing.T) {
	readOnlyData(t, "small")

	controlled := map[*storage.EdgedbRequirement]bool{}
	for _, h := range storage.SyntheticData.Hazards {
		for _, r := range h.Controls {
			controlled[r] = true
		}
	}
	free := 0
	for _, r := range storage.SyntheticData.Requirements {
		if nameOf(r.Level) != "SYS.1" || controlled[r] {
			continue
		}
		free++
		if r.MSafety != "" || r.Safety != "" {
			t.Errorf("%s %s, controlled by no measure, is of class %q (original %q)", r.Release, r.ObjectText, r.MSafety, r.Safety)
		}
	}
	if free == 0 {
		t.Fatal("every SYS.1 is controlled by a measure")
	}
}
