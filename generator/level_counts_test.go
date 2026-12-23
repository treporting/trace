//go:build unit

package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/treporting/trace/generator/configuration"
	"github.com/treporting/trace/storage"
)

// the count per parent the file gives a level, read under every parent

// buildTrees builds four trees of small at a revision.
func buildTrees(t *testing.T, shape storage.Revision) *storage.Release {
	t.Helper()
	var data storage.SyntheticDataModel
	var release storage.Release
	var objectID int64
	BuildFromLevels(&data, &release, buildContext{
		sizes:        sizesOf(t, "small"),
		organization: "organization-1", project: "p", baseline: "b", revision: "r", version: "v",
		function: "function-1", feature: "feature-1.1", stream: 1, lproject: 1,
		shape: shape,
	}, &objectID, 4)
	return &release
}

// walkRequirements calls visit on every requirement of the release once.
func walkRequirements(release *storage.Release, visit func(r *storage.EdgedbRequirement)) {
	seen := map[*storage.EdgedbRequirement]bool{}
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if seen[r] {
			return
		}
		seen[r] = true
		visit(r)
		for _, c := range r.ParentOf {
			walk(c)
		}
	}
	for _, r := range release.Requirements {
		walk(r)
	}
}

// every level with a count per parent: that many under each parent, on a
// test level times the test cases per requirement of the revision, in each
// stream or platform the parent is tested on
//
//	Every level the file gives a count, those under a level of a count of its
//	own as well - SWE.4 TC under SWE.3, SWE.5 TC under SWE.2 - which
//	Test_BuildFromLevelsFollowsTheTable leaves out, its multipliers being
//	ratios down the whole tree. A SWE.2 without a component carries no SWE.5
//	TC.
//
// @implements TC_63@1.1.1
func Test_EveryParentCarriesTheCountOfItsLevel(t *testing.T) {
	levels := LevelByName()

	for n := 1; n <= len(configured().Revisions); n++ {
		shape := RevisionAt(n)
		under := map[string]int{} //	level -> parents read
		walkRequirements(buildTrees(t, shape), func(r *storage.EdgedbRequirement) {
			for _, entry := range configured().Levels {
				if entry.PerParent == 0 || entry.Under != nameOf(r.Level) {
					continue
				}
				lvl := levels[entry.Name]
				want := entry.PerParent
				if lvl.Kind == KindTestcase {
					want *= int(shape.TestcasesPerRequirement)
				}

				per := map[string]int{} //	stream|library -> objects of the level
				if lvl.Kind == KindTestcase {
					for _, tc := range r.TestedBy {
						if nameOf(tc.Level) == entry.Name {
							per[tc.Stream+"|"+tc.Library]++
						}
					}
				} else {
					for _, c := range r.ParentOf {
						if nameOf(c.Level) == entry.Name {
							per[c.Library]++
						}
					}
				}
				if len(per) == 0 {
					if lvl.PerComponent && r.Component == "" {
						continue
					}
					t.Errorf("revision %d: %s %s carries no %s, want %d", n, nameOf(r.Level), r.ObjectText, entry.Name, want)
					continue
				}
				for in, got := range per {
					if got != want {
						t.Errorf("revision %d: %s %s carries %d %s in %s, want %d", n, nameOf(r.Level), r.ObjectText, got, entry.Name, in, want)
					}
				}
				under[entry.Name]++
			}
		})
		for _, entry := range configured().Levels {
			if entry.PerParent > 0 && under[entry.Name] == 0 {
				t.Errorf("revision %d: no parent of %s read", n, entry.Name)
			}
		}
		t.Logf("revision %d, %v test cases per requirement: parents read %v", n, shape.TestcasesPerRequirement, under)
	}
}

// a level the file gives a count of zero: none, nor anything under it
//
//	SWE.6 TP and SYS.5 TC at zero, in a file of the test's own; SYS.5 TR
//	hangs under SYS.5 TC.
//
// @implements TC_63@1.1.1
func Test_ALevelOfCountZeroIsNotBuilt(t *testing.T) {
	own := string(configuration.Delivered)
	for _, level := range []string{"SWE.6 TP", "SYS.5 TC"} {
		at := strings.Index(own, "{name: "+level+",")
		if at < 0 {
			t.Fatalf("configuration.yaml has no level %s", level)
		}
		end := at + strings.Index(own[at:], "\n")
		line := own[at:end]
		if !strings.Contains(line, "per_parent: 1,") {
			t.Fatalf("configuration.yaml gives %s no per_parent of 1", level)
		}
		own = own[:at] + strings.Replace(line, "per_parent: 1,", "per_parent: 0,", 1) + own[end:]
	}
	path := filepath.Join(t.TempDir(), "configuration.yaml")
	if err := os.WriteFile(path, []byte(own), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := UseConfiguration(configuration.UseDelivered()); err != nil {
			t.Fatal(err)
		}
	})
	if err := UseConfigurationFile(path); err != nil {
		t.Fatal(err)
	}

	built := countTree(buildTrees(t, RevisionAt(3)))
	for _, level := range []string{"SWE.6 TP", "SYS.5 TC", "SYS.5 TR"} {
		if built[level] != 0 {
			t.Errorf("%s: %d built, want none", level, built[level])
		}
	}
	//	and the levels beside them still are
	for _, level := range []string{"SWE.6 TC", "SYS.4 TC", "SYS.3"} {
		if built[level] == 0 {
			t.Errorf("%s: none built", level)
		}
	}
}

// a test level: per requirement the test cases the revision of its release
// gives, all of them in the last library of the release
//
//	Read in small, under every requirement and in each stream it is tested
//	on: the count the file gives the level times the test cases per
//	requirement of the revision of the release. A level above the lproject
//	stands in no library and is read in the release. In the libraries before
//	the last a requirement holds fewer, those that have entered by then.
//	The results per test case are Test_TheDataFollowsTheRevisionShape's.
//
// @implements TC_64@2.1.1
func Test_ARequirementHoldsAllItsTestCasesInTheLastLibrary(t *testing.T) {
	readOnlyData(t, "small")
	levels := LevelByName()

	revision := map[string]storage.Revision{} //	release -> the revision of it
	last := map[string]bool{}                 //	the last library of each release
	for _, o := range storage.SyntheticData.Organizations {
		for _, rp := range o.RProjects {
			for i, release := range rp.Releases {
				revision[release.Name] = RevisionAt(i + 1)
				for _, lp := range rp.LProjects {
					if libraries := librariesOfRelease(lp, release); len(libraries) > 0 {
						last[libraries[len(libraries)-1].Name] = true
					}
				}
			}
		}
	}

	checked := 0
	for _, r := range storage.SyntheticData.Requirements {
		if r.Library != "" && !last[r.Library] {
			continue
		}
		for _, entry := range configured().Levels {
			if entry.PerParent == 0 || entry.Under != nameOf(r.Level) || levels[entry.Name].Kind != KindTestcase {
				continue
			}
			want := entry.PerParent * int(revision[r.Release].TestcasesPerRequirement)
			per := map[string]int{} //	stream|library -> test cases
			for _, tc := range r.TestedBy {
				if nameOf(tc.Level) == entry.Name && (tc.Library == "" || last[tc.Library]) {
					per[tc.Stream+"|"+tc.Library]++
				}
			}
			if len(per) == 0 {
				if want > 0 && (!levels[entry.Name].PerComponent || r.Component != "") {
					t.Errorf("%s %s %s: no %s in the last library, want %d", r.Release, nameOf(r.Level), r.ObjectKey, entry.Name, want)
				}
				continue
			}
			for in, got := range per {
				if got != want {
					t.Errorf("%s %s %s: %d %s in %s, want %d", r.Release, nameOf(r.Level), r.ObjectKey, got, entry.Name, in, want)
				}
				checked++
			}
		}
	}
	if checked == 0 {
		t.Fatal("no requirement read in the last library of its release")
	}
	t.Logf("%d requirements, levels and streams read in the last library of their release", checked)
}
