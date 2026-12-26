//go:build unit

package storage

import (
	"encoding/json"
	"testing"
)

// a function in two build outputs is two rows of the code tab
//
//	A library with two build outputs, reporter and encryptsystems: a.go@Linked
//	in both implements a requirement, a.go@Alone in both implements none. At
//	the object code each piece is a row of its own - two for each function -
//	and both rows of a.go@Linked carry its requirement and the level above
//	it, both of a.go@Alone nothing. The tree reaches a.go@Linked as other
//	objects of the same pieces, as a read of the tree hands them out.
//
// @implements TC_85@1.1.1
func Test_EachPieceOfObjectCodeIsARow(t *testing.T) {

	piece := func(key, output string) *EdgedbCode {
		return &EdgedbCode{ObjectKey: key, Level: "oc1", ModuleID: output, Release: "R1",
			Library: "R1.0", MStatus: ChangeNew}
	}
	var inScope, reached []*EdgedbCode
	for _, output := range []string{"reporter", "encryptsystems"} {
		linked := piece("a.go@Linked", output)
		read := *linked
		inScope = append(inScope, linked, piece("a.go@Alone", output))
		reached = append(reached, &read)
	}

	design := &EdgedbRequirement{ObjectKey: "SWE 3.1", ModuleID: "unit", ObjectID: 1,
		Level: "SWE.3", MStatus: "approved", ImplementedBy: reached}
	roots := []*EdgedbRequirement{{ObjectKey: "SYS 1.1", ModuleID: "sys", ObjectID: 1,
		Level: "SYS.1", MStatus: "approved", ParentOf: []*EdgedbRequirement{design}}}

	head := headerOf(t, "SYS.1,SWE.3,SC,OC")
	filterTrace := FilterTrace{Status: "Status", Header: head, Feature: "*", Function: "*", Priority: "*"}
	atObjectCode := func(code *EdgedbCode) bool { return head.KeyOf(code.Level) == "oc1" }

	out := EdgedbTraceTable{Header: head}
	ProcessCode(false, &out, CodesInScope(roots, inScope, atObjectCode), filterTrace)

	rows := map[string][]EdgedbTraceRow{}
	for _, row := range out.Rows {
		if row.Mode != "" {
			rows[row.Mode] = append(rows[row.Mode], row)
		}
	}
	design3, system1 := head.KeyOf("SWE.3"), head.KeyOf("SYS.1")
	for key, want := range map[string]string{"a.go@Linked": "SWE 3.1,", "a.go@Alone": ""} {
		if len(rows[key]) != 2 {
			t.Errorf("%s has %d rows, want one per build output - 2", key, len(rows[key]))
			continue
		}
		above := map[string]string{"a.go@Linked": "SYS 1.1,", "a.go@Alone": ""}[key]
		for _, row := range rows[key] {
			if row.Names[design3] != want || row.Names[system1] != above {
				t.Errorf("a row of %s carries %q at SWE.3 and %q at SYS.1, want %q and %q",
					key, row.Names[design3], row.Names[system1], want, above)
			}
		}
	}
}

// a row from the object code hands its build output
//
//	The pieces of a.go@Both in reporter and in encryptsystems, and its
//	source code: at the object code each row hands output, the module of its
//	piece, as the viewer reads it; at the source code no row does, and
//	neither does the summary or a row below a function.
//
// @implements TC_89@1.1.1
func Test_ARowFromTheObjectCodeHandsItsBuildOutput(t *testing.T) {

	of := func(level, module string) *EdgedbCode {
		return &EdgedbCode{ObjectKey: "a.go@Both", Level: level, ModuleID: module, Release: "R1",
			Library: "R1.0", MStatus: ChangeNew}
	}
	source := of("sc1", "a.go")
	inScope := []*EdgedbCode{source, of("oc1", "reporter"), of("oc1", "encryptsystems")}

	head := headerOf(t, "SWE.3,SC,OC")
	filterTrace := FilterTrace{Status: "Status", Header: head, Feature: "*", Function: "*", Priority: "*"}

	outputsAt := func(level string) (outputs []string, others int) {
		out := EdgedbTraceTable{Header: head}
		ProcessCode(false, &out, CodesInScope(nil, inScope,
			func(code *EdgedbCode) bool { return code.Level == level }), filterTrace)
		react := WriteMaturityToObjectJson(&out, out.Header, ShapeSingleRequirements)
		rows := append([]ReactTraceRow{}, react.Rows...)
		if react.Summary != nil {
			rows = append(rows, *react.Summary)
		}
		for _, row := range rows {
			data, err := json.Marshal(row)
			if err != nil {
				t.Fatal(err)
			}
			var flat map[string]interface{}
			if err := json.Unmarshal(data, &flat); err != nil {
				t.Fatal(err)
			}
			output, named := flat["output"]
			switch {
			case row.ObjectKey != "":
				if named {
					outputs = append(outputs, output.(string))
				}
			case named:
				others++
			}
		}
		return outputs, others
	}

	outputs, others := outputsAt("oc1")
	if len(outputs) != 2 || outputs[0] != "reporter" || outputs[1] != "encryptsystems" {
		t.Errorf("the rows from the object code hand output %v, want [reporter encryptsystems]", outputs)
	}
	if others != 0 {
		t.Errorf("%d rows that are no piece of object code hand an output, want none", others)
	}
	if outputs, others := outputsAt("sc1"); len(outputs)+others != 0 {
		t.Errorf("at the source code %v rows and %d others hand an output, want none", outputs, others)
	}
}
