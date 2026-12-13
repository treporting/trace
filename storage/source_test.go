package storage_test

import (
	"testing"

	"github.com/treporting/trace/storage"
)

//
// the contract of Source, as the Memory implementation keeps it.
//
// Three things are promised and none of them is visible in a type: the rows
// come back in the storage's own order, the components and artifacts are the
// objects of the tree - projects, baselines and systems copies in the form
// every mode hands them, see HandedProjects - and a method that takes an
// organization honours it. Reading live rests on all three.
//

// the unfiltered methods hand back the tree's rows
//
//	Same length and same order, and for the components the same pointers. A
//	Source that reordered would change a table without changing a number in
//	it. Projects and baselines are copies since 2026-12-13, with their links
//	one step deep: a reader finds a linked one by what names it.
func Test_Source_HandsBackTheTreesOwnRows(t *testing.T) {

	freshData(t, "tiny")

	t.Run("projects", func(t *testing.T) {
		got, err := storage.Data.Projects()
		if err != nil {
			t.Fatalf("Projects() error = %v", err)
		}
		samePointers(t, "projects", len(storage.SyntheticData.Projects), len(got),
			func(i int) bool {
				own := storage.SyntheticData.Projects[i]
				return got[i] != own && got[i].Organization == own.Organization && got[i].Name == own.Name
			})
	})

	t.Run("baselines", func(t *testing.T) {
		got, err := storage.Data.Baselines()
		if err != nil {
			t.Fatalf("Baselines() error = %v", err)
		}
		samePointers(t, "baselines", len(storage.SyntheticData.Baselines), len(got),
			func(i int) bool {
				own := storage.SyntheticData.Baselines[i]
				return got[i] != own && got[i].Organization == own.Organization &&
					got[i].Project == own.Project && got[i].Name == own.Name
			})
	})

	t.Run("components", func(t *testing.T) {
		got, err := storage.Data.Components()
		if err != nil {
			t.Fatalf("Components() error = %v", err)
		}
		samePointers(t, "components", len(storage.SyntheticData.Components), len(got),
			func(i int) bool { return got[i] == storage.SyntheticData.Components[i] })
	})
}

// samePointers holds the length and then every pointer, and says which index
// broke rather than only that something did
func samePointers(t *testing.T, what string, want, got int, same func(int) bool) {
	t.Helper()

	if want == 0 {
		t.Fatalf("the tree holds no %s, so this test compares nothing", what)
	}
	if got != want {
		t.Fatalf("%s: %d rows, want %d", what, got, want)
	}
	for i := 0; i < want; i++ {
		if !same(i) {
			t.Fatalf("%s: row %d is not the tree's row in its place", what, i)
		}
	}
}

// the three that take an organization select by it, and nothing else
//
//	Against the tree walked independently, so that the test does not compare
//	the implementation with itself. The order has to survive the filter too: a
//	filter that collected into a map and read it back out would pass a count
//	and fail here.
func Test_Source_SelectsByOrganization(t *testing.T) {

	freshData(t, "tiny")

	organizations := map[string]bool{}
	for _, project := range storage.SyntheticData.Projects {
		organizations[project.Organization] = true
	}
	if len(organizations) == 0 {
		t.Fatal("no organization in the tree")
	}

	for organization := range organizations {

		t.Run("artifacts of "+organization, func(t *testing.T) {
			var want []*storage.EdgedbArtifact
			for _, artifact := range storage.SyntheticData.Artifacts {
				if artifact.Organization == organization {
					want = append(want, artifact)
				}
			}
			got, err := storage.Data.Artifacts(organization)
			if err != nil {
				t.Fatalf("Artifacts() error = %v", err)
			}
			samePointers(t, "artifacts", len(want), len(got),
				func(i int) bool { return got[i] == want[i] })
		})

		t.Run("systems of "+organization, func(t *testing.T) {
			var want []*storage.EdgedbSystem
			for _, system := range storage.SyntheticData.Systems {
				if system.Organization == organization {
					want = append(want, system)
				}
			}
			got, err := storage.Data.Systems(organization)
			if err != nil {
				t.Fatalf("Systems() error = %v", err)
			}
			//	copies, in the order of the tree
			samePointers(t, "systems", len(want), len(got),
				func(i int) bool { return got[i] != want[i] && got[i].Name == want[i].Name })
		})

		t.Run("requirements of "+organization, func(t *testing.T) {
			var want []*storage.EdgedbRequirement
			for _, requirement := range storage.SyntheticData.Requirements {
				if requirement.Organization == organization {
					want = append(want, requirement)
				}
			}
			got, err := storage.Memory{}.Requirements(organization)
			if err != nil {
				t.Fatalf("Requirements() error = %v", err)
			}
			samePointers(t, "requirements", len(want), len(got),
				func(i int) bool { return got[i] == want[i] })
		})
	}
}

// an organization nobody has is answered with nothing, not with everything
//
//	This is the failing case the three filtered methods need and the unfiltered
//	ones cannot have. A parameter that is taken and not read is how "source"
//	survived on every route of this service for months: it was validated,
//	passed to every Get and branched on nowhere. Here it would be a whole
//	branch answered under the name of one organization.
func Test_Source_AnUnknownOrganizationSelectsNothing(t *testing.T) {

	freshData(t, "tiny")

	if len(storage.SyntheticData.Artifacts) == 0 || len(storage.SyntheticData.Requirements) == 0 {
		t.Fatal("the tree is empty, so an empty answer below would say nothing")
	}

	artifacts, err := storage.Data.Artifacts("gibt-es-nicht")
	if err != nil {
		t.Fatalf("Artifacts() error = %v", err)
	}
	if len(artifacts) != 0 {
		t.Errorf("Artifacts(unknown) = %d rows, want none of %d",
			len(artifacts), len(storage.SyntheticData.Artifacts))
	}

	systems, err := storage.Data.Systems("gibt-es-nicht")
	if err != nil {
		t.Fatalf("Systems() error = %v", err)
	}
	if len(systems) != 0 {
		t.Errorf("Systems(unknown) = %d rows, want none of %d",
			len(systems), len(storage.SyntheticData.Systems))
	}

	requirements, err := storage.Memory{}.Requirements("gibt-es-nicht")
	if err != nil {
		t.Fatalf("Requirements() error = %v", err)
	}
	if len(requirements) != 0 {
		t.Errorf("Requirements(unknown) = %d rows, want none of %d",
			len(requirements), len(storage.SyntheticData.Requirements))
	}
}

// the hierarchy is the tree's own, unfiltered
func Test_Source_HierarchyIsTheWholeHierarchy(t *testing.T) {

	freshData(t, "tiny")

	got, err := storage.Data.Hierarchy()
	if err != nil {
		t.Fatalf("Hierarchy() error = %v", err)
	}
	if len(got) != len(storage.SyntheticData.Organizations) {
		t.Fatalf("Hierarchy() = %d organizations, want %d",
			len(got), len(storage.SyntheticData.Organizations))
	}
	if len(got) == 0 {
		t.Fatal("no organization in the tree, so this compares nothing")
	}
	for i := range got {
		if got[i].Name != storage.SyntheticData.Organizations[i].Name {
			t.Errorf("organization %d is %q, want %q",
				i, got[i].Name, storage.SyntheticData.Organizations[i].Name)
		}
	}
}

// the default source is the one filled at startup
//
//	Data is used before prepareData has run - every test in this package that
//	does not set it reads it - so it cannot be nil to begin with.
func Test_Source_TheDefaultIsMemory(t *testing.T) {

	if _, isMemory := storage.Data.(storage.Memory); !isMemory {
		t.Errorf("Data is %T, want Memory", storage.Data)
	}
}

// Tree answers the release the scope names, and only that one
//
//	The failure this guards against is the walk that finds the wrong release,
//	which is easy to write and hard to see: two vehicle projects of one
//	organization may name a release alike - both had an "R110" until
//	2026-12-03 - so matching on the release name alone answers whichever
//	comes first. It was the fault that made
//	hierarchyOf necessary on 2026-10-12.
func Test_Source_TreeIsTheReleaseTheScopeNames(t *testing.T) {

	//	two vehicle projects and three releases, on tiny
	//
	//	tiny has one of each, so the test it needs would have skipped - and a
	//	skipped test is not a test. These are the two dimensions the failure
	//	lives in: two releases to tell apart, and two vehicle projects whose
	//	releases carry the same names.
	freshDataWith(t, "tiny", func(s *storage.SyntheticSizeSet) {
		s.RProjects = 2
		s.Releases = 3
	})

	//	the tree's own hierarchy, which holds the roots of each release - the
	//	one Hierarchy hands holds names and spans alone
	organizations := storage.SyntheticData.Organizations
	if len(organizations) == 0 || len(organizations[0].RProjects) < 2 {
		t.Fatalf("%d rproject(s) in the tree, want 2", len(organizations[0].RProjects))
	}

	//	the second vehicle project, not the first
	//
	//	The walk that matches on the release name alone answers the first
	//	project's release whatever was asked for, and asking the first would
	//	not notice.
	rproject := organizations[0].RProjects[1]
	if len(rproject.Releases) < 2 {
		t.Fatalf("%s has %d release(s), want at least 2",
			rproject.Name, len(rproject.Releases))
	}

	//	the vehicle project and its subsystems, which is what a root may belong to
	ofRProject := map[string]bool{rproject.Name: true}
	for _, lproject := range rproject.LProjects {
		ofRProject[lproject.Name] = true
	}

	for _, release := range rproject.Releases {
		t.Run(rproject.Name+" "+release.Name, func(t *testing.T) {

			got, err := storage.Data.Tree(storage.FilterTrace{
				Organization: organizations[0].Name,
				RProject:     rproject.Name,
				Release:      release.Name,
			})
			if err != nil {
				t.Fatalf("Tree() error = %v", err)
			}
			if len(got) != len(release.Requirements) {
				t.Fatalf("Tree(%s) = %d roots, want %d",
					release.Name, len(got), len(release.Requirements))
			}
			if len(got) == 0 {
				t.Fatal("the release has no root, so this compares nothing")
			}

			//	a copy and not the tree's own rows, which is the one place in
			//	this interface where that is the promise
			for i := range got {
				if got[i] == release.Requirements[i] {
					t.Fatalf("root %d is the tree's own object, want a copy", i)
				}
				if got[i].ObjectKey != release.Requirements[i].ObjectKey {
					t.Errorf("root %d is %q, want %q",
						i, got[i].ObjectKey, release.Requirements[i].ObjectKey)
				}

				//	the row's own project and baseline, which is what tells the
				//	two vehicle projects apart
				//
				//	Added after the counter-proof: a walk that matched on the
				//	release name alone was caught by
				//	Test_Source_TreeOfAnUnknownScopeIsEmpty and not by this
				//	test, which is the one written for it. Both projects have
				//	the same number of roots with the same object keys, so the
				//	comparison above passes on the wrong release.
				//
				//	The vehicle project or one of its subsystems, not the
				//	vehicle project alone. A release's roots include the
				//	subsystems' - hierarchyOf places a requirement under the
				//	vehicle project its own project belongs to - and asking
				//	for the vehicle project alone called 10 of 28 roots wrong
				//	on the first run, which was the assertion being wrong
				//	about the data rather than the data being wrong.
				if !ofRProject[got[i].Project] {
					t.Errorf("root %d belongs to project %q, which is not %s or one of its subsystems",
						i, got[i].Project, rproject.Name)
				}
				if got[i].Release != release.Name {
					t.Errorf("root %d belongs to release %q, want %q",
						i, got[i].Release, release.Name)
				}
			}
		})
	}
}

// a scope that names no release is answered with nothing, and not with an error
//
//	An unknown filter selects nothing here as everywhere else. An error would
//	be read as a failed read and answered 503, which would make a typo in a
//	release name look like an instance that went away.
//
// @verifies SR_46@1.1.1
func Test_Source_TreeOfAnUnknownScopeIsEmpty(t *testing.T) {

	freshData(t, "tiny")

	for _, scope := range []storage.FilterTrace{
		{Organization: "gibt-es-nicht", RProject: "rproject-1.1", Release: "release-1.1.1"},
		{Organization: "organization-1", RProject: "gibt-es-nicht", Release: "release-1.1.1"},
		{Organization: "organization-1", RProject: "rproject-1.1", Release: "gibt-es-nicht"},
	} {
		got, err := storage.Data.Tree(scope)
		if err != nil {
			t.Errorf("Tree(%+v) error = %v, want none", scope, err)
		}
		if len(got) != 0 {
			t.Errorf("Tree(%+v) = %d roots, want none", scope, len(got))
		}
	}
}
