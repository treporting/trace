//go:build integration && roundtrip

package storage

import (
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"
)

// the narrow hierarchy names everything the whole one names
//
//	What a client picks from is organization, rproject, release, lproject and
//	library. ReadHierarchy reads four queries and no requirement, so what has
//	to hold is that those five lists come back the same - and that the releases
//	carry no requirements, which is the saving.
func Test_ReadHierarchy_NamesWhatTheWholeOneNames(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	storage := New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}

	start := time.Now()
	narrow, err := storage.ReadHierarchy()
	if err != nil {
		t.Fatalf("ReadHierarchy: %v", err)
	}
	narrowTook := time.Since(start)

	start = time.Now()
	whole, err := storage.ReadSyntheticData()
	if err != nil {
		t.Fatalf("ReadSyntheticData: %v", err)
	}
	wholeTook := time.Since(start)

	t.Logf("ReadHierarchy %v against ReadSyntheticData %v",
		narrowTook.Round(time.Millisecond), wholeTook.Round(time.Millisecond))

	if names(narrow) != names(whole) {
		t.Errorf("the names differ\nnarrow: %s\nwhole:  %s", names(narrow), names(whole))
	}
	if names(narrow) == "" {
		t.Fatal("no names at all, so this compares nothing")
	}

	//	and the releases carry nothing, which is the point
	under := 0
	for _, o := range narrow.Organizations {
		for _, rp := range o.RProjects {
			for _, rel := range rp.Releases {
				under += len(rel.Requirements)
			}
		}
	}
	if under != 0 {
		t.Errorf("%d requirements hang in the narrow hierarchy, want none", under)
	}
}

// every name a client picks from, as one string
func names(data SyntheticDataModel) string {

	var out []string
	for _, o := range data.Organizations {
		for _, rp := range o.RProjects {
			out = append(out, o.Name+"/"+rp.Name+" header="+fmt.Sprint(rp.Header))
			for _, rel := range rp.Releases {
				out = append(out, "  release "+rel.Name+" "+rel.StartAt+".."+rel.EndAt)
			}
			for _, lp := range rp.LProjects {
				out = append(out, "  lproject "+lp.Name)
				for _, lib := range lp.Libraries {
					out = append(out, "    library "+lib.Name+" "+lib.StartAt+".."+lib.EndAt)
				}
			}
		}
	}
	return strings.Join(out, "\n")
}

// the roots of a scope are the roots the whole read puts in that release
//
//	What this holds is the narrowing: ReadRoots asks for a scope and
//	"not exists .childOf" of it, where the whole read asks for every
//	requirement and finds the roots in Go. Both have to name the same objects,
//	with the same testcases hanging on them.
func Test_ReadRoots_AreTheRootsOfThatRelease(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	storage := New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}

	whole, err := storage.ReadSyntheticData()
	if err != nil {
		t.Fatalf("ReadSyntheticData: %v", err)
	}
	if len(whole.Organizations) == 0 {
		t.Fatal("the branch holds no hierarchy")
	}

	for _, o := range whole.Organizations {
		for _, rp := range o.RProjects {

			//	the rproject and its subsystems, which is what a release
			//	holds the work of
			projects := []string{rp.Name}
			for _, lp := range rp.LProjects {
				projects = append(projects, lp.Name)
			}

			for _, release := range rp.Releases {
				t.Run(o.Name+"/"+rp.Name+"/"+release.Name, func(t *testing.T) {

					start := time.Now()
					got, err := storage.ReadRoots(ReadScope{
						Organization: o.Name,
						Projects:     projects,
						Release:      release.Name,
					})
					if err != nil {
						t.Fatalf("ReadRoots: %v", err)
					}
					t.Logf("%d roots in %v", len(got), time.Since(start).Round(time.Millisecond))

					if len(got) != len(release.Requirements) {
						t.Fatalf("%d roots, the whole read puts %d in this release",
							len(got), len(release.Requirements))
					}
					if len(got) == 0 {
						t.Fatal("no root, so this compares nothing")
					}

					want := map[string]int{}
					for _, r := range release.Requirements {
						want[key(r)] = len(r.TestedBy)
					}
					for _, r := range got {
						tests, there := want[key(r)]
						if !there {
							t.Errorf("root %s is not one of the release's", key(r))
							continue
						}
						if tests != len(r.TestedBy) {
							t.Errorf("root %s carries %d testcases, the whole read gives it %d",
								key(r), len(r.TestedBy), tests)
						}
					}
				})
			}
		}
	}
}

// what names one requirement among the release's
func key(r *EdgedbRequirement) string {
	return r.Project + "|" + r.Library + "|" + r.Level + "|" + r.ObjectKey
}

// Branch.Roots answers one release, and the scope says which
//
//	The fault this catches: Roots passed its scope on without the release, so
//	it answered the roots of every release of the project. Slow - 3.6 s for a
//	configuration against 300 ms - and wrong, since Memory.Roots answers one.
//	The nineteen-route comparison between the two sources passed anyway,
//	because the functions and features of small are the same in every release,
//	so the check has to be on the rows and not on the answer.
func Test_BranchRoots_AnswersOneRelease(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	storage := New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}
	branch := NewBranch(storage)

	organizations, err := branch.Hierarchy()
	if err != nil {
		t.Fatalf("Hierarchy: %v", err)
	}
	if len(organizations) == 0 || len(organizations[0].RProjects) == 0 {
		t.Fatal("the branch holds no hierarchy")
	}
	rproject := organizations[0].RProjects[0]
	if len(rproject.Releases) < 2 {
		t.Fatalf("%s has %d release(s), so one cannot be told from another",
			rproject.Name, len(rproject.Releases))
	}

	for _, release := range rproject.Releases {
		t.Run(release.Name, func(t *testing.T) {

			start := time.Now()
			roots, err := branch.Roots(FilterTrace{
				Organization: organizations[0].Name,
				RProject:     rproject.Name,
				Release:      release.Name,
			})
			if err != nil {
				t.Fatalf("Roots: %v", err)
			}
			t.Logf("%d roots in %v", len(roots), time.Since(start).Round(time.Millisecond))

			if len(roots) == 0 {
				t.Fatal("no root, so this says nothing")
			}
			for _, root := range roots {
				if root.Release != release.Name {
					t.Fatalf("a root of %s carries baseline %q", release.Name, root.Release)
				}
			}
		})
	}
}

// Test_ReadScopeLibrary_IsTheClonerPredicates asks the server what Go decided.
//
//	The library narrowing was a pass in Go after the read until 2026-10-13:
//	cloneTree copied the tree and dropped what did not belong to the library.
//	It is a filter in the read now, and the two have to agree row for row -
//	a filter that drops one row too many loses a part of the tree, and one
//	that drops one too few puts another delivery's work in the answer.
//
//	So both, over the same scope: the narrow read, and the whole read with
//	wantRequirement, wantTestcase and wantTestresult applied to it in Go.
func Test_ReadScopeLibrary_IsTheClonerPredicates(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	storage := New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}

	organizations, err := NewBranch(storage).Hierarchy()
	if err != nil {
		t.Fatalf("Hierarchy: %v", err)
	}
	if len(organizations) == 0 || len(organizations[0].RProjects) == 0 {
		t.Fatal("the branch holds no hierarchy")
	}
	rproject := organizations[0].RProjects[0]

	scope := ReadScope{Organization: organizations[0].Name}
	for name := range ProjectsOfRProject(organizations, rproject.Name) {
		scope.Projects = append(scope.Projects, name)
	}

	whole, err := storage.ReadScoped(scope)
	if err != nil {
		t.Fatalf("the whole scope: %v", err)
	}
	t.Logf("the scope holds %d requirements, %d testcases, %d testresults",
		len(whole.Requirements), len(whole.Testcases), len(whole.Testresults))

	//	three libraries, because every one of them is a read of the scope
	const enough = 3
	checked := 0
	for _, lproject := range rproject.LProjects {
		for _, library := range lproject.Libraries {
			if checked == enough {
				break
			}

			narrowScope := scope
			narrowScope.Library = library.Name
			narrow, err := storage.ReadScoped(narrowScope)
			if err != nil {
				t.Fatalf("%s: %v", library.Name, err)
			}
			if len(narrow.Requirements) == 0 {
				continue
			}

			c := &cloner{scope: FilterTrace{Library: library.Name}}

			byRead := map[string][]int64{}
			for _, r := range narrow.Requirements {
				byRead["requirement"] = append(byRead["requirement"], r.ObjectID)
			}
			for _, tc := range narrow.Testcases {
				byRead["testcase"] = append(byRead["testcase"], tc.ObjectID)
			}
			for _, tr := range narrow.Testresults {
				byRead["testresult"] = append(byRead["testresult"], tr.ObjectID)
			}

			byGo := map[string][]int64{}
			for _, r := range whole.Requirements {
				if c.wantRequirement(r) {
					byGo["requirement"] = append(byGo["requirement"], r.ObjectID)
				}
			}
			for _, tc := range whole.Testcases {
				if c.wantTestcase(tc) {
					byGo["testcase"] = append(byGo["testcase"], tc.ObjectID)
				}
			}
			for _, tr := range whole.Testresults {
				if c.wantTestresult(tr) {
					byGo["testresult"] = append(byGo["testresult"], tr.ObjectID)
				}
			}

			for _, what := range []string{"requirement", "testcase", "testresult"} {
				read, inGo := byRead[what], byGo[what]
				sort.Slice(read, func(i, j int) bool { return read[i] < read[j] })
				sort.Slice(inGo, func(i, j int) bool { return inGo[i] < inGo[j] })
				if len(read) != len(inGo) {
					t.Errorf("%s, %ss: the read kept %d, the predicates %d",
						library.Name, what, len(read), len(inGo))
					continue
				}
				for i := range read {
					if read[i] != inGo[i] {
						t.Errorf("%s, %ss: the read has %d where the predicates have %d",
							library.Name, what, read[i], inGo[i])
						break
					}
				}
				t.Logf("%s: %d %ss agree", library.Name, len(read), what)
			}
			checked++
		}
	}

	if checked == 0 {
		t.Fatal("no library of this rproject answered a row, so this says nothing")
	}
}
