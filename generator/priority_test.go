//go:build unit

package generator

import (
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// the three priorities, highest first
// @implements TC_61@1.1.1
func Test_Priorities(t *testing.T) {

	if len(storage.Priorities) != 3 {
		t.Fatalf("%d priorities, want three: %v", len(storage.Priorities), storage.Priorities)
	}
	//	the order is the rule HigherPriority reads
	for i, want := range []string{"high", "medium", "low"} {
		if storage.Priorities[i] != want {
			t.Errorf("priority %d is %q, want %q - the order is highest first", i, storage.Priorities[i], want)
		}
	}
	for _, p := range storage.Priorities {
		if !storage.IsPriority(p) {
			t.Errorf("IsPriority(%q) is false", p)
		}
	}
	for _, nicht := range []string{"", "High", "urgent", "1"} {
		if storage.IsPriority(nicht) {
			t.Errorf("IsPriority(%q) is true", nicht)
		}
	}
}

// the higher of two priorities wins
//
//	A requirement can be reached from several SYS.1 - three in ten SYS.2 hang
//	from two to four of them - and those may ask for different priorities.
//	Work that is urgent for one function does not become less urgent because
//	another function can wait.
//
// @implements TC_61@1.1.1
func Test_HigherPriority(t *testing.T) {

	for _, tt := range []struct {
		a, b, want string
	}{
		{a: "high", b: "low", want: "high"},
		{a: "low", b: "high", want: "high"},
		{a: "medium", b: "low", want: "medium"},
		{a: "low", b: "medium", want: "medium"},
		{a: "high", b: "medium", want: "high"},
		{a: "high", b: "high", want: "high"},
		{a: "low", b: "low", want: "low"},
		//	one of them unset
		{a: "", b: "low", want: "low"},
		{a: "medium", b: "", want: "medium"},
		//	neither, which is what an orphan has
		{a: "", b: "", want: ""},
		//	a value the list does not know counts as none
		{a: "urgent", b: "", want: ""},
		{a: "urgent", b: "low", want: "low"},
	} {
		if got := HigherPriority(tt.a, tt.b); got != tt.want {
			t.Errorf("HigherPriority(%q, %q) = %q, want %q", tt.a, tt.b, got, tt.want)
		}
	}
}

// the shares are three, five and two in ten
// @implements TC_58@1.1.1
func Test_PriorityOf_Shares(t *testing.T) {

	counts := map[string]int{}
	for n := 1; n <= 1000; n++ {
		counts[priorityOf(n)]++
	}

	for _, tt := range []struct {
		priority string
		want     int
	}{
		{priority: "high", want: 300},
		{priority: "medium", want: 500},
		{priority: "low", want: 200},
	} {
		if counts[tt.priority] != tt.want {
			t.Errorf("%s is %d of 1000, want %d", tt.priority, counts[tt.priority], tt.want)
		}
	}
}

// the roots carry the shares the generator asks for
//
//	Drawn from the running number of the level and not from the object id:
//	the ids count every object of every level, so the roots sit at the
//	interval of a whole subtree and their ids mod ten land on a few residues.
//	That gave 0.161 / 0.635 / 0.203 where three, five and two in ten are
//	meant.
//
// @implements TC_58@1.1.1
func Test_TheRootsCarryTheShares(t *testing.T) {

	readOnlyData(t, "small")

	counts := map[string]int{}
	sum := 0
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		if nameOf(r.Level) != "SYS.1" {
			return
		}
		sum++
		counts[r.MPriority]++
	})

	if sum == 0 {
		t.Fatal("no SYS.1 at all; the rest of this test would pass on nothing")
	}
	if counts[""] != 0 {
		t.Errorf("%d of %d SYS.1 carry no priority; a root draws its own", counts[""], sum)
	}

	//	in the order generated: the SYS.1 of a release, as they were built,
	//	run through high, medium and low at three, five and two in ten - one
	//	place in the run of ten explains every one of them
	inOrder := 0
	for o := range storage.SyntheticData.Organizations {
		for p := range storage.SyntheticData.Organizations[o].RProjects {
			for _, release := range storage.SyntheticData.Organizations[o].RProjects[p].Releases {
				var drawn []string
				for _, r := range release.Requirements {
					if nameOf(r.Level) == "SYS.1" && r.Library == release.Requirements[0].Library {
						drawn = append(drawn, r.MPriority)
					}
				}
				inOrder += len(drawn)
				explained := false
				for start := 0; start < 10 && !explained; start++ {
					explained = true
					for i, priority := range drawn {
						if priority != priorityOf(start+i) {
							explained = false
							break
						}
					}
				}
				if !explained {
					t.Errorf("%s: the SYS.1 in the order built carry %v, which no run of three, five and two in ten gives", release.Name, drawn)
				}
			}
		}
	}
	if inOrder == 0 {
		t.Error("no SYS.1 held in the order built")
	}
	t.Logf("%d SYS.1 held in the order built", inOrder)

	for _, tt := range []struct {
		priority string
		want     float64
	}{
		{priority: "high", want: 0.3},
		{priority: "medium", want: 0.5},
		{priority: "low", want: 0.2},
	} {
		share := float64(counts[tt.priority]) / float64(sum)
		if share < tt.want-0.05 || share > tt.want+0.05 {
			t.Errorf("%s is %.3f of the SYS.1, want about %.1f", tt.priority, share, tt.want)
		}
		t.Logf("%-7s %.3f of %d SYS.1", tt.priority, share, sum)
	}
}

// the priority comes down the tree, and every level carries it
//
//	Unlike the feature, which stops at SWE.1: what is urgent stays urgent in
//	the design and in the tests written for it, and a view that asks for the
//	high priority work wants the whole trace of it.
//
//	In the generated data. The real data sets a priority where it sets one -
//	the trace keeps a requirement that has none.
//
// @implements TC_59@1.1.1
func Test_ThePriorityComesDownTheTree(t *testing.T) {

	readOnlyData(t, "small")

	without := map[string]int{}
	with := map[string]int{}
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		if r.MPriority == "" {
			without[nameOf(r.Level)]++
			return
		}
		with[nameOf(r.Level)]++
		//	the spelling that differs is Test_ASpellingThatDiffers'
		if !storage.IsPriority(r.MPriority) && !spelledDifferently(r.MPriority) {
			t.Errorf("%s carries %q, which is not one of %v", r.ObjectKey, r.MPriority, storage.Priorities)
		}
		//	the attribute text beside the value, the way Status has it
		if r.Priority != "Priority = "+r.MPriority {
			t.Errorf("%s has MPriority %q and Priority %q", r.ObjectKey, r.MPriority, r.Priority)
		}
	})

	//	the priority of its parent, the highest where it has several, and the
	//	same on the test cases written for it
	//
	//	In the spelling of the parent's tree: below the SYS.2 that is spelled differently the same
	//	value is written with a capital, which Test_ASpellingThatDiffers holds.
	parents := map[*storage.EdgedbRequirement][]*storage.EdgedbRequirement{}
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		for _, k := range r.ParentOf {
			parents[k] = append(parents[k], r)
		}
	})
	wrong, compared := 0, 0
	for k, ps := range parents {
		highest := ""
		for _, p := range ps {
			highest = HigherPriority(highest, strings.ToLower(p.MPriority))
		}
		compared++
		if strings.ToLower(k.MPriority) != highest {
			wrong++
			if wrong <= 3 {
				t.Errorf("%s carries %q, its %d parents ask for %q at most", k.ObjectKey, k.MPriority, len(ps), highest)
			}
		}
	}
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		for _, tc := range r.TestedBy {
			if tc == nil || r.MPriority == "" {
				continue
			}
			compared++
			if !strings.EqualFold(tc.MPriority, r.MPriority) {
				wrong++
				if wrong <= 3 {
					t.Errorf("test case %s carries %q, its requirement %s %q", tc.ObjectKey, tc.MPriority, r.ObjectKey, r.MPriority)
				}
			}
		}
	})
	if wrong > 0 {
		t.Errorf("%d of %d requirements and test cases differ from their parent's priority", wrong, compared)
	}

	for _, level := range []string{"SYS.1", "SYS.2", "SYS.3", "SYS.3=SWE.1", "SWE.1", "SWE.2", "SWE.3"} {
		if with[level] == 0 {
			t.Errorf("not one %s carries a priority", level)
			continue
		}
		//	the ones without are the orphans, which hang from no root
		if without[level]*10 > with[level] {
			t.Errorf("%d of %d %s carry none; only the orphans should", without[level], with[level]+without[level], level)
		}
		t.Logf("%-12s %6d with a priority, %4d without", level, with[level], without[level])
	}
}

// a requirement shared across functions takes the highest of them
//
//	The second pass gives three in ten SYS.2 another two to four SYS.1
//	parents, from other functions, and those were drawn separately. The
//	shared one has to carry the highest of all of them.
//
// @implements TC_87@1.1.1
func Test_ASharedRequirementTakesTheHighestPriority(t *testing.T) {

	readOnlyData(t, "small")

	//	the parents of each requirement, by pointer
	eltern := map[*storage.EdgedbRequirement][]*storage.EdgedbRequirement{}
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		for _, k := range r.ParentOf {
			eltern[k] = append(eltern[k], r)
		}
	})

	geteilt, falsch := 0, 0
	for kind, vaeter := range eltern {
		if len(vaeter) < 2 {
			continue
		}
		geteilt++

		hoechste := ""
		for _, v := range vaeter {
			hoechste = HigherPriority(hoechste, v.MPriority)
		}
		if kind.MPriority != hoechste {
			falsch++
			if falsch <= 3 {
				var hatten []string
				for _, v := range vaeter {
					hatten = append(hatten, v.MPriority)
				}
				t.Errorf("%s carries %q, its %d parents ask for %v - the highest is %q",
					kind.ObjectKey, kind.MPriority, len(vaeter), hatten, hoechste)
			}
		}
	}

	if geteilt == 0 {
		t.Fatal("no requirement with two parents; the rest of this test would pass on nothing")
	}
	if falsch != 0 {
		t.Errorf("%d of %d shared requirements do not carry the highest of their parents", falsch, geteilt)
	}
	t.Logf("%d shared requirements, all at the highest of their parents", geteilt)
}

// a test result: the mapped priority of its test case alone
//
// @implements TC_60@1.1.1
func Test_AResultCarriesTheMappedPriorityOfItsTestcase(t *testing.T) {
	readOnlyData(t, "small")

	results := 0
	for _, r := range storage.SyntheticData.Requirements {
		for _, tc := range r.TestedBy {
			for _, tr := range tc.ResultOf {
				results++
				if tr.Priority != "" {
					t.Errorf("%s %s writes the original %q, want none", tr.Library, tr.ObjectText, tr.Priority)
				}
				if tr.MPriority != tc.MPriority {
					t.Errorf("%s %s maps %q, its test case %s %q", tr.Library, tr.ObjectText, tr.MPriority, tc.ObjectText, tc.MPriority)
				}
			}
		}
	}
	if results == 0 {
		t.Fatal("no result in small")
	}
}

// the higher of two classes, by the ranking, lowest first
func Test_HigherSafety(t *testing.T) {

	ranking := []string{"QM", "A", "B", "C", "D"}
	for _, tt := range []struct{ a, b, want string }{
		{"A", "C", "C"},
		{"D", "QM", "D"},
		{"B", "", "B"},
		{"", "", ""},
		//	a class the ranking does not name stands below every one it does
		{"X", "QM", "QM"},
		{"X", "", "X"},
	} {
		if got := HigherSafety(tt.a, tt.b, ranking); got != tt.want {
			t.Errorf("HigherSafety(%q, %q) = %q, want %q", tt.a, tt.b, got, tt.want)
		}
	}
}
