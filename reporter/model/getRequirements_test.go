//go:build unit

package model

import (
	"testing"

	generator "github.com/treporting/trace/generator"
	model "github.com/treporting/trace/storage"
)

//
// usage:
// execute all tests: go test -v
// execute all tests (including packages):
//	go test -v ./...
// execute selected test:
//	go test -v -run Test_GetRequirements_FilterFeature
// execute all tests with coverage result:
//	go test -v ./... -cover
//

// load trace
//
//	the feature tree of a feature
func Test_GetFeatureTree_FilterFeature(t *testing.T) {

	//var outputTable model.EdgedbTraceTable
	var requirements []*model.EdgedbRequirement

	readOnlyData(t, "tiny")

	// filter
	var filterTrace model.FilterTrace
	filterTrace.Header = model.SyntheticHead()
	filterTrace.Organization = "organization-1"
	filterTrace.RProject = "rproject-1.1"
	filterTrace.Release = "release-1.1.1"
	filterTrace.LProject = "lproject-1.1.1"
	filterTrace.Library = "library-1.1.1.1"
	filterTrace.Level = ""
	filterTrace.Launch = "1_branch-1"
	filterTrace.Platform = "platform-1"
	filterTrace.Function = ""
	filterTrace.Feature = ""
	filterTrace.Status = "Status"
	filterTrace.Platform = "platform-1"
	filterTrace.Stream = "stream-1"
	filterTrace.Coverage = ""
	/*
		filterTrace.Header = model.HeaderASPICE
		ssHeader := strings.Split(filterTrace.Header, ",")
		for i:=0; i < len(ssHeader); i++ {
			outputTable.Header = append(outputTable.Header, ssHeader[i])
		}
	*/
	//	one feature holds the roots of one revision - and, since 2026-10-08, the
	//	requirements that carry no feature at all come with it: the filter keeps
	//	an object whose field is empty, whatever was asked for. So expected is
	//	the count of those that do carry one, and everything beyond them has to
	//	carry none - which is the stronger half of this test.
	testTable := []struct {
		level    string
		feature  string
		expected int
	}{
		{"", "feature-1.1", generator.RevisionAt(1).Roots},
		{"", "feature-2.1", generator.RevisionAt(1).Roots},
	}

	for _, test := range testTable {

		// set filter
		filterTrace.Level = test.level
		filterTrace.Feature = test.feature

		// the feature tree, which filters on the feature at the level
		tree, err := GetFeatureTree(filterTrace)
		if err != nil {
			t.Errorf("GetFeatureTree(%v) error = %v", test.level, err)
			continue
		}
		requirements = tree.ParentOf

		withFeature := 0
		for _, r := range requirements {
			if r.MFeature == "" {
				continue
			}
			withFeature++
			if !model.FilterWantedEntry(r.MFeature, test.feature) {
				t.Errorf("%s carries %q, which is not %q",
					r.ObjectKey, r.MFeature, test.feature)
				break
			}
		}
		if withFeature != test.expected {
			t.Errorf("GetFeatureTree(%v, %v) = %v carrying a feature, expected %v",
				test.level, test.feature, withFeature, test.expected)
		}
	}
}

// Feature and function act on the level chosen alone, since 2026-12-03:
// GetRequirements answers the same with them as without, and the table and the
// feature tree ask them of the requirements at the level.
//
//	It held them against the roots before. In the real data the roots are
//	r1, which carries no feature, so every tree fell out and feature=Filter
//	on SR answered no rows.
func Test_GetRequirements_LevelAloneFilters(t *testing.T) {

	readOnlyData(t, "tiny")

	for _, level := range []string{"", "r2"} {
		filterTrace := tinyFilter()
		filterTrace.Level = level
		all, err := GetRequirements(filterTrace)
		if err != nil {
			t.Fatal(err)
		}

		filterTrace.Feature = "no-such-feature"
		filterTrace.Function = "no-such-function"
		filtered, err := GetRequirements(filterTrace)
		if err != nil {
			t.Fatal(err)
		}
		if len(all) == 0 || len(filtered) != len(all) {
			t.Errorf("level %q: %d requirements with feature and function, %d without",
				level, len(filtered), len(all))
		}
	}
}
