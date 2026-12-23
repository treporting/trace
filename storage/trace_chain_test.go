//go:build unit

package storage

import (
	"strings"
	"testing"
)

// A row of the requirements tab entered at SWE.1 names the chain above it -
// SYS.2 and SYS.1 - as the code tab does, each with its state.
//
// @implements TC_7@1.1.1
func Test_ARowEnteredAtSwe1NamesTheChainAboveIt(t *testing.T) {

	sys1 := &EdgedbRequirement{ObjectID: 1, ObjectKey: "SYS1-A", Level: "SYS.1", MStatus: "approved"}
	sys2 := &EdgedbRequirement{ObjectID: 2, ObjectKey: "SYS2-A", Level: "SYS.2", MStatus: "review"}
	swe1 := &EdgedbRequirement{ObjectID: 3, ObjectKey: "SWE1-A", Level: "SWE.1", MStatus: "approved"}
	sys1.ParentOf = []*EdgedbRequirement{sys2}
	sys2.ParentOf = []*EdgedbRequirement{swe1}

	var out EdgedbTraceTable
	out.Header = headerOf(t, "SYS.1,SYS.2,SWE.1")
	var filterTrace FilterTrace
	filterTrace.Status = "Status"
	filterTrace.Header = out.Header
	filterTrace.Platform = "platform-1"
	filterTrace.Stream = "stream-1"
	filterTrace.Chain = RequirementsAboveOf([]*EdgedbRequirement{sys1})

	ProcessRequirements(false, &out, []*EdgedbRequirement{swe1}, filterTrace, "requirements")

	subject := out.Rows[0]
	for level, want := range map[string]string{"SYS.1": "SYS1-A", "SYS.2": "SYS2-A", "SWE.1": "SWE1-A"} {
		key := out.Header.KeyOf(level)
		if !strings.Contains(subject.Names[key], want) {
			t.Errorf("%s (%s): names %q, want %s", level, key, subject.Names[key], want)
		}
	}
	if state := subject.States[out.Header.KeyOf("SYS.2")]; !strings.Contains(state, "review=1") {
		t.Errorf("SYS.2 state %q, want review=1", state)
	}
}

// Without a chain - the feature tab, the maturity route - nothing is written
// above the level.
//
// @implements TC_8@1.1.1
func Test_NoChainWritesNothingAbove(t *testing.T) {

	swe1 := &EdgedbRequirement{ObjectID: 3, ObjectKey: "SWE1-A", Level: "SWE.1", MStatus: "approved"}
	var out EdgedbTraceTable
	out.Header = headerOf(t, "SYS.1,SWE.1")
	var filterTrace FilterTrace
	filterTrace.Status = "Status"
	filterTrace.Header = out.Header

	ProcessRequirements(false, &out, []*EdgedbRequirement{swe1}, filterTrace, "requirements")

	if names := out.Rows[0].Names[out.Header.KeyOf("SYS.1")]; names != "" {
		t.Errorf("SYS.1 names %q, want none", names)
	}
}
