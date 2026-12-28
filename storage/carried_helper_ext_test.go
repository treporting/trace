//go:build unit || (integration && roundtrip)

package storage_test

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// what the objects of one level carry, as the walk over Tree found it until
// 2026-12-28: the roots without a level, and with one every requirement,
// test and code of the tree whose level the head resolves to the key
func carriedByTheTree(t *testing.T, source storage.Source, scope storage.FilterTrace, key string) []string {
	t.Helper()

	roots, err := source.Tree(scope)
	if err != nil {
		t.Fatalf("Tree: %v", err)
	}
	found := map[storage.Carried]bool{}
	if key == "" {
		for _, root := range roots {
			found[storage.Carried{Function: root.MFunction, Feature: root.MFeature, Priority: root.MPriority}] = true
		}
		return sortedCarried(found)
	}

	head := storage.Head(storage.SyntheticHead())
	at := func(level string) bool { return head.KeyOf(level) == key }
	seen := map[*storage.EdgedbRequirement]bool{}
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if seen[r] {
			return
		}
		seen[r] = true
		if at(r.Level) {
			found[storage.Carried{Function: r.MFunction, Feature: r.MFeature, Priority: r.MPriority}] = true
		}
		for _, tc := range r.TestedBy {
			if at(tc.Level) {
				found[storage.Carried{Function: tc.MFunction, Feature: tc.MFeature, Priority: tc.MPriority}] = true
			}
		}
		for _, code := range r.ImplementedBy {
			if at(code.Level) {
				found[storage.Carried{Function: code.MFunction, Feature: code.MFeature, Priority: code.MPriority}] = true
			}
		}
		for _, below := range r.ParentOf {
			walk(below)
		}
	}
	for _, root := range roots {
		walk(root)
	}
	return sortedCarried(found)
}

// what the objects of one level carry, as Carried reads it
func carriedByTheRead(t *testing.T, source storage.Source, scope storage.FilterTrace, key string) []string {
	t.Helper()

	var levels []string
	of := storage.TypeNone
	if key != "" {
		levels = storage.Head(storage.SyntheticHead()).NamesOf(key)
		of = storage.TypesOfKey(key)
	}
	carried, err := source.Carried(scope, levels, of)
	if err != nil {
		t.Fatalf("Carried: %v", err)
	}
	found := map[storage.Carried]bool{}
	for _, one := range carried {
		if found[one] {
			t.Errorf("%s at %q: %v answered twice", scope.Library, key, one)
		}
		found[one] = true
	}
	return sortedCarried(found)
}

func sortedCarried(found map[storage.Carried]bool) []string {

	list := make([]string, 0, len(found))
	for one := range found {
		list = append(list, fmt.Sprintf("%q/%q/%q", one.Function, one.Feature, one.Priority))
	}
	sort.Strings(list)
	return list
}

// the scopes the comparison runs over: one library, a star over the
// libraries of a release, and no library
func carriedScopes(t *testing.T, source storage.Source) []storage.FilterTrace {
	t.Helper()

	scope := storage.FilterTrace{Organization: "organization-1", RProject: "rproject-1.1",
		Release: "release-1.1.1", LProject: "lproject-1.1.1"}
	whole, err := source.Tree(scope)
	if err != nil {
		t.Fatalf("Tree: %v", err)
	}
	var libraries []string
	newest := map[string]string{}
	var walk func(r *storage.EdgedbRequirement)
	seen := map[*storage.EdgedbRequirement]bool{}
	walk = func(r *storage.EdgedbRequirement) {
		if seen[r] {
			return
		}
		seen[r] = true
		for _, tc := range r.TestedBy {
			if tc.Library != "" && !slices.Contains(libraries, tc.Library) {
				libraries = append(libraries, tc.Library)
			}
			if tc.Library != "" && tc.Library > newest[tc.Project] {
				newest[tc.Project] = tc.Library
			}
		}
		for _, below := range r.ParentOf {
			walk(below)
		}
	}
	for _, root := range whole {
		walk(root)
	}
	sort.Strings(libraries)
	if len(libraries) < 2 {
		t.Fatalf("release-1.1.1 delivers %d libraries; a star over them compares nothing a library does not", len(libraries))
	}

	one, star := scope, scope
	one.Library = libraries[0]
	//	a star as the reporter resolves it, each lproject in one library of
	//	its own - here the last by name, which is not the one above
	star.Library, star.Libraries = "*", newest
	return []storage.FilterTrace{one, star, scope}
}

// the lists Carried reads are the ones the walk over Tree finds, for no level
// and for every key of the head, in every scope
func sameAsTheTree(t *testing.T, mode string, source storage.Source) {
	t.Helper()

	keys := []string{""}
	for _, column := range storage.SyntheticHead() {
		keys = append(keys, column.Key)
	}

	compared := map[storage.ReadTypes]int{}
	for _, scope := range carriedScopes(t, source) {
		for _, key := range keys {
			want := carriedByTheTree(t, source, scope, key)
			got := carriedByTheRead(t, source, scope, key)
			if strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("%s, library %q %v, level %q: Carried answers\n%s\nthe tree holds\n%s",
					mode, scope.Library, scope.Libraries, key, strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
			if len(want) > 0 {
				compared[storage.TypesOfKey(key)] += len(want)
			}
		}
	}

	//	the roots, the requirements, the tests and the code each compared
	//	on something, or the comparison says nothing about them
	for _, of := range []storage.ReadTypes{storage.TypeNone, storage.TypeRequirement, storage.TypeTestcase, storage.TypeCode} {
		if compared[of] == 0 {
			t.Errorf("%s: no object of type %v carries anything in these scopes, so nothing is compared", mode, of)
		}
	}
	t.Logf("%s: compared %v combinations by type", mode, compared)
}

// reachedOnlyThroughTheRead changes generated data so that a store reaches
// some of it only by the two links its read adds to the tree: a test
// procedure through the test case it carries out (ThroughProcedures), and
// object code through the source code it is built from (ThroughSourceCode).
//
//	The generated data reaches neither that way alone: every procedure hangs
//	on its requirement as well, and no object code is generated. So the
//	procedures are taken off the requirements, and each piece of source code
//	gets object code built from it, with a function of its own. It answers
//	both, for a store whose writer goes by the requirements' tests.
func reachedOnlyThroughTheRead(t *testing.T, data *storage.SyntheticDataModel) (procedures []*storage.EdgedbTest, objects []*storage.EdgedbCode) {
	t.Helper()

	var requirements []*storage.EdgedbRequirement
	seen := map[*storage.EdgedbRequirement]bool{}
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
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
	taken := map[*storage.EdgedbTest]bool{}
	for _, r := range requirements {
		var kept []*storage.EdgedbTest
		for _, test := range r.TestedBy {
			if storage.KindOfColumn(test.Level) != storage.LevelTestprocedure {
				kept = append(kept, test)
				continue
			}
			if !taken[test] {
				taken[test] = true
				procedures = append(procedures, test)
			}
		}
		r.TestedBy = kept
	}
	for _, source := range slices.Clone(data.Codes) {
		if source.Level != "sc1" || len(source.Implements) == 0 {
			continue
		}
		object := *source
		object.Level, object.ModuleID, object.MFunction = "oc1", "object-of-"+source.ModuleID, "function-of-object-code"
		object.Implements, object.BuiltInto = nil, nil
		object.BuiltFrom = []*storage.EdgedbCode{source}
		data.Codes = append(data.Codes, &object)
		objects = append(objects, &object)
	}
	if len(procedures) == 0 || len(objects) == 0 {
		t.Fatalf("%d procedures taken off, %d pieces of object code built - the change changes nothing",
			len(procedures), len(objects))
	}
	return procedures, objects
}
