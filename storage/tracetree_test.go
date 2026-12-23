//go:build unit

package storage

import (
	"strings"
	"testing"
)

//
// the rows a tree of requirements makes, which is printRequirement.
//
// It was at 0 %: the tests of ProcessRequirements hand it requirements with no
// children, so the recursion that builds the trace below the first level never
// ran. It is not a printer despite the name - it opens a row per requirement,
// writes the states of its subtree into the row above, and calls itself for
// each child whose level the header names.
//

// a SYS.1 with children down to a testcase, and tests on the way
func treeForRows() *EdgedbRequirement {

	result := &EdgedbTestresult{
		ObjectKey: "SWE.4 TR.1", Level: "SWE.4 TR MiL",
		Stream: "stream-1", MStatus: "passed",
	}
	testcase := &EdgedbTest{
		ObjectKey: "SWE.4 TC.1", Level: "SWE.4 TC",
		Stream: "stream-1", MStatus: "stable",
		ResultOf: []*EdgedbTestresult{result},
	}

	unitDesign := &EdgedbRequirement{
		ObjectKey: "SWE 3.1", Level: "SWE.3", MStatus: "draft",
		Component: "component-1", Unit: "unit-1",
		Coverage: "Design,UnitTest",
		TestedBy: []*EdgedbTest{testcase},
	}
	//	a second child of the same level, which is what makes the row count
	//	above it move - see thisRequirementRowCount
	secondUnit := &EdgedbRequirement{
		ObjectKey: "SWE 3.2", Level: "SWE.3", MStatus: "approved",
	}
	//	and one whose level the header does not name, so the other branch runs
	offTheHeader := &EdgedbRequirement{
		ObjectKey: "SWE 2.1", Level: "SWE.2", MStatus: "draft",
	}

	software := &EdgedbRequirement{
		ObjectKey: "SWE 1.1", Level: "SWE.1", MStatus: "approved",
		Feature: "feature-1.1", Function: "function-1", MPriority: "high",
		ParentOf: []*EdgedbRequirement{unitDesign, secondUnit, offTheHeader},
	}
	return &EdgedbRequirement{
		ObjectKey: "SYS 1.1", Level: "SYS.1", MStatus: "approved",
		Feature: "feature-1.1", Function: "function-1", MPriority: "high",
		ParentOf: []*EdgedbRequirement{software},
	}
}

// the tree comes out as rows, one per requirement the header names
//
// @implements TC_1@1.2.1, TC_11@1.1.1
func Test_PrintRequirement_WalksTheTree(t *testing.T) {

	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, "SYS.1,SWE.1,SWE.3,SWE.4 TC,SWE.4 TR MiL")

	var out EdgedbTraceTable
	out.Header = filterTrace.Header

	ProcessRequirements(false, &out, []*EdgedbRequirement{treeForRows()}, filterTrace, "requirements")

	if len(out.Rows) == 0 {
		t.Fatal("no row at all; the tree was not walked")
	}

	//	the row of the root carries the states of what hangs under it
	root := out.Rows[0]
	for _, k := range []struct{ level, want string }{
		{"SYS.1", "approved=1"},
		{"SWE.1", "approved=1"},
		{"SWE.3", "draft=1"},
	} {
		if got := root.States[columnKey(k.level)]; !strings.Contains(got, k.want) {
			t.Errorf("the root's %s cell is %q, want %q in it", k.level, got, k.want)
		}
	}

	//	and a row of its own per requirement below
	//
	//	In Names and not in Mode: Mode is the subject of a row, which only the
	//	row the mode opens carries. A requirement's own row holds its key under
	//	its level, and the first column stays empty - that is how the table
	//	shows a subject once with its subtree underneath.
	keys := map[string]bool{}
	for _, row := range out.Rows {
		for _, key := range row.Names {
			for _, single := range strings.Split(key, ",") {
				if single = strings.TrimSpace(single); single != "" {
					keys[single] = true
				}
			}
		}
	}
	for _, name := range []string{"SYS 1.1", "SWE 1.1", "SWE 3.1", "SWE 3.2"} {
		if !keys[name] {
			t.Errorf("%q is in no row, and the header names its level", name)
		}
	}
	//	the one whose level the header leaves out is in none
	if keys["SWE 2.1"] {
		t.Error("SWE 2.1 is in a row, and SWE.2 is not in the header")
	}
}

// the same tree with verbose on, which is the other half of every branch
//
//	Every step of printRequirement and addTestsTo is wrapped in `if verbose`,
//	and a run with it off leaves those statements unread. It is not only
//	coverage: a Println of a nil map or an index out of range would take the
//	request down, and the flag is set by hand when something has to be looked
//	at - the worst moment to find out.
func Test_PrintRequirement_Verbose(t *testing.T) {

	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, "SYS.1,SWE.1,SWE.3,SWE.4 TC,SWE.4 TR MiL")

	for _, mode := range []string{"requirements", "feature", "testcases"} {
		t.Run(mode, func(t *testing.T) {

			var out EdgedbTraceTable
			out.Header = filterTrace.Header

			if mode == "testcases" {
				filterTrace.TestcaseLevel = "r7tc"
			}

			//	it must not panic
			ProcessRequirements(true, &out, []*EdgedbRequirement{treeForRows()}, filterTrace, mode)

			//	mode testcases answers nothing here, and that is right: the entry
			//	is the SYS.1 and the testcase hangs from the SWE.3, so there is no
			//	subject of the level asked for. The route narrows to the
			//	requirements that carry one before it gets here.
			if mode != "testcases" && len(out.Rows) == 0 {
				t.Errorf("mode %s with verbose on answers no row", mode)
			}
		})
	}
}
