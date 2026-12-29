//go:build unit

package storage

import (
	"strings"
	"testing"
)

// a table entered at the hazards: a hazard without a measure counts a missing
// link at the hazard's level, a measure that controls no requirement at the
// measure's level, and a hazard whose measure controls one counts none
//
//	HZ-1                          no measure
//	HZ-2 -> SG-2                  controls nothing
//	HZ-3 -> SG-3 controls KF-3
//
// @implements TC_103@1.1.1, TC_104@1.1.1
func Test_ProcessHazards_AMissingMeasureAndAMissingControlAreMissingLinks(t *testing.T) {

	kf3 := &EdgedbRequirement{ObjectKey: "KF-3", ModuleID: "module-SYS.1", ObjectID: 3, Level: "SYS.1", MStatus: "approved"}
	sg2 := &EdgedbHazard{ObjectKey: "SG-2", Level: "Safety Goal", MStatus: "approved"}
	sg3 := &EdgedbHazard{ObjectKey: "SG-3", Level: "Safety Goal", MStatus: "approved", Controls: []*EdgedbRequirement{kf3}}
	hz1 := &EdgedbHazard{ObjectKey: "HZ-1", Level: "HARA", MStatus: "approved"}
	hz2 := &EdgedbHazard{ObjectKey: "HZ-2", Level: "HARA", MStatus: "approved", ParentOf: []*EdgedbHazard{sg2}}
	hz3 := &EdgedbHazard{ObjectKey: "HZ-3", Level: "HARA", MStatus: "approved", ParentOf: []*EdgedbHazard{sg3}}
	below := map[string]*EdgedbRequirement{RequirementIdentity(kf3): kf3}

	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, headerWithHazards)

	var out EdgedbTraceTable
	out.Header = filterTrace.Header
	ProcessHazards(false, &out, []*EdgedbHazard{hz1, hz2, hz3}, "h1", below, false, filterTrace)
	rows := rowsBySubject(out)

	missing := func(subject, column string) bool {
		return strings.Contains(rows[subject].States[columnKey(column)], "missingLink")
	}
	if got := subjectNames(rows); len(got) != 3 {
		t.Fatalf("rows for %v, want one per hazard: HZ-1, HZ-2, HZ-3", got)
	}
	if !missing("HZ-1", "HARA") {
		t.Errorf("HZ-1 has no measure, and its row counts %q at HARA: no missing link",
			rows["HZ-1"].States[columnKey("HARA")])
	}
	if !missing("HZ-2", "Safety Goal") {
		t.Errorf("SG-2 controls nothing, and the row of HZ-2 counts %q at Safety Goal: no missing link",
			rows["HZ-2"].States[columnKey("Safety Goal")])
	}
	for _, column := range []string{"HARA", "Safety Goal"} {
		if missing("HZ-3", column) {
			t.Errorf("HZ-3 and SG-3 are linked, and the row of HZ-3 counts %q at %s: a missing link",
				rows["HZ-3"].States[columnKey(column)], column)
		}
	}
}
