package generator

import (
	"strings"

	"github.com/treporting/trace/storage"
)

// BuildFaults builds into a release the faults that sit on objects the trees
// already hold: a missing object, an unknown value, a spelling
// that differs and a key given twice.
//
//	After the hazards, which raise priorities and safety down the trees and
//	would otherwise write over a spelling, and before the code, which takes
//	the priority of the SWE.3 it implements and so carries the spelling on.
func (b *levelBuilder) BuildFaults(release *storage.Release) {
	spelled := b.buildSpellingThatDiffers(release)
	b.buildMissingObject(release, spelled)
	b.buildKeyGivenTwice(release)
	b.buildUnknownVerdict(release)
}

// buildUnknownVerdict has the first test result of the release write its
// verdict as unknown and map it to unknown.
//
//	Neither pass nor fail and not empty: a verdict the source does not give,
//	which a report has to answer as unknown rather than count as passed or
//	as zero. In every library it stands in, so it is one result throughout.
//	A release without results, the first of tiny, carries none.
//
// @implements SR_5@2.1.1
func (b *levelBuilder) buildUnknownVerdict(release *storage.Release) {
	if b.firstResult == "" {
		return
	}
	seen := map[*storage.EdgedbTestresult]bool{}
	visited := map[*storage.EdgedbRequirement]bool{}
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if r == nil || visited[r] {
			return
		}
		visited[r] = true
		for _, tc := range r.TestedBy {
			for _, tr := range tc.ResultOf {
				if seen[tr] || tr.ObjectText != b.firstResult {
					continue
				}
				seen[tr] = true
				tr.Status = "unknown"
				tr.MStatus = "unknown"
			}
		}
		for _, child := range r.ParentOf {
			walk(child)
		}
	}
	for _, r := range release.Requirements {
		walk(r)
	}
}

// buildMissingObject has one SYS.3 name in its source ids an object the data
// set does not hold.
//
//	The SYS.3 with the highest running number names the key its parent would
//	have with the id 0, e.g. R2:0: ids count from 1, so it reads like a real
//	link and is sure to name no object. Every other object leaves its source
//	ids empty, so whatever stands there is the fault.
//
//	Only below a SYS.2 that has a parent and is not the one spelled differently, so that
//	no object carries two faults: the highest SYS.3 of all hung below the
//	SYS.2 spelled differently in three of five releases of small and took its spelling,
//	and in the first release below a SYS.2 without a parent - trace#89.
//
// @implements SR_3@3.2.1
func (b *levelBuilder) buildMissingObject(release *storage.Release, spelled *storage.EdgedbRequirement) {
	sys2 := LevelByName()["SYS.2"].Key()
	sys3 := LevelByName()["SYS.3"].Key()

	//	the SYS.2 that hang below a SYS.1, the orphans being roots
	withParent := map[*storage.EdgedbRequirement]bool{}
	seen := map[*storage.EdgedbRequirement]bool{}
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true
		for _, child := range r.ParentOf {
			if child != nil && child.Level == sys2 {
				withParent[child] = true
			}
			walk(child)
		}
	}
	for _, r := range release.Requirements {
		walk(r)
	}

	var chosen, parent *storage.EdgedbRequirement
	for s := range withParent {
		if s == spelled {
			continue
		}
		for _, child := range s.ParentOf {
			if child != nil && child.Level == sys3 &&
				(chosen == nil || b.serialOfRequirement(child) > b.serialOfRequirement(chosen)) {
				chosen, parent = child, s
			}
		}
	}
	if chosen == nil {
		return
	}
	prefix, _, _ := strings.Cut(parent.ObjectKey, ":")
	chosen.SourceIDs = prefix + ":0"
}

// buildSpellingThatDiffers writes the priority of one SYS.2 and of everything
// below it with a capital first letter.
//
//	The SYS.2 with exactly one parent and the highest running number: one
//	parent, so that the highest priority a shared SYS.2 takes from its parents
//	does not meet it; the highest number, so that it is none of the
//	first objects of the level. Its parent keeps high, the SYS.2 writes High -
//	the same value in two spellings, which a report can name at that link and
//	a filter on high loses, with the tree below it. The value is known in its
//	other spelling, unlike the unknown verdict.
//
//	It answers the SYS.2 it chose, nil where there is none, for the missing object
//	to keep out of its tree.
//
// @implements SR_6@2.2.1
func (b *levelBuilder) buildSpellingThatDiffers(release *storage.Release) *storage.EdgedbRequirement {
	sys2 := LevelByName()["SYS.2"].Key()

	parents := map[*storage.EdgedbRequirement]int{}
	seen := map[*storage.EdgedbRequirement]bool{}
	var count func(r *storage.EdgedbRequirement)
	count = func(r *storage.EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true
		for _, child := range r.ParentOf {
			if child != nil && child.Level == sys2 {
				parents[child]++
			}
			count(child)
		}
	}
	for _, r := range release.Requirements {
		count(r)
	}

	var chosen *storage.EdgedbRequirement
	for r, n := range parents {
		if n != 1 || r.MPriority == "" {
			continue
		}
		if chosen == nil || b.serialOfRequirement(r) > b.serialOfRequirement(chosen) {
			chosen = r
		}
	}
	if chosen == nil {
		return nil
	}

	done := map[*storage.EdgedbRequirement]bool{}
	var spell func(r *storage.EdgedbRequirement)
	spell = func(r *storage.EdgedbRequirement) {
		if r == nil || done[r] {
			return
		}
		done[r] = true
		if r.MPriority != "" {
			r.MPriority = capitalized(r.MPriority)
			r.Priority = "Priority = " + r.MPriority
		}
		for _, tc := range r.TestedBy {
			if tc != nil && tc.MPriority != "" {
				tc.MPriority = capitalized(tc.MPriority)
				tc.Priority = "Priority = " + tc.MPriority
			}
		}
		for _, child := range r.ParentOf {
			spell(child)
		}
	}
	spell(chosen)
	return chosen
}

// buildKeyGivenTwice gives one SYS.1 of function-2 the key of the first SYS.1
// of function-1.
//
//	The one with the highest running number, so that it is none of the first
//	objects of its module. Its id and everything else stay its own, the way a
//	copied module carries keys over: the two objects are in two modules, so
//	the storage holds both, and a report that joins by key mixes them
//	up.
//
// @implements SR_53@1.2.1
func (b *levelBuilder) buildKeyGivenTwice(release *storage.Release) {
	sys1 := LevelByName()["SYS.1"].Key()

	var first, chosen *storage.EdgedbRequirement
	for _, r := range release.Requirements {
		if r == nil || r.Level != sys1 {
			continue
		}
		switch r.Function {
		case "function-1":
			if r.ObjectID == 1 {
				first = r
			}
		case "function-2":
			if chosen == nil || b.serialOfRequirement(r) > b.serialOfRequirement(chosen) {
				chosen = r
			}
		}
	}
	if first == nil || chosen == nil {
		return
	}
	chosen.ObjectKey = first.ObjectKey
}

// capitalized is a value with a capital first letter: high becomes High.
func capitalized(value string) string {
	if value == "" {
		return value
	}
	return strings.ToUpper(value[:1]) + value[1:]
}
