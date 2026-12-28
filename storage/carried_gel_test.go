//go:build integration && roundtrip

package storage_test

import (
	"testing"

	"github.com/treporting/trace/generator"
	"github.com/treporting/trace/storage"
)

// the lists of the filters function, feature and priority read narrow from
// a gel branch are the ones its tree holds, and follow the two links the read
// adds to the tree
//
//	It empties the branch it is given and writes tiny into it, changed as
//	reachedOnlyThroughTheRead changes it - see Test_RoundTrip for how to run
//	it, on a branch of its own:
//
//	  go test -tags integration,roundtrip ./storage/ -run Test_CarriedIsWhatTheTreeHolds_Gel \
//	    -gel-options options.json -gel-branch carried
func Test_CarriedIsWhatTheTreeHolds_Gel(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	gel := storage.New(false)
	if err := gel.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}
	for _, remove := range []func() (int, error){
		func() (int, error) { return gel.DeleteRequirement("") },
		func() (int, error) { return gel.DeleteTestcase("") },
		func() (int, error) { return gel.DeleteTestprocedure("") },
		func() (int, error) { return gel.DeleteTestresult("") },
		func() (int, error) { return gel.DeleteCode() },
		func() (int, error) { return gel.DeleteArtifact() },
		func() (int, error) { return gel.DeleteBaseline() },
		func() (int, error) { return gel.DeleteComponent() },
		func() (int, error) { return gel.DeleteSystem() },
		func() (int, error) { return gel.DeleteProject() },
		func() (int, error) { return gel.DeleteHeader() },
	} {
		if _, err := remove(); err != nil {
			t.Fatalf("emptying the branch: %v", err)
		}
	}

	var written storage.SyntheticDataModel
	generator.CreateSyntheticData("tiny", &written)
	procedures, objects := reachedOnlyThroughTheRead(t, &written)

	//	writeAll writes the tests it finds on the requirements, which the
	//	procedures are no longer, and no code
	writeAll(t, gel, &written)
	if err := gel.WriteTestcaseBatch(procedures); err != nil {
		t.Fatalf("WriteTestcaseBatch: %v", err)
	}
	for _, procedure := range procedures {
		for _, testcase := range procedure.Implements {
			if err := gel.InsertLinkTestprocedureTestcase(*procedure, *testcase); err != nil {
				t.Fatalf("InsertLinkTestprocedureTestcase: %v", err)
			}
		}
	}
	if err := gel.WriteCodeBatch(written.Codes); err != nil {
		t.Fatalf("WriteCodeBatch: %v", err)
	}
	for _, requirement := range written.Requirements {
		for _, code := range requirement.ImplementedBy {
			if err := gel.InsertLinkRequirementCode(*requirement, *code); err != nil {
				t.Fatalf("InsertLinkRequirementCode: %v", err)
			}
		}
	}
	for _, object := range objects {
		if err := gel.InsertLinkObjectCodeSourceCode(*object, *object.BuiltFrom[0]); err != nil {
			t.Fatalf("InsertLinkObjectCodeSourceCode: %v", err)
		}
	}

	source := storage.NewBranch(gel)

	//	the tree reaches both, or the comparison holds nothing about them
	scope := carriedScopes(t, source)[0]
	for _, key := range []string{"r5tp", "oc1"} {
		if len(carriedByTheTree(t, source, scope, key)) == 0 {
			t.Fatalf("the tree of %s holds nothing at %s", scope.Library, key)
		}
	}
	sameAsTheTree(t, "gel", source)
}
