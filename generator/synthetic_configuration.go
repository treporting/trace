package generator

import (
	"github.com/treporting/trace/generator/configuration"
	"github.com/treporting/trace/storage"
)

//
// The configuration of the generator: what it builds.
//
// The sizes and the values every size shares are kept apart from the
// generation, so that a size of one's own, a share or a store is an entry in a
// file and not a change of the generator (trace#63). The sizes can be checked
// without building the data, which for the larger sizes takes a long time.
// The file and its reading are the package configuration, which the storage
// reads the stores and the levels from as well.
//

// UseConfigurationFile makes the generator read its configuration from a
// file - the one named on the command line. Without it the generator reads
// configuration/configuration.yaml, built in.
//
//	The level table of the storage is built anew from the file, so the
//	reporter reads the data with the levels it was generated with.
func UseConfigurationFile(path string) error {
	c, err := configuration.UseFile(path)
	if err != nil {
		return err
	}
	return UseConfiguration(c)
}

// configured is the configuration of the named file, else the one built in.
func configured() *configuration.Configuration {
	return configuration.Current()
}

// configuredLevel is the level of the configuration with this key - a
// hazard or a clause, which are no rows of the level table of the storage.
//
//	configuration.Read refuses a file without h1 and n1, the two it is asked
//	for.
func configuredLevel(key string) configuration.Level {
	for _, l := range configured().Levels {
		if l.Key == key {
			return l
		}
	}
	panic("the configuration has no level " + key)
}

// PresetSizes is the sizes of a size name, and whether the configuration has
// that name.
//
//	A value and not a state. The presets set nineteen package variables until
//	2026-10-15, and "tiny" set none of them - it left the sizes as they stood,
//	which was what let a test scale one dimension. So tiny built whatever the
//	run before it had left behind. Each size is a whole set now, and the
//	generator is handed one; there is nothing left over between two runs.
//
//	An unknown name is tiny, and says so with false.
//
// @implements SR_1@2.1.1, SR_2@1.2.1
func PresetSizes(format string) (storage.SyntheticSizeSet, bool) {

	c := configured()
	entry, known := c.Sizes[format]
	if !known {
		entry = c.Sizes[configuration.Fallback]
	}

	return storage.SyntheticSizeSet{
		Organizations: entry.Organizations,
		RProjects:     entry.RProjects,
		LProjects:     entry.LProjects,
		Releases:      entry.Releases,
		//	copies, so a caller that changes a list changes its own
		LibrariesPerRelease:     append([]int(nil), entry.LibrariesPerRelease...),
		Functions:               entry.Functions,
		Features:                entry.Features,
		Streams:                 entry.Streams,
		ComponentsSwe3:          entry.Components,
		UnitsPerComponentSwe3:   entry.UnitsPerComponent,
		RequirementsPerUnitSwe3: entry.RequirementsPerUnit,
		Standards:               entry.Standards,
		ClausesPerStandard:      entry.ClausesPerStandard,
		RepeatRuns:              entry.RepeatRuns,
		Safety:                  append([]string(nil), c.SafetyRanking...),
		SafetyOfHazards:         append([]string(nil), c.SafetyClasses...),
	}, known
}

// featuresForFunction is how many features function n carries, counted from
// 1, for a size of this many features.
//
//	The weight of function_weights, 1.0 past the list, rounded, and at least
//	one: a function with no feature builds nothing at all, which is not what a
//	small weight is meant to say. It was storage.FeaturesForFunction over a
//	list in storages until 2026-12-04, which only the generator read.
//
// @implements SR_13@1.1.1
func featuresForFunction(features, n int) int {
	return featuresWeighted(configured().FunctionWeights, features, n)
}

// featuresWeighted is featuresForFunction over these weights, so that a test
// can hand it a weight the file does not hold - one whose product rounds to
// zero.
func featuresWeighted(weights []float64, features, n int) int {
	weight := 1.0
	if n >= 1 && n <= len(weights) {
		weight = weights[n-1]
	}

	count := int(float64(features)*weight + 0.5)
	if count < 1 {
		count = 1
	}
	return count
}

// TotalFeatures is how many features all the functions of a size carry
// together, by the weights of the configuration.
//
//	The count of the root requirements is this sum times the roots a feature
//	has, not the functions times the features - the functions do not carry the
//	same number. Exported for the tests of the reporter, which count what the
//	generator built; storage.TotalFeatures until 2026-12-04.
func TotalFeatures(sizes storage.SyntheticSizeSet) int {
	total := 0
	for n := 1; n <= sizes.Functions; n++ {
		total += featuresForFunction(sizes.Features, n)
	}
	return total
}

// RevisionAt is the shape of revision n, counted from 1: revisions of the
// configuration, release 1 first.
//
//	Past the end the last one holds, so a size with more releases than the
//	file has revisions keeps producing the newest shape rather than stopping.
//	A release reads its own shape and the next one, because the libraries
//	inside it are the steps between the two - which is why the file holds six
//	for five releases. It was the table Revisions of the storage until
//	2026-12-04; exported for the tests of the storage and the reporter, which
//	count what the generator built.
//
// @implements SR_28@1.2.1
func RevisionAt(n int) storage.Revision {
	revisions := configured().Revisions
	n = min(max(n, 1), len(revisions))
	r := revisions[n-1]
	return storage.Revision{
		Roots:                   r.Sys1PerFeature,
		TestcasesPerRequirement: float64(r.TestCasesPerRequirement),
		TestresultsPerTestcase:  float64(r.RunsPerTestCase),
		FailedShare:             r.Failed,
		ChangedShare:            r.Changed,
		DraftShare:              r.Draft,
		ReviewShare:             r.Review,
		SettledShare:            r.Approved,
	}
}
