//go:build unit

package model

import (
	"slices"
	"testing"

	model "github.com/treporting/trace/storage"
)

// the stores count the artifacts in them, by level
//
// The chart of the systems tab had nothing to draw on 2026-10-18: a store
// names its levels in the generator's words and the artifacts carry keys
// since the day before, so every count was 0. Held here: the stores together
// count every artifact that names a store, and read as medical they carry
// medical's names and none of a level it does not have.
//
// @implements TC_216@1.2.1
func Test_GetSystemsCountsTheArtifacts(t *testing.T) {

	readOnlyData(t, "small")

	artifacts, err := model.Data.Artifacts("organization-1")
	if err != nil {
		t.Fatalf("Artifacts: %v", err)
	}
	inAStore := 0
	for _, a := range artifacts {
		if a.System != "" {
			inAStore++
		}
	}

	for _, process := range []string{"", "medical"} {

		systems, err := GetSystems(model.FilterTrace{Organization: "organization-1", Process: process})
		if err != nil {
			t.Fatalf("GetSystems(%q): %v", process, err)
		}

		total := 0
		for _, s := range systems {
			total += s.Total
			for _, l := range s.Levels {
				if process == "medical" {
					medical, _ := model.ProcessHeader("medical")
					named := false
					for _, column := range medical {
						named = named || column.Name == l.Level
					}
					if !named {
						t.Errorf("store %s read as medical lists %q, which medical does not name", s.Name, l.Level)
					}
				}
			}
		}

		//	every artifact in a store is counted where the process has its level
		if process == "" && total != inAStore {
			t.Errorf("the stores count %d artifacts, %d name a store", total, inAStore)
		}
		if total == 0 {
			t.Errorf("read as %q the stores count nothing", process)
		}
		t.Logf("process %-8q: %d stores count %d of %d artifacts", process, len(systems), total, inAStore)
	}
}

// A store holding artifacts of two categories at one level: the answer holds
// its count of that level and its count of each category.
//
// @implements TC_241@1.1.1
func Test_GetSystemsCountsTheCategories(t *testing.T) {

	artifacts := []*model.EdgedbArtifact{
		{System: "s-1", Level: "d1", Category: "Sourcecode"},
		{System: "s-1", Level: "d1", Category: "Sourcecode"},
		{System: "s-1", Level: "d1", Category: "Requirement"},
		{System: "s-2", Level: "d1", Category: "Document"},
		{Level: "d1", Category: "Document"},
	}
	got := categoriesPerStore(artifacts)

	want := map[string][]CategoryCount{
		"s-1": {{Category: "Requirement", Count: 1}, {Category: "Sourcecode", Count: 2}},
		"s-2": {{Category: "Document", Count: 1}},
	}
	if len(got) != len(want) {
		t.Fatalf("%d stores counted, want %d: %v", len(got), len(want), got)
	}
	for store, categories := range want {
		if !slices.Equal(got[store], categories) {
			t.Errorf("store %s counts %v, want %v", store, got[store], categories)
		}
	}

	//	and in the answer of a whole data set, beside the levels: every
	//	artifact of a store in one category, as in one level
	readOnlyData(t, "small")
	systems, err := GetSystems(model.FilterTrace{Organization: "organization-1"})
	if err != nil {
		t.Fatalf("GetSystems: %v", err)
	}
	for _, s := range systems {
		perCategory := 0
		for _, c := range s.Categories {
			perCategory += c.Count
		}
		if perCategory != s.Total {
			t.Errorf("store %s counts %d per category and %d per level", s.Name, perCategory, s.Total)
		}
	}
}
