//go:build unit

package model

import (
	"testing"

	model "github.com/treporting/trace/storage"
)

// withLooseLibrary is tiny with one library more, delivered into no release
type withLooseLibrary struct{ model.Memory }

func (withLooseLibrary) Baselines() ([]*model.EdgedbBaseline, error) {
	baselines, err := model.Memory{}.Baselines()
	loose := &model.EdgedbBaseline{Organization: "organization-1", Project: "lproject-1.1.1",
		Name: "library-loose", Category: "library", StartAt: "2026-01-01", EndAt: "2026-01-31"}
	return append(baselines, loose), err
}

// a library delivered into no release: it is listed with no release, not
// dropped
//
// @implements TC_81@1.2.1
func Test_ALibraryOfNoReleaseIsListedWithoutOne(t *testing.T) {

	readOnlyData(t, "tiny")
	was := model.Data
	model.Data = withLooseLibrary{}
	t.Cleanup(func() { model.Data = was })

	rows, err := GetBaselines(model.FilterTrace{Organization: "organization-1", RProject: "rproject-1.1"})
	if err != nil {
		t.Fatalf("GetBaselines: %v", err)
	}
	var loose *BaselineState
	delivered := 0
	for _, row := range rows {
		if row.Name == "library-loose" {
			loose = row
		} else if row.Category == "library" && row.ChildOf != "" {
			delivered++
		}
	}
	if loose == nil {
		t.Fatalf("the library of no release is dropped: %d rows", len(rows))
	}
	if loose.ChildOf != "" {
		t.Errorf("the library of no release is listed under %q", loose.ChildOf)
	}
	if delivered == 0 {
		t.Error("no library is listed under its release - the rest would pass on nothing")
	}
}

// withoutComponents is tiny with its subsystem stripped of its components
type withoutComponents struct{ model.Memory }

func (withoutComponents) Components() ([]*model.EdgedbComponent, error) {
	return nil, nil
}

// a subsystem with no component: the answer names it with none
//
//	The project names its subsystem, and the subsystem answers its components
//	with their units - an empty list where it has none, not an error.
//
// @implements TC_83@1.1.1
func Test_ASubsystemWithNoComponentIsNamedWithNone(t *testing.T) {

	readOnlyData(t, "tiny")
	scope := model.FilterTrace{Organization: "organization-1", RProject: "rproject-1.1", Release: "*",
		LProject: "lproject-1.1.1"}

	some, err := GetComponentList(scope)
	if err != nil || len(some) == 0 {
		t.Fatalf("with its components the subsystem answers %d, %v - the rest would pass on nothing", len(some), err)
	}

	was := model.Data
	model.Data = withoutComponents{}
	t.Cleanup(func() { model.Data = was })

	projects, err := GetProjects(model.FilterTrace{Organization: "organization-1"})
	if err != nil {
		t.Fatalf("GetProjects: %v", err)
	}
	named := false
	for _, p := range projects {
		named = named || (p.Name == "lproject-1.1.1" && p.ChildOf == "rproject-1.1")
	}
	if !named {
		t.Error("without components the project no longer names its subsystem")
	}
	none, err := GetComponentList(scope)
	if err != nil || none == nil || len(none) != 0 {
		t.Errorf("the subsystem with no component answers %v, %v - want an empty list", none, err)
	}
}
