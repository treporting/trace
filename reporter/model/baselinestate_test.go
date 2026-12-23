//go:build unit

package model

import (
	"sort"
	"strings"
	"testing"

	model "github.com/treporting/trace/storage"
)

// the baselines of a project, each with what it is assigned to, how many
// artifacts it holds, and its platforms, safety classes and streams
//
//	Assigned to every project whose artifacts carry it: a library to the
//	subsystem that made it, a release to the rproject and to the
//	subsystems whose work it carries. The platforms, safety classes and
//	streams as the baseline carries them, each once.
//
// @implements TC_218@1.1.1
func Test_ABaselineSaysWhatItIsAssignedToAndWhatItHolds(t *testing.T) {

	readOnlyData(t, "small")

	organizations, err := model.Data.Hierarchy()
	if err != nil {
		t.Fatalf("Hierarchy: %v", err)
	}
	organization := organizations[0].Name
	rproject := organizations[0].RProjects[0].Name

	artifacts, err := model.Data.Artifacts(organization)
	if err != nil {
		t.Fatalf("Artifacts: %v", err)
	}
	carriers := map[string]map[string]bool{}
	for _, a := range artifacts {
		if carriers[a.Baseline] == nil {
			carriers[a.Baseline] = map[string]bool{}
		}
		carriers[a.Baseline][a.Project] = true
	}
	baselines, err := model.Data.Baselines()
	if err != nil {
		t.Fatalf("Baselines: %v", err)
	}
	source := map[string]*model.EdgedbBaseline{}
	for _, b := range baselines {
		source[b.Project+"|"+b.Name] = b
	}

	rows, err := GetBaselines(model.FilterTrace{Organization: organization, RProject: rproject})
	if err != nil {
		t.Fatalf("GetBaselines: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("no baseline answered")
	}

	var assignedToSeveral, withPlatforms, withSafeties, withStreams bool
	for _, row := range rows {
		b := source[row.Project+"|"+row.Name]
		if b == nil {
			t.Fatalf("%s of %s is no baseline of the source", row.Name, row.Project)
		}

		var want []string
		for project := range carriers[row.Name] {
			want = append(want, project)
		}
		sort.Strings(want)
		if row.AssignedTo != strings.Join(want, ", ") {
			t.Errorf("%s is assigned to %q, its artifacts are of %q", row.Name, row.AssignedTo, strings.Join(want, ", "))
		}
		assignedToSeveral = assignedToSeveral || len(want) > 1

		if row.Artifacts == 0 {
			t.Errorf("%s holds no artifact", row.Name)
		}

		for _, field := range []struct{ name, got, carried string }{
			{"platforms", row.Platforms, b.Platforms},
			{"safety classes", row.Safeties, b.Safeties},
			{"streams", row.Streams, b.Streams},
		} {
			if want := strings.Join(model.ListOf(field.carried), ", "); field.got != want {
				t.Errorf("%s answers the %s %q, it carries %q", row.Name, field.name, field.got, want)
			}
		}
		withPlatforms = withPlatforms || row.Platforms != ""
		withSafeties = withSafeties || row.Safeties != ""
		withStreams = withStreams || row.Streams != ""
	}
	if !assignedToSeveral || !withPlatforms || !withSafeties || !withStreams {
		t.Errorf("the rest would pass on nothing: assigned to several %v, platforms %v, safety classes %v, streams %v",
			assignedToSeveral, withPlatforms, withSafeties, withStreams)
	}
}
