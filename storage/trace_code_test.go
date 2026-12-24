//go:build unit

package storage

import (
	"strings"
	"testing"
)

// a row of the code tab is a function with everything above it
//
//	Its change, the SWE.3 it implements, and the way up to SYS.1, each with
//	its tests - one row however many ways lead down to it, and a requirement
//	reached by two of them counted once.
//
// @implements TC_60@2.1.1
func Test_ARowOfTheCodeTabIsAFunctionAndItsChain(t *testing.T) {

	code := &EdgedbCode{ObjectKey: "SC 1", Level: "sc1", MStatus: ChangeChanged}
	other := &EdgedbCode{ObjectKey: "SC 2", Level: "sc1", MStatus: ChangeNew}

	design := func(key string, codes ...*EdgedbCode) *EdgedbRequirement {
		return &EdgedbRequirement{ObjectKey: key, ModuleID: "unit", ObjectID: int64(len(key)),
			Level: "SWE.3", MStatus: "approved", ImplementedBy: codes,
			TestedBy: []*EdgedbTest{{ObjectKey: "TC " + key, Level: "SWE.4 TC",
				MStatus: "stable", Stream: "stream-1"}}}
	}
	first, second := design("SWE 3.1", code), design("SWE 3.22", code, other)

	architecture := &EdgedbRequirement{ObjectKey: "SWE 2.1", ModuleID: "arch", ObjectID: 1,
		Level: "SWE.2", MStatus: "review", ParentOf: []*EdgedbRequirement{first, second},
		TestedBy: []*EdgedbTest{{ObjectKey: "TC SWE 2.1", Level: "SWE.5 TC",
			MStatus: "draft", Stream: "stream-1"}}}
	roots := []*EdgedbRequirement{
		{ObjectKey: "SYS 1.1", ModuleID: "sys", ObjectID: 1, Level: "SYS.1", MStatus: "approved",
			ParentOf: []*EdgedbRequirement{architecture}},
		{ObjectKey: "SYS 1.2", ModuleID: "sys", ObjectID: 2, Level: "SYS.1", MStatus: "draft",
			ParentOf: []*EdgedbRequirement{architecture}},
	}

	var out EdgedbTraceTable
	out.Header = headerOf(t, "SYS.1,SWE.2,SWE.3,SWE.4 TC,SWE.5 TC,SC")
	var filterTrace FilterTrace
	filterTrace.Status = "Status"
	filterTrace.Header = out.Header
	filterTrace.Platform = "platform-1"
	filterTrace.Stream = "stream-1"

	ProcessCode(false, &out, CodesOfTree(roots), filterTrace)

	if len(out.Rows) != 4 {
		t.Fatalf("%d rows, want two per function - 4", len(out.Rows))
	}
	row := out.Rows[0]
	if row.Mode != "SC 1" {
		t.Fatalf("the first row is %q, want SC 1", row.Mode)
	}

	for key, want := range map[string]string{
		"sc1":  "changed=1",
		"r7":   "approved=2",
		"r6":   "review=1",
		"r1":   "approved=1,draft=1",
		"r7tc": "stable=2,missingTestresult=2",
		"r6tc": "draft=1,missingTestresult=1",
	} {
		if got := strings.TrimSpace(row.States[key]); got != want {
			t.Errorf("%s is %q, want %q", key, got, want)
		}
	}
	//	below each function the row of its keys, each with its state
	detail := out.Rows[1]
	if detail.Mode != "" || detail.Names["r1"] != "SYS 1.1,SYS 1.2," || detail.States["r1"] != "approved,draft," {
		t.Errorf("the row below SC 1 is %q with r1 %q = %q, want the keys of SYS.1 and their states",
			detail.Mode, detail.Names["r1"], detail.States["r1"])
	}
	if got := out.Rows[2].States["r7"]; got != "approved=1" {
		t.Errorf("SC 2 implements one SWE.3, its cell is %q", got)
	}
}

// the filters of the first level are asked of the function
//
// @implements TC_35@1.1.1, TC_36@1.1.1, TC_37@1.1.1
func Test_TheCodeTabFiltersOnTheFunction(t *testing.T) {

	design := &EdgedbRequirement{ObjectKey: "SWE 3.1", Level: "SWE.3", ModuleID: "unit-1.m",
		MStatus: "approved"}
	code := &EdgedbCode{ObjectKey: "SC 1", Level: "sc1", MStatus: ChangeNew,
		MFeature: "feature-1", MPriority: "high", Component: "component-1",
		Implements: []*EdgedbRequirement{design}}
	design.ImplementedBy = []*EdgedbCode{code}
	roots := []*EdgedbRequirement{design}

	for _, test := range []struct {
		named     string
		feature   string
		priority  string
		component string
		unit      string
		rows      int
	}{
		{"its feature", "feature-1", "*", "", "", 1},
		{"another feature", "feature-2", "*", "", "", 0},
		{"its priority", "*", "high", "", "", 1},
		{"another priority", "*", "low", "", "", 0},
		{"its component", "*", "*", "component-1", "*", 1},
		{"another component", "*", "*", "component-2", "*", 0},
		//	the unit of the design it implements, not its own file
		{"the unit of its design", "*", "*", "*", "unit-1.m", 1},
		{"its file", "*", "*", "*", "src/unit-1.c", 0},
	} {
		t.Run(test.named, func(t *testing.T) {
			var out EdgedbTraceTable
			out.Header = headerOf(t, "SWE.3,SC")
			filterTrace := FilterTrace{Status: "Status", Header: out.Header,
				Feature: test.feature, Function: "*", Priority: test.priority,
				Component: test.component, Unit: test.unit}

			ProcessCode(false, &out, CodesOfTree(roots), filterTrace)
			if len(out.Rows) != 2*test.rows {
				t.Errorf("%d rows, want %d", len(out.Rows), test.rows)
			}
		})
	}
}

// A unit is the function's own file where the data names files units, and
// the module of the design it implements where the data cuts units there.
//
// @implements TC_36@1.1.1
func Test_CodeInUnit_OwnFileOrTheDesignsModule(t *testing.T) {

	tools := &EdgedbCode{ModuleID: "3f9a12c0", ObjectKey: "annotation/check/check.go@Run",
		Implements: []*EdgedbRequirement{{ModuleID: "8b0d4e17"}}}
	if !CodeInUnit(tools, "annotation/check/check.go") {
		t.Error("a function of tools is not in its own file")
	}
	if CodeInUnit(tools, "link/check/check.go") {
		t.Error("a function of tools is in another file")
	}

	generated := &EdgedbCode{ModuleID: "src/unit-1-1-4-2.c",
		Implements: []*EdgedbRequirement{{ModuleID: "unit-1-1-4-2"}}}
	if !CodeInUnit(generated, "unit-1-1-4-2") {
		t.Error("a generated function is not in the unit of its design")
	}
	if CodeInUnit(generated, "unit-1-1-4-3") {
		t.Error("a generated function is in another unit")
	}
}

// a row of the code tab carries the function on both levels of code
//
//	Asked at the source code or at the object code, the row of a function
//	built into both holds both cells, the object code built from the source
//	code; the object code of another library under the same key, built from
//	nothing in the row, stays out. A function a requirement reaches comes
//	from another read than the codes of the scope, its links naming other
//	objects of the same pieces: it is joined all the same.
//
// @implements TC_71@1.2.1, TC_72@1.2.1
func Test_ARowOfTheCodeTabCarriesBothLevelsOfCode(t *testing.T) {

	of := func(key, level, library, state string) *EdgedbCode {
		return &EdgedbCode{ObjectKey: key, Level: level, Release: "R1", Library: library,
			MStatus: state}
	}
	sourceBoth, objectBoth := of("a.go@Both", "sc1", "R1.0", ChangeChanged), of("a.go@Both", "oc1", "R1.0", ChangeNew)
	objectBoth.BuiltFrom, sourceBoth.BuiltInto = []*EdgedbCode{sourceBoth}, []*EdgedbCode{objectBoth}
	sourceAlone := of("a.go@Alone", "sc1", "R1.0", ChangeUnchanged)
	//	the same key in another library, not built from it
	objectElsewhere := of("a.go@Alone", "oc1", "R1.1", ChangeNew)
	inScope := []*EdgedbCode{sourceBoth, objectBoth, sourceAlone, objectElsewhere}

	head := headerOf(t, "SWE.3,SC,OC")
	rowsAt := func(level string) map[string]EdgedbTraceRow {
		var entries []*CodeInTrace
		for _, code := range inScope {
			if code.Level == level && code.Library == "R1.0" {
				entries = append(entries, &CodeInTrace{Code: code})
			}
		}
		JoinLevelsOfCode(entries, inScope)

		out := EdgedbTraceTable{Header: head}
		ProcessCode(false, &out, entries, FilterTrace{Status: "Status", Header: head,
			Feature: "*", Function: "*", Priority: "*"})
		rows := map[string]EdgedbTraceRow{}
		for _, row := range out.Rows {
			if row.Mode != "" {
				rows[row.Mode] = row
			}
		}
		return rows
	}

	for _, level := range []string{"sc1", "oc1"} {
		row, found := rowsAt(level)["a.go@Both"]
		if !found {
			t.Fatalf("at %s there is no row of a.go@Both", level)
		}
		for key, want := range map[string]string{"sc1": "changed=1", "oc1": "new=1"} {
			if got := strings.TrimSpace(row.States[key]); got != want {
				t.Errorf("at %s the %s cell of a.go@Both is %q, want %q", level, key, got, want)
			}
		}
	}

	//	the same function out of another read, as the tree hands it
	readSource, readObject := *sourceBoth, *objectBoth
	readSource.BuiltInto, readObject.BuiltFrom = []*EdgedbCode{&readObject}, []*EdgedbCode{&readSource}
	for _, entry := range []*CodeInTrace{{Code: &readSource}, {Code: &readObject}} {
		JoinLevelsOfCode([]*CodeInTrace{entry}, inScope)
		want := objectBoth
		if entry.Code.Level == "oc1" {
			want = sourceBoth
		}
		if len(entry.OtherLevels) != 1 || entry.OtherLevels[0] != want {
			t.Errorf("a.go@Both at %s out of another read is joined to %v, want the %s of the scope",
				entry.Code.Level, entry.OtherLevels, want.Level)
		}
	}

	row := rowsAt("sc1")["a.go@Alone"]
	if row.Names["oc1"] != "" || row.States["oc1"] != "" {
		t.Errorf("a.go@Alone has no object code in R1.0, its cell is %q = %q",
			row.Names["oc1"], row.States["oc1"])
	}
	if got := strings.TrimSpace(row.States["sc1"]); got != "unchanged=1" {
		t.Errorf("the sc1 cell of a.go@Alone is %q, want unchanged=1", got)
	}
}
