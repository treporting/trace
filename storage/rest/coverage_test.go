//go:build unit

package rest_test

import (
	"testing"

	storage "github.com/treporting/trace/storage"
)

// A function the tests call with 7 of its 15 statements run, and one without
// coverage, found in the storage of each mode: the first is handed with
// called, 15 and 7, the second with none, the same in every mode; gel is
// Test_CoverageAsNumbers_Gel of the storage.
//
// @implements TC_77@1.1.1
func Test_WriteCodeBatch_TheCoverageAsNumbers(t *testing.T) {

	for mode, store := range modes(t) {
		t.Run(mode, func(t *testing.T) {
			piece := func(key string) *storage.EdgedbCode {
				return &storage.EdgedbCode{Organization: "o", Project: "lp", Release: "R1", Library: "L1",
					Level: "sc1", ModuleID: "a.go", ObjectID: 1, ObjectKey: key, Version: "1.1.1", MStatus: "new"}
			}
			measured, none := piece("a.go@Measured"), piece("a.go@None")
			measured.Coverage, measured.CoverageCalled, measured.CoverageStatements, measured.CoverageStatementsRun = "called; 7/15", true, 15, 7
			if err := store.WriteCodeBatch([]*storage.EdgedbCode{measured, none}); err != nil {
				t.Fatal(err)
			}

			var found []storage.EdgedbCode
			if err := store.Find("code", storage.Narrowing{Organization: "o", Projects: []string{"lp"}}, &found); err != nil {
				t.Fatal(err)
			}
			byKey := map[string]storage.EdgedbCode{}
			for _, code := range found {
				byKey[code.ObjectKey] = code
			}
			if len(byKey) != 2 {
				t.Fatalf("%d pieces of code found, want 2: %v", len(byKey), byKey)
			}
			if got := byKey["a.go@Measured"]; got.Coverage != "called; 7/15" || !got.CoverageCalled || got.CoverageStatements != 15 || got.CoverageStatementsRun != 7 {
				t.Errorf("the measured function is handed with %q, called %v, %d statements, %d run; want called; 7/15, true, 15, 7",
					got.Coverage, got.CoverageCalled, got.CoverageStatements, got.CoverageStatementsRun)
			}
			if got := byKey["a.go@None"]; got.Coverage != "" || got.CoverageCalled || got.CoverageStatements != 0 || got.CoverageStatementsRun != 0 {
				t.Errorf("the function without coverage is handed with %q, called %v, %d statements, %d run; want none",
					got.Coverage, got.CoverageCalled, got.CoverageStatements, got.CoverageStatementsRun)
			}
		})
	}
}
