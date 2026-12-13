package storage

import (
	"fmt"
	"testing"
)

//
// Rebuilding Organization -> RProject -> {Releases, LProjects} out of the rows.
//
//	Without a database, because the case that matters cannot be reached with
//	one in reasonable time: it needs two vehicle projects under one
//	organization, which is the medium preset and 108719 requirements to write.
//	The round trip in roundtrip_test.go runs on tiny, where there is one
//	vehicle project and this says nothing.
//

// a subsystem goes under the vehicle project that names it
//
//	Two vehicle projects of one organization. From 2026-10-11 to 2026-12-03
//	their releases were called the same - R, the organization's number, the
//	release's number and a nought - so the release name could not say which
//	project a subsystem belongs to, and the baselines cannot either: a library
//	baseline names its release, a release baseline names its project.
//	Project.parentOf is the only thing that answers it, and the names that
//	carry their parents' numbers again since are not read for it.
func Test_HierarchyOf_ASubsystemGoesWhereItsParentSays(t *testing.T) {

	laa1 := &EdgedbProject{Organization: "organization-1", Name: "lproject-1.1.1", Category: "lproject"}
	lab1 := &EdgedbProject{Organization: "organization-1", Name: "lproject-1.2.1", Category: "lproject"}
	lab2 := &EdgedbProject{Organization: "organization-1", Name: "lproject-1.2.2", Category: "lproject"}

	libraryOf111 := &EdgedbBaseline{Organization: "organization-1", Project: "lproject-1.1.1",
		Name: "library-1.1.1.1", Category: "library", StartAt: "2024-01-08", EndAt: "2024-01-21"}
	libraryOf121 := &EdgedbBaseline{Organization: "organization-1", Project: "lproject-1.2.1",
		Name: "library-1.2.1.1", Category: "library", StartAt: "2024-01-08", EndAt: "2024-01-21"}
	libraryOf122 := &EdgedbBaseline{Organization: "organization-1", Project: "lproject-1.2.2",
		Name: "library-1.2.2.2", Category: "library", StartAt: "2024-01-22", EndAt: "2024-02-04"}

	data := SyntheticDataModel{
		Projects: []*EdgedbProject{
			{Organization: "organization-1", Name: "rproject-1.1", Category: "rproject",
				ParentOf: []*EdgedbProject{laa1}},
			{Organization: "organization-1", Name: "rproject-1.2", Category: "rproject",
				ParentOf: []*EdgedbProject{lab1, lab2}},
			laa1, lab1, lab2,
		},
		Baselines: []*EdgedbBaseline{
			//	two releases under each vehicle project
			{Organization: "organization-1", Project: "rproject-1.1", Name: "release-1.1.1", Category: "release",
				StartAt: "2024-01-08", EndAt: "2024-04-06"},
			{Organization: "organization-1", Project: "rproject-1.1", Name: "release-1.1.2", Category: "release",
				StartAt: "2024-04-07", EndAt: "2024-07-05"},
			{Organization: "organization-1", Project: "rproject-1.2", Name: "release-1.2.1", Category: "release",
				StartAt: "2024-01-08", EndAt: "2024-04-06"},
			{Organization: "organization-1", Project: "rproject-1.2", Name: "release-1.2.2", Category: "release",
				StartAt: "2024-04-07", EndAt: "2024-07-05"},
			//	and a library of each subsystem
			libraryOf111, libraryOf121, libraryOf122,
		},
	}

	organizations := hierarchyOf(&data)

	if len(organizations) != 1 || organizations[0].Name != "organization-1" {
		t.Fatalf("got %d organizations, want the one organization-1: %+v", len(organizations), organizations)
	}

	//	what each vehicle project holds, written out
	got := map[string]string{}
	for _, rproject := range organizations[0].RProjects {
		var releases, lprojects string
		for _, release := range rproject.Releases {
			releases += release.Name + "(" + release.StartAt + ".." + release.EndAt + ") "
		}
		for _, lproject := range rproject.LProjects {
			lprojects += lproject.Name + "["
			for _, library := range lproject.Libraries {
				lprojects += library.Name + " "
			}
			lprojects += "] "
		}
		got[rproject.Name] = "releases: " + releases + "subsystems: " + lprojects
	}

	want := map[string]string{
		"rproject-1.1": "releases: release-1.1.1(2024-01-08..2024-04-06) release-1.1.2(2024-04-07..2024-07-05) " +
			"subsystems: lproject-1.1.1[library-1.1.1.1 ] ",
		"rproject-1.2": "releases: release-1.2.1(2024-01-08..2024-04-06) release-1.2.2(2024-04-07..2024-07-05) " +
			"subsystems: lproject-1.2.1[library-1.2.1.1 ] lproject-1.2.2[library-1.2.2.2 ] ",
	}

	if len(got) != len(want) {
		t.Fatalf("got %d vehicle projects, want %d: %v", len(got), len(want), got)
	}
	for name, wanted := range want {
		if got[name] != wanted {
			t.Errorf("%s holds\n  %s\nwant\n  %s", name, got[name], wanted)
		}
	}
}

// the roots of a release are the requirements nobody has as a child
//
//	And they go under the vehicle project of their own project, which for a
//	requirement below SYS.3 is the subsystem's. Two releases of one
//	organization called R110, as until 2026-12-03, is what makes that a
//	question: without the link the root would land under either.
func Test_HierarchyOf_TheRootsOfAReleaseAreItsOwn(t *testing.T) {

	underA := &EdgedbRequirement{Organization: "organization-1", Project: "lproject-1.1.1", Release: "release-1.1.1",
		ObjectKey: "under-rproject-1.1", Level: "SWE.1"}
	rootA := &EdgedbRequirement{Organization: "organization-1", Project: "rproject-1.1", Release: "release-1.1.1",
		ObjectKey: "root-rproject-1.1", Level: "SYS.1", ParentOf: []*EdgedbRequirement{underA}}
	rootB := &EdgedbRequirement{Organization: "organization-1", Project: "rproject-1.2", Release: "release-1.2.1",
		ObjectKey: "root-rproject-1.2", Level: "SYS.1"}

	//	the ids the read would have given them
	for i, requirement := range []*EdgedbRequirement{rootA, underA, rootB} {
		requirement.ID[0] = byte(i + 1)
	}

	laa1 := &EdgedbProject{Organization: "organization-1", Name: "lproject-1.1.1", Category: "lproject"}

	data := SyntheticDataModel{
		Projects: []*EdgedbProject{
			{Organization: "organization-1", Name: "rproject-1.1", Category: "rproject",
				ParentOf: []*EdgedbProject{laa1}},
			{Organization: "organization-1", Name: "rproject-1.2", Category: "rproject"},
			laa1,
		},
		Baselines: []*EdgedbBaseline{
			{Organization: "organization-1", Project: "rproject-1.1", Name: "release-1.1.1", Category: "release"},
			{Organization: "organization-1", Project: "rproject-1.2", Name: "release-1.2.1", Category: "release"},
		},
		Requirements: []*EdgedbRequirement{rootA, underA, rootB},
	}

	organizations := hierarchyOf(&data)

	got := map[string]string{}
	for _, rproject := range organizations[0].RProjects {
		for _, release := range rproject.Releases {
			keys := ""
			for _, root := range release.Requirements {
				keys += root.ObjectKey + " "
			}
			got[rproject.Name+"/"+release.Name] = keys
		}
	}

	want := map[string]string{
		"rproject-1.1/release-1.1.1": "root-rproject-1.1 ",
		"rproject-1.2/release-1.2.1": "root-rproject-1.2 ",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("the roots per release are\n  %v\nwant\n  %v", got, want)
	}

	//	underA hangs from rootA and is nobody's root
	if len(rootA.ParentOf) != 1 || rootA.ParentOf[0] != underA {
		t.Errorf("the tree under root-rproject-1.1 was changed: %+v", rootA.ParentOf)
	}
}
