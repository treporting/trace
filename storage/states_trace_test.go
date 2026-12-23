//go:build unit

package storage

import "testing"

// four SYS.1 of one project: three in release R1, two of them of function-1
// and one of function-2, and one of function-1 in release R2
func requirementsOfTwoReleases() []*EdgedbRequirement {
	of := func(key string, id int64, release, function, status string) *EdgedbRequirement {
		return &EdgedbRequirement{ObjectKey: key, ModuleID: "module-SYS.1", ObjectID: id, Level: "SYS.1",
			Project: "lproject-1", Release: release, MFunction: function, MStatus: status}
	}
	return []*EdgedbRequirement{
		of("KF-1", 1, "R1", "function-1", "approved"),
		of("KF-2", 2, "R1", "function-1", "draft"),
		of("KF-3", 3, "R1", "function-2", "approved"),
		of("KF-4", 4, "R2", "function-1", "approved"),
	}
}

// the states of release R1 at SYS.1 under a narrowing, and the rows the
// trace of that release opens under the same narrowing, each by its state
func statesAndTrace(t *testing.T, function string) (states, rows map[string]int) {
	t.Helper()

	all := requirementsOfTwoReleases()
	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, "SYS.1")
	filterTrace.Function = function

	//	the trace of R1: its requirements, entered at SYS.1
	var ofR1 []*EdgedbRequirement
	statusOf := map[string]string{}
	for _, r := range all {
		statusOf[r.ObjectKey] = r.MStatus
		if r.Release == "R1" {
			ofR1 = append(ofR1, r)
		}
	}
	var out EdgedbTraceTable
	out.Header = filterTrace.Header
	ProcessRequirements(false, &out, OnLevel(filterTrace.Header, "r1", ofR1), filterTrace, "requirements")
	rows = map[string]int{}
	for subject := range rowsBySubject(out) {
		rows[statusOf[subject]]++
	}

	counted := filterTrace
	counted.Level = "r1"
	states = StatesOf(SyntheticDataModel{Requirements: all}, counted, map[string]bool{"lproject-1": true}, "R1", "")
	return states, rows
}

// a release and a narrowing: the states count exactly the objects the trace
// of that release answers under the same narrowing
//
// @implements TC_16@1.1.1
func Test_TheStatesCountWhatTheTraceAnswers(t *testing.T) {

	for _, function := range []string{"", "function-1", "function-2"} {
		states, rows := statesAndTrace(t, function)
		if len(rows) == 0 {
			t.Fatalf("function %q: the trace has no rows; the rest would pass on nothing", function)
		}
		for _, state := range []string{"approved", "draft"} {
			if states[state] != rows[state] {
				t.Errorf("function %q: %d %s counted, the trace has %d rows of it",
					function, states[state], state, rows[state])
			}
		}
	}
}

// an object the narrowing leaves out of the trace: the states do not count it
//
//	KF-3 is of another function and KF-4 of another release: the one
//	approved under function-1 in R1 is KF-1 alone.
//
// @implements TC_17@1.1.1
func Test_TheStatesLeaveOutWhatTheNarrowingLeavesOut(t *testing.T) {

	states, _ := statesAndTrace(t, "function-1")
	if states["approved"] != 1 || states["draft"] != 1 {
		t.Errorf("states = %v, want approved=1 (KF-1) and draft=1 (KF-2) - not KF-3 of function-2, not KF-4 of R2", states)
	}
}
