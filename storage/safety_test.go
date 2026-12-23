//go:build unit

package storage_test

import (
	"github.com/treporting/trace/generator"
	"github.com/treporting/trace/storage"
)

import "testing"

// the safety class reaches every level from the hazards
//
// Drawn on a hazard, carried to its measures, raised on every SYS.1 a measure
// controls and carried down from there to every requirement below, onto the
// testcases written for them and onto their results. A requirement reached
// from several parents - three in ten SYS.2 - carries the highest of their
// classes, and a SYS.1 no measure controls carries none. Since 2026-10-18;
// it was drawn on the SYS.1 by function before.
//
// @implements TC_26@1.1.1, TC_27@1.1.1
func Test_TheSafetyReachesEveryLevel(t *testing.T) {

	classes := []string{"QM", "A", "B", "C", "D"}
	readOnlyData(t, "small")

	//	every parent of every requirement, by pointer, and every measure
	//	controlling one
	parentsOf := map[*storage.EdgedbRequirement][]*storage.EdgedbRequirement{}
	for _, r := range storage.SyntheticData.Requirements {
		for _, child := range r.ParentOf {
			parentsOf[child] = append(parentsOf[child], r)
		}
	}
	controlledBy := map[*storage.EdgedbRequirement][]*storage.EdgedbHazard{}
	for _, h := range storage.SyntheticData.Hazards {
		for _, r := range h.Controls {
			controlledBy[r] = append(controlledBy[r], h)
		}
	}

	used := map[string]int{}
	for _, r := range storage.SyntheticData.Requirements {
		used[r.MSafety]++

		//	exactly the highest of its parents' and its measures', never
		//	lower and never higher
		want := ""
		for _, p := range parentsOf[r] {
			want = generator.HigherSafety(want, p.MSafety, classes)
		}
		for _, h := range controlledBy[r] {
			want = generator.HigherSafety(want, h.MSafety, classes)
		}
		if r.MSafety != want {
			t.Fatalf("%s %s is %q, the highest of its %d parents and %d measures is %q",
				nameOf(r.Level), r.ObjectKey, r.MSafety, len(parentsOf[r]), len(controlledBy[r]), want)
		}

		for _, tc := range r.TestedBy {
			if tc.MSafety != r.MSafety {
				t.Fatalf("testcase %s is %q, the requirement it tests %q", tc.ObjectKey, tc.MSafety, r.MSafety)
			}
			for _, tr := range tc.ResultOf {
				if tr.MSafety != tc.MSafety {
					t.Fatalf("result %s is %q, its testcase %q", tr.ObjectKey, tr.MSafety, tc.MSafety)
				}
			}
		}
	}

	for _, class := range storage.SyntheticData.Sizes.SafetyOfHazards {
		if used[class] == 0 {
			t.Errorf("no requirement is %s - used: %v", class, used)
		}
	}
	if used[""] == 0 {
		t.Errorf("every requirement is classified - a SYS.1 no measure controls should carry none: %v", used)
	}
	t.Logf("requirements per class: %v", used)
}

// the hazards of a release are counted per function, and their measures
// control SYS.1 that stay roots
//
// The user's design of 2026-10-18: one or two hazards per function, one or
// two measures per hazard, one or two SYS.1 per measure. A measure carries
// its hazard's class, and a SYS.1 it controls is still a root - the hazard
// is its own type and no requirement's parent.
func Test_TheHazardsControlSys1ThatStayRoots(t *testing.T) {

	readOnlyData(t, "small")

	release := storage.SyntheticData.Organizations[0].RProjects[0].Releases[0]
	if len(release.Hazards) == 0 {
		t.Fatal("the release has no hazard")
	}

	perFunction := map[string]int{}
	for _, h1 := range release.Hazards {
		if h1.Level != "h1" {
			t.Fatalf("hazard %s is at %q, want h1", h1.ObjectKey, h1.Level)
		}
		perFunction[h1.MFunction]++
		if n := len(h1.ParentOf); n < 1 || n > 2 {
			t.Errorf("hazard %s has %d measures, want one or two", h1.ObjectKey, n)
		}
		for _, h2 := range h1.ParentOf {
			if h2.Level != "h2" || h2.MSafety != h1.MSafety {
				t.Errorf("measure %s is at %q with %q, its hazard %q", h2.ObjectKey, h2.Level, h2.MSafety, h1.MSafety)
			}
			if n := len(h2.Controls); n < 1 || n > 2 {
				t.Errorf("measure %s controls %d SYS.1, want one or two", h2.ObjectKey, n)
			}
			for _, r := range h2.Controls {
				if r.Level != "r1" || r.MFunction != h2.MFunction || !r.IsRoot {
					t.Errorf("measure %s controls %s at %q of %q, root %v - want a SYS.1 root of %s",
						h2.ObjectKey, r.ObjectKey, r.Level, r.MFunction, r.IsRoot, h2.MFunction)
				}
				if generator.HigherSafety(r.MSafety, h2.MSafety, storage.SyntheticData.Sizes.Safety) != r.MSafety {
					t.Errorf("SYS.1 %s is %q, below its measure's %q", r.ObjectKey, r.MSafety, h2.MSafety)
				}
			}
		}
	}
	want := map[string]int{"function-1": 2, "function-2": 1, "function-3": 2}
	for function, n := range want {
		if perFunction[function] != n {
			t.Errorf("%s has %d hazards, want %d - all: %v", function, perFunction[function], n, perFunction)
		}
	}

	//	every SYS.1 no measure controls carries none
	controlled := map[*storage.EdgedbRequirement]bool{}
	for _, h := range storage.SyntheticData.Hazards {
		for _, r := range h.Controls {
			controlled[r] = true
		}
	}
	for _, r := range release.Requirements {
		if r.Level == "r1" && !controlled[r] && r.MSafety != "" {
			t.Fatalf("SYS.1 %s is controlled by no measure and carries %q", r.ObjectKey, r.MSafety)
		}
	}
	t.Logf("hazards per function: %v", perFunction)
}

// the filter on safety keeps what it asks for, and EMPTY the unclassified
//
// Not the priority's rule: an empty safety says "not classified", so a chosen
// class means that class alone and EMPTY means the objects that carry none -
// the way function and feature are filtered. A star is every class.
//
// @implements TC_21@1.1.1
func Test_Filter_Requirements_Safety(t *testing.T) {

	for _, tt := range []struct {
		name   string
		safety string
		wanted string
		want   bool
	}{
		{name: "the same", safety: "B", wanted: "B", want: true},
		{name: "another one", safety: "A", wanted: "B", want: false},
		{name: "no filter keeps everything", safety: "A", wanted: "", want: true},
		{name: "an unclassified object is not B", safety: "", wanted: "B", want: false},
		{name: "EMPTY is the unclassified", safety: "", wanted: storage.EntryEmpty, want: true},
		{name: "a classified object is not EMPTY", safety: "QM", wanted: storage.EntryEmpty, want: false},
		{name: "a star is every class", safety: "A", wanted: "*", want: true},
		{name: "a star keeps the unclassified", safety: "", wanted: "*", want: true},
	} {
		t.Run(tt.name, func(t *testing.T) {

			var filterTrace storage.FilterTrace
			filterTrace.Safety = tt.wanted

			got := storage.ProcessFilterOnRequirements("r1", "some", "", "", "", tt.safety, filterTrace)
			if got != tt.want {
				t.Errorf("object %q against filter %q = %v, want %v", tt.safety, tt.wanted, got, tt.want)
			}
		})
	}
}

// a chosen class narrows the requirements and the testcases of the trace
//
// Over generated data whose hazards are all C: what OpensRows and
// WantedTestcases keep for C carries C and nothing else, and what they keep
// for EMPTY - what no measure reaches - carries none.
func Test_TheTraceNarrowsBySafety(t *testing.T) {

	freshDataWith(t, "small", func(sizes *storage.SyntheticSizeSet) {
		sizes.SafetyOfHazards = []string{"C"}
	})

	for _, tt := range []struct{ wanted, carried string }{
		{"C", "C"},
		{storage.EntryEmpty, ""},
	} {
		filterTrace := storage.FilterTrace{Safety: tt.wanted, Header: storage.SyntheticHead()}

		requirements, testcases := 0, 0
		for _, r := range storage.SyntheticData.Requirements {
			if !storage.OpensRows(r, filterTrace) {
				continue
			}
			if r.MSafety != tt.carried {
				t.Fatalf("%s %s is %q and was kept for %s", nameOf(r.Level), r.ObjectKey, r.MSafety, tt.wanted)
			}
			requirements++
			for _, key := range []string{"r7tc", "r5tc", "r3tc"} {
				for _, tc := range storage.WantedTestcases(key, r.TestedBy, filterTrace) {
					if tc.MSafety != tt.carried {
						t.Fatalf("testcase %s is %q and was kept for %s", tc.ObjectKey, tc.MSafety, tt.wanted)
					}
					testcases++
				}
			}
		}
		if requirements == 0 {
			t.Fatalf("%s kept no requirement", tt.wanted)
		}
		t.Logf("%s keeps %d requirements and %d testcases", tt.wanted, requirements, testcases)
	}
}
