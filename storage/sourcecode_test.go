//go:build unit

package storage

import (
	"slices"
	"testing"
)

// Object code reaches the requirements of the source code it is built from,
// once, however often it is read; the requirements gain it beside the source
// code, and object code built from nothing reaches none.
//
// @implements TC_60@2.1.1
func Test_ThroughSourceCode_ObjectCodeTakesTheRequirementsOfItsSourceCode(t *testing.T) {

	design := &EdgedbRequirement{ObjectKey: "SR_1"}
	source := &EdgedbCode{ObjectKey: "a.go@F", Level: "sc1", ObjectID: 1, Implements: []*EdgedbRequirement{design}}
	design.ImplementedBy = []*EdgedbCode{source}
	inOne := &EdgedbCode{ObjectKey: "a.go@F", Level: "oc1", ObjectID: 1, ModuleID: "one", BuiltFrom: []*EdgedbCode{source}}
	inTwo := &EdgedbCode{ObjectKey: "a.go@F", Level: "oc1", ObjectID: 1, ModuleID: "two", BuiltFrom: []*EdgedbCode{source}}
	source.BuiltInto = []*EdgedbCode{inOne, inTwo}
	alone := &EdgedbCode{ObjectKey: "b.go@G", Level: "oc1", ObjectID: 2}

	codes := []*EdgedbCode{source, inOne, inTwo, alone}
	ThroughSourceCode(codes)
	ThroughSourceCode(codes)

	if want := []*EdgedbCode{source, inOne, inTwo}; !slices.Equal(design.ImplementedBy, want) {
		t.Errorf("SR_1 is implemented by %d pieces of code, want the source code and its two pieces of object code",
			len(design.ImplementedBy))
	}
	for _, object := range []*EdgedbCode{inOne, inTwo} {
		if len(object.Implements) != 1 || object.Implements[0] != design {
			t.Errorf("the object code in %s implements %d requirements, want SR_1 once", object.ModuleID,
				len(object.Implements))
		}
	}
	if len(source.Implements) != 1 {
		t.Errorf("the source code implements %d requirements, want its own SR_1 alone", len(source.Implements))
	}
	if len(alone.Implements) != 0 {
		t.Errorf("object code built from nothing implements %d requirements, want none", len(alone.Implements))
	}
}
