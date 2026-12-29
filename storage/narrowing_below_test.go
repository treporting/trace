//go:build unit

package storage

import "testing"

// the rows of a trace of SYS.1 and SYS.2 under a narrowing
func traceOfTwoLevels(t *testing.T, narrow func(*FilterTrace), roots ...*EdgedbRequirement) map[string]EdgedbTraceRow {
	t.Helper()

	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, "SYS.1,SYS.2")
	filterTrace.Platform = ""
	narrow(&filterTrace)

	var out EdgedbTraceTable
	out.Header = filterTrace.Header
	ProcessRequirements(false, &out, roots, filterTrace, "requirements")
	return rowsBySubject(out)
}

// a requirement of another platform below one of the platform asked for is
// not answered
//
//	KF-1 is of platform-1 and of platform-2, LH-1 below it of platform-1,
//	LH-2 of platform-2 alone.
//
// @implements TC_24@1.1.1
func Test_ARequirementOfAnotherPlatformBelowIsNotAnswered(t *testing.T) {

	lh1 := &EdgedbRequirement{ObjectKey: "LH-1", ModuleID: "module-SYS.2", ObjectID: 1, Level: "SYS.2",
		MStatus: "approved", MPlatformLaunch: "platform-1 = 1_branch-1"}
	lh2 := &EdgedbRequirement{ObjectKey: "LH-2", ModuleID: "module-SYS.2", ObjectID: 2, Level: "SYS.2",
		MStatus: "approved", MPlatformLaunch: "platform-2 = 1_branch-1"}
	kf1 := &EdgedbRequirement{ObjectKey: "KF-1", ModuleID: "module-SYS.1", ObjectID: 1, Level: "SYS.1",
		MStatus: "approved", MPlatformLaunch: "platform-1 = 1_branch-1\nplatform-2 = 1_branch-1",
		ParentOf: []*EdgedbRequirement{lh1, lh2}}

	rows := traceOfTwoLevels(t, func(f *FilterTrace) { f.Platform = "platform-1"; f.Below = true }, kf1)

	if _, there := rows["KF-1"]; !there {
		t.Fatalf("no row for KF-1, which is of platform-1: %v", subjectNames(rows))
	}
	wantNames(t, rows, "KF-1", map[string]string{"SYS.2": "LH-1"})
	wantNotNamed(t, rows, "KF-1", "SYS.2", "LH-2")
}

// a requirement whose own safety class is set is answered with its own
//
//	LH-1 carries A below KF-1 of C: asked for A it is answered, asked for C
//	it is not - its parent's class is not its own.
//
// @implements TC_28@1.1.1
func Test_ARequirementIsAnsweredWithItsOwnSafetyClass(t *testing.T) {

	lh1 := &EdgedbRequirement{ObjectKey: "LH-1", ModuleID: "module-SYS.2", ObjectID: 1, Level: "SYS.2",
		MStatus: "approved", MSafety: "A"}
	kf1 := &EdgedbRequirement{ObjectKey: "KF-1", ModuleID: "module-SYS.1", ObjectID: 1, Level: "SYS.1",
		MStatus: "approved", MSafety: "C", ParentOf: []*EdgedbRequirement{lh1}}

	//	entered at SYS.2, where LH-1 opens a row of its own
	atSys2 := OnLevel(SyntheticHead(), "r2", []*EdgedbRequirement{kf1})

	asA := traceOfTwoLevels(t, func(f *FilterTrace) { f.Safety = "A" }, atSys2...)
	if _, there := asA["LH-1"]; !there {
		t.Errorf("asked for A, no row for LH-1, which carries A: %v", subjectNames(asA))
	}
	asC := traceOfTwoLevels(t, func(f *FilterTrace) { f.Safety = "C" }, atSys2...)
	if _, there := asC["LH-1"]; there {
		t.Errorf("asked for C, LH-1 is answered - with its parent's class, not its own A")
	}
}

// a requirement with two parents of platform 1 and platform 2 is answered
// with both platforms
//
//	LH-1 hangs from KF-1 of platform-1 and from KF-2 of platform-2, and
//	carries both, as the data carry them down: asked for either platform it
//	is answered below the parent of that platform.
//
// @implements TC_29@1.1.1
func Test_ARequirementWithParentsOfTwoPlatformsIsAnsweredWithBoth(t *testing.T) {

	lh1 := &EdgedbRequirement{ObjectKey: "LH-1", ModuleID: "module-SYS.2", ObjectID: 1, Level: "SYS.2",
		MStatus: "approved", MPlatformLaunch: "platform-1 = 1_branch-1\nplatform-2 = 1_branch-1"}
	kf1 := &EdgedbRequirement{ObjectKey: "KF-1", ModuleID: "module-SYS.1", ObjectID: 1, Level: "SYS.1",
		MStatus: "approved", MPlatformLaunch: "platform-1 = 1_branch-1", ParentOf: []*EdgedbRequirement{lh1}}
	kf2 := &EdgedbRequirement{ObjectKey: "KF-2", ModuleID: "module-SYS.1", ObjectID: 2, Level: "SYS.1",
		MStatus: "approved", MPlatformLaunch: "platform-2 = 1_branch-1", ParentOf: []*EdgedbRequirement{lh1}}

	for platform, parent := range map[string]string{"platform-1": "KF-1", "platform-2": "KF-2"} {
		rows := traceOfTwoLevels(t, func(f *FilterTrace) { f.Platform = platform }, kf1, kf2)
		wantNames(t, rows, parent, map[string]string{"SYS.2": "LH-1"})
	}
}

// a requirement with one parent of launch L1 is answered with launch L1
//
//	LH-1 carries the launch of KF-1, as the data carry it down: asked for
//	that launch it is answered, asked for another it is not.
//
// @implements TC_30@1.1.1
func Test_ARequirementIsAnsweredWithTheLaunchOfItsParent(t *testing.T) {

	lh1 := &EdgedbRequirement{ObjectKey: "LH-1", ModuleID: "module-SYS.2", ObjectID: 1, Level: "SYS.2",
		MStatus: "approved", MPlatformLaunch: "platform-1 = L1"}
	kf1 := &EdgedbRequirement{ObjectKey: "KF-1", ModuleID: "module-SYS.1", ObjectID: 1, Level: "SYS.1",
		MStatus: "approved", MPlatformLaunch: "platform-1 = L1", ParentOf: []*EdgedbRequirement{lh1}}

	atSys2 := OnLevel(SyntheticHead(), "r2", []*EdgedbRequirement{kf1})

	asL1 := traceOfTwoLevels(t, func(f *FilterTrace) { f.Platform = "platform-1"; f.Launch = "L1" }, atSys2...)
	if _, there := asL1["LH-1"]; !there {
		t.Errorf("asked for L1, no row for LH-1, which carries L1: %v", subjectNames(asL1))
	}
	asL2 := traceOfTwoLevels(t, func(f *FilterTrace) { f.Platform = "platform-1"; f.Launch = "L2" }, atSys2...)
	if _, there := asL2["LH-1"]; there {
		t.Errorf("asked for L2, LH-1 is answered, which carries L1 alone")
	}
}
