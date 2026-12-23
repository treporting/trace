//go:build unit

package model

// Does the check that a project's data and its head agree see what it is for?

import (
	"testing"

	generator "github.com/treporting/trace/generator"
	model "github.com/treporting/trace/storage"
)

// The generated data carries only levels its head names.
//
//	The generator puts SyntheticHeader on every rproject and writes the
//	names of its level table, and until 2026-10-15 one of them - SYS.4 TR -
//	was not in that head. A shared name table resolved it anyway; through the
//	head it resolves to nothing, which is what this holds.
func Test_TheGeneratedDataCarriesOnlyLevelsItsHeadNames(t *testing.T) {

	readOnlyData(t, "tiny")

	for _, organization := range model.SyntheticData.Organizations {
		for _, rproject := range organization.RProjects {

			columns, err := model.Data.Header(organization.Name, rproject.Name)
			if err != nil {
				t.Fatalf("Header(%s, %s): %v", organization.Name, rproject.Name, err)
			}
			counted, err := model.Data.LevelCounts(organization.Name, rproject.Name)
			if err != nil {
				t.Fatalf("LevelCounts(%s, %s): %v", organization.Name, rproject.Name, err)
			}

			//	every level of the table, the two of the hazards and the one
			//	of the clauses, or the check passes on nothing - h1, h2 and n1
			//	are not rows of the level table, BuildHazards and
			//	BuildNormatives make them since 2026-10-18
			if len(counted) != len(generator.Levels)+3 ||
				counted["h1"] == 0 || counted["h2"] == 0 || counted["n1"] == 0 {
				t.Errorf("%s/%s carries %d levels, the level table has %d, the hazards two and the clauses one: %v",
					organization.Name, rproject.Name, len(counted), len(generator.Levels), counted)
			}
			if unmapped := model.Head(columns).UnmappedLevels(counted); len(unmapped) != 0 {
				t.Errorf("%s/%s carries levels its head does not name: %v",
					organization.Name, rproject.Name, unmapped)
			}
		}
	}
}
