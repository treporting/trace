//go:build unit

package model

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"

	model "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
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
// @implements TC_53@1.4.1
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
// @implements TC_54@1.4.1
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

// the requirements of every release of generated data, each once
func requirementsOf(data *model.SyntheticDataModel) []*model.EdgedbRequirement {

	var requirements []*model.EdgedbRequirement
	seen := map[*model.EdgedbRequirement]bool{}
	var walk func(r *model.EdgedbRequirement)
	walk = func(r *model.EdgedbRequirement) {
		if seen[r] {
			return
		}
		seen[r] = true
		requirements = append(requirements, r)
		for _, below := range r.ParentOf {
			walk(below)
		}
	}
	for o := range data.Organizations {
		for p := range data.Organizations[o].RProjects {
			for r := range data.Organizations[o].RProjects[p].Releases {
				for _, root := range data.Organizations[o].RProjects[p].Releases[r].Requirements {
					walk(root)
				}
			}
		}
	}
	return requirements
}

// fromSqlite writes data into a sqlite file of the test and answers from it
// until the test ends
func fromSqlite(t *testing.T, data model.SyntheticDataModel) {
	t.Helper()

	store, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if _, err := store.Write(data); err != nil {
		t.Fatal(err)
	}
	was := model.Data
	model.Data = sqlstore.Source{Store: store, Name: "sqlite"}
	t.Cleanup(func() { model.Data = was })
}

// the function, feature and priority answered at a level hold the three
// one object carries
func answeredAt(t *testing.T, scope model.FilterTrace, carried model.Carried) {
	t.Helper()

	for _, list := range []struct {
		name, want string
		get        func(model.FilterTrace) ([]string, error)
	}{
		{"functions", carried.Function, GetFunctions},
		{"features", carried.Feature, GetFeatures},
		{"priorities", carried.Priority, GetPriorities},
	} {
		got, err := list.get(scope)
		if err != nil {
			t.Fatalf("%s: %v", list.name, err)
		}
		if !slices.Contains(got, list.want) {
			t.Errorf("the %s at %s are %v, without %q", list.name, scope.Level, got, list.want)
		}
	}
}

// a test procedure that carries out a test case of a requirement of the
// scope and is tested by no requirement itself: its function, feature and
// priority are answered at its level
//
//	Every procedure the generator writes is tested by its requirement as
//	well, so one is taken off every requirement, and given a function,
//	feature and priority no other object carries. Over sqlite, whose read
//	hangs a procedure on the requirements of its test cases.
//
// @implements TC_230@1.2.1
func Test_AProcedureOnlyItsTestCaseHangsOnIsAnsweredAtItsLevel(t *testing.T) {

	freshData(t, "tiny")
	generated := model.SyntheticData
	scope := tinyFilter()

	var procedure *model.EdgedbTest
	for _, r := range requirementsOf(&generated) {
		if r.Release != scope.Release || procedure != nil {
			continue
		}
		for _, testcase := range r.TestedBy {
			for _, tp := range testcase.ImplementedBy {
				if procedure == nil && tp.Library == scope.Library {
					procedure = tp
				}
			}
		}
	}
	if procedure == nil {
		t.Fatalf("no test procedure in %s carries out a test case of a requirement", scope.Library)
	}
	taken := 0
	for _, r := range requirementsOf(&generated) {
		kept := r.TestedBy[:0:0]
		for _, test := range r.TestedBy {
			if test == procedure {
				taken++
				continue
			}
			kept = append(kept, test)
		}
		r.TestedBy = kept
	}
	if taken == 0 {
		t.Fatalf("%s is tested by no requirement already - the test changes nothing", procedure.ObjectKey)
	}
	procedure.MFunction, procedure.MFeature, procedure.MPriority =
		"function-of-the-procedure", "feature-of-the-procedure", "priority-of-the-procedure"

	fromSqlite(t, generated)
	scope.Level = scope.Header.KeyOf(procedure.Level)
	answeredAt(t, scope, model.Carried{Function: procedure.MFunction, Feature: procedure.MFeature,
		Priority: procedure.MPriority})
}

// object code built from source code that implements a requirement of the
// scope: its function, feature and priority are answered at its level
//
//	The generator writes no object code, so a piece is built from a piece of
//	source code of the scope, with a function, feature and priority no other
//	object carries. Over sqlite, whose read hangs object code on the
//	requirements of its source code.
//
// @implements TC_231@1.2.1
func Test_ObjectCodeIsAnsweredAtItsLevel(t *testing.T) {

	freshData(t, "tiny")
	generated := model.SyntheticData
	scope := tinyFilter()

	var source *model.EdgedbCode
	for _, code := range generated.Codes {
		if source == nil && code.Level == "sc1" && code.Release == scope.Release &&
			code.Library == scope.Library && len(code.Implements) > 0 {
			source = code
		}
	}
	if source == nil {
		t.Fatalf("no source code in %s implements a requirement", scope.Library)
	}
	object := *source
	object.Level, object.ModuleID = "oc1", "object-of-"+source.ModuleID
	object.MFunction, object.MFeature, object.MPriority =
		"function-of-the-object-code", "feature-of-the-object-code", "priority-of-the-object-code"
	object.Implements, object.BuiltInto = nil, nil
	object.BuiltFrom = []*model.EdgedbCode{source}
	generated.Codes = append(generated.Codes, &object)

	fromSqlite(t, generated)
	scope.Level = "oc1"
	answeredAt(t, scope, model.Carried{Function: object.MFunction, Feature: object.MFeature,
		Priority: object.MPriority})
}
