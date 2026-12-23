//go:build unit

package generator

import (
	"strconv"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// the clauses of a release: three specs of five, each addressed by one or two
// requirements, every level among them
//
// The user's counts of 2026-10-18. A clause names requirements of any level
// and nothing else for a start, and what it names stays where it is - a
// SYS.1 a clause names is still a root.
// @implements TC_89@1.1.1, TC_113@1.1.1
func Test_TheClausesOfTheNormsAreAddressed(t *testing.T) {

	readOnlyData(t, "small")

	release := storage.SyntheticData.Organizations[0].RProjects[0].Releases[0]
	sizes := storage.SyntheticData.Sizes
	if sizes.Standards != 3 || sizes.ClausesPerStandard != 5 {
		t.Fatalf("small meets %d standards of %d clauses, want 3 of 5", sizes.Standards, sizes.ClausesPerStandard)
	}
	if len(release.Normatives) != sizes.Standards*sizes.ClausesPerStandard {
		t.Fatalf("%d clauses, want %d", len(release.Normatives), sizes.Standards*sizes.ClausesPerStandard)
	}

	perSpec := map[string]int{}
	levels := map[string]bool{}
	for _, clause := range release.Normatives {
		if clause.Level != "n1" {
			t.Fatalf("clause %s is at %q, want n1", clause.ObjectKey, clause.Level)
		}
		perSpec[clause.ModuleID]++
		if n := len(clause.Requirements); n < 1 || n > 2 {
			t.Errorf("clause %s is addressed by %d requirements, want one or two", clause.ObjectKey, n)
		}
		for _, r := range clause.Requirements {
			levels[r.Level] = true
			if r.Level == "r1" && !r.IsRoot {
				t.Errorf("clause %s names SYS.1 %s, which is no root any more", clause.ObjectKey, r.ObjectKey)
			}
		}
	}
	if len(perSpec) != sizes.Standards {
		t.Errorf("clauses in %d standards, want %d: %v", len(perSpec), sizes.Standards, perSpec)
	}
	for spec, n := range perSpec {
		if n != sizes.ClausesPerStandard {
			t.Errorf("%s has %d clauses, want %d", spec, n, sizes.ClausesPerStandard)
		}
	}
	for level := 1; level <= normativeLevels; level++ {
		key := "r" + string(rune('0'+level))
		if !levels[key] {
			t.Errorf("no clause is addressed at %s - levels: %v", key, levels)
		}
	}

	//	built in every release, not only the first
	for _, later := range storage.SyntheticData.Organizations[0].RProjects[0].Releases[1:] {
		if len(later.Normatives) != sizes.Standards*sizes.ClausesPerStandard {
			t.Errorf("%s: %d clauses, want %d", later.Name, len(later.Normatives), sizes.Standards*sizes.ClausesPerStandard)
		}
		at := map[string]bool{}
		for _, clause := range later.Normatives {
			if n := len(clause.Requirements); n < 1 || n > 2 {
				t.Errorf("%s: clause %s is addressed by %d requirements, want one or two", later.Name, clause.ObjectKey, n)
			}
			for _, r := range clause.Requirements {
				at[r.Level] = true
			}
		}
		for level := 1; level <= normativeLevels; level++ {
			if key := "r" + string(rune('0'+level)); !at[key] {
				t.Errorf("%s: no clause is addressed at %s", later.Name, key)
			}
		}
	}

	//	every SYS.1 and every requirement without a parent a root, every
	//	requirement with a parent not - in every release, not only those a
	//	clause names
	hasParent := map[*storage.EdgedbRequirement]bool{}
	all := []*storage.EdgedbRequirement{}
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		all = append(all, r)
		for _, k := range r.ParentOf {
			hasParent[k] = true
		}
	})
	wrong := 0
	for _, r := range all {
		want := !hasParent[r] || nameOf(r.Level) == "SYS.1"
		if r.IsRoot != want {
			wrong++
			if wrong <= 3 {
				t.Errorf("%s %s: root %v, with a parent %v", nameOf(r.Level), r.ObjectKey, r.IsRoot, hasParent[r])
			}
		}
	}
	if wrong > 0 {
		t.Errorf("%d of %d requirements marked root wrongly", wrong, len(all))
	}
}

// the standards and the hazard log are artifacts of stores of their own
//
// The user's rules of 2026-10-18: a standard is one artifact, at 0.1, in
// the norm store (s-8) - a standard does not change; the hazard log is one
// artifact a release in codebeamer (s-9), a revision on each time.
// @implements TC_35@1.1.1, TC_115@1.1.1
func Test_TheStandardsAndTheHazardLogAreArtifacts(t *testing.T) {

	readOnlyData(t, "small")

	rproject := storage.SyntheticData.Organizations[0].RProjects[0]
	releases := len(rproject.Releases)

	standards, logs := map[string][]string{}, []string{}
	for _, a := range storage.SyntheticData.Artifacts {
		if a.Project != rproject.Name {
			continue
		}
		switch a.System {
		case "s-8":
			standards[a.ModuleID] = append(standards[a.ModuleID], a.Revision)
		case "s-9":
			logs = append(logs, a.Revision)
		}
	}
	if len(standards) != storage.SyntheticData.Sizes.Standards {
		t.Errorf("%d standards are artifacts, want %d: %v", len(standards), storage.SyntheticData.Sizes.Standards, standards)
	}
	for module, revisions := range standards {
		if len(revisions) != 1 || revisions[0] != "0.1" {
			t.Errorf("standard %s is artifact %v, want once at 0.1", module, revisions)
		}
	}
	if len(logs) != releases {
		t.Fatalf("the hazard log is %d artifacts, want one per release, %d: %v", len(logs), releases, logs)
	}
	for i, revision := range logs {
		if want := "0." + string(rune('1'+i)); revision != want {
			t.Errorf("hazard log artifact %d is at %s, want %s", i+1, revision, want)
		}
	}

	//	and the stores say what they hold
	for _, store := range Stores() {
		if (store.Name == "s-8" && store.Category != "NORM") || (store.Name == "s-9" && store.Category != "CODEBEAMER") {
			t.Errorf("store %s is kept in %q", store.Name, store.Category)
		}
	}
}

// every library baseline names a revision of its own
//
// The user's rule of 2026-10-19: a test file delivered per library is a
// revision on in each library, and the objects of a library carry the
// revision its artifact names. Until then every library of a release named
// the release's revision.
// @implements TC_24@1.1.1
func Test_EveryLibraryBaselineIsARevisionOn(t *testing.T) {

	readOnlyData(t, "small")

	//	every level delivered per library, not only the SWE.4 test files
	perLibrary := map[string]bool{}
	for _, l := range configured().Levels {
		if l.PerLibrary {
			perLibrary[l.Key] = true
		}
	}
	perModule := map[string][]*storage.EdgedbArtifact{}
	levels := map[string]int{}
	for _, a := range storage.SyntheticData.Artifacts {
		if perLibrary[a.Level] && a.Baseline != "" {
			perModule[a.Project+"|"+a.ModuleID] = append(perModule[a.Project+"|"+a.ModuleID], a)
			levels[a.Level]++
		}
	}
	for level := range perLibrary {
		if levels[level] == 0 {
			t.Errorf("no artifact of %s, which is delivered per library", nameOf(level))
		}
	}
	if len(perModule) == 0 {
		t.Fatal("no file delivered per library - the check would pass on nothing")
	}

	revisionOf := map[string]string{}
	for module, artifacts := range perModule {
		seen := map[string]string{}
		last := 0
		for _, a := range artifacts {
			if other, twice := seen[a.Revision]; twice {
				t.Fatalf("%s names %s in %s and in %s", module, a.Revision, other, a.Baseline)
			}
			seen[a.Revision] = a.Baseline
			n, _ := strconv.Atoi(strings.TrimPrefix(a.Revision, "0."))
			if n <= last {
				t.Fatalf("%s goes from 0.%d back to %s at %s", module, last, a.Revision, a.Baseline)
			}
			last = n
			revisionOf[module+"|"+a.Baseline] = a.Revision
		}
	}

	//	and an object of a library carries the revision its library names
	checked := map[string]int{}
	held := func(level, project, module, library, revision, key string) {
		if !perLibrary[level] || library == "" {
			return
		}
		want, there := revisionOf[project+"|"+module+"|"+library]
		if !there {
			t.Errorf("%s %s of %s: no artifact of %s in that library", nameOf(level), key, library, module)
			return
		}
		if revision != want {
			t.Errorf("%s %s of %s is at %s, its library's artifact at %s", nameOf(level), key, library, revision, want)
		}
		checked[nameOf(level)]++
	}
	for _, r := range storage.SyntheticData.Requirements {
		held(r.Level, r.Project, r.ModuleID, r.Library, r.Revision, r.ObjectKey)
	}
	//	the test cases and results by their requirement: the lists of the data
	//	set do not hold every copy of a library
	seenTest := map[*storage.EdgedbTest]bool{}
	seenResult := map[*storage.EdgedbTestresult]bool{}
	for _, r := range storage.SyntheticData.Requirements {
		for _, tc := range r.TestedBy {
			if tc == nil || seenTest[tc] {
				continue
			}
			seenTest[tc] = true
			held(tc.Level, tc.Project, tc.ModuleID, tc.Library, tc.Revision, tc.ObjectKey)
			for _, tr := range tc.ResultOf {
				if tr == nil || seenResult[tr] {
					continue
				}
				seenResult[tr] = true
				held(tr.Level, tr.Project, tr.ModuleID, tr.Library, tr.Revision, tr.ObjectKey)
			}
		}
	}
	if len(checked) == 0 {
		t.Error("no object was held against its library's revision")
	}
	t.Logf("objects held against their library's revision: %v", checked)
}

// A clause has a state of its own, as its source system keeps it -
// applicable or tailored - and mstatus is mapped from it, since 2026-12-03.
// It took mstatus from the first requirement that addresses it before.
// @implements TC_109@1.1.1, TC_114@1.1.1
func Test_AClauseHasItsOwnStatus(t *testing.T) {

	readOnlyData(t, "small")

	release := storage.SyntheticData.Organizations[0].RProjects[0].Releases[0]
	states := map[string]int{}
	for _, clause := range release.Normatives {
		if clause.Status != "Status = "+clause.MStatus {
			t.Errorf("clause %s: status %q, mstatus %q", clause.ObjectKey, clause.Status, clause.MStatus)
		}
		states[clause.MStatus]++
	}
	if len(states) != 2 || states[clauseApplicable] == 0 || states[clauseTailored] == 0 {
		t.Errorf("states of the clauses %v, want applicable and tailored", states)
	}

	//	which one: the last clause of a standard tailored, the others
	//	applicable, in every release
	last := storage.SyntheticData.Sizes.ClausesPerStandard
	for _, r := range storage.SyntheticData.Organizations[0].RProjects[0].Releases {
		for _, clause := range r.Normatives {
			number, _ := strconv.Atoi(clause.ObjectText[strings.LastIndex(clause.ObjectText, " ")+1:])
			want := clauseApplicable
			if number == last {
				want = clauseTailored
			}
			if clause.MStatus != want {
				t.Errorf("%s: %s is %q, want %q", r.Name, clause.ObjectText, clause.MStatus, want)
			}
		}
	}
}
