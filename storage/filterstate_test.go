//go:build unit

package storage

import (
	"encoding/json"
	"testing"
)

// which state a filter reads out of a states field
//
//	The field holds either one state or a run of "name = value" lines, and the
//	filter names the ones to read in order. Four of its branches were unread:
//	the SYS.1 LH exception, the early return for a field with no "=", the
//	debug printing, and the two states that are filtered out by being named.
func Test_FilterOnState(t *testing.T) {

	for _, f := range []struct {
		name                       string
		debug                      bool
		level, states, filterState string
		want                       string
	}{
		//	no filter: the field comes back as it stands, whatever is in it
		{name: "no filter", states: "approved", want: "approved"},
		{name: "no filter over a run", states: "Status = approved", want: "Status = approved"},

		//	a field with no "=" is one state and is its own answer
		{name: "single state", states: "approved", filterState: "Status", want: "approved"},

		//	a run: the first filter name that matches wins
		{name: "one of a run", states: "Status = approved\nIStatus = draft",
			filterState: "Status", want: "approved"},
		{name: "the second filter name", states: "Status = approved\nIStatus = draft",
			filterState: "IStatus", want: "draft"},
		{name: "in filter order, not field order", states: "Status = approved\nIStatus = draft",
			filterState: "IStatus,Status", want: "approved"},
		{name: "no name matches", states: "Status = approved",
			filterState: "MStatus", want: ""},

		//	two states are filtered out by being named - @todo: this is fixed
		{name: "verworfen is dropped", states: "Status = verworfen",
			filterState: "Status", want: ""},
		{name: "n/a is dropped", states: "Status = n/a",
			filterState: "Status", want: ""},

		//	the SYS.1 LH exception, which answers a sentence rather than a state
		//
		//	By key since 2026-10-15: "SYS.1 LH" is what one project calls r1.
		{name: "SYS.1 LH without BSM-ZZ", level: "r1",
			states: "Status = approved", filterState: "BSM-ZZ=ja",
			want: "filter out BSM-ZZ != ja"},
		//	the state it then reads is Status and not BSM-ZZ: the entry
		//	"BSM-ZZ=ja" is a flag smuggled into the list of state names, and the
		//	names are compared without a value, so it matches no state at all
		{name: "SYS.1 LH with BSM-ZZ", level: "r1",
			states: "BSM-ZZ = ja\nStatus = approved", filterState: "BSM-ZZ=ja,Status",
			want: "approved"},
		//	and it is only that column
		{name: "another level, same filter", level: "r5",
			states: "Status = approved", filterState: "BSM-ZZ=ja,Status",
			want: "approved"},

		//	debug prints every pair it walks and changes no answer
		{name: "debug on", debug: true, states: "Status = approved",
			filterState: "Status", want: "approved"},
	} {
		t.Run(f.name, func(t *testing.T) {
			if got := FilterOnState(f.debug, f.level, f.states, f.filterState); got != f.want {
				t.Errorf("FilterOnState(%v, %q, %q, %q) = %q, want %q",
					f.debug, f.level, f.states, f.filterState, got, f.want)
			}
		})
	}
}

// the two branches of processFilterOnRequirements nothing reached
//
//	Both are "@todo: this is fixed" in the source, which is why they are worth
//	a test of their own: a rule written for one level and one word is the kind
//	that is changed without anyone noticing which case it was for.
func Test_ProcessFilterOnRequirements_TheFixedBranches(t *testing.T) {

	//	FilterOnState answers this sentence for a SYS.1 LH without BSM-ZZ, and
	//	the filter drops the object by reading the sentence back
	t.Run("the sentence FilterOnState answers", func(t *testing.T) {

		var filterTrace FilterTrace

		if processFilterOnRequirements("r1", "filter out BSM-ZZ != ja", "", "", "", "", filterTrace) {
			t.Error("a SYS.1 whose state says BSM-ZZ != ja was kept")
		}
		//	and only on that level, because the guard asks for SYS.1
		if !processFilterOnRequirements("r5", "filter out BSM-ZZ != ja", "", "", "", "", filterTrace) {
			t.Error("a SWE.1 with the same state was dropped; the rule is on SYS.1")
		}
	})

	//	a platform_launch line of the shape "Anlauf = <platform>", where the
	//	halves are the other way round from "<platform> = <launch>"
	t.Run("Anlauf on the left", func(t *testing.T) {

		var filterTrace FilterTrace
		filterTrace.Platform = "platform-1"
		filterTrace.Launch = "1_branch-1"

		if !processFilterOnRequirements("r1", "approved",
			"Anlauf = platform-1", "", "", "", filterTrace) {
			t.Error("a line with Anlauf on the left was dropped")
		}
		//	the platform has to be in the right half all the same
		if processFilterOnRequirements("r1", "approved",
			"Anlauf = platform-9", "", "", "", filterTrace) {
			t.Error("a line naming another platform was kept")
		}
	})
}

// a function that is chosen drops what does not carry it
//
//	The first-level filter on the function, and the level filter beside it,
//	were unread: the tests of ProcessRequirements name no function and hand it
//	requirements of the level asked for, so neither continue ever ran.
func Test_ProcessRequirements_FirstLevelFilters(t *testing.T) {

	queryFor := func() []*EdgedbRequirement {
		return []*EdgedbRequirement{
			{ObjectKey: "SYS 1.1", Level: "SYS.1", MStatus: "approved",
				MFunction: "function-1", MFeature: "feature-1.1"},
			{ObjectKey: "SYS 1.2", Level: "SYS.1", MStatus: "approved",
				MFunction: "function-2", MFeature: "feature-2.1"},
			//	below the level asked for, and with nothing above it - the
			//	case LevelIsBelow is there for
			{ObjectKey: "SWE 1.1", Level: "SWE.1", MStatus: "draft",
				MFunction: "function-1", MFeature: "feature-1.1"},
		}
	}

	rowCount := func(filterTrace FilterTrace) int {
		t.Helper()

		var out EdgedbTraceTable
		out.Header = headerOf(t, "SYS.1,SWE.1")
		filterTrace.Header = headerOf(t, "SYS.1,SWE.1")
		filterTrace.Status = "Status"

		ProcessRequirements(false, &out, queryFor(), filterTrace, "requirements")

		n := 0
		for _, row := range out.Rows {
			if row.Mode != "" {
				n++
			}
		}
		return n
	}

	var nothingChosen FilterTrace
	everything := rowCount(nothingChosen)
	if everything != 3 {
		t.Fatalf("%d rows without a filter, want 3", everything)
	}

	//	one function: the two that carry it, and not the other
	oneFunction := nothingChosen
	oneFunction.Function = "function-1"
	if got := rowCount(oneFunction); got != 2 {
		t.Errorf("function-1 selects %d rows, want 2", got)
	}

	//	one level: the SWE.1 is below SYS.1, so it comes along - a requirement
	//	written without a link upwards is its own start
	oneLevel := nothingChosen
	oneLevel.Level = "r1"
	if got := rowCount(oneLevel); got != 3 {
		t.Errorf("level r1 selects %d rows, want 3 - the SWE.1 hangs from nothing", got)
	}

	//	and a level nothing is at or below drops everything
	anotherLevel := nothingChosen
	anotherLevel.Level = "r3tc"
	if got := rowCount(anotherLevel); got != 0 {
		t.Errorf("level r3tc selects %d rows, want none", got)
	}
}

// Test_ARequirementRowCarriesItsVerificationMethod: a row of the requirements
// tab names how its requirement is shown to be met, beside its name, and the
// answer the viewer reads carries it under "method". One that names none is
// answered as unknown, since 2026-12-09; it was left empty before.
//
// @implements TC_58@1.1.1, TC_59@1.1.1
func Test_ARequirementRowCarriesItsVerificationMethod(t *testing.T) {

	requirements := []*EdgedbRequirement{
		{ObjectKey: "SYS 1.1", Level: "SYS.1", MStatus: "approved", VerificationMethod: "test,review"},
		{ObjectKey: "SYS 1.2", Level: "SYS.1", MStatus: "draft"},
	}
	var out EdgedbTraceTable
	out.Header = headerOf(t, "SYS.1")
	var filterTrace FilterTrace
	filterTrace.Header = out.Header
	filterTrace.Status = "Status"
	ProcessRequirements(false, &out, requirements, filterTrace, "requirements")

	methods := map[string]string{}
	for _, row := range out.Rows {
		if row.Mode != "" {
			methods[row.Mode] = row.Method
		}
	}
	if methods["SYS 1.1"] != "test,review" || methods["SYS 1.2"] != "unknown" {
		t.Errorf("methods by row: %v, want SYS 1.1 test,review and SYS 1.2 unknown", methods)
	}

	answer := WriteMaturityToObjectJson(&out, out.Header, ShapeTotals)
	written, err := json.Marshal(answer.Rows[0])
	if err != nil {
		t.Fatal(err)
	}
	var back ReactTraceRow
	if err := json.Unmarshal(written, &back); err != nil {
		t.Fatal(err)
	}
	if back.ObjectKey != "SYS 1.1" || back.Method != "test,review" {
		t.Errorf("the answer carries %s, read back as object_key %q and method %q", written, back.ObjectKey, back.Method)
	}
}
