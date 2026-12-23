//go:build unit

package model

// Does /configuration answer the head of the project it says it chose?
//
//	The selection in GetConfiguration guards every value it assigns: a single
//	value with "if config.X == """ so the first match wins, a list with "if
//	config.RProject == rp.Name" so only the chosen project's entries are
//	added. The head was assigned without a guard, inside the project loop, so
//	for a filter that matches more than one project it is the last project's
//	head beside the first project's name.

import (
	"strings"
	"testing"

	model "github.com/treporting/trace/storage"
)

// twoProjectsWithOwnHeads installs an organization with two rprojects
// whose heads differ, and removes it again when the test ends.
func twoProjectsWithOwnHeads(t *testing.T, firstHead, secondHead []model.NamedColumn) {
	t.Helper()

	model.SyntheticData = model.SyntheticDataModel{
		Organizations: []model.Organization{
			{
				Name: "organization-1",
				RProjects: []model.RProject{
					{Name: "rproject-1.1", Header: firstHead,
						Releases:  []model.Release{{Name: "release-1.1.1"}},
						LProjects: []model.LProject{{Name: "lproject-1.1.1"}}},
					{Name: "rproject-1.2", Header: secondHead,
						Releases:  []model.Release{{Name: "release-1.2.1"}},
						LProjects: []model.LProject{{Name: "lproject-1.2.1"}}},
				},
			},
		},
	}

	t.Cleanup(func() { model.SyntheticData = model.SyntheticDataModel{} })
}

// two heads of their own, by key: the seven of a project whose software
// branch has no test level, and a shorter one
var headOfSeven = []model.NamedColumn{
	{Key: "r1", Name: "SYS.1"}, {Key: "r2", Name: "SYS.2"}, {Key: "r3", Name: "SYS.3"},
	{Key: "r4", Name: "SYS.3=SWE.1"}, {Key: "r5", Name: "SWE.1"}, {Key: "r6", Name: "SWE.2"},
	{Key: "r7", Name: "SWE.3"},
}
var headOfThree = []model.NamedColumn{
	{Key: "r1", Name: "SYS.1"}, {Key: "r2", Name: "SYS.2"}, {Key: "r3", Name: "SYS.3"},
}

// The head belongs to the project the answer names.
//
//	rproject="*" is what the viewer sends before anything is chosen, and it
//	matches every project of the organization. The answer says rproject-1.1, so the
//	head has to be the head of rproject-1.1.
func Test_GetConfiguration_AnswersTheHeadOfTheProjectItChose(t *testing.T) {

	twoProjectsWithOwnHeads(t, headOfSeven, headOfThree)

	config, err := GetConfiguration(model.FilterTrace{
		Organization: "*", RProject: "*", Release: "*", LProject: "*"})
	if err != nil {
		t.Fatalf("GetConfiguration: %v", err)
	}

	if config.RProject != "rproject-1.1" {
		t.Fatalf("the answer chose rproject=%q, want the first", config.RProject)
	}
	if config.Header != namesJoined(headOfSeven) {
		t.Errorf("rproject=%q and header\n\t%q\nwant the head of %q\n\t%q",
			config.RProject, config.Header, config.RProject, headOfSeven)
	}
	if len(config.HeaderColumns) != 7 {
		t.Errorf("%d columns for a head of 7", len(config.HeaderColumns))
	}
}

// namesJoined is the comma-separated names of a head, which is what
// ConfigurationModel.Header carries for the status band.
func namesJoined(header []model.NamedColumn) string {

	names := make([]string, 0, len(header))
	for _, column := range header {
		names = append(names, column.Name)
	}
	return strings.Join(names, ",")
}

// A release that delivers no library answers the rproject as its lproject
// and the release as its library: the user's call of 2026-11-18. Not the
// star, which it answered for both from 2026-11-12 until the user's rule of
// 2026-11-13; a star is offered beside two lprojects only, see allLProjects.
//
//	Both ways it happens: rproject-1.2 has no subsystem, and rproject-1.1 has lproject-1.1.1,
//	which this fixture delivers into no release.
func Test_GetConfiguration_AReleaseWithoutALibraryIsItsOwn(t *testing.T) {

	twoProjectsWithOwnHeads(t, headOfSeven, headOfThree)
	model.SyntheticData.Organizations[0].RProjects[1].LProjects = nil

	for _, wanted := range []struct {
		project, lproject, library string
	}{
		{"rproject-1.1", "rproject-1.1", "release-1.1.1"},
		{"rproject-1.2", "rproject-1.2", "release-1.2.1"},
	} {
		config, err := GetConfiguration(model.FilterTrace{
			Organization: "organization-1", RProject: wanted.project, Release: "*", LProject: "", Library: "*"})
		if err != nil {
			t.Fatalf("GetConfiguration(%s): %v", wanted.project, err)
		}
		if config.LProject != wanted.lproject || config.Library != wanted.library {
			t.Errorf("%s answers lproject=%q library=%q, want %q and %q", wanted.project,
				config.LProject, config.Library, wanted.lproject, wanted.library)
		}

		//	and offered as the only choice
		if len(config.LProjects) != 1 || config.LProjects[0] != wanted.lproject ||
			len(config.Libraries) != 1 || config.Libraries[0] != wanted.library {
			t.Errorf("%s answers lprojects=%v libraries=%v, want [%s] and [%s]",
				wanted.project, config.LProjects, config.Libraries, wanted.lproject, wanted.library)
		}

		//	and a launch, a platform and a stream to send, the star where the
		//	data names none: an empty one is refused by the maturity routes
		if len(config.Platforms) == 0 || len(config.Platforms[0].Launches) == 0 || len(config.Streams) == 0 {
			t.Errorf("%s answers platforms=%v streams=%v, want a value each, the star if need be",
				wanted.project, config.Platforms, config.Streams)
		}
	}
}
