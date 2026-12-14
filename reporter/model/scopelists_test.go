package model

import (
	"slices"
	"sort"
	"strings"
	"testing"

	model "github.com/treporting/trace/storage"
)

// onceEach fails where a list names an entry twice.
func onceEach(t *testing.T, what string, list []string) {
	t.Helper()
	seen := map[string]bool{}
	for _, entry := range list {
		if seen[entry] {
			t.Errorf("%s names %q twice: %v", what, entry, list)
		}
		seen[entry] = true
	}
}

// sameSet fails where a list and what the data hold differ.
func sameSet(t *testing.T, what string, got []string, want map[string]bool) {
	t.Helper()
	var wanted []string
	for entry := range want {
		wanted = append(wanted, entry)
	}
	sorted := slices.Clone(got)
	sort.Strings(sorted)
	sort.Strings(wanted)
	if strings.Join(sorted, "|") != strings.Join(wanted, "|") {
		t.Errorf("%s lists %v, the data hold %v", what, sorted, wanted)
	}
}

// A scope answers the organizations, projects, subsystems, releases and
// libraries to choose from, each once.
//
//	Held against the hierarchy the data hold, and the libraries against the
//	release they are delivered into.
//
// @implements TC_41@1.1.1
func Test_TheScopeListsItsBaselinesOnce(t *testing.T) {

	readOnlyData(t, "tiny")
	scope := tinyFilter()

	config, err := GetConfiguration(scope)
	if err != nil {
		t.Fatalf("GetConfiguration: %v", err)
	}

	organizations, rprojects, releases, lprojects := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, organization := range model.SyntheticData.Organizations {
		organizations[organization.Name] = true
		if organization.Name != scope.Organization {
			continue
		}
		for _, rproject := range organization.RProjects {
			rprojects[rproject.Name] = true
			if rproject.Name != scope.RProject {
				continue
			}
			for _, release := range rproject.Releases {
				releases[release.Name] = true
			}
			for _, lproject := range rproject.LProjects {
				lprojects[lproject.Name] = true
			}
		}
	}

	for _, list := range []struct {
		what string
		got  []string
		want map[string]bool
	}{
		{"organizations", config.Organizations, organizations},
		{"rprojects", config.RProjects, rprojects},
		{"releases", config.Releases, releases},
		{"lprojects", config.LProjects, lprojects},
	} {
		onceEach(t, list.what, list.got)
		sameSet(t, list.what, list.got, list.want)
	}

	onceEach(t, "libraries", config.Libraries)
	if len(config.Libraries) == 0 || !slices.Contains(config.Libraries, scope.Library) {
		t.Errorf("libraries %v, want %s among them", config.Libraries, scope.Library)
	}
}

// The functions, features, priorities, safety classes, platforms, launches
// and streams of a scope are those its objects carry, each once, and no other.
//
//	At r5, where the requirements carry a function each and many share one -
//	the case of its test case. The priorities hold the same at r5 in
//	Test_GetPriorities_TheOnesTheObjectsCarry; the safety classes are those of
//	the hazards, which carry them down, in
//	Test_GetSafetyClassesAreTheHazardsClasses.
//
// @implements TC_42@1.1.1, TC_43@1.1.1
func Test_TheScopeListsWhatItsObjectsCarryOnce(t *testing.T) {

	readOnlyData(t, "tiny")
	scope := tinyFilter()
	scope.Level = "r5"

	roots, err := model.Data.Tree(scope)
	if err != nil {
		t.Fatalf("Tree: %v", err)
	}

	functions, features, platforms, launches, streams := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	carriers := map[string]int{}
	var walk func(r *model.EdgedbRequirement)
	walk = func(r *model.EdgedbRequirement) {
		if scope.Header.KeyOf(r.Level) == "r5" {
			for _, name := range model.EntriesOf(r.MFunction) {
				functions[name] = true
				carriers[name]++
			}
			for _, name := range model.EntriesOf(r.MFeature) {
				features[name] = true
			}
		}
		for _, line := range model.ListOf(r.MPlatformLaunch) {
			if platform, of := model.PlatformAndLaunches(line); platform != "" {
				platforms[platform] = true
				for _, launch := range of {
					launches[launch] = true
				}
			}
		}
		for _, tc := range r.TestedBy {
			if tc.Library == scope.Library && strings.TrimSpace(tc.Stream) != "" {
				streams[strings.TrimSpace(tc.Stream)] = true
			}
		}
		for _, below := range r.ParentOf {
			walk(below)
		}
	}
	for _, root := range roots {
		walk(root)
	}

	if len(functions) == 0 || len(features) == 0 || len(platforms) == 0 || len(launches) == 0 || len(streams) == 0 {
		t.Fatalf("the r5 objects carry %d functions, %d features, %d platforms, %d launches, %d streams - "+
			"a list compared with nothing says nothing", len(functions), len(features), len(platforms), len(launches), len(streams))
	}

	shared := ""
	for name, n := range carriers {
		if n > 1 {
			shared = name
			break
		}
	}
	if shared == "" {
		t.Fatalf("no function carried by two r5 requirements in %s/%s - the test says nothing", scope.Release, scope.Library)
	}

	gotFunctions, err := GetFunctions(scope)
	if err != nil {
		t.Fatalf("GetFunctions: %v", err)
	}
	gotFeatures, err := GetFeatures(scope)
	if err != nil {
		t.Fatalf("GetFeatures: %v", err)
	}
	onceEach(t, "functions", gotFunctions)
	sameSet(t, "functions", gotFunctions, functions)
	onceEach(t, "features", gotFeatures)
	sameSet(t, "features", gotFeatures, features)

	config, err := GetConfiguration(scope)
	if err != nil {
		t.Fatalf("GetConfiguration: %v", err)
	}
	var gotPlatforms, gotLaunches []string
	for _, p := range config.Platforms {
		gotPlatforms = append(gotPlatforms, p.Platform)
		gotLaunches = append(gotLaunches, p.Launches...)
	}
	onceEach(t, "platforms", gotPlatforms)
	sameSet(t, "platforms", gotPlatforms, platforms)
	sameSet(t, "launches", slices.Compact(slices.Sorted(slices.Values(gotLaunches))), launches)
	onceEach(t, "streams", config.Streams)
	sameSet(t, "streams", config.Streams, streams)

	t.Logf("%s carried by %d r5 requirements, listed once", shared, carriers[shared])
}
