//go:build unit

package storage

import "testing"

// a field of the filter, and a requirement that carries the value asked for
// in it or another
type rowsNarrowing struct {
	name   string
	narrow func(*FilterTrace)
	carry  func(requirement *EdgedbRequirement, asked bool)
}

// the fields of the filter a requirement carries
//
//	The stream is the platform on SYS, see StreamFilterFor, and is not a
//	field of a requirement of its own.
var rowsNarrowings = []rowsNarrowing{
	{"function", func(f *FilterTrace) { f.Function = "function-1" },
		func(r *EdgedbRequirement, asked bool) { r.MFunction = pick(asked, "function-1", "function-2") }},
	{"feature", func(f *FilterTrace) { f.Feature = "feature-1" },
		func(r *EdgedbRequirement, asked bool) { r.MFeature = pick(asked, "feature-1", "feature-2") }},
	{"priority", func(f *FilterTrace) { f.Priority = "high" },
		func(r *EdgedbRequirement, asked bool) { r.MPriority = pick(asked, "high", "low") }},
	{"safety", func(f *FilterTrace) { f.Safety = "A" },
		func(r *EdgedbRequirement, asked bool) { r.MSafety = pick(asked, "A", "B") }},
	{"platform", func(f *FilterTrace) { f.Platform = "platform-1" },
		func(r *EdgedbRequirement, asked bool) {
			r.MPlatformLaunch = pick(asked, "platform-1 = 1_branch-1", "platform-2 = 1_branch-1")
		}},
}

// pick is the first where asked, the second where not.
func pick(asked bool, yes, no string) string {
	if asked {
		return yes
	}
	return no
}

// two rows, KF-1 carrying what is asked and KF-2 not, and below KF-1 LH-1
// carrying it and LH-2 not
func twoRowsWithTwoBelow(carry func(*EdgedbRequirement, bool)) []*EdgedbRequirement {
	lh1 := &EdgedbRequirement{ObjectKey: "LH-1", ModuleID: "module-SYS.2", ObjectID: 1, Level: "SYS.2",
		MStatus: "approved"}
	lh2 := &EdgedbRequirement{ObjectKey: "LH-2", ModuleID: "module-SYS.2", ObjectID: 2, Level: "SYS.2",
		MStatus: "approved"}
	kf1 := &EdgedbRequirement{ObjectKey: "KF-1", ModuleID: "module-SYS.1", ObjectID: 1, Level: "SYS.1",
		MStatus: "approved", ParentOf: []*EdgedbRequirement{lh1, lh2}}
	kf2 := &EdgedbRequirement{ObjectKey: "KF-2", ModuleID: "module-SYS.1", ObjectID: 2, Level: "SYS.1",
		MStatus: "approved"}
	carry(kf1, true)
	carry(kf2, false)
	carry(lh1, true)
	carry(lh2, false)
	return []*EdgedbRequirement{kf1, kf2}
}

// the filter asked for the rows only narrows the rows, and leaves every
// object linked below them in the table
//
// @implements TC_121@2.2.1
func Test_TheFilterForTheRowsOnlyLeavesWhatIsBelow(t *testing.T) {
	for _, narrowing := range rowsNarrowings {
		t.Run(narrowing.name, func(t *testing.T) {
			rows := traceOfTwoLevels(t, narrowing.narrow, twoRowsWithTwoBelow(narrowing.carry)...)

			if _, there := rows["KF-2"]; there {
				t.Errorf("a row for KF-2, which carries another %s: %v", narrowing.name, subjectNames(rows))
			}
			wantNames(t, rows, "KF-1", map[string]string{"SYS.2": "LH-1"})
			wantNames(t, rows, "KF-1", map[string]string{"SYS.2": "LH-2"})
		})
	}
}

// the filter asked for below as well narrows the rows and every object
// linked below them
//
// @implements TC_122@2.2.1
func Test_TheFilterBelowAsWellNarrowsWhatIsBelow(t *testing.T) {
	for _, narrowing := range rowsNarrowings {
		t.Run(narrowing.name, func(t *testing.T) {
			narrow := func(f *FilterTrace) {
				narrowing.narrow(f)
				f.Below = true
			}
			rows := traceOfTwoLevels(t, narrow, twoRowsWithTwoBelow(narrowing.carry)...)

			if _, there := rows["KF-2"]; there {
				t.Errorf("a row for KF-2, which carries another %s: %v", narrowing.name, subjectNames(rows))
			}
			wantNames(t, rows, "KF-1", map[string]string{"SYS.2": "LH-1"})
			wantNotNamed(t, rows, "KF-1", "SYS.2", "LH-2")
		})
	}
}
