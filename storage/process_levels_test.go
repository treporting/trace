//go:build unit

package storage

import "testing"

// a chain of requirements over five levels, each level by its key, as the
// generated data carries them
//
//	r1 KF-1 -> r2 LH-1 -> r3 PH-1 -> r4 CR-1 -> r5 SR-1
func chainOverFiveLevels() *EdgedbRequirement {
	var below *EdgedbRequirement
	for i := 5; i >= 1; i-- {
		r := &EdgedbRequirement{ObjectKey: []string{"KF-1", "LH-1", "PH-1", "CR-1", "SR-1"}[i-1],
			ModuleID: "module-r" + string(rune('0'+i)), ObjectID: 1, Level: "r" + string(rune('0'+i)), MStatus: "approved"}
		if below != nil {
			r.ParentOf = []*EdgedbRequirement{below}
		}
		below = r
	}
	return below
}

// the row of KF-1 in a trace read with a head of these keys
func rowOfTheChain(t *testing.T, keys ...string) EdgedbTraceRow {
	t.Helper()

	var named []NamedColumn
	for _, key := range keys {
		named = append(named, NamedColumn{Key: key, Name: "level " + key})
	}
	head, err := ColumnsOfHeader(named)
	if err != nil {
		t.Fatal(err)
	}
	filterTrace := filterForTests(t)
	filterTrace.Header = head
	filterTrace.Platform = ""

	var out EdgedbTraceTable
	out.Header = head
	ProcessRequirements(false, &out, []*EdgedbRequirement{chainOverFiveLevels()}, filterTrace, "requirements")
	row, there := rowsBySubject(out)["KF-1"]
	if !there {
		t.Fatalf("no row for KF-1")
	}
	return row
}

// a model that has no level between two levels of the data set: that level
// is left out, and the trace still reaches the level below it
//
//	A head of r1, r2 and r5, the way medical has no r3 and no r4.
//
// @implements TC_31@1.1.1
func Test_ALevelTheModelLacksIsLeftOutAndWalkedThrough(t *testing.T) {

	row := rowOfTheChain(t, "r1", "r2", "r5")

	for key, name := range map[string]string{"r2": "LH-1", "r5": "SR-1"} {
		if !hasName(row.Names[key], name) {
			t.Errorf("KF-1 names %q under %s, want %s", row.Names[key], key, name)
		}
	}
	for _, key := range []string{"r3", "r4"} {
		if cell := row.Names[key]; cell != "" {
			t.Errorf("KF-1 names %q under %s, a level the model does not have", cell, key)
		}
	}
}

// a model that has every level of the data set: no level is left out
//
// @implements TC_32@1.1.1
func Test_AModelWithEveryLevelLeavesNoneOut(t *testing.T) {

	row := rowOfTheChain(t, "r1", "r2", "r3", "r4", "r5")

	for key, name := range map[string]string{"r2": "LH-1", "r3": "PH-1", "r4": "CR-1", "r5": "SR-1"} {
		if !hasName(row.Names[key], name) {
			t.Errorf("KF-1 names %q under %s, want %s", row.Names[key], key, name)
		}
	}
}
