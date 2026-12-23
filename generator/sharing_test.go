//go:build unit

package generator

import (
	"testing"

	"github.com/treporting/trace/storage"
)

// the requirements of every release, from its roots
//
// Not SyntheticData.Requirements: that is every object there is, so walking
// down from each one visits every subtree again for every node in it. It made
// a tree look like a graph once - 1587 SWE.1 with 7839 visits - and the graph
// this file is about is the real one, built by the second pass.
func walkFromRoots(yield func(*storage.EdgedbRequirement)) {

	seen := map[*storage.EdgedbRequirement]bool{}

	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true
		yield(r)
		for _, k := range r.ParentOf {
			walk(k)
		}
	}

	for o := range storage.SyntheticData.Organizations {
		for p := range storage.SyntheticData.Organizations[o].RProjects {
			for rel := range storage.SyntheticData.Organizations[o].RProjects[p].Releases {
				for _, r := range storage.SyntheticData.Organizations[o].RProjects[p].Releases[rel].Requirements {
					walk(r)
				}
			}
		}
	}
}

// the feature comes down the tree as far as SWE.1
//
//	It stopped at SYS.1, which is why asking the trace for a feature with the
//	view set to SWE answered with nothing at all: the trace starts at SWE.1 and
//	no SWE.1 carried one.
//
// @implements TC_55@1.1.1
func Test_TheFeatureReachesSWE1(t *testing.T) {

	readOnlyData(t, "small")

	carried := map[string]int{}
	without := map[string]int{}
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		if len(storage.ListOf(r.MFeature)) > 0 {
			carried[nameOf(r.Level)]++
		} else {
			without[nameOf(r.Level)]++
		}
	})

	//	every requirement below a SYS.1, down to SWE.1: the feature of its tree
	//
	//	Edge by edge, so a requirement below several parents is held to each of
	//	them, and a tree is held from its SYS.1 down without a gap.
	belowARoot := map[string]bool{"SYS.2": true, "SYS.3": true, "SYS.3=SWE.1": true, "SWE.1": true}
	edges, wrong := 0, 0
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		if nameOf(r.Level) == "SYS.1" && len(storage.ListOf(r.MFeature)) == 0 {
			t.Errorf("SYS.1 %s carries no feature", r.ObjectKey)
		}
		for _, k := range r.ParentOf {
			if !belowARoot[nameOf(k.Level)] {
				continue
			}
			edges++
			for _, f := range storage.ListOf(r.MFeature) {
				if !storage.InList(k.MFeature, f) {
					wrong++
					if wrong <= 3 {
						t.Errorf("%s %s hangs from %s but does not carry its feature %q, only %q",
							nameOf(k.Level), k.ObjectKey, r.ObjectKey, f, k.MFeature)
					}
				}
			}
		}
	})
	if edges == 0 {
		t.Fatal("no requirement below a SYS.1 down to SWE.1")
	}
	if wrong > 0 {
		t.Errorf("%d features of a parent missing below it, of %d links", wrong, edges)
	}

	//	every requirement level, SWE.2 and SWE.3 among them
	//
	//	Those two were asked for the opposite until 2026-10-08 - the level table
	//	said they carry none, on the reading that a unit design is written once
	//	and belongs to no feature. It cost the requirements tab both levels: a
	//	feature chosen there matched nothing and the table came back empty. All
	//	three of function, feature and priority come down the whole tree now.
	//
	//	An orphan still carries none - it hangs from nothing, so there is no
	//	feature to come down to it - so this asks that most of a level carries
	//	one, not that all of it does.
	for _, level := range []string{"SYS.1", "SYS.2", "SYS.3", "SYS.3=SWE.1",
		"SWE.1", "SWE.2", "SWE.3"} {
		if carried[level] == 0 {
			t.Errorf("%s carries no feature at all (%d without)", level, without[level])
			continue
		}
		if without[level] > carried[level] {
			t.Errorf("%s carries a feature on %d and none on %d", level, carried[level], without[level])
		}
	}
}

// three in ten SYS.2 hang from two to four SYS.1
//
//	The second pass assigns them, after every tree of the release is built - it
//	cannot happen while descending, because a tree is built per function and
//	feature and the SYS.1 to assign to do not exist yet.
//
// @implements TC_84@1.1.1
func Test_SomeSys2HangFromSeveralSys1(t *testing.T) {

	readOnlyData(t, "small")

	//	by pointer, which is one object: the same ObjectKey stands in every
	//	release, so counting by key merges requirements that have nothing to
	//	do with each other
	parents := map[*storage.EdgedbRequirement]int{}
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		if nameOf(r.Level) != "SYS.1" {
			return
		}
		for _, k := range r.ParentOf {
			if nameOf(k.Level) == "SYS.2" {
				parents[k]++
			}
		}
	})

	if len(parents) == 0 {
		t.Fatal("no SYS.2 under any SYS.1")
	}

	shared, most := 0, 0
	for _, n := range parents {
		if n > 1 {
			shared++
		}
		if n > most {
			most = n
		}
	}

	share := 100 * float64(shared) / float64(len(parents))
	t.Logf("%d of %d SYS.2 hang from more than one SYS.1 (%.0f%%), at most %d",
		shared, len(parents), share, most)

	//	three in ten, chosen by object id so a requirement is shared in every
	//	library it lives in - a few of the chosen find no second parent in
	//	their library, so the share is three in ten rounded, not exactly
	asked := configured().SharedSys2
	if inTen := int(share/10 + 0.5); inTen != asked.ShareInTen {
		t.Errorf("%.0f%% of SYS.2 are shared, %d in ten, want %d in ten", share, inTen, asked.ShareInTen)
	}

	//	two to four parents: no shared one with fewer or more, and every
	//	number in between taken
	byCount := map[int]int{}
	for _, n := range parents {
		if n > 1 {
			byCount[n]++
		}
	}
	for n, count := range byCount {
		if n < asked.ParentsMin || n > asked.ParentsMax {
			t.Errorf("%d SYS.2 hang from %d SYS.1, want %d to %d", count, n, asked.ParentsMin, asked.ParentsMax)
		}
	}
	for n := asked.ParentsMin; n <= asked.ParentsMax; n++ {
		if byCount[n] == 0 {
			t.Errorf("no SYS.2 hangs from %d SYS.1 - by number of parents: %v", n, byCount)
		}
	}
	if most > asked.ParentsMax {
		t.Errorf("a SYS.2 hangs from %d SYS.1, more than the %d asked for", most, asked.ParentsMax)
	}
}

// a shared SYS.2 carries the feature of each of its parents
//
//	Two SYS.1 of one function and feature can both be parents - a pair builds
//	more than one tree - so it is at most one feature per parent, not exactly.
//
// @implements TC_85@1.1.1
func Test_ASharedSys2CarriesItsParentsFeatures(t *testing.T) {

	readOnlyData(t, "small")

	parents := map[*storage.EdgedbRequirement][]*storage.EdgedbRequirement{}
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		if nameOf(r.Level) != "SYS.1" {
			return
		}
		for _, k := range r.ParentOf {
			if nameOf(k.Level) == "SYS.2" {
				parents[k] = append(parents[k], r)
			}
		}
	})

	checked := 0
	for s, eltern := range parents {
		if len(eltern) < 2 {
			continue
		}
		checked++

		//	at most one per parent
		if n := len(storage.ListOf(s.MFeature)); n > len(eltern) {
			t.Errorf("%s carries %d features under %d parents", s.ObjectKey, n, len(eltern))
		}
		for _, e := range eltern {
			if !storage.InList(s.MFeature, e.MFeature) {
				t.Errorf("%s hangs from %s but does not carry its feature %q, only %q",
					s.ObjectKey, e.ObjectKey, e.MFeature, s.MFeature)
			}
			if !storage.InList(s.MFunction, e.MFunction) {
				t.Errorf("%s hangs from %s but does not carry its function %q, only %q",
					s.ObjectKey, e.ObjectKey, e.MFunction, s.MFunction)
			}
		}

		//	and so does everything below it
		for _, k := range s.ParentOf {
			if nameOf(k.Level) == "SYS.3" && len(storage.ListOf(k.MFeature)) < len(storage.ListOf(s.MFeature)) {
				t.Errorf("%s carries %d features, its SYS.3 child %s only %d",
					s.ObjectKey, len(storage.ListOf(s.MFeature)), k.ObjectKey, len(storage.ListOf(k.MFeature)))
			}
		}
	}

	if checked == 0 {
		t.Fatal("no shared SYS.2 to check")
	}
	t.Logf("%d shared SYS.2 checked", checked)
}

// the parents of a shared SYS.2 spread across functions
//
//	A requirement serving two features of one function is the ordinary case and
//	says little. One serving two functions is what the real data is full of,
//	and what the trace table has to show twice.
//
// @implements TC_86@1.1.1
func Test_ASharedSys2SpreadsAcrossFunctions(t *testing.T) {

	readOnlyData(t, "small")

	parents := map[*storage.EdgedbRequirement][]*storage.EdgedbRequirement{}
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		if nameOf(r.Level) != "SYS.1" {
			return
		}
		for _, k := range r.ParentOf {
			if nameOf(k.Level) == "SYS.2" {
				parents[k] = append(parents[k], r)
			}
		}
	})

	mitZweiFunktionen, geteilt := 0, 0
	for s, eltern := range parents {
		if len(eltern) < 2 {
			continue
		}
		geteilt++
		if len(storage.ListOf(s.MFunction)) > 1 {
			mitZweiFunktionen++
		}
	}

	if geteilt == 0 {
		t.Fatal("no shared SYS.2 to check")
	}
	t.Logf("%d of %d shared SYS.2 carry more than one function", mitZweiFunktionen, geteilt)

	//	every one of them: a function it does not have yet is asked for first,
	//	and only a fourth parent with three functions comes from one it has
	if mitZweiFunktionen != geteilt {
		t.Errorf("only %d of %d shared SYS.2 reach a second function", mitZweiFunktionen, geteilt)
	}
}
