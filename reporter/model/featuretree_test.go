//go:build unit

package model

import (
	"testing"

	model "github.com/treporting/trace/storage"
)

// the trace of a feature as a tree
//
// The model of /requirements/features since 2026-10-18, built in its handler
// until then. The feature at the root, below it requirements of that feature.
// Its csv is the json's since 2026-12-09 - see answerCsv in routers.
func Test_GetFeatureTreeIsTheFeaturesTrace(t *testing.T) {

	readOnlyData(t, "small")

	organizations, err := model.Data.Hierarchy()
	if err != nil {
		t.Fatalf("Hierarchy: %v", err)
	}
	rproject := organizations[0].RProjects[0]
	scope := model.FilterTrace{
		Organization: organizations[0].Name, RProject: rproject.Name,
		Release:  rproject.Releases[len(rproject.Releases)-1].Name,
		LProject: rproject.LProjects[0].Name, Library: "*",
		Launch: "*", Platform: "*", Stream: "*",
		Feature: "feature-1.1",
	}

	root, err := GetFeatureTree(scope)
	if err != nil {
		t.Fatalf("GetFeatureTree: %v", err)
	}
	if root.ObjectKey != "feature-1.1" || root.Feature != "feature-1.1" || root.Level != "feature" {
		t.Errorf("the root is %q / %q / %q, want the feature", root.ObjectKey, root.Feature, root.Level)
	}
	if len(root.ParentOf) == 0 {
		t.Fatal("feature-1.1 has no requirement below it")
	}
	for _, r := range root.ParentOf {
		if !model.InList(r.Feature, "feature-1.1") {
			t.Fatalf("%s below feature-1.1 carries the features %q", r.ObjectKey, r.Feature)
		}
	}

	//	a feature nobody has: the root and nothing below it
	scope.Feature = "feature-9.9"
	empty, err := GetFeatureTree(scope)
	if err != nil {
		t.Fatalf("GetFeatureTree(unknown): %v", err)
	}
	if len(empty.ParentOf) != 0 {
		t.Errorf("feature-9.9 has %d requirements below it", len(empty.ParentOf))
	}
	t.Logf("feature-1.1: %d requirements at the top", len(root.ParentOf))
}

// the tree narrows by priority and safety class as the table does
//
//	The route read both keys and the tree applied neither until 2026-12-09:
//	measured on the generated data, feature-1.1 had 7 requirements at the top
//	under every priority and every class, while the table beside it went from
//	33 rows to none. A requirement with no priority is kept; a class means
//	that class.
func Test_GetFeatureTreeNarrowsByPriorityAndSafety(t *testing.T) {

	readOnlyData(t, "small")

	organizations, err := model.Data.Hierarchy()
	if err != nil {
		t.Fatalf("Hierarchy: %v", err)
	}
	rproject := organizations[0].RProjects[0]
	scope := model.FilterTrace{
		Organization: organizations[0].Name, RProject: rproject.Name,
		Release:  rproject.Releases[len(rproject.Releases)-1].Name,
		LProject: rproject.LProjects[0].Name, Library: "*",
		Launch: "*", Platform: "*", Stream: "*",
		Feature: "feature-1.1", Priority: "*", Safety: "*",
	}
	all, err := GetFeatureTree(scope)
	if err != nil {
		t.Fatalf("GetFeatureTree: %v", err)
	}

	priorities, classes := map[string]int{}, map[string]int{}
	for _, r := range all.ParentOf {
		priorities[r.MPriority]++
		classes[r.MSafety]++
	}
	if len(priorities) < 2 || len(classes) < 2 {
		t.Fatalf("feature-1.1 carries the priorities %v and the classes %v - "+
			"too few to tell a narrowing from none", priorities, classes)
	}

	for priority, want := range priorities {
		if priority == "" {
			continue
		}
		narrowed := scope
		narrowed.Priority = priority
		tree, err := GetFeatureTree(narrowed)
		if err != nil {
			t.Fatalf("GetFeatureTree(priority=%s): %v", priority, err)
		}
		if got := len(tree.ParentOf); got != want+priorities[""] {
			t.Errorf("priority=%s: %d requirements, want %d of it and %d with none",
				priority, got, want, priorities[""])
		}
	}
	for class, want := range classes {
		if class == "" {
			continue
		}
		narrowed := scope
		narrowed.Safety = class
		tree, err := GetFeatureTree(narrowed)
		if err != nil {
			t.Fatalf("GetFeatureTree(safety=%s): %v", class, err)
		}
		if got := len(tree.ParentOf); got != want {
			t.Errorf("safety=%s: %d requirements, want %d", class, got, want)
		}
	}
	t.Logf("feature-1.1: priorities %v, classes %v", priorities, classes)
}
