//go:build unit

package storage

import "testing"

// two hazards, each with a measure that controls a SYS.1 of its own
//
//	HZ-1 -> SG-1 controls KF-1
//	HZ-2 -> SG-2 controls KF-2
func hazardsWithMeasures() (hazards []*EdgedbHazard, requirements []*EdgedbRequirement) {

	kf1 := &EdgedbRequirement{ObjectKey: "KF-1", ModuleID: "module-SYS.1", ObjectID: 1, Level: "SYS.1", MStatus: "approved"}
	kf2 := &EdgedbRequirement{ObjectKey: "KF-2", ModuleID: "module-SYS.1", ObjectID: 2, Level: "SYS.1", MStatus: "approved"}

	sg1 := &EdgedbHazard{ObjectKey: "SG-1", Level: "Safety Goal", MStatus: "approved", Controls: []*EdgedbRequirement{kf1}}
	sg2 := &EdgedbHazard{ObjectKey: "SG-2", Level: "Safety Goal", MStatus: "approved", Controls: []*EdgedbRequirement{kf2}}
	hz1 := &EdgedbHazard{ObjectKey: "HZ-1", Level: "HARA", MStatus: "approved", ParentOf: []*EdgedbHazard{sg1}}
	hz2 := &EdgedbHazard{ObjectKey: "HZ-2", Level: "HARA", MStatus: "approved", ParentOf: []*EdgedbHazard{sg2}}

	return []*EdgedbHazard{hz1, hz2}, []*EdgedbRequirement{kf1, kf2}
}

const headerWithHazards = "HARA,Safety Goal,SYS.1"

// a requirement's row names the measure that controls it and that measure's
// hazard where the request asks for the levels above, and neither where it
// does not
//
// @implements TC_61@1.1.1, TC_105@1.1.1
func Test_ARequirementsRowNamesWhatStandsAboveWhereAsked(t *testing.T) {

	hazards, requirements := hazardsWithMeasures()

	traceOf := func(asked bool) map[string]EdgedbTraceRow {
		filterTrace := filterForTests(t)
		filterTrace.Header = headerOf(t, headerWithHazards)
		if asked {
			filterTrace.Above = HazardsAboveOf(hazards)
		}
		var out EdgedbTraceTable
		out.Header = filterTrace.Header
		ProcessRequirements(false, &out, requirements, filterTrace, "requirements")
		return rowsBySubject(out)
	}

	asked := traceOf(true)
	if got := subjectNames(asked); len(got) != 2 || got[0] != "KF-1" || got[1] != "KF-2" {
		t.Fatalf("rows for %v, want one per requirement: KF-1, KF-2", got)
	}
	wantNames(t, asked, "KF-1", map[string]string{"Safety Goal": "SG-1", "HARA": "HZ-1"})
	wantNames(t, asked, "KF-2", map[string]string{"Safety Goal": "SG-2", "HARA": "HZ-2"})
	wantNotNamed(t, asked, "KF-1", "Safety Goal", "SG-2")
	wantNotNamed(t, asked, "KF-1", "HARA", "HZ-2")

	notAsked := traceOf(false)
	for _, subject := range []string{"KF-1", "KF-2"} {
		row, there := notAsked[subject]
		if !there {
			t.Errorf("no row for %s where the levels above are not asked for", subject)
			continue
		}
		for _, column := range []string{"Safety Goal", "HARA"} {
			if cell := row.Names[columnKey(column)]; cell != "" {
				t.Errorf("row %s names %q under %s, where the levels above are not asked for", subject, cell, column)
			}
		}
	}
}

// a table entered at a measure, asking for the levels above: each row names
// the hazard above its own measure
//
// @implements TC_62@1.1.1
func Test_AMeasuresRowNamesItsHazardWhereAsked(t *testing.T) {

	hazards, requirements := hazardsWithMeasures()
	below := map[string]*EdgedbRequirement{}
	for _, r := range requirements {
		below[RequirementIdentity(r)] = r
	}

	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, headerWithHazards)

	var out EdgedbTraceTable
	out.Header = filterTrace.Header
	ProcessHazards(false, &out, hazards, "h2", below, true, filterTrace)
	rows := rowsBySubject(out)

	if got := subjectNames(rows); len(got) != 2 || got[0] != "SG-1" || got[1] != "SG-2" {
		t.Fatalf("rows for %v, want one per measure: SG-1, SG-2", got)
	}
	wantNames(t, rows, "SG-1", map[string]string{"HARA": "HZ-1", "Safety Goal": "SG-1", "SYS.1": "KF-1"})
	wantNames(t, rows, "SG-2", map[string]string{"HARA": "HZ-2", "Safety Goal": "SG-2", "SYS.1": "KF-2"})
	wantNotNamed(t, rows, "SG-1", "HARA", "HZ-2")
	wantNotNamed(t, rows, "SG-2", "HARA", "HZ-1")
}
