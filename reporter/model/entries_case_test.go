//go:build unit

package model

import (
	"slices"
	"strings"
	"testing"

	model "github.com/treporting/trace/storage"
)

// Two objects of a level whose features differ in upper and lower case
// alone are offered one feature - since 2026-12-30, as the filter finds them
// alike.
//
//	Three r5 requirements of the scope: two carry Trace and one TRACE. The
//	select offers the feature once, in the spelling first in sort order.
//
// @implements TC_237@1.1.1
func Test_GetFeatures_OffersEntriesAlikeInCaseOnce(t *testing.T) {

	freshData(t, "tiny")
	scope := tinyFilter()
	scope.Level = "r5"

	roots, err := model.Data.Tree(scope)
	if err != nil {
		t.Fatalf("Tree: %v", err)
	}

	//	three r5 requirements of the scope, found in the tree the lists read
	var marked []*model.EdgedbRequirement
	seen := map[string]bool{}
	var walk func(r *model.EdgedbRequirement)
	walk = func(r *model.EdgedbRequirement) {
		if len(marked) < 3 && scope.Header.KeyOf(r.Level) == "r5" && !seen[r.ObjectKey] {
			seen[r.ObjectKey] = true
			marked = append(marked, r)
		}
		for _, below := range r.ParentOf {
			walk(below)
		}
	}
	for _, root := range roots {
		walk(root)
	}
	if len(marked) < 3 {
		t.Fatalf("tiny holds %d r5 requirements in %s/%s, the test needs 3", len(marked), scope.Release, scope.Library)
	}

	//	set on the generated objects, which Tree copies on every call
	spelt := map[[2]string]string{
		{marked[0].ObjectKey, marked[0].Release}: "Trace",
		{marked[1].ObjectKey, marked[1].Release}: "Trace",
		{marked[2].ObjectKey, marked[2].Release}: "TRACE",
	}
	for _, r := range model.SyntheticData.Requirements {
		if feature, there := spelt[[2]string{r.ObjectKey, r.Release}]; there {
			r.MFeature = feature
		}
	}

	features, err := GetFeatures(scope)
	if err != nil {
		t.Fatalf("GetFeatures: %v", err)
	}
	var alike []string
	for _, f := range features {
		if strings.EqualFold(f, "trace") {
			alike = append(alike, f)
		}
	}
	if len(alike) != 1 || alike[0] != "TRACE" {
		t.Errorf("offers %v of TRACE and Trace, want TRACE once", alike)
	}
}

// a priority is spelt as the ranking spells it, one the ranking does not
// name as it came
//
// @implements TC_237@1.1.1
func Test_SpelledAsRanked(t *testing.T) {

	got := spelledAsRanked([]string{"High", "medium", "URGENT"}, []string{"low", "medium", "high"})
	want := []string{"high", "medium", "URGENT"}
	if !slices.Equal(got, want) {
		t.Errorf("spelledAsRanked = %v, want %v", got, want)
	}
}
