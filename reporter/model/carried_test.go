//go:build unit

package model

import (
	"strings"
	"testing"

	model "github.com/treporting/trace/storage"
)

// the trace of a release of small that has test results, from SYS.1 down
func carriedTrace(t *testing.T) []*model.EdgedbRequirement {
	t.Helper()

	readOnlyData(t, "small")
	scope := tinyFilter()
	scope.Level = "r1"
	scope.Release = "release-1.1.3"
	scope.Library = "*"
	roots, err := GetRequirements(scope)
	if err != nil {
		t.Fatalf("GetRequirements: %v", err)
	}
	if len(roots) == 0 {
		t.Fatal("nothing answered")
	}
	return roots
}

// a requirement that carries no function, feature or priority, below one that
// does: it is answered with those of its parent
//
//	The data carry them down, so a requirement with one parent is answered
//	with its parent's three, mapped as they are. One with several parents
//	carries those of each and is left out here.
//
// @implements TC_53@1.3.1
func Test_ARequirementIsAnsweredWithWhatItsParentCarries(t *testing.T) {

	roots := carriedTrace(t)

	parents := map[string]map[string]bool{}
	var count func(r *model.EdgedbRequirement)
	count = func(r *model.EdgedbRequirement) {
		for _, below := range r.ParentOf {
			id := model.RequirementIdentity(below)
			if parents[id] == nil {
				parents[id] = map[string]bool{}
			}
			parents[id][model.RequirementIdentity(r)] = true
			count(below)
		}
	}
	for _, r := range roots {
		count(r)
	}

	compared := 0
	var walk func(r *model.EdgedbRequirement)
	walk = func(r *model.EdgedbRequirement) {
		for _, below := range r.ParentOf {
			if len(parents[model.RequirementIdentity(below)]) == 1 && r.MFeature != "" {
				compared++
				for _, field := range []struct{ name, parent, child string }{
					{"function", r.MFunction, below.MFunction},
					{"feature", r.MFeature, below.MFeature},
					{"priority", r.MPriority, below.MPriority},
				} {
					//	the generator writes a capital into a few on purpose -
					//	see synthetic_faults.go - and the value stays the one
					if !strings.EqualFold(field.child, field.parent) {
						t.Errorf("%s below %s is answered with the %s %q, its parent carries %q",
							below.ObjectKey, r.ObjectKey, field.name, field.child, field.parent)
					}
				}
			}
			walk(below)
		}
	}
	for _, r := range roots {
		walk(r)
	}
	if compared == 0 {
		t.Fatal("no requirement with one parent that carries a feature - the rest would pass on nothing")
	}
}

// a test result two levels below a requirement with a feature: it is
// answered with that feature
//
//	The requirement, its test case, and the result of that.
//
// @implements TC_54@1.3.1
func Test_ATestResultIsAnsweredWithTheFeatureOfItsRequirement(t *testing.T) {

	roots := carriedTrace(t)

	compared := 0
	var walk func(r *model.EdgedbRequirement)
	walk = func(r *model.EdgedbRequirement) {
		if r.MFeature != "" {
			carried := map[string]bool{}
			for _, testcase := range r.TestedBy {
				for _, result := range testcase.ResultOf {
					compared++
					for k := range carried {
						delete(carried, k)
					}
					for _, feature := range model.ListOf(result.MFeature) {
						carried[feature] = true
					}
					for _, feature := range model.ListOf(r.MFeature) {
						if !carried[feature] {
							t.Errorf("a result of %s is answered with %q, the requirement carries %q",
								r.ObjectKey, result.MFeature, feature)
						}
					}
				}
			}
		}
		for _, below := range r.ParentOf {
			walk(below)
		}
	}
	for _, r := range roots {
		walk(r)
	}
	if compared == 0 {
		t.Fatal("no test result below a requirement with a feature - the rest would pass on nothing")
	}
}
