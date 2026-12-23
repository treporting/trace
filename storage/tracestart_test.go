//go:build unit

package storage

import (
	"sort"
	"testing"
)

// the trace from each kind of object a row can start at that has no test of
// its own elsewhere: a hazard, a test procedure, a test result

// rowsBySubject is the rows that open a subject, by the subject's name.
func rowsBySubject(out EdgedbTraceTable) map[string]EdgedbTraceRow {
	rows := map[string]EdgedbTraceRow{}
	for _, row := range out.Rows {
		if row.Mode != "" {
			rows[row.Mode] = row
		}
	}
	return rows
}

// subjectNames is the names of the subjects, sorted.
func subjectNames(rows map[string]EdgedbTraceRow) []string {
	var names []string
	for name := range rows {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// wantNames fails where a row does not name an object in a column.
func wantNames(t *testing.T, rows map[string]EdgedbTraceRow, subject string, names map[string]string) {
	t.Helper()
	row, there := rows[subject]
	if !there {
		t.Errorf("no row for %s", subject)
		return
	}
	for column, name := range names {
		key := columnKey(column)
		if !hasName(row.Names[key], name) {
			t.Errorf("row %s names %q under %s, want %s", subject, row.Names[key], column, name)
		}
	}
}

// wantNotNamed fails where a row names an object in a column.
func wantNotNamed(t *testing.T, rows map[string]EdgedbTraceRow, subject, column, name string) {
	t.Helper()
	if hasName(rows[subject].Names[columnKey(column)], name) {
		t.Errorf("row %s names %s under %s, which is another row's", subject, name, column)
	}
}

// a requirement of SWE.1 with one below it, tested by two test cases, each
// carried out by a procedure of its own with one result
//
//	SWE.1 SR-1 -> SWE.2 AR-1
//	SR-1 <- TC-1 <- TP-1 <- TR-1
//	SR-1 <- TC-2 <- TP-2 <- TR-2
func requirementWithProcedures() *EdgedbRequirement {

	tr1 := &EdgedbTestresult{ObjectKey: "TR-1", ObjectID: 1, Level: "SWE.6 TR PiL", MStatus: "passed", Stream: "stream-1"}
	tr2 := &EdgedbTestresult{ObjectKey: "TR-2", ObjectID: 2, Level: "SWE.6 TR PiL", MStatus: "failed", Stream: "stream-1"}

	tc1 := &EdgedbTest{ObjectKey: "TC-1", ObjectID: 11, Level: "SWE.6 TC", MStatus: "approved", Stream: "stream-1"}
	tc2 := &EdgedbTest{ObjectKey: "TC-2", ObjectID: 12, Level: "SWE.6 TC", MStatus: "approved", Stream: "stream-1"}
	tp1 := &EdgedbTest{ObjectKey: "TP-1", ObjectID: 21, Level: "SWE.6 TP", MStatus: "approved", Stream: "stream-1",
		Implements: []*EdgedbTest{tc1}, ResultOf: []*EdgedbTestresult{tr1}}
	tp2 := &EdgedbTest{ObjectKey: "TP-2", ObjectID: 22, Level: "SWE.6 TP", MStatus: "approved", Stream: "stream-1",
		Implements: []*EdgedbTest{tc2}, ResultOf: []*EdgedbTestresult{tr2}}
	tc1.ImplementedBy = []*EdgedbTest{tp1}
	tc2.ImplementedBy = []*EdgedbTest{tp2}

	ar1 := &EdgedbRequirement{ObjectKey: "AR-1", ModuleID: "module-SWE.2", ObjectID: 2, Level: "SWE.2", MStatus: "approved"}
	sr1 := &EdgedbRequirement{ObjectKey: "SR-1", ModuleID: "module-SWE.1", ObjectID: 1, Level: "SWE.1", MStatus: "approved",
		ParentOf: []*EdgedbRequirement{ar1}, TestedBy: []*EdgedbTest{tc1, tc2}}

	requirements := []*EdgedbRequirement{sr1}
	ThroughProcedures(requirements, []*EdgedbTest{tc1, tc2, tp1, tp2})
	return sr1
}

const headerForProcedures = "SWE.1,SWE.2,SWE.6 TP,SWE.6 TC,SWE.6 TR PiL"

// the trace from a test level: the table a request for that level makes
func traceFromTestLevel(t *testing.T, key string) map[string]EdgedbTraceRow {
	t.Helper()

	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, headerForProcedures)
	filterTrace.TestcaseLevel = key

	var out EdgedbTraceTable
	out.Header = filterTrace.Header
	ProcessRequirements(false, &out, []*EdgedbRequirement{requirementWithProcedures()}, filterTrace, "testcases")
	return rowsBySubject(out)
}

// a row per test procedure, with the test case it carries out, its result
// and the requirement it was written for with what is linked below that
//
// @implements TC_63@1.2.1
func Test_TheTraceFromATestProcedureLevel(t *testing.T) {

	rows := traceFromTestLevel(t, "r5tp")

	if got := subjectNames(rows); len(got) != 2 || got[0] != "TP-1" || got[1] != "TP-2" {
		t.Fatalf("rows for %v, want one per procedure: TP-1, TP-2", got)
	}
	wantNames(t, rows, "TP-1", map[string]string{
		"SWE.6 TC": "TC-1", "SWE.6 TR PiL": "TR-1", "SWE.1": "SR-1", "SWE.2": "AR-1"})
	wantNames(t, rows, "TP-2", map[string]string{
		"SWE.6 TC": "TC-2", "SWE.6 TR PiL": "TR-2", "SWE.1": "SR-1", "SWE.2": "AR-1"})

	//	each its own: not the case or the result of the other procedure
	wantNotNamed(t, rows, "TP-1", "SWE.6 TC", "TC-2")
	wantNotNamed(t, rows, "TP-1", "SWE.6 TR PiL", "TR-2")
	wantNotNamed(t, rows, "TP-2", "SWE.6 TC", "TC-1")
	wantNotNamed(t, rows, "TP-2", "SWE.6 TR PiL", "TR-1")
}

// a row per test result, with the test it is a result of and the
// requirement that test was written for with what is linked below that
//
// @implements TC_64@1.2.1
func Test_TheTraceFromATestResultLevel(t *testing.T) {

	rows := traceFromTestLevel(t, "r5tr")

	if got := subjectNames(rows); len(got) != 2 || got[0] != "TR-1" || got[1] != "TR-2" {
		t.Fatalf("rows for %v, want one per result: TR-1, TR-2", got)
	}
	wantNames(t, rows, "TR-1", map[string]string{
		"SWE.6 TP": "TP-1", "SWE.1": "SR-1", "SWE.2": "AR-1"})
	wantNames(t, rows, "TR-2", map[string]string{
		"SWE.6 TP": "TP-2", "SWE.1": "SR-1", "SWE.2": "AR-1"})

	//	the result alone: not the other run
	wantNotNamed(t, rows, "TR-1", "SWE.6 TR PiL", "TR-2")
	wantNotNamed(t, rows, "TR-2", "SWE.6 TR PiL", "TR-1")
}

// a row per hazard, with its measures and the requirements and test results
// below them
//
//	HZ-1 -> SG-1 controls SYS.1 KF-1 -> SYS.2 LH-1 <- SYS.5 TC-5 <- TR-5
//	HZ-2 -> SG-2 controls SYS.1 KF-2
//
// @implements TC_2@1.2.1
func Test_TheTraceFromAHazard(t *testing.T) {

	//	a test of the system side runs on a platform, which is its stream
	tr5 := &EdgedbTestresult{ObjectKey: "TR-5", ObjectID: 5, Level: "SYS.5 TR", MStatus: "passed", Stream: "platform-1"}
	tc5 := &EdgedbTest{ObjectKey: "TC-5", ObjectID: 5, Level: "SYS.5 TC", MStatus: "approved", Stream: "platform-1",
		ResultOf: []*EdgedbTestresult{tr5}}
	lh1 := &EdgedbRequirement{ObjectKey: "LH-1", ModuleID: "module-SYS.2", ObjectID: 1, Level: "SYS.2", MStatus: "approved",
		TestedBy: []*EdgedbTest{tc5}}
	kf1 := &EdgedbRequirement{ObjectKey: "KF-1", ModuleID: "module-SYS.1", ObjectID: 1, Level: "SYS.1", MStatus: "approved",
		ParentOf: []*EdgedbRequirement{lh1}}
	kf2 := &EdgedbRequirement{ObjectKey: "KF-2", ModuleID: "module-SYS.1", ObjectID: 2, Level: "SYS.1", MStatus: "approved"}

	sg1 := &EdgedbHazard{ObjectKey: "SG-1", Level: "Safety Goal", MStatus: "approved", Controls: []*EdgedbRequirement{kf1}}
	sg2 := &EdgedbHazard{ObjectKey: "SG-2", Level: "Safety Goal", MStatus: "approved", Controls: []*EdgedbRequirement{kf2}}
	hz1 := &EdgedbHazard{ObjectKey: "HZ-1", Level: "HARA", MStatus: "approved", ParentOf: []*EdgedbHazard{sg1}}
	hz2 := &EdgedbHazard{ObjectKey: "HZ-2", Level: "HARA", MStatus: "approved", ParentOf: []*EdgedbHazard{sg2}}

	below := map[string]*EdgedbRequirement{
		RequirementIdentity(kf1): kf1,
		RequirementIdentity(kf2): kf2,
	}

	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, "HARA,Safety Goal,SYS.1,SYS.2,SYS.5 TC,SYS.5 TR")

	var out EdgedbTraceTable
	out.Header = filterTrace.Header
	ProcessHazards(false, &out, []*EdgedbHazard{hz1, hz2}, "h1", below, false, filterTrace)
	rows := rowsBySubject(out)

	if got := subjectNames(rows); len(got) != 2 || got[0] != "HZ-1" || got[1] != "HZ-2" {
		t.Fatalf("rows for %v, want one per hazard: HZ-1, HZ-2", got)
	}
	wantNames(t, rows, "HZ-1", map[string]string{
		"HARA": "HZ-1", "Safety Goal": "SG-1", "SYS.1": "KF-1", "SYS.2": "LH-1", "SYS.5 TC": "TC-5", "SYS.5 TR": "TR-5"})
	wantNames(t, rows, "HZ-2", map[string]string{
		"HARA": "HZ-2", "Safety Goal": "SG-2", "SYS.1": "KF-2"})

	//	each its own: not the measure or the requirement of the other hazard
	wantNotNamed(t, rows, "HZ-1", "Safety Goal", "SG-2")
	wantNotNamed(t, rows, "HZ-2", "SYS.1", "KF-1")
	wantNotNamed(t, rows, "HZ-2", "SYS.5 TR", "TR-5")
}
