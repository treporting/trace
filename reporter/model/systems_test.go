//go:build unit

package model

import (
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
// @implements TC_216@1.1.1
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
