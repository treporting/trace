//go:build unit

package storage

import "testing"

// a narrowing by a feature or a priority that differs from the one an object carries in
// upper and lower case alone finds that object
//
//	The user needs carry TRACE and the levels below them Trace: a narrowing
//	by either found the other's objects not at all until 2026-12-30. The same
//	for function, priority and safety class, which narrow the same way.
//
// @implements TC_123@2.2.1
func Test_ANarrowingFindsAnEntryInAnotherCase(t *testing.T) {

	for _, f := range []struct {
		name   string
		narrow func(*FilterTrace)
		carry  func(*EdgedbRequirement)
	}{
		{"feature", func(f *FilterTrace) { f.Feature = "TRACE" }, func(r *EdgedbRequirement) { r.MFeature = "Trace" }},
		{"feature", func(f *FilterTrace) { f.Feature = "trace" }, func(r *EdgedbRequirement) { r.MFeature = "TRACE" }},
		{"function", func(f *FilterTrace) { f.Function = "FILTER" }, func(r *EdgedbRequirement) { r.MFunction = "Filter" }},
		{"safety", func(f *FilterTrace) { f.Safety = "qm" }, func(r *EdgedbRequirement) { r.MSafety = "QM" }},
		{"priority", func(f *FilterTrace) { f.Priority = "high" }, func(r *EdgedbRequirement) { r.MPriority = "High" }},
	} {
		t.Run(f.name, func(t *testing.T) {
			kf1 := &EdgedbRequirement{ObjectKey: "KF-1", ModuleID: "module-SYS.1", ObjectID: 1, Level: "SYS.1",
				MStatus: "approved"}
			f.carry(kf1)

			rows := traceOfTwoLevels(t, f.narrow, kf1)
			if _, there := rows["KF-1"]; !there {
				t.Errorf("no row for KF-1, which carries the %s asked for in another case: %v",
					f.name, subjectNames(rows))
			}
		})
	}
}

// a prefix is still no entry, in another case as well
//
// @implements TC_123@2.2.1
func Test_InListAlikeIsNotAPrefixTest(t *testing.T) {

	field := "Trace\nFilter"
	for _, f := range []struct {
		wanted string
		want   bool
	}{
		{"TRACE", true},
		{"filter", true},
		{"TRAC", false},
		{"Traces", false},
	} {
		if got := InListAlike(field, f.wanted); got != f.want {
			t.Errorf("InListAlike(%q, %q) = %v, want %v", field, f.wanted, got, f.want)
		}
	}
}
