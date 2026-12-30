//go:build unit

package model

import (
	"slices"
	"strings"
	"testing"

	model "github.com/treporting/trace/storage"
)

// Function and feature are set on each level of its own, so the select of
// the requirements, tests and code tabs offers the entries of the level
// shown, and the feature tab, which sends no level, those of the roots.
// Decided 2026-11-12.
//
//	One object of each kind is given an entry no other object carries: a
//	function on one SWE.1 requirement, a feature on one SWE.6 testcase, a
//	function on one function of the code. Each must be offered at its own
//	level and nowhere else - not at the roots, and not at another level.
func Test_EntriesOfScope_OffersTheLevelShown(t *testing.T) {

	freshData(t, "tiny")
	scope := tinyFilter()

	roots, err := model.Data.Tree(scope)
	if err != nil {
		t.Fatalf("Tree: %v", err)
	}

	//	one of each kind in this scope, found in the tree the lists read
	var requirement *model.EdgedbRequirement
	var testcase *model.EdgedbTest
	var code *model.EdgedbCode
	var walk func(r *model.EdgedbRequirement)
	walk = func(r *model.EdgedbRequirement) {
		if requirement == nil && scope.Header.KeyOf(r.Level) == "r5" {
			requirement = r
		}
		for _, tc := range r.TestedBy {
			if testcase == nil && scope.Header.KeyOf(tc.Level) == "r5tc" {
				testcase = tc
			}
		}
		for _, c := range r.ImplementedBy {
			if code == nil && scope.Header.KeyOf(c.Level) == "sc1" {
				code = c
			}
		}
		for _, below := range r.ParentOf {
			walk(below)
		}
	}
	for _, root := range roots {
		walk(root)
	}
	if requirement == nil || testcase == nil || code == nil {
		t.Fatalf("tiny holds an r5 (%v), an r5tc (%v) and an sc1 (%v) in %s/%s",
			requirement != nil, testcase != nil, code != nil, scope.Release, scope.Library)
	}

	//	set on the generated objects, which Tree copies on every call
	for _, r := range model.SyntheticData.Requirements {
		if r.ObjectKey == requirement.ObjectKey && r.Release == requirement.Release {
			r.MFunction = "function-of-swe1"
		}
	}
	//	the testcases as the requirements hold them, which is what Tree
	//	copies - not SyntheticData.Testcases
	for _, r := range model.SyntheticData.Requirements {
		for _, tc := range r.TestedBy {
			if tc.ObjectKey == testcase.ObjectKey && tc.Release == testcase.Release {
				tc.MFeature = "feature-of-swe6"
			}
		}
	}
	for _, c := range model.SyntheticData.Codes {
		if c.ObjectKey == code.ObjectKey && c.Release == code.Release {
			c.MFunction = "function-of-code"
		}
	}

	for _, wanted := range []struct {
		level   string
		lists   func(model.FilterTrace) ([]string, error)
		entry   string
		offered bool
	}{
		{"", GetFunctions, "function-of-swe1", false},
		{"r1", GetFunctions, "function-of-swe1", false},
		{"r5", GetFunctions, "function-of-swe1", true},
		{"", GetFeatures, "feature-of-swe6", false},
		{"r5", GetFeatures, "feature-of-swe6", false},
		{"r5tc", GetFeatures, "feature-of-swe6", true},
		{"r5", GetFunctions, "function-of-code", false},
		{"sc1", GetFunctions, "function-of-code", true},
	} {
		asked := scope
		asked.Level = wanted.level
		entries, err := wanted.lists(asked)
		if err != nil {
			t.Fatalf("level %q: %v", wanted.level, err)
		}
		if slices.Contains(entries, wanted.entry) != wanted.offered {
			t.Errorf("level %q offers %s: %v, want %v", wanted.level, wanted.entry,
				!wanted.offered, wanted.offered)
		}
	}
}

// The priorities a select offers are the ones the objects of the scope carry,
// each once, and no other - since 2026-12-09. The viewer offered a
// fixed high, medium and low of its own until then.
//
//	One r5 requirement is given a priority no other object carries: offered at
//	r5, not at the roots. And no EntryEmpty, which the priority filter does not
//	know as a choice.
func Test_GetPriorities_TheOnesTheObjectsCarry(t *testing.T) {

	freshData(t, "tiny")
	scope := tinyFilter()
	scope.Level = "r5"

	roots, err := model.Data.Tree(scope)
	if err != nil {
		t.Fatalf("Tree: %v", err)
	}

	//	what the r5 requirements carry, and one of them to mark
	carried := map[string]bool{}
	var marked *model.EdgedbRequirement
	var walk func(r *model.EdgedbRequirement)
	walk = func(r *model.EdgedbRequirement) {
		if scope.Header.KeyOf(r.Level) == "r5" {
			for _, p := range model.ListOf(r.MPriority) {
				carried[p] = true
			}
			if marked == nil {
				marked = r
			}
		}
		for _, below := range r.ParentOf {
			walk(below)
		}
	}
	for _, root := range roots {
		walk(root)
	}
	if marked == nil || len(carried) == 0 {
		t.Fatalf("tiny holds r5 requirements with a priority in %s/%s", scope.Release, scope.Library)
	}

	priorities, err := GetPriorities(scope)
	if err != nil {
		t.Fatalf("GetPriorities: %v", err)
	}
	//	by the name in lower case: high and High are one entry - see
	//	entriesOfScope - and the generated data spell one priority both ways
	offered := map[string]bool{}
	for _, p := range priorities {
		if offered[strings.ToLower(p)] {
			t.Errorf("%s offered twice: %v", p, priorities)
		}
		offered[strings.ToLower(p)] = true
		if !carried[p] {
			t.Errorf("%s offered, but no r5 requirement carries it", p)
		}
	}
	for p := range carried {
		if !offered[strings.ToLower(p)] {
			t.Errorf("%s carried, but not offered: %v", p, priorities)
		}
	}
	if offered[model.EntryEmpty] {
		t.Errorf("%s offered among the priorities", model.EntryEmpty)
	}

	//	a priority of one r5 requirement alone
	for _, r := range model.SyntheticData.Requirements {
		if r.ObjectKey == marked.ObjectKey && r.Release == marked.Release {
			r.MPriority = "priority-of-swe1"
		}
	}
	for _, wanted := range []struct {
		level   string
		offered bool
	}{
		{"", false},
		{"r1", false},
		{"r5", true},
	} {
		asked := scope
		asked.Level = wanted.level
		priorities, err := GetPriorities(asked)
		if err != nil {
			t.Fatalf("level %q: %v", wanted.level, err)
		}
		if slices.Contains(priorities, "priority-of-swe1") != wanted.offered {
			t.Errorf("level %q offers priority-of-swe1: %v, want %v", wanted.level,
				!wanted.offered, wanted.offered)
		}
	}
}
