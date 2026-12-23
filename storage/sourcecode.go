package storage

// ThroughSourceCode gives object code the requirements of the source code it
// is built from, and those requirements the object code.
//
//	Object code is built from source code and implements nothing itself: the
//	storage keeps its builtFrom and no implements (attributes.md 25.1.1). The
//	readers walk a requirement's implementedBy for the code under it - the
//	trace, the maturity, the states - so the read follows builtFrom once, here,
//	and the readers stay as they are, the way ThroughProcedures carries a
//	procedure to the requirements of its cases. Decided 2026-12-22.
//
//	Each added once. Called after the links are stitched, both implements of
//	the source code and builtFrom of the object code; a no-op where no object
//	code is read.
//
// @implements SR_20@3.1.1
func ThroughSourceCode(codes []*EdgedbCode) {

	for _, object := range codes {
		for _, source := range object.BuiltFrom {
			for _, requirement := range source.Implements {
				if !containsCode(requirement.ImplementedBy, object) {
					requirement.ImplementedBy = append(requirement.ImplementedBy, object)
					sortCodes(requirement.ImplementedBy)
				}
				if !containsRequirement(object.Implements, requirement) {
					object.Implements = append(object.Implements, requirement)
				}
			}
		}
	}
}

func containsCode(codes []*EdgedbCode, code *EdgedbCode) bool {
	for _, c := range codes {
		if c == code {
			return true
		}
	}
	return false
}

func containsRequirement(requirements []*EdgedbRequirement, requirement *EdgedbRequirement) bool {
	for _, r := range requirements {
		if r == requirement {
			return true
		}
	}
	return false
}
