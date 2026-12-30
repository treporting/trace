//go:build unit

package model

import (
	"testing"

	model "github.com/treporting/trace/storage"
)

// A requirement of the feature implemented by a source code that an object
// code is built from: the tree answers the source code below the requirement
// and the object code below the source code, each with its state.
//
//	As the read hands them: the object code under the requirement beside its
//	source code, built from it - see storage ThroughSourceCode. A second
//	source code with nothing built from it stands below the requirement alone.
//
// @implements TC_238@1.1.1
func Test_FeatureTreeAnswer_ObjectCodeBelowItsSourceCode(t *testing.T) {

	source := &model.EdgedbCode{ObjectKey: "SC-1", Level: "SC", MStatus: "changed"}
	alone := &model.EdgedbCode{ObjectKey: "SC-2", Level: "SC", MStatus: "unchanged"}
	object := &model.EdgedbCode{ObjectKey: "OC-1", Level: "OC", MStatus: "new", BuiltFrom: []*model.EdgedbCode{source}}
	source.BuiltInto = []*model.EdgedbCode{object}
	sr := &model.EdgedbRequirement{ObjectKey: "SR-1", Level: "SWE.1", MStatus: "approved",
		ImplementedBy: []*model.EdgedbCode{object, source, alone}}
	root := &model.EdgedbRequirement{ObjectKey: "feature-1", Level: "feature",
		ParentOf: []*model.EdgedbRequirement{sr}}

	answer, err := FeatureTreeAnswer(root)
	if err != nil {
		t.Fatal(err)
	}

	children, _ := answer["parentOf"].([]any)
	if len(children) != 1 {
		t.Fatalf("the root answers %d requirements, want SR-1: %v", len(children), answer)
	}
	requirement := children[0].(map[string]any)
	if requirement["object_key"] != "SR-1" || requirement["mstatus"] != "approved" {
		t.Errorf("the requirement is answered as %v", requirement)
	}

	codes, _ := requirement["implementedBy"].([]any)
	below := map[string]map[string]any{}
	for _, code := range codes {
		one := code.(map[string]any)
		below[one["object_key"].(string)] = one
	}
	if len(below) != 2 || below["SC-1"] == nil || below["SC-2"] == nil {
		t.Fatalf("below SR-1 %v, want the source code SC-1 and SC-2 alone", codes)
	}
	if below["SC-1"]["mstatus"] != "changed" || below["SC-2"]["mstatus"] != "unchanged" {
		t.Errorf("the source code without its state: %v", codes)
	}

	built, _ := below["SC-1"]["builtInto"].([]any)
	if len(built) != 1 {
		t.Fatalf("below SC-1 %v, want the object code OC-1", below["SC-1"]["builtInto"])
	}
	if oc := built[0].(map[string]any); oc["object_key"] != "OC-1" || oc["mstatus"] != "new" {
		t.Errorf("below SC-1 %v, want OC-1, new", oc)
	}
	if _, there := below["SC-2"]["builtInto"]; there {
		t.Errorf("SC-2, which nothing is built from, answers builtInto: %v", below["SC-2"])
	}
}
