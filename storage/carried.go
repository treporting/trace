package storage

//
// What the lists of the filters function, feature and priority are made of.
//
//	The values of the objects of one level, and nothing else of them: no link,
//	no text, no tree. The lists read the whole tree of the release and library
//	until 2026-12-28 and kept one field of it - 3.4 s per list on large.
//

import (
	"fmt"
	"strings"
)

// Carried is what an object carries that a filter list offers: its function,
// its feature and its priority, as stored.
type Carried struct {
	Function, Feature, Priority string
}

// carriedSet collects each Carried once, in the order it is met.
type carriedSet struct {
	seen map[Carried]bool
	list []Carried
}

func (set *carriedSet) add(one Carried) {

	if set.seen == nil {
		set.seen = map[Carried]bool{}
	}
	if !set.seen[one] {
		set.seen[one] = true
		set.list = append(set.list, one)
	}
}

// carriedOfRequirement is what a requirement carries.
func carriedOfRequirement(r *EdgedbRequirement) Carried {
	return Carried{r.MFunction, r.MFeature, r.MPriority}
}

// memoryRelease is the release of the tree in memory that a scope names, or
// nil, found as Memory.Tree finds it.
func memoryRelease(scope FilterTrace) *Release {

	for o := range SyntheticData.Organizations {
		if SyntheticData.Organizations[o].Name != scope.Organization {
			continue
		}
		for p := range SyntheticData.Organizations[o].RProjects {
			if SyntheticData.Organizations[o].RProjects[p].Name != scope.RProject {
				continue
			}
			for r := range SyntheticData.Organizations[o].RProjects[p].Releases {
				release := &SyntheticData.Organizations[o].RProjects[p].Releases[r]
				if release.Name == scope.Release {
					return release
				}
			}
		}
	}
	return nil
}

// Carried is what the objects Tree holds carry, read off the tree in memory
// without the copy Tree makes.
//
//	The same objects, by the same rule: cloneTree drops a requirement and what
//	hangs under it where it belongs to another library, and a test case where
//	wantTestcase says no; the code it leaves as it is. A cycle, which Tree
//	answers with an error, is walked once here.
//
// @implements SR_45@1.2.1
func (Memory) Carried(scope FilterTrace, levels []string, of ReadTypes) ([]Carried, error) {

	release := memoryRelease(scope)
	if release == nil {
		return nil, nil
	}
	want := &cloner{libraries: scope.LibrariesOf()}
	var set carriedSet

	if len(levels) == 0 {
		for _, root := range release.Requirements {
			if want.wantRequirement(root) {
				set.add(carriedOfRequirement(root))
			}
		}
		return set.list, nil
	}

	at := map[string]bool{}
	for _, level := range levels {
		at[level] = true
	}
	seen := map[*EdgedbRequirement]bool{}
	var walk func(r *EdgedbRequirement)
	walk = func(r *EdgedbRequirement) {
		if seen[r] {
			return
		}
		seen[r] = true

		if of.has(TypeRequirement) && at[r.Level] {
			set.add(carriedOfRequirement(r))
		}
		if of.has(TypeTestcase) {
			for _, tc := range r.TestedBy {
				if want.wantTestcase(tc) && at[tc.Level] {
					set.add(Carried{tc.MFunction, tc.MFeature, tc.MPriority})
				}
			}
		}
		if of.has(TypeCode) {
			for _, code := range r.ImplementedBy {
				if at[code.Level] {
					set.add(Carried{code.MFunction, code.MFeature, code.MPriority})
				}
			}
		}
		for _, below := range r.ParentOf {
			if want.wantRequirement(below) {
				walk(below)
			}
		}
	}
	for _, root := range release.Requirements {
		if want.wantRequirement(root) {
			walk(root)
		}
	}
	return set.list, nil
}

// Carried is what the objects Tree holds carry, read without the tree.
//
// @implements SR_45@1.2.1
func (b Branch) Carried(scope FilterTrace, levels []string, of ReadTypes) ([]Carried, error) {

	if b.storage == nil || b.storage.client == nil {
		return nil, &ReadError{
			Err: fmt.Errorf("no connection; call InitDatabases first")}
	}
	read, err := b.readScopeOf(scope)
	if err != nil {
		return nil, err
	}
	read.Release = scope.Release
	read.Library = scope.Library
	read.Libraries = scope.Libraries

	carried, err := b.storage.ReadCarried(read, levels, of)
	if err != nil {
		return nil, &ReadError{Err: err}
	}
	return carried, nil
}

// ReadCarried is the function, feature and priority of the objects of some
// levels in one scope, each combination once - one query, and no link table
// read.
//
//	The objects Branch.Tree hands over, chosen by the same filters
//	readScoped sends:
//
//	    no level      the roots of the scope, by is_root, as ReadRoots
//	    requirement   the requirements of the scope at the level
//	    test          the tests of the scope a requirement of it is tested by,
//	                  and the procedures of the scope that carry one of those
//	                  out - ThroughProcedures
//	    code          the code of the scope a requirement of it is implemented
//	                  by, and the object code of the scope built from one of
//	                  those - ThroughSourceCode
//
//	Nothing for another type: the walk over the tree reaches neither a
//	result nor a hazard nor a clause.
func (s *Storage) ReadCarried(scope ReadScope, levels []string, of ReadTypes) ([]Carried, error) {

	if s.client == nil {
		return nil, fmt.Errorf("no connection; call InitDatabases first")
	}

	whereRequirement := scope.where(TypeRequirement)
	var objects string
	switch {
	case len(levels) == 0:
		objects = "select Requirement" + andFilter(whereRequirement, ".is_root")
	case of.has(TypeRequirement):
		objects = "select Requirement" + andFilter(whereRequirement, levelIn(levels))
	case of.has(TypeTestcase):
		objects = "with R := (select Requirement" + whereRequirement + "),\n" +
			"  C := (select R.testedBy" + scope.where(TypeTestcase) + "),\n" +
			"  P := (select C[is Testcase].<implements[is Testprocedure]" + scope.where(TypeTestcase) + ")\n" +
			"select (C union P) filter " + levelIn(levels)
	case of.has(TypeCode):
		objects = "with R := (select Requirement" + whereRequirement + "),\n" +
			"  D := (select R.implementedBy" + scope.where(TypeCode) + "),\n" +
			"  O := (select D.<builtFrom[is Code]" + scope.where(TypeCode) + ")\n" +
			"select (D union O) filter " + levelIn(levels)
	default:
		return nil, nil
	}

	var rows []struct {
		Function string `gel:"function"`
		Feature  string `gel:"feature"`
		Priority string `gel:"priority"`
	}
	query := "select distinct (for o in (" + objects + ") union " +
		"(function := o.mfunction, feature := o.mfeature, priority := o.mpriority))"
	if err := s.client.Query(s.ctx, query, &rows); err != nil {
		return nil, fmt.Errorf("reading what the objects carry: %w", err)
	}

	carried := make([]Carried, 0, len(rows))
	for _, row := range rows {
		carried = append(carried, Carried{row.Function, row.Feature, row.Priority})
	}
	return carried, nil
}

// andFilter is a filter where with one more condition.
func andFilter(where, condition string) string {

	if where == "" {
		return " filter " + condition
	}
	return where + " and " + condition
}

// levelIn is the condition that the level is one of these.
func levelIn(levels []string) string {

	quotedLevels := make([]string, 0, len(levels))
	for _, level := range levels {
		quotedLevels = append(quotedLevels, quoted(level))
	}
	return ".level in {" + strings.Join(quotedLevels, ", ") + "}"
}
