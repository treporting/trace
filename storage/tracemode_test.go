//go:build unit

package storage

import (
	"maps"
	"strings"
	"testing"
)

// a requirement with three testcases of one level and one of another
//
// Three, because a requirement carries more than one testcase of a level in
// the real shape of the data: 800 requirements carry 1200 SWE.4 TC and ten
// carry fifty SWE.5 TC.
func requirementWithTests() *EdgedbRequirement {
	return &EdgedbRequirement{
		ObjectKey: "SWE 3.1",
		Level:     "SWE.3",
		MStatus:   "draft",
		TestedBy: []*EdgedbTest{
			{ObjectKey: "TC.1", Level: "SWE.4 TC", MStatus: "draft", Stream: "stream-1",
				ResultOf: []*EdgedbTestresult{{ObjectKey: "TR.1", Level: "SWE.4 TR MiL", MStatus: "passed", Stream: "stream-1"}}},
			{ObjectKey: "TC.2", Level: "SWE.4 TC", MStatus: "review", Stream: "stream-1",
				ResultOf: []*EdgedbTestresult{{ObjectKey: "TR.2", Level: "SWE.4 TR MiL", MStatus: "failed", Stream: "stream-1"}}},
			{ObjectKey: "TC.3", Level: "SWE.4 TC", MStatus: "stable", Stream: "stream-1"},
			{ObjectKey: "TC.9", Level: "SWE.5 TC", MStatus: "draft", Stream: "stream-1"},
		},
	}
}

const headerForTests = "SWE.3,SWE.4 TC,SWE.4 TR MiL,SWE.5 TC"

func filterForTests(t *testing.T) FilterTrace {
	t.Helper()

	var filterTrace FilterTrace
	filterTrace.Status = "Status"
	filterTrace.Header = headerOf(t, headerForTests)
	filterTrace.Stream = "stream-1"
	filterTrace.Platform = "platform-1"
	return filterTrace
}

// the rows the first column names, per mode
func subjectsOf(out EdgedbTraceTable) []string {
	var names []string
	for _, row := range out.Rows {
		if row.Mode != "" {
			names = append(names, row.Mode)
		}
	}
	return names
}

// mode testcases makes one row per testcase of the level
//
//	The requirements mode gives one row per requirement, so a requirement
//	carrying three SWE.4 TC was one row naming all three in a cell. The point
//	of this mode is that each of them is a row of its own.
//
// @implements TC_3@1.2.1, TC_101@1.1.1
func Test_ModeTestcases_OneRowPerTestcase(t *testing.T) {

	filterTrace := filterForTests(t)
	filterTrace.TestcaseLevel = "r7tc"

	var out EdgedbTraceTable
	out.Header = headerOf(t, headerForTests)

	ProcessRequirements(false, &out, []*EdgedbRequirement{requirementWithTests()}, filterTrace, "testcases")

	got := subjectsOf(out)
	want := []string{"TC.1", "TC.2", "TC.3"}

	if len(got) != len(want) {
		t.Fatalf("%d rows named, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d is named %q, want %q", i, got[i], want[i])
		}
	}
}

// each row carries its own testcase and nobody else's
//
//	Handing every subject the same slice is the mistake this guards: append
//	onto one shared backing array and the first entry of the row is whichever
//	one was written last, so all three rows would show the same testcase.
func Test_ModeTestcases_EachRowCarriesItsOwnTestcase(t *testing.T) {

	filterTrace := filterForTests(t)
	filterTrace.TestcaseLevel = "r7tc"

	var out EdgedbTraceTable
	out.Header = headerOf(t, headerForTests)

	ProcessRequirements(false, &out, []*EdgedbRequirement{requirementWithTests()}, filterTrace, "testcases")

	//	the state of the one testcase in the cell, per row
	states := map[string]string{}
	for _, row := range out.Rows {
		if row.Mode == "" {
			continue
		}
		states[row.Mode] = row.States[columnKey("SWE.4 TC")]
	}

	for name, wanted := range map[string]string{"TC.1": "draft", "TC.2": "review", "TC.3": "stable"} {
		if !strings.Contains(states[name], wanted) {
			t.Errorf("row %s has SWE.4 TC = %q, want it to hold %q", name, states[name], wanted)
		}
	}
	//	and exactly one of them, not all three
	for name, got := range states {
		for _, otherStream := range []string{"draft", "review", "stable"} {
			if strings.Contains(got, otherStream) && !strings.Contains(statesWanted(name), otherStream) {
				t.Errorf("row %s names %q, which belongs to another testcase: %q", name, otherStream, got)
			}
		}
	}
}

func statesWanted(name string) string {
	switch name {
	case "TC.1":
		return "draft"
	case "TC.2":
		return "review"
	case "TC.3":
		return "stable"
	}
	return ""
}

// the testcases of the other levels come along in every row
//
//	They hang from the same requirement and belong in the trace whichever row
//	it is. Only the level the rows are made of is split.
//
// @implements TC_3@1.2.1, TC_101@1.1.1
func Test_ModeTestcases_TheOtherLevelsStay(t *testing.T) {

	filterTrace := filterForTests(t)
	filterTrace.TestcaseLevel = "r7tc"

	var out EdgedbTraceTable
	out.Header = headerOf(t, headerForTests)

	ProcessRequirements(false, &out, []*EdgedbRequirement{requirementWithTests()}, filterTrace, "testcases")

	for _, row := range out.Rows {
		if row.Mode == "" {
			continue
		}
		if !strings.Contains(row.Names[columnKey("SWE.5 TC")], "TC.9") {
			t.Errorf("row %s lost the SWE.5 TC: %q", row.Mode, row.Names[columnKey("SWE.5 TC")])
		}
		if !strings.Contains(row.Names[columnKey("SWE.3")], "SWE 3.1") {
			t.Errorf("row %s lost the requirement it hangs from: %q", row.Mode, row.Names[columnKey("SWE.3")])
		}
	}
}

// the result of a testcase follows it into its row
//
// @implements TC_3@1.2.1, TC_101@1.1.1
func Test_ModeTestcases_TheResultFollowsItsTestcase(t *testing.T) {

	filterTrace := filterForTests(t)
	filterTrace.TestcaseLevel = "r7tc"

	var out EdgedbTraceTable
	out.Header = headerOf(t, headerForTests)

	ProcessRequirements(false, &out, []*EdgedbRequirement{requirementWithTests()}, filterTrace, "testcases")

	for _, row := range out.Rows {
		switch row.Mode {
		case "TC.1":
			if !strings.Contains(row.States[columnKey("SWE.4 TR MiL")], "passed") {
				t.Errorf("TC.1 should carry its passed result, has %q", row.States[columnKey("SWE.4 TR MiL")])
			}
		case "TC.2":
			if !strings.Contains(row.States[columnKey("SWE.4 TR MiL")], "failed") {
				t.Errorf("TC.2 should carry its failed result, has %q", row.States[columnKey("SWE.4 TR MiL")])
			}
		case "TC.3":
			if strings.Contains(row.States[columnKey("SWE.4 TR MiL")], "passed") ||
				strings.Contains(row.States[columnKey("SWE.4 TR MiL")], "failed") {
				t.Errorf("TC.3 was never run and must carry no result, has %q", row.States[columnKey("SWE.4 TR MiL")])
			}
		}
	}
}

// a requirement with no testcase of the level opens no row
//
//	GetRequirements selects what carries such a test, so this is the case of
//	something below carrying it and this one not. A row of its own would be a
//	line with an empty first column.
func Test_ModeTestcases_NothingOfThatLevelIsNoRow(t *testing.T) {

	filterTrace := filterForTests(t)
	filterTrace.TestcaseLevel = "r5tc"

	var out EdgedbTraceTable
	out.Header = headerOf(t, headerForTests)

	ProcessRequirements(false, &out, []*EdgedbRequirement{requirementWithTests()}, filterTrace, "testcases")

	if n := len(subjectsOf(out)); n != 0 {
		t.Errorf("%d rows for a level this requirement has no test of: %v", n, subjectsOf(out))
	}
}

// without a testcase level the mode opens no row at all
//
//	Rather than one row per testcase of every level at once. The router sets
//	it beside the mode, and the two belong together.
func Test_ModeTestcases_WithoutALevelIsNoRow(t *testing.T) {

	var out EdgedbTraceTable
	out.Header = headerOf(t, headerForTests)

	ProcessRequirements(false, &out, []*EdgedbRequirement{requirementWithTests()}, filterForTests(t), "testcases")

	if n := len(subjectsOf(out)); n != 0 {
		t.Errorf("%d rows without a testcase level: %v", n, subjectsOf(out))
	}
}

// the requirements mode is one row per requirement, as before
//
//	The modes share one loop now, so this says the other two are untouched:
//	three testcases of a level stay one row there, named after the
//	requirement.
//
// @implements TC_1@1.2.1
func Test_ModeRequirements_StaysOneRowPerRequirement(t *testing.T) {

	var out EdgedbTraceTable
	out.Header = headerOf(t, headerForTests)

	ProcessRequirements(false, &out, []*EdgedbRequirement{requirementWithTests()}, filterForTests(t), "requirements")

	got := subjectsOf(out)
	if len(got) != 1 || got[0] != "SWE 3.1" {
		t.Fatalf("rows named %v, want one named SWE 3.1", got)
	}
	//	and that one row names all three testcases
	for _, name := range []string{"TC.1", "TC.2", "TC.3"} {
		if !strings.Contains(out.Rows[0].Names[columnKey("SWE.4 TC")], name) {
			t.Errorf("the requirement row lost %s: %q", name, out.Rows[0].Names[columnKey("SWE.4 TC")])
		}
	}
}

// the feature mode gathers a run of one feature into one row, as before
//
// @implements TC_13@1.1.1, TC_54@1.1.1
func Test_ModeFeature_StaysOneRowPerFeature(t *testing.T) {

	firstOther := requirementWithTests()
	firstOther.MFeature = "feature-1"
	secondOther := requirementWithTests()
	secondOther.ObjectKey = "SWE 3.2"
	secondOther.MFeature = "feature-1"
	thirdOther := requirementWithTests()
	thirdOther.ObjectKey = "SWE 3.3"
	thirdOther.MFeature = "feature-2"

	var out EdgedbTraceTable
	out.Header = headerOf(t, headerForTests)

	ProcessRequirements(false, &out, []*EdgedbRequirement{firstOther, secondOther, thirdOther}, filterForTests(t), "feature")

	got := subjectsOf(out)
	want := []string{"feature-1", "feature-2"}

	if len(got) != len(want) {
		t.Fatalf("rows named %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d is named %q, want %q", i, got[i], want[i])
		}
	}
}

// an unknown mode is reported, not panicked over
func Test_AnUnknownModeIsReported(t *testing.T) {

	var out EdgedbTraceTable
	out.Header = headerOf(t, headerForTests)

	ProcessRequirements(false, &out, []*EdgedbRequirement{requirementWithTests()}, filterForTests(t), "bananas")

	if len(out.Rows) != 0 {
		t.Errorf("an unknown mode wrote %d rows", len(out.Rows))
	}
}

// the subjects do not share one backing array
//
//	append(otherLevels, tc) once per subject looks right and is not: the slice of
//	the other levels is handed to append again and again, and as soon as it
//	has spare capacity every subject writes its testcase into the same slot.
//	The last one wins and all rows show that one.
//
//	Three of the other levels, because that is what it takes to have spare
//	capacity: appending into len 1 cap 1 gives cap 2, into len 2 cap 2 gives
//	cap 4, so at len 3 there is room for a fourth. With one or two of them the
//	bug cannot be seen at all, which is how the first version of this test
//	passed against the broken code.
func Test_TestcaseSubjects_DoNotShareABackingArray(t *testing.T) {

	//	every testcase carries a stream, because the collector filters on it
	//
	//	A testcase of the other stream opened a row and was then dropped out
	//	of that row's own cell, so the filter is asked here too. An empty
	//	Stream passes nothing, which is what the real data never has.
	tested := []*EdgedbTest{
		{ObjectKey: "TC.1", Level: "SWE.4 TC", Stream: "stream-1"},
		{ObjectKey: "TC.2", Level: "SWE.4 TC", Stream: "stream-1"},
		{ObjectKey: "A", Level: "SWE.5 TC", Stream: "stream-1"},
		{ObjectKey: "B", Level: "SWE.6 TC", Stream: "stream-1"},
		{ObjectKey: "C", Level: "SYS.4 TC", Stream: "platform-1"},
	}

	subjects := testcaseSubjects("r7tc", tested, filterForTests(t))

	if len(subjects) != 2 {
		t.Fatalf("%d subjects, want 2", len(subjects))
	}
	for _, subject := range subjects {
		//	the testcase of this subject is the one the row is named after
		if subject.tested[0].ObjectKey != subject.name {
			t.Errorf("subject %s carries %s first; the rows share one array",
				subject.name, subject.tested[0].ObjectKey)
		}
		//	exactly one of the level, and the three others
		ofThisLevel := 0
		for _, tc := range subject.tested {
			if tc.Level == "SWE.4 TC" {
				ofThisLevel++
			}
		}
		if ofThisLevel != 1 {
			t.Errorf("subject %s carries %d testcases of its level, want 1", subject.name, ofThisLevel)
		}
		if len(subject.tested) != 4 {
			t.Errorf("subject %s carries %d tests, want 1 + 3 of the other levels", subject.name, len(subject.tested))
		}
	}
}

// the other levels keep their order
func Test_TestcaseSubjects_KeepTheOtherLevels(t *testing.T) {

	tested := []*EdgedbTest{
		{ObjectKey: "A", Level: "SWE.5 TC", Stream: "stream-1"},
		{ObjectKey: "TC.1", Level: "SWE.4 TC", Stream: "stream-1"},
		{ObjectKey: "B", Level: "SWE.6 TC", Stream: "stream-1"},
	}

	subjects := testcaseSubjects("r7tc", tested, filterForTests(t))

	if len(subjects) != 1 {
		t.Fatalf("%d subjects, want 1", len(subjects))
	}
	var keys []string
	for _, tc := range subjects[0].tested {
		keys = append(keys, tc.ObjectKey)
	}
	want := []string{"TC.1", "A", "B"}
	for i := range want {
		if keys[i] != want[i] {
			t.Errorf("tests are %v, want %v", keys, want)
			break
		}
	}
}

// a testcase of the other stream opens no row
//
//	It used to: testcaseSubjects took every testcase of the level and
//	addTestsTo then dropped the ones of the other stream, so the row named a
//	SWE.4 TC in its first column and had nothing under SWE.4 TC. 400 of 1200
//	rows on the generated data, and the table said nothing about it.
func Test_TestcaseSubjects_SkipTheOtherStream(t *testing.T) {

	tested := []*EdgedbTest{
		{ObjectKey: "TC.1", Level: "SWE.4 TC", Stream: "stream-1"},
		{ObjectKey: "TC.2", Level: "SWE.4 TC", Stream: "stream-2"},
	}

	subjects := testcaseSubjects("r7tc", tested, filterForTests(t))

	if len(subjects) != 1 {
		var names []string
		for _, s := range subjects {
			names = append(names, s.name)
		}
		t.Fatalf("%d subjects (%v), want only the one of stream-1", len(subjects), names)
	}
	if subjects[0].name != "TC.1" {
		t.Errorf("the subject is %s, want TC.1", subjects[0].name)
	}
}

// a SYS testcase is held against the platform, not the stream
//
//	The one rule, read from StreamFilterFor: holding a SYS testcase against
//	filterTrace.Stream worked only while both namespaces said "stream-N".
func Test_TestcaseSubjects_ReadTheRightNamespace(t *testing.T) {

	tested := []*EdgedbTest{
		{ObjectKey: "TC.1", Level: "SYS.4 TC", Stream: "platform-1"},
		{ObjectKey: "TC.2", Level: "SYS.4 TC", Stream: "platform-2"},
	}

	//	a head with the SYS.4 column, or the level resolves to nothing
	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, headerForTests+",SYS.4 TC")

	subjects := testcaseSubjects("r3tc", tested, filterTrace)

	if len(subjects) != 1 || subjects[0].name != "TC.1" {
		var names []string
		for _, s := range subjects {
			names = append(names, s.name)
		}
		t.Fatalf("subjects %v, want only TC.1 - the one of platform-1", names)
	}
}

// a row whose own cell would be empty is no row
//
//	The whole table, not just the collector: this is what the 400 rows looked
//	like from outside.
func Test_ModeTestcases_NoRowWithAnEmptyCellOfItsOwn(t *testing.T) {

	requirement := requirementWithTests()
	requirement.TestedBy = append(requirement.TestedBy,
		&EdgedbTest{ObjectKey: "TC.4", Level: "SWE.4 TC", MStatus: "draft", Stream: "stream-2"})

	filterTrace := filterForTests(t)
	filterTrace.TestcaseLevel = "r7tc"

	var out EdgedbTraceTable
	out.Header = headerOf(t, headerForTests)

	ProcessRequirements(false, &out, []*EdgedbRequirement{requirement}, filterTrace, "testcases")

	for _, row := range out.Rows {
		if row.Mode == "" {
			continue
		}
		if row.Names[columnKey("SWE.4 TC")] == "" {
			t.Errorf("row %s names a testcase the filter drops; its own cell is empty", row.Mode)
		}
		if row.Mode == "TC.4" {
			t.Errorf("TC.4 is of stream-2 and opened a row under an stream-1 filter")
		}
	}
}

// a level that can have a child still reports one that has none
//
//	The other half of the rule: switching the marker off everywhere would
//	lose the finding it exists for. A SYS.1 without a SYS.2 is a real break
//	in the trace.
func Test_AMissingLinkIsStillReported(t *testing.T) {

	requirement := &EdgedbRequirement{
		ObjectKey: "SYS 1.1",
		Level:     "SYS.1",
		MStatus:   "approved",
	}

	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, "SYS.1,SYS.2")

	var out EdgedbTraceTable
	out.Header = headerOf(t, "SYS.1,SYS.2")

	ProcessRequirements(false, &out, []*EdgedbRequirement{requirement}, filterTrace, "requirements")

	found := false
	for _, row := range out.Rows {
		if strings.Contains(row.States[columnKey("SYS.1")], "missingLink") {
			found = true
		}
	}
	if !found {
		t.Error("a SYS.1 without a SYS.2 is a break in the trace and has to be reported")
	}
}

// the testcases tab filters on the feature of the testcase, not of its parent
//
//	A SWE.4 TC hangs from a SWE.3, and SWE.3 carries no feature - so the
//	first-level filter, which asks the requirement that opens the row, would
//	drop every row of this level whenever a feature is named. The testcase
//	carries its own copy, and this is where it is read.
func Test_TestcaseSubjects_FilterOnFeature(t *testing.T) {

	tested := []*EdgedbTest{
		{ObjectKey: "TC.1", Level: "SWE.4 TC", Stream: "stream-1", MFeature: "feature-1.1"},
		{ObjectKey: "TC.2", Level: "SWE.4 TC", Stream: "stream-1", MFeature: "feature-1.2"},
		{ObjectKey: "TC.3", Level: "SWE.4 TC", Stream: "stream-1", MFeature: "feature-1.1\nfeature-1.2"},
		{ObjectKey: "TC.4", Level: "SWE.4 TC", Stream: "stream-1", MFeature: ""},
	}

	//	no feature named: all four, the way an unset filter means everything
	all := testcaseSubjects("r7tc", tested, filterForTests(t))
	if len(all) != 4 {
		t.Fatalf("without a feature: %d subjects, want 4", len(all))
	}

	filter := filterForTests(t)
	filter.Feature = "feature-1.1"

	subjects := testcaseSubjects("r7tc", tested, filter)

	//	the one that carries it and the one that carries both. Not the one of
	//	the other feature, and not the one that carries none.
	//
	//	TC.4 was in this list between 2026-10-08 and 2026-10-10, on the rule
	//	the priority has: an object that makes no claim is not the one to drop.
	//	feature and function are offered with EMPTY at the head of their list,
	//	so there is an entry that asks for the ones carrying none - and keeping
	//	them here as well put them under every feature that was ever picked.
	//	priority has no such entry and keeps the old rule.
	var names []string
	for _, subject := range subjects {
		names = append(names, subject.name)
	}
	if strings.Join(names, ",") != "TC.1,TC.3" {
		t.Errorf("feature=feature-1.1 selects %v, want [TC.1 TC.3]", names)
	}

	//	and EMPTY is where TC.4 is
	filter.Feature = EntryEmpty
	names = nil
	for _, subject := range testcaseSubjects("r7tc", tested, filter) {
		names = append(names, subject.name)
	}
	if strings.Join(names, ",") != "TC.4" {
		t.Errorf("feature=EMPTY selects %v, want [TC.4]", names)
	}
}

// and on the priority of the testcase, with the same two exceptions
//
//	"*" is every priority, and a testcase without one is kept: the priority
//	does not have to be set at all. Both come from PriorityWanted, which the
//	requirement filter reads as well, so the two cannot come to disagree.
func Test_TestcaseSubjects_FilterOnPriority(t *testing.T) {

	tested := []*EdgedbTest{
		{ObjectKey: "TC.1", Level: "SWE.4 TC", Stream: "stream-1", MPriority: "high"},
		{ObjectKey: "TC.2", Level: "SWE.4 TC", Stream: "stream-1", MPriority: "medium"},
		{ObjectKey: "TC.3", Level: "SWE.4 TC", Stream: "stream-1", MPriority: "low"},
		{ObjectKey: "TC.4", Level: "SWE.4 TC", Stream: "stream-1", MPriority: ""},
	}

	namesOf := func(filter FilterTrace) []string {
		var names []string
		for _, subject := range testcaseSubjects("r7tc", tested, filter) {
			names = append(names, subject.name)
		}
		return names
	}

	cases := []struct {
		priority string
		want     []string
	}{
		//	the one of that priority, and the one that has none
		{"high", []string{"TC.1", "TC.4"}},
		{"medium", []string{"TC.2", "TC.4"}},
		{"low", []string{"TC.3", "TC.4"}},
		//	every one of them, twice over
		{"*", []string{"TC.1", "TC.2", "TC.3", "TC.4"}},
		{"", []string{"TC.1", "TC.2", "TC.3", "TC.4"}},
	}

	for _, oneCase := range cases {
		filter := filterForTests(t)
		filter.Priority = oneCase.priority

		got := namesOf(filter)
		if strings.Join(got, ",") != strings.Join(oneCase.want, ",") {
			t.Errorf("priority=%q selects %v, want %v", oneCase.priority, got, oneCase.want)
		}
	}
}

// a stream is the one asked for, not one it is a prefix of
//
//	The three places that hold a stream against the filter compared with
//	strings.Contains until 2026-10-08, so a filter of one stream selected every
//	stream it is a prefix of - the same fault the function field carried as
//	HasPrefix and the feature list as Contains over joined names.
//
//	stream-1 is a prefix of stream-10, which a size of ten streams has. The
//	hardware generations of 2026-10-11 to 2026-12-04, HW7, HW70 and HW700,
//	were prefixes of one another by construction, so two streams showed it
//	then; the names here are those the generator gives the streams.
//
//	Asked through testcaseSubjects, which is one of the three and the one whose
//	answer is a row rather than a cell.
func Test_TestcaseSubjects_AStreamIsNotAPrefix(t *testing.T) {

	tested := []*EdgedbTest{
		{ObjectKey: "TC.1", Level: "SWE.4 TC", Stream: "stream-1"},
		{ObjectKey: "TC.2", Level: "SWE.4 TC", Stream: "stream-10"},
		{ObjectKey: "TC.3", Level: "SWE.4 TC", Stream: "stream-100"},
	}

	namesOf := func(gewuenscht string) string {
		t.Helper()

		filter := filterForTests(t)
		filter.Stream = gewuenscht

		var names []string
		for _, subject := range testcaseSubjects("r7tc", tested, filter) {
			names = append(names, subject.name)
		}
		return strings.Join(names, ",")
	}

	//	the one that was wrong: Contains("stream-10", "stream-1") is true, and
	//	Contains("stream-100", "stream-1") and Contains("stream-100", "stream-10") with it
	if got := namesOf("stream-1"); got != "TC.1" {
		t.Errorf("stream-1 selects %q, want TC.1 alone", got)
	}
	if got := namesOf("stream-10"); got != "TC.2" {
		t.Errorf("stream-10 selects %q, want TC.2 alone", got)
	}
	if got := namesOf("stream-100"); got != "TC.3" {
		t.Errorf("stream-100 selects %q, want TC.3 alone", got)
	}
	//	and the two exceptions of the shared rule hold here too
	if got := namesOf("*"); got != "TC.1,TC.2,TC.3" {
		t.Errorf("a star selects %q, want every one of them", got)
	}
	if got := namesOf(""); got != "TC.1,TC.2,TC.3" {
		t.Errorf("no stream selects %q, want every one of them", got)
	}
}

// a test that carries no stream is kept, as one with no feature is
//
//	The shared rule keeps an object whose field is empty, whatever was asked
//	for. Contains answered the other way - Contains("", "stream-1") is false -
//	so such a test was dropped, which loses the row rather than narrowing it.
func Test_TestcaseSubjects_AStreamlessTestIsKept(t *testing.T) {

	tested := []*EdgedbTest{
		{ObjectKey: "TC.1", Level: "SWE.4 TC", Stream: "stream-1"},
		{ObjectKey: "TC.2", Level: "SWE.4 TC", Stream: ""},
	}

	filter := filterForTests(t)
	filter.Stream = "stream-1"

	var names []string
	for _, subject := range testcaseSubjects("r7tc", tested, filter) {
		names = append(names, subject.name)
	}
	if strings.Join(names, ",") != "TC.1,TC.2" {
		t.Errorf("stream-1 selects %v, want both - the one with no stream is kept", names)
	}
}

// a row of the trace by test case names the design technique of its test case
//
//	Under "method", the field a requirement row names its verification method
//	in, and read back from the answer the viewer reads.
//
// @implements TC_117@1.1.1
func Test_ModeTestcases_EachRowCarriesItsDesignTechnique(t *testing.T) {

	filterTrace := filterForTests(t)
	filterTrace.TestcaseLevel = "r7tc"

	requirement := &EdgedbRequirement{ObjectKey: "SWE 3.1", Level: "SWE.3", MStatus: "draft",
		TestedBy: []*EdgedbTest{
			{ObjectKey: "TC.1", Level: "SWE.4 TC", MStatus: "draft", Stream: "stream-1",
				DesignTechnique: "boundary value analysis"},
			{ObjectKey: "TC.2", Level: "SWE.4 TC", MStatus: "review", Stream: "stream-1",
				DesignTechnique: "equivalence partitioning"},
		}}

	var out EdgedbTraceTable
	out.Header = headerOf(t, headerForTests)
	ProcessRequirements(false, &out, []*EdgedbRequirement{requirement}, filterTrace, "testcases")

	methods := map[string]string{}
	for _, row := range out.Rows {
		if row.Mode != "" {
			methods[row.Mode] = row.Method
		}
	}
	want := map[string]string{"TC.1": "boundary value analysis", "TC.2": "equivalence partitioning"}
	if !maps.Equal(methods, want) {
		t.Errorf("design techniques by row: %v, want %v", methods, want)
	}

	answer := WriteMaturityToObjectJson(&out, out.Header, ShapeTotals)
	for _, row := range answer.Rows {
		if technique, there := want[row.ObjectKey]; there && row.Method != technique {
			t.Errorf("the answer carries %q for %s, want %q", row.Method, row.ObjectKey, technique)
		}
	}
}
