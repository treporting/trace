//go:build unit

package storage

import (
	"encoding/json"
	"testing"
)

// The row of each function of the source code carries its coverage as the
// extractor wrote it, and the row of a function without one carries none -
// in the trace and in the row handed to the viewer, under coverage.
//
// @implements TC_76@1.2.1
func Test_TheRowOfAFunctionCarriesItsCoverage(t *testing.T) {

	want := map[string]string{
		"SC 1": "called; 12/15",
		"SC 2": "not called; 0/4",
		"SC 3": "",
	}
	codes := []*CodeInTrace{}
	for _, key := range []string{"SC 1", "SC 2", "SC 3"} {
		codes = append(codes, &CodeInTrace{Code: &EdgedbCode{ObjectKey: key, Level: "sc1",
			MStatus: ChangeNew, Coverage: want[key]}})
	}

	for _, shape := range []MaturityShape{ShapeTotals, ShapeKeys} {

		var out EdgedbTraceTable
		out.Header = headerOf(t, "SYS.1,SWE.2,SWE.3,SC")
		ProcessCode(false, &out, codes, FilterTrace{Status: "Status", Header: out.Header})

		got := map[string]string{}
		for _, row := range out.Rows {
			if row.Mode != "" {
				got[row.Mode] = row.Coverage
			}
		}
		if len(got) != len(want) {
			t.Fatalf("%d rows of functions, want %d: %v", len(got), len(want), got)
		}
		for key, coverage := range want {
			if got[key] != coverage {
				t.Errorf("the row of %s carries the coverage %q, want %q", key, got[key], coverage)
			}
		}

		//	and the row the viewer reads names it coverage
		react := WriteMaturityToObjectJson(&out, out.Header, shape)
		for _, row := range react.Rows {
			data, err := json.Marshal(row)
			if err != nil {
				t.Fatal(err)
			}
			var flat map[string]interface{}
			if err := json.Unmarshal(data, &flat); err != nil {
				t.Fatal(err)
			}
			coverage, named := flat["coverage"]
			if want[row.ObjectKey] == "" {
				if named {
					t.Errorf("shape %d: the row of %q hands coverage %v, want none", shape, row.ObjectKey, coverage)
				}
				continue
			}
			if coverage != want[row.ObjectKey] {
				t.Errorf("shape %d: the row of %s hands coverage %v, want %q", shape, row.ObjectKey, coverage, want[row.ObjectKey])
			}

			//	and reads it back
			var back ReactTraceRow
			if err := json.Unmarshal(data, &back); err != nil {
				t.Fatal(err)
			}
			if back.Coverage != want[row.ObjectKey] || back.Cells["coverage"] != "" {
				t.Errorf("shape %d: the row of %s reads back coverage %q, cell %q", shape, row.ObjectKey, back.Coverage, back.Cells["coverage"])
			}
		}
	}
}
