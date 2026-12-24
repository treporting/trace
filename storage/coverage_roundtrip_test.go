//go:build integration && roundtrip

package storage

import (
	"testing"
)

// A function the tests call with 7 of its 15 statements run, and one without
// coverage, through gel: the first is found with called, 15 and 7, the second
// with none, as in the other modes (Test_WriteCodeBatch_TheCoverageAsNumbers
// of the rest storage).
//
//	go test -tags integration,roundtrip ./storage/ -run Test_CoverageAsNumbers_Gel -v \
//	  -gel-options <instance.json> -gel-branch <branch>
//
// It empties the code of the branch first.
//
// @implements TC_77@1.1.1
func Test_CoverageAsNumbers_Gel(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}
	s := New(false)
	if err := s.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteCode(); err != nil {
		t.Fatal(err)
	}

	piece := func(key string) *EdgedbCode {
		return &EdgedbCode{Organization: "o424", Project: "p424", Release: "R1", Library: "R1.0",
			Level: "sc1", ModuleID: "a.go", ObjectID: 1, ObjectKey: key, Version: "1.1.1", MStatus: "new"}
	}
	measured, none := piece("a.go@Measured"), piece("a.go@None")
	measured.Coverage, measured.Called, measured.Statements, measured.Run = "called; 7/15", true, 15, 7
	if err := s.WriteCodeBatch([]*EdgedbCode{measured, none}); err != nil {
		t.Fatal(err)
	}

	var found []EdgedbCode
	if err := s.Find("code", Narrowing{Organization: "o424", Projects: []string{"p424"}}, &found); err != nil {
		t.Fatal(err)
	}
	byKey := map[string]EdgedbCode{}
	for _, code := range found {
		byKey[code.ObjectKey] = code
	}
	if len(byKey) != 2 {
		t.Fatalf("%d pieces of code found, want 2", len(byKey))
	}
	if got := byKey["a.go@Measured"]; got.Coverage != "called; 7/15" || !got.Called || got.Statements != 15 || got.Run != 7 {
		t.Errorf("the measured function is found with %q, called %v, %d statements, %d run; want called; 7/15, true, 15, 7",
			got.Coverage, got.Called, got.Statements, got.Run)
	}
	if got := byKey["a.go@None"]; got.Coverage != "" || got.Called || got.Statements != 0 || got.Run != 0 {
		t.Errorf("the function without coverage is found with %q, called %v, %d statements, %d run; want none",
			got.Coverage, got.Called, got.Statements, got.Run)
	}
}
