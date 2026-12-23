//go:build unit

package model

import (
	"slices"
	"testing"

	model "github.com/treporting/trace/storage"
)

// the safety classes come off the hazards, in the order they first appear
//
// The classes the select offers. The test gives the hazards three classes in
// turn; the hazards of function-1 come first, which is the order they come
// back in. EMPTY in front, because a SYS.1 no measure controls and the
// orphans carry no class - they are the unclassified the select has to reach.
func Test_GetSafetyClassesAreTheHazardsClasses(t *testing.T) {

	classes := []string{"QM", "A", "B"}
	freshDataWith(t, "small", func(sizes *model.SyntheticSizeSet) {
		sizes.SafetyOfHazards = classes
	})

	organizations, err := model.Data.Hierarchy()
	if err != nil {
		t.Fatalf("Hierarchy: %v", err)
	}
	rproject := organizations[0].RProjects[0]

	got, err := GetSafetyClasses(model.FilterTrace{
		Organization: organizations[0].Name,
		RProject:     rproject.Name,
		Release:      rproject.Releases[0].Name,
		LProject:     "*",
		Library:      "*",
	})
	if err != nil {
		t.Fatalf("GetSafetyClasses: %v", err)
	}
	want := append([]string{model.EntryEmpty}, classes...)
	if !slices.Equal(got, want) {
		t.Errorf("GetSafetyClasses = %v, want %v", got, want)
	}
}
