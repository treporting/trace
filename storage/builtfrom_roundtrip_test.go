//go:build integration && roundtrip

package storage

import (
	"testing"
)

// Object code built from its source code, through gel: written with its link
// to the source code and none to the requirement, read back with builtFrom
// and builtInto, and under the requirement of its source code as the read
// derives it.
//
//	go test -tags integration,roundtrip ./storage/ -run Test_BuiltFrom_Gel -v \
//	  -gel-options <instance.json> -gel-branch <branch>
//
// It empties the requirements and the code of the branch first.
//
// @implements TC_60@2.1.1
func Test_BuiltFrom_Gel(t *testing.T) {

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
	if _, err := s.DeleteRequirement(""); err != nil {
		t.Fatal(err)
	}

	scope := ReadScope{Organization: "o388", Projects: []string{"p388"}, Release: "R1", Library: "R1.0"}
	requirement := &EdgedbRequirement{Organization: "o388", Project: "p388", Release: "R1", Library: "R1.0",
		Level: "r7", ModuleID: "m", ObjectID: 1, ObjectKey: "SD_1", Version: "1.1.1", MStatus: "approved"}
	if err := s.WriteRequirement(requirement); err != nil {
		t.Fatal(err)
	}
	piece := func(level, module string) *EdgedbCode {
		return &EdgedbCode{Organization: "o388", Project: "p388", Release: "R1", Library: "R1.0",
			Level: level, ModuleID: module, ObjectID: 1, ObjectKey: "a.go@F", Version: "1.1.1", MStatus: "new"}
	}
	source, inOne, inTwo := piece("sc1", "a.go"), piece("oc1", "one"), piece("oc1", "two")
	source.Coverage = "called; 7/15"
	if err := s.WriteCodeBatch([]*EdgedbCode{source, inOne, inTwo}); err != nil {
		t.Fatal(err)
	}
	if err := s.InsertLinkRequirementCode(*requirement, *source); err != nil {
		t.Fatal(err)
	}
	for _, object := range []*EdgedbCode{inOne, inTwo} {
		if err := s.InsertLinkObjectCodeSourceCode(*object, *source); err != nil {
			t.Fatal(err)
		}
	}

	//	what is stored: no implements of the object code
	var implementing int64
	if err := s.client.QuerySingle(s.ctx,
		"select count((select Code filter .organization = 'o388' and .level = 'oc1' and exists .implements))",
		&implementing); err != nil {
		t.Fatal(err)
	}
	if implementing != 0 {
		t.Errorf("%d pieces of object code are stored implementing a requirement, want none", implementing)
	}

	data, err := s.ReadScoped(scope)
	if err != nil {
		t.Fatal(err)
	}
	var read *EdgedbRequirement
	for _, r := range data.Requirements {
		if r.ObjectKey == "SD_1" {
			read = r
		}
	}
	if read == nil {
		t.Fatal("SD_1 is not read back")
	}
	byModule := map[string]*EdgedbCode{}
	for _, code := range data.Codes {
		byModule[code.ModuleID] = code
	}
	sc, one, two := byModule["a.go"], byModule["one"], byModule["two"]
	if sc == nil || one == nil || two == nil {
		t.Fatalf("the code read back is %d pieces, want the source code and two pieces of object code",
			len(data.Codes))
	}
	if sc.Coverage != "called; 7/15" || one.Coverage != "" {
		t.Errorf("the coverage is %q on the source code and %q on the object code, want called; 7/15 and none",
			sc.Coverage, one.Coverage)
	}
	for _, object := range []*EdgedbCode{one, two} {
		if len(object.BuiltFrom) != 1 || object.BuiltFrom[0] != sc {
			t.Errorf("the object code in %s is built from %d pieces, want the source code", object.ModuleID,
				len(object.BuiltFrom))
		}
		if len(object.Implements) != 1 || object.Implements[0] != read {
			t.Errorf("the object code in %s implements %d requirements, want SD_1 through its source code",
				object.ModuleID, len(object.Implements))
		}
	}
	if len(sc.BuiltInto) != 2 {
		t.Errorf("the source code has %d pieces of object code built from it, want 2", len(sc.BuiltInto))
	}
	if len(read.ImplementedBy) != 3 {
		t.Errorf("SD_1 is implemented by %d pieces of code, want the source code and its two pieces of object code",
			len(read.ImplementedBy))
	}

	if _, err := s.DeleteCode(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteRequirement(""); err != nil {
		t.Fatal(err)
	}
}
