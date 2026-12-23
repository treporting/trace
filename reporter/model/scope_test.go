//go:build unit

package model

import (
	"testing"

	model "github.com/treporting/trace/storage"
)

// tiny with two rprojects, each with a subsystem, which share the keys
// of their requirements
func twoProjects(t *testing.T) {
	t.Helper()

	freshDataWith(t, "tiny", func(sizes *model.SyntheticSizeSet) { sizes.RProjects = 2 })
}

// every requirement of an answer and of what hangs below it
func everyAnswered(requirements []*model.EdgedbRequirement) []*model.EdgedbRequirement {

	var out []*model.EdgedbRequirement
	var walk func(r *model.EdgedbRequirement)
	walk = func(r *model.EdgedbRequirement) {
		out = append(out, r)
		for _, below := range r.ParentOf {
			walk(below)
		}
	}
	for _, r := range requirements {
		walk(r)
	}
	return out
}

// a request that names an organization, a project, one subsystem and a
// baseline: every object answered belongs to that scope
//
//	The release's own objects carry no library, those of the subsystem's
//	library carry the one asked for.
//
// @implements TC_26@1.1.1
func Test_EveryObjectAnsweredBelongsToTheScopeAsked(t *testing.T) {

	twoProjects(t)
	scope := tinyFilter()
	scope.Level = "r5"

	requirements, err := GetRequirements(scope)
	if err != nil {
		t.Fatalf("GetRequirements: %v", err)
	}
	answered := everyAnswered(requirements)
	if len(answered) == 0 {
		t.Fatal("nothing answered")
	}
	for _, r := range answered {
		if r.Organization != scope.Organization ||
			(r.Project != scope.RProject && r.Project != scope.LProject) ||
			r.Release != scope.Release ||
			(r.Library != "" && r.Library != scope.Library) {
			t.Errorf("%s of %s, %s, %s, %s is outside the scope asked for",
				r.ObjectKey, r.Organization, r.Project, r.Release, r.Library)
		}
	}

	//	the data hold objects outside it, or the rest would pass on nothing
	outside := 0
	for _, r := range model.SyntheticData.Requirements {
		if r.Project != scope.LProject || r.Release != scope.Release {
			outside++
		}
	}
	if outside == 0 {
		t.Fatal("the data hold nothing outside the scope")
	}
}

// two projects with a requirement of the same key: a request for one project
// answers only its own
//
// @implements TC_27@1.1.1
func Test_ARequestForOneProjectAnswersOnlyItsOwn(t *testing.T) {

	twoProjects(t)
	scope := tinyFilter()
	scope.Level = "r5"

	ofProject := map[string]map[string]bool{}
	for _, r := range model.SyntheticData.Requirements {
		if ofProject[r.ObjectKey] == nil {
			ofProject[r.ObjectKey] = map[string]bool{}
		}
		ofProject[r.ObjectKey][r.Project] = true
	}

	requirements, err := GetRequirements(scope)
	if err != nil {
		t.Fatalf("GetRequirements: %v", err)
	}
	shared := 0
	for _, r := range everyAnswered(requirements) {
		if r.Project != scope.LProject && r.Project != scope.RProject {
			t.Errorf("%s of %s answered for %s", r.ObjectKey, r.Project, scope.LProject)
		}
		if len(ofProject[r.ObjectKey]) > 1 {
			shared++
		}
	}
	if shared == 0 {
		t.Fatal("no answered key is held by another project too - the rest would pass on nothing")
	}
}
