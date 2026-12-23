//go:build unit

package model

import (
	"strings"
	"testing"

	model "github.com/treporting/trace/storage"
)

// the projects of an organization, each once, with where it is stored and how
// many baselines and artifacts it holds
//
// The rproject and its subsystem, the subsystem naming the
// rproject it was cut from, and on each the stores its artifacts lie in, its
// baselines and the artifacts the source holds for it. No model test had held
// this route's model until 2026-10-18; its router test asked for json and csv
// alone.
//
// @implements TC_217@1.1.1
func Test_GetProjectsAreTheOrganizationsOwn(t *testing.T) {

	readOnlyData(t, "small")

	organizations, err := model.Data.Hierarchy()
	if err != nil {
		t.Fatalf("Hierarchy: %v", err)
	}
	rproject := organizations[0].RProjects[0]
	lproject := rproject.LProjects[0]

	projects, err := GetProjects(model.FilterTrace{Organization: organizations[0].Name})
	if err != nil {
		t.Fatalf("GetProjects: %v", err)
	}

	artifacts, err := model.Data.Artifacts(organizations[0].Name)
	if err != nil {
		t.Fatalf("Artifacts: %v", err)
	}
	counted := map[string]int{}
	storedIn := map[string]map[string]bool{}
	for _, a := range artifacts {
		counted[a.Project]++
		if storedIn[a.Project] == nil {
			storedIn[a.Project] = map[string]bool{}
		}
		storedIn[a.Project][a.System] = true
	}

	baselines, err := model.Data.Baselines()
	if err != nil {
		t.Fatalf("Baselines: %v", err)
	}
	//	the baselines each project has work under - a subsystem its libraries
	//	and the releases it works in - read from the other end of the link
	baselinesOf := map[string]int{}
	for _, b := range baselines {
		for _, project := range b.AssignedTo {
			baselinesOf[project.Name]++
		}
	}

	//	the rows name no organization since 2026-12-09, so the projects of
	//	the one asked for are read off its hierarchy
	ofOrganization := map[string]bool{}
	for _, r := range organizations[0].RProjects {
		ofOrganization[r.Name] = true
		for _, l := range r.LProjects {
			ofOrganization[l.Name] = true
		}
	}

	seen := map[string]*ProjectState{}
	for _, p := range projects {
		if seen[p.Name] != nil {
			t.Fatalf("%s answered twice", p.Name)
		}
		seen[p.Name] = p
		if !ofOrganization[p.Name] {
			t.Errorf("%s is no project of the organization asked for", p.Name)
		}
		if p.Artifacts != counted[p.Name] {
			t.Errorf("%s says %d artifacts, the source holds %d", p.Name, p.Artifacts, counted[p.Name])
		}
		if p.Baselines != baselinesOf[p.Name] {
			t.Errorf("%s says %d baselines, the source holds %d", p.Name, p.Baselines, baselinesOf[p.Name])
		}
		stores := map[string]bool{}
		for _, name := range strings.Split(p.StoredAt, ", ") {
			stores[name] = true
		}
		for store := range storedIn[p.Name] {
			if !stores[store] {
				t.Errorf("%s is stored at %q, and an artifact of it lies in %s", p.Name, p.StoredAt, store)
			}
		}
	}

	rprojectRow, subsystem := seen[rproject.Name], seen[lproject.Name]
	if rprojectRow == nil || subsystem == nil {
		t.Fatalf("projects answered: %v, want %s and %s among them", keysOf(seen), rproject.Name, lproject.Name)
	}
	if rprojectRow.ChildOf != "" {
		t.Errorf("the rproject %s is a child of %q", rprojectRow.Name, rprojectRow.ChildOf)
	}
	if subsystem.ChildOf != rproject.Name {
		t.Errorf("the subsystem %s is a child of %q, want %s", subsystem.Name, subsystem.ChildOf, rproject.Name)
	}
	if rprojectRow.Artifacts == 0 || subsystem.Artifacts == 0 || rprojectRow.Baselines == 0 ||
		subsystem.Baselines == 0 || rprojectRow.StoredAt == "" || subsystem.StoredAt == "" {
		t.Errorf("an empty project: %+v, %+v", *rprojectRow, *subsystem)
	}

	//	an organization nobody has holds no project
	none, err := GetProjects(model.FilterTrace{Organization: "does-not-exist"})
	if err != nil || len(none) != 0 {
		t.Errorf("GetProjects(unknown) = %d, %v - want none", len(none), err)
	}
}

func keysOf(m map[string]*ProjectState) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
