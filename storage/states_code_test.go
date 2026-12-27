//go:build unit

package storage

import (
	"maps"
	"testing"
)

// a library holding source code and object code: the states of the source
// code and the states of the object code are counted apart, each only from
// the pieces of that release and library
//
//	Library L1 of release R1 holds two functions of source code and three of
//	object code. The object code of library L2 and of release R2 is there to
//	be left out.
//
// @implements TC_70@1.1.1
func Test_SourceAndObjectCodeAreCountedApart(t *testing.T) {

	of := func(key, level, release, library, status string) *EdgedbCode {
		return &EdgedbCode{ObjectKey: key, Level: level, Project: "lproject-1",
			Release: release, Library: library, MStatus: status}
	}
	data := SyntheticDataModel{Codes: []*EdgedbCode{
		of("f1", "sc1", "R1", "L1", ChangeNew),
		of("f2", "sc1", "R1", "L1", ChangeChanged),
		of("f1", "oc1", "R1", "L1", ChangeChanged),
		of("f2", "oc1", "R1", "L1", ChangeUnchanged),
		of("f3", "oc1", "R1", "L1", ChangeUnchanged),
		of("f1", "oc1", "R1", "L2", ChangeNew),
		of("f1", "oc1", "R2", "L1", ChangeNew),
	}}
	projects := map[string]bool{"lproject-1": true}

	for _, c := range []struct {
		level string
		want  map[string]int
	}{
		{"sc1", map[string]int{ChangeNew: 1, ChangeChanged: 1}},
		{"oc1", map[string]int{ChangeChanged: 1, ChangeUnchanged: 2}},
	} {
		filterTrace := filterForTests(t)
		filterTrace.Header = headerOf(t, "SWE.3,SC,OC")
		filterTrace.Level = c.level

		got := StatesOf(data, filterTrace, projects, "R1", "L1")
		if !maps.Equal(got, c.want) {
			t.Errorf("%s of R1 and L1: %v counted, want %v", c.level, got, c.want)
		}
	}
}

// A library whose source code holds a function called with 12 of 15
// statements run, one not called with 0 of 4, and one without coverage, and
// a library none of whose functions has its coverage measured: the first
// counts 2 functions measured, 1 called, 19 statements and 12 run, the second
// none.
//
// @implements TC_78@2.1.1
func Test_CoverageOf_CountsTheMeasuredFunctions(t *testing.T) {

	of := func(key, library, coverage string, called bool, statements, run int64) *EdgedbCode {
		return &EdgedbCode{ObjectKey: key, Level: "sc1", Project: "lproject-1", Release: "R1", Library: library,
			MStatus: ChangeNew, Coverage: coverage, CoverageCalled: called, CoverageStatements: statements, CoverageStatementsRun: run}
	}
	data := SyntheticDataModel{Codes: []*EdgedbCode{
		of("f1", "L1", "called; 12/15", true, 15, 12),
		of("f2", "L1", "not called; 0/4", false, 4, 0),
		of("f3", "L1", "", false, 0, 0),
		of("f1", "L2", "", false, 0, 0),
		of("f2", "L2", "", false, 0, 0),
	}}
	projects := map[string]bool{"lproject-1": true}
	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, "SWE.3,SC,OC")
	filterTrace.Level = "sc1"

	if got, want := CoverageOf(data, filterTrace, projects, "R1", "L1"),
		(CodeCoverage{Functions: 2, FunctionsCalled: 1, Statements: 19, StatementsRun: 12}); got != want {
		t.Errorf("L1 counts %+v, want %+v", got, want)
	}
	if got := CoverageOf(data, filterTrace, projects, "R1", "L2"); got != (CodeCoverage{}) {
		t.Errorf("L2 counts %+v, want none", got)
	}
}
