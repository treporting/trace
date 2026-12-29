//go:build unit

package storage

import (
	"maps"
	"strconv"
	"strings"
	"testing"
)

// a place marked as missing is counted as a missing place of its own, and
// never added to the states of the objects that are there
//
//	A cell that holds one approved test case and gets a missing one beside it
//	still counts one approved: the missing place is not a test case.
//
// @implements TC_98@1.1.1
func Test_AMissingPlaceIsCountedAsNotCovered(t *testing.T) {

	got := addStateToFeatureRow("approved=1", "missingTestcase", "Status")
	if !strings.Contains(got, "missingTestcase=1") || !strings.Contains(got, "approved=1") ||
		strings.Contains(got, "approved=2") {
		t.Errorf("approved=1 with a missing test case beside it is %q, want approved=1 and missingTestcase=1", got)
	}

	alone := addStateToFeatureRow("", "missingTestcase", "Status")
	if alone != "missingTestcase=1" {
		t.Errorf("a missing test case alone is %q, want missingTestcase=1", alone)
	}
}

// requirements of SWE.3 of one subsystem: two approved in library L1 and one
// draft in library L2 of release R1, and one approved in L1 of release R2
func requirementsOfTwoLibraries() []*EdgedbRequirement {
	of := func(id int64, release, library, status string) *EdgedbRequirement {
		return &EdgedbRequirement{ObjectKey: "SWE 3." + strconv.FormatInt(id, 10), ModuleID: "module-SWE.3", ObjectID: id,
			Level: "SWE.3", Project: "lproject-1", Release: release, Library: library, MStatus: status}
	}
	return []*EdgedbRequirement{
		of(1, "R1", "L1", "approved"),
		of(2, "R1", "L1", "approved"),
		of(3, "R1", "L2", "draft"),
		of(4, "R2", "L1", "approved"),
	}
}

// requirements of one level in two libraries of a release: their states are
// counted per release and per library
//
// @implements TC_99@1.1.1
func Test_TheStatesAreCountedPerReleaseAndLibrary(t *testing.T) {

	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, "SWE.2,SWE.3")
	filterTrace.Level = filterTrace.Header.KeyOf("SWE.3")
	data := SyntheticDataModel{Requirements: requirementsOfTwoLibraries()}
	projects := map[string]bool{"lproject-1": true}

	for _, c := range []struct {
		release, library string
		want             map[string]int
	}{
		{"R1", "L1", map[string]int{"approved": 2}},
		{"R1", "L2", map[string]int{"draft": 1}},
		{"R2", "L1", map[string]int{"approved": 1}},
	} {
		if got := StatesOf(data, filterTrace, projects, c.release, c.library); !maps.Equal(got, c.want) {
			t.Errorf("%s and %s: %v counted, want %v", c.release, c.library, got, c.want)
		}
	}
}

// a requirement reached on two paths of the trace: its state is counted once
//
//	Read through two parents, the same requirement comes twice - two objects
//	with one identity.
//
// @implements TC_100@1.1.1
func Test_ARequirementReachedTwiceIsCountedOnce(t *testing.T) {

	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, "SWE.2,SWE.3")
	filterTrace.Level = filterTrace.Header.KeyOf("SWE.3")
	once := requirementsOfTwoLibraries()[0]
	again := *once
	data := SyntheticDataModel{Requirements: []*EdgedbRequirement{once, &again}}

	got := StatesOf(data, filterTrace, map[string]bool{"lproject-1": true}, "R1", "L1")
	if want := map[string]int{"approved": 1}; !maps.Equal(got, want) {
		t.Errorf("one requirement read twice: %v counted, want %v", got, want)
	}
}

// test cases, test procedures and test results of one level: the states of
// each are counted apart, per release and per library
//
//	In library L1 of release R1 a requirement is tested by a procedure, an
//	approved test case run with a pass and a draft test case not run. The
//	test case of library L2 is there to be left out.
//
// @implements TC_102@1.1.1
func Test_TestCasesProceduresAndResultsAreCountedApart(t *testing.T) {

	test := func(key, level, library, status string, results ...*EdgedbTestresult) *EdgedbTest {
		return &EdgedbTest{ObjectKey: key, Level: level, Project: "lproject-1", Release: "R1", Library: library,
			MStatus: status, Stream: "stream-1", ResultOf: results}
	}
	passed := &EdgedbTestresult{ObjectKey: "TR.1", Level: "SWE.4 TR MiL", Project: "lproject-1", Release: "R1",
		Library: "L1", MStatus: "passed", Stream: "stream-1"}
	requirement := &EdgedbRequirement{ObjectKey: "SWE 3.1", ModuleID: "module-SWE.3", ObjectID: 1, Level: "SWE.3",
		Project: "lproject-1", Release: "R1", Library: "L1", MStatus: "approved",
		TestedBy: []*EdgedbTest{
			test("TP.1", "SWE.4 TP", "L1", ChangeNew),
			test("TC.1", "SWE.4 TC", "L1", "approved", passed),
			test("TC.2", "SWE.4 TC", "L1", "draft"),
			test("TC.3", "SWE.4 TC", "L2", "approved"),
		}}
	data := SyntheticDataModel{Requirements: []*EdgedbRequirement{requirement}}

	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, "SWE.3,SWE.4 TP,SWE.4 TC,SWE.4 TR MiL")
	for _, c := range []struct {
		level string
		want  map[string]int
	}{
		{"SWE.4 TP", map[string]int{ChangeNew: 1}},
		{"SWE.4 TC", map[string]int{"approved": 1, "draft": 1}},
		{"SWE.4 TR MiL", map[string]int{"passed": 1}},
	} {
		counted := filterTrace
		counted.Level = filterTrace.Header.KeyOf(c.level)
		got := StatesOf(data, counted, map[string]bool{"lproject-1": true}, "R1", "L1")
		if !maps.Equal(got, c.want) {
			t.Errorf("%s of R1 and L1: %v counted, want %v", c.level, got, c.want)
		}
	}
}
