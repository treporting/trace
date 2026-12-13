package storage_test

import (
	"github.com/treporting/trace/generator"
	"github.com/treporting/trace/storage"
)

import (
	"os"
	"sync"
	"testing"
)

//
// Shared helpers for the synthetic data tests of this package.
//

// freshData generates the data of a preset into the global SyntheticData, and
// empties it again when the test ends.
func freshData(t *testing.T, format string) {
	t.Helper()

	freshDataWith(t, format, nil)
}

// freshDataWith works like freshData but lets change alter the preset's sizes
// before the data is generated - one dimension scaled, or RepeatRuns switched
// on - without paying for one of the larger presets.
//
//	The sizes are this run's alone: the generator is handed them and keeps
//	nothing, so there is nothing to put back afterwards. Until 2026-10-15 the
//	presets set package variables and tiny left them as they stood, so a test
//	that asked for small left small behind for every tiny after it.
func freshDataWith(t *testing.T, format string, change func(*storage.SyntheticSizeSet)) {
	t.Helper()

	sizes, known := generator.PresetSizes(format)
	if !known {
		t.Fatalf("no preset is called %q", format)
	}
	if change != nil {
		change(&sizes)
	}

	storage.SyntheticData = storage.SyntheticDataModel{}
	generator.CreateSyntheticDataWith(sizes, &storage.SyntheticData)

	t.Cleanup(func() {
		storage.SyntheticData = storage.SyntheticDataModel{}
	})
}

// sizesOf is the sizes of a preset, failing the test on a name no preset has.
func sizesOf(t *testing.T, format string) storage.SyntheticSizeSet {
	t.Helper()

	sizes, known := generator.PresetSizes(format)
	if !known {
		t.Fatalf("no preset is called %q", format)
	}
	return sizes
}

// heavyPreset is the preset of the tests that need more than one vehicle
// project: medium in the gate, and what CM_TEST_PRESET says in the quick one.
//
//	ci/check.sh test runs them on medium, before a merge to main. ci/check.sh
//	test --quick sets CM_TEST_PRESET=small and runs them on small, before a
//	commit. Measured on 2026-10-17, the eight of this package hold on small
//	as well, with something to check: a subsystem, two projects, libraries.
func heavyPreset(t *testing.T) string {
	t.Helper()

	format := os.Getenv("CM_TEST_PRESET")
	if format == "" {
		format = "medium"
	}
	if _, known := generator.PresetSizes(format); !known {
		t.Fatalf("CM_TEST_PRESET=%q is no preset", format)
	}
	return format
}

// sharedData is the data of a preset, generated once per test binary.
//
//	Medium takes about 37 s with -race, and nine tests generated it each for
//	themselves - half the time of this package, measured on 2026-10-17. They
//	only read it, so they read one copy. A test that changes the data takes
//	freshData instead.
var sharedData sync.Map //	format -> *sharedPreset

type sharedPreset struct {
	once sync.Once
	data storage.SyntheticDataModel
}

func sharedDataOf(t *testing.T, format string) *storage.SyntheticDataModel {
	t.Helper()

	sizes, known := generator.PresetSizes(format)
	if !known {
		t.Fatalf("no preset is called %q", format)
	}

	entry, _ := sharedData.LoadOrStore(format, &sharedPreset{})
	shared := entry.(*sharedPreset)
	shared.once.Do(func() {
		generator.CreateSyntheticDataWith(sizes, &shared.data)
	})
	return &shared.data
}

// sharedHeavyData puts the shared data of the heavy preset into the global
// SyntheticData for one test, the way freshData does with a fresh one.
func sharedHeavyData(t *testing.T) {
	t.Helper()

	storage.SyntheticData = *sharedDataOf(t, heavyPreset(t))
	t.Cleanup(func() {
		storage.SyntheticData = storage.SyntheticDataModel{}
	})
}

// nameOf is the generator's name of a level the data carries.
//
//	The generated data carries keys since 2026-10-17 - r1, r7tc - and the
//	tests of this package speak of the levels in the generator's own words,
//	SYS.1 and SWE.4 TC, which is how the level table spells them. A name
//	answers itself, so the same test reads data written before that day.
func nameOf(level string) string {
	for _, column := range storage.SyntheticHeader {
		if column.Key == level {
			return column.Name
		}
	}
	return level
}

// the requirements of every release, from its roots
//
// Not SyntheticData.Requirements: that is every object there is, so walking
// down from each one visits every subtree again for every node in it. It made
// a tree look like a graph once - 1587 SWE.1 with 7839 visits - and the graph
// this file is about is the real one, built by the second pass.
func walkFromRoots(yield func(*storage.EdgedbRequirement)) {

	seen := map[*storage.EdgedbRequirement]bool{}

	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true
		yield(r)
		for _, k := range r.ParentOf {
			walk(k)
		}
	}

	for o := range storage.SyntheticData.Organizations {
		for p := range storage.SyntheticData.Organizations[o].RProjects {
			for rel := range storage.SyntheticData.Organizations[o].RProjects[p].Releases {
				for _, r := range storage.SyntheticData.Organizations[o].RProjects[p].Releases[rel].Requirements {
					walk(r)
				}
			}
		}
	}
}
