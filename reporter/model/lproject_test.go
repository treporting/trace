//go:build unit

package model

import (
	"sort"
	"strings"
	"testing"

	model "github.com/treporting/trace/storage"
)

// The lproject is found by the project each object carries, at any depth:
// r1 -> r2 -> r3 -> r5 puts the r5 on the fourth step, where r1 -> r2 -> r3
// had the lproject on the third. "*" keeps every lproject.
//
// @implements TC_29@1.2.1
func Test_KeptForLProject_AtAnyDepth(t *testing.T) {

	for _, tt := range []struct{ lproject, wanted string }{
		{"storage", "ARC_1 ARC_2 ARC_3 SYS_1 SYS_2 UN_1 storage SR_1 storage SR_2"},
		{"*", "ARC_1 ARC_2 ARC_3 SYS_1 SYS_2 UN_1 extractor-content SR_1 reporter SR_1 " +
			"storage SR_1 storage SR_2 viewer SR_1"},
	} {
		t.Run(tt.lproject, func(t *testing.T) {

			//	a tree of its own each: the narrowing writes into it
			kept := keptForLProject(productTree(), "product", tt.lproject)

			var keys []string
			seen := map[*model.EdgedbRequirement]bool{}
			var walk func([]*model.EdgedbRequirement)
			walk = func(in []*model.EdgedbRequirement) {
				for _, r := range in {
					if !seen[r] {
						seen[r] = true
						keys = append(keys, r.ObjectKey)
					}
					walk(r.ParentOf)
				}
			}
			walk(kept)
			sort.Strings(keys)

			if got := strings.Join(keys, " "); got != tt.wanted {
				t.Errorf("kept\n  %s\nwanted\n  %s", got, tt.wanted)
			}
		})
	}
}

// productTree is r1 -> r2 -> r3 of product with the r5 of four lprojects
// below.
func productTree() []*model.EdgedbRequirement {

	node := func(project, key string, below ...*model.EdgedbRequirement) *model.EdgedbRequirement {
		return &model.EdgedbRequirement{Project: project, ObjectKey: key, ParentOf: below}
	}

	storage1 := node("storage", "storage SR_1")
	storage2 := node("storage", "storage SR_2")
	reporter1 := node("reporter", "reporter SR_1")
	content1 := node("extractor-content", "extractor-content SR_1")

	//	an r3 two r2 share, so a node reached twice
	arc := node("product", "ARC_1", storage1, reporter1)
	return []*model.EdgedbRequirement{
		node("product", "UN_1", node("product", "SYS_1", arc), node("product", "SYS_2", arc,
			node("product", "ARC_2", storage2))),
		//	an r3 with no r2 above it, holding another lproject's r5
		node("product", "ARC_3", content1),
		//	a root of another lproject
		node("viewer", "viewer SR_1"),
	}
}

// A release that delivers two lprojects is offered with "*" in front of them,
// and a star on the lproject or the library is a star on both: every lproject,
// each in the newest library it delivered - the user's calls of 2026-11-25,
// see allLProjects and ResolveLibraryStar.
//
// @implements TC_28@2.1.1, TC_196@2.1.1
func Test_GetConfiguration_AStarForEveryLProject(t *testing.T) {

	model.SyntheticData = model.SyntheticDataModel{
		Organizations: []model.Organization{{Name: "organization-1", RProjects: []model.RProject{{
			Name: "product", Header: headOfSeven, Releases: []model.Release{{Name: "P048"}},
			LProjects: []model.LProject{
				{Name: "storage", Libraries: []model.Library{{Name: "S1"}, {Name: "S2"}}},
				{Name: "viewer", Libraries: []model.Library{{Name: "V1"}}},
			}}, {
			//	another rproject with a release of the same name, whose
			//	lproject the star must not take in
			Name: "other", Header: headOfSeven, Releases: []model.Release{{Name: "P048"}},
			LProjects: []model.LProject{{Name: "elsewhere", Libraries: []model.Library{{Name: "E1"}}}},
		}}}},
		Baselines: []*model.EdgedbBaseline{{Organization: "organization-1", Category: "release", Name: "P048",
			ParentOf: []*model.EdgedbBaseline{{Project: "storage", Name: "S1"}, {Project: "storage", Name: "S2"},
				{Project: "viewer", Name: "V1"}, {Project: "elsewhere", Name: "E1"}}}},
	}
	t.Cleanup(func() { model.SyntheticData = model.SyntheticDataModel{} })

	for _, tt := range []struct {
		lproject, library                 string
		wantLProject, wantLibrary, wanted string
	}{
		{"", "", "storage", "S2", "* S1 S2"},
		{"storage", "S1", "storage", "S1", "* S1 S2"},
		{"*", "", "*", "*", "*"},
		{"*", "S1", "*", "*", "*"},
		{"", "*", "*", "*", "*"},
		{"viewer", "*", "*", "*", "*"},
	} {
		config, err := GetConfiguration(model.FilterTrace{Organization: "organization-1", RProject: "product",
			Release: "P048", LProject: tt.lproject, Library: tt.library})
		if err != nil {
			t.Fatalf("GetConfiguration: %v", err)
		}
		if got := strings.Join(config.LProjects, " "); got != "* storage viewer" {
			t.Errorf("lproject=%q offers %q, want the star in front", tt.lproject, got)
		}
		if config.LProject != tt.wantLProject || config.Library != tt.wantLibrary ||
			strings.Join(config.Libraries, " ") != tt.wanted {
			t.Errorf("lproject=%q library=%q answers %q %q of %v, want %q %q of %s", tt.lproject, tt.library,
				config.LProject, config.Library, config.Libraries, tt.wantLProject, tt.wantLibrary, tt.wanted)
		}
	}

	//	and what a route reads under the star: the newest of each lproject
	//	of this rproject, none of the other one
	for _, scope := range []model.FilterTrace{{LProject: "*", Library: "S1"}, {LProject: "viewer", Library: "*"}} {
		scope.Organization, scope.RProject, scope.Release = "organization-1", "product", "P048"
		resolved, err := ResolveLibraryStar(scope)
		if err != nil {
			t.Fatalf("ResolveLibraryStar: %v", err)
		}
		if resolved.LProject != "*" || resolved.Library != "*" || strings.Join(resolved.Libraries, " ") != "S2 V1" {
			t.Errorf("%s/%s resolves to %s/%s of %v, want */* of S2 V1", scope.LProject, scope.Library,
				resolved.LProject, resolved.Library, resolved.Libraries)
		}
	}
	if kept, _ := ResolveLibraryStar(model.FilterTrace{LProject: "storage", Library: "S1"}); kept.Libraries != nil {
		t.Errorf("no star resolves to %v, want nothing", kept.Libraries)
	}
}
