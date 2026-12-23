//go:build unit

package generator

import (
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/treporting/trace/generator/configuration"
	"github.com/treporting/trace/storage"
)

// the SYS.1 carry the launches of their release, and the later features their own
//
// The user's rule of 2026-10-17, over the five releases of small: one launch
// in releases 1 and 2, two in 3 and 4, three in 5. function-1 gains a feature
// from release 3 on, launched with 2 and 3, and another from release 5 on,
// launched with 3 - and neither stands in a release before.
// @implements TC_13@1.1.1, TC_51@1.1.1, TC_52@1.1.1
func Test_TheSys1CarryTheLaunchesOfTheirRelease(t *testing.T) {

	readOnlyData(t, "small")

	releaseOf := map[string]int{}
	for i, release := range storage.SyntheticData.Organizations[0].RProjects[0].Releases {
		releaseOf[release.Name] = i + 1
	}
	if len(releaseOf) != 5 {
		t.Fatalf("small has %d releases, the rule is written for 5", len(releaseOf))
	}

	//	the later features, read from the data and the configuration file
	//
	//	Only what the requirements name, so the test runs against any build of
	//	them: a feature of function-1 that release 1 does not hold is a later
	//	one, and the k-th of them by number is the k-th later feature of
	//	function-1 in the configuration file.
	inFirst := map[string]bool{}
	var later []string
	for _, r := range storage.SyntheticData.Requirements {
		if nameOf(r.Level) == "SYS.1" && r.Function == "function-1" && releaseOf[r.Release] == 1 {
			inFirst[r.Feature] = true
		}
	}
	for _, r := range storage.SyntheticData.Requirements {
		if nameOf(r.Level) == "SYS.1" && r.Function == "function-1" && !inFirst[r.Feature] && !slices.Contains(later, r.Feature) {
			later = append(later, r.Feature)
		}
	}
	featureNumber := func(feature string) int {
		_, n, _ := strings.Cut(feature, ".")
		number, _ := strconv.Atoi(n)
		return number
	}
	sort.Slice(later, func(i, j int) bool { return featureNumber(later[i]) < featureNumber(later[j]) })

	var configured1 []configuration.LaterFeature
	for _, f := range configured().LaterFeatures {
		if f.Function == 1 {
			configured1 = append(configured1, f)
		}
	}
	if len(later) != len(configured1) {
		t.Fatalf("function-1 gains %d features after release 1 (%v), the configuration file gives %d",
			len(later), later, len(configured1))
	}
	gained := map[string]configuration.LaterFeature{}
	for k, feature := range later {
		gained[feature] = configured1[k]
	}

	launches := configured().Launches
	seen := map[string]map[int]bool{}
	for _, r := range storage.SyntheticData.Requirements {
		if nameOf(r.Level) != "SYS.1" || r.Feature == "" {
			continue
		}
		release := releaseOf[r.Release]
		if seen[r.Feature] == nil {
			seen[r.Feature] = map[int]bool{}
		}
		seen[r.Feature][release] = true

		want := launchLinesOf(launches[min(release, len(launches))-1])
		if f, ok := gained[r.Feature]; ok && r.Function == "function-1" {
			want = launchLinesOf(f.Launches)
		}
		if r.MPlatformLaunch != want {
			t.Fatalf("SYS.1 %s of %s in release %d carries %q, want %q",
				r.ObjectKey, r.Feature, release, r.MPlatformLaunch, want)
		}
		//	the mapped value alone, the original empty
		if r.PlatformLaunch != "" {
			t.Fatalf("SYS.1 %s carries the original %q, want it empty", r.ObjectKey, r.PlatformLaunch)
		}
	}

	//	the example of the test cases: one launch in releases 1 and 2, two in
	//	3 and 4, three in 5; the first later feature of function-1 from
	//	release 3 on with 2 and 3
	for i, want := range []int{1, 1, 2, 2, 3} {
		if got := len(launches[min(i+1, len(launches))-1]); got != want {
			t.Errorf("release %d has %d launches, want %d", i+1, got, want)
		}
	}
	if first := configured1[0]; first.FromRelease != 3 || !slices.Equal(first.Launches, []int{2, 3}) {
		t.Errorf("the first later feature of function-1 comes from release %d with %v, want 3 with [2 3]", first.FromRelease, first.Launches)
	}

	for feature, f := range gained {
		for release := 1; release <= 5; release++ {
			if seen[feature][release] != (release >= f.FromRelease) {
				t.Errorf("%s stands in release %d: %v, want it from release %d on",
					feature, release, seen[feature][release], f.FromRelease)
			}
		}
	}
	if !seen["feature-1.1"][1] || !seen["feature-1.1"][5] {
		t.Error("feature-1.1 is missing from release 1 or 5")
	}
}

// launchLinesOf is the launches as the generator writes them, one line per
// platform:
// platform-1=1_branch-1,2_branch-1 and platform-2=1_branch-2,2_branch-2.
func launchLinesOf(launches []int) string {
	lines := []string{}
	for p := 1; p <= 2; p++ {
		names := []string{}
		for _, n := range launches {
			names = append(names, strconv.Itoa(n)+"_branch-"+strconv.Itoa(p))
		}
		lines = append(lines, "platform-"+strconv.Itoa(p)+"="+strings.Join(names, ","))
	}
	return strings.Join(lines, "\n")
}

// every requirement below a SYS.1 carries the launches of its parents
//
// Inherited like the priority: a requirement takes its parent's field, and one
// reached from several - three in ten SYS.2 - is launched wherever any of them
// is, so it carries the union.
// @implements TC_56@1.1.1
func Test_TheLaunchComesDownTheTree(t *testing.T) {

	readOnlyData(t, "small")

	parentsOf := map[*storage.EdgedbRequirement][]*storage.EdgedbRequirement{}
	for _, r := range storage.SyntheticData.Requirements {
		for _, child := range r.ParentOf {
			parentsOf[child] = append(parentsOf[child], r)
		}
	}

	merged := 0
	for child, parents := range parentsOf {
		want := ""
		for _, p := range parents {
			want = storage.MergedPlatformLaunch(want, p.MPlatformLaunch)
		}
		if child.MPlatformLaunch != want {
			t.Fatalf("%s %s carries %q, its %d parents %q",
				nameOf(child.Level), child.ObjectKey, child.MPlatformLaunch, len(parents), want)
		}
		if len(parents) > 1 {
			merged++
		}
	}
	if merged == 0 {
		t.Error("no requirement with more than one parent - the union is untested")
	}
	t.Logf("%d requirements with a parent, %d with several", len(parentsOf), merged)
}

// two platform/launch fields as one
// @implements TC_56@1.1.1
func Test_MergedPlatformLaunch(t *testing.T) {

	for _, tt := range []struct{ a, b, want string }{
		{"platform-1=1_branch-1\nplatform-2=1_branch-2", "platform-1=2_branch-1,3_branch-1\nplatform-2=2_branch-2,3_branch-2",
			"platform-1=1_branch-1,2_branch-1,3_branch-1\nplatform-2=1_branch-2,2_branch-2,3_branch-2"},
		{"platform-1=1_branch-1", "", "platform-1=1_branch-1"},
		{"", "platform-1=1_branch-1", "platform-1=1_branch-1"},
		{"platform-1=2_branch-1", "platform-1=2_branch-1", "platform-1=2_branch-1"},
		{"platform-1=1_branch-1", "platform-2=1_branch-2", "platform-1=1_branch-1\nplatform-2=1_branch-2"},
	} {
		if got := storage.MergedPlatformLaunch(tt.a, tt.b); got != tt.want {
			t.Errorf("MergedPlatformLaunch(%q, %q) = %q, want %q", tt.a, tt.b, got, tt.want)
		}
	}
}

// a new version where the launches change, not with every release
//
// The user's rule of 2026-10-17: releases 1 and 2 are version-1, 3 and 4
// version-2, 5 version-3 - on the requirements and on their tests alike.
// @implements TC_54@1.1.1
func Test_TheVersionChangesWithTheLaunches(t *testing.T) {

	readOnlyData(t, "small")

	want := map[string]string{}
	for i, release := range storage.SyntheticData.Organizations[0].RProjects[0].Releases {
		want[release.Name] = "version-" + strconv.Itoa([]int{1, 1, 2, 2, 3}[i])
	}

	checked := 0
	for _, r := range storage.SyntheticData.Requirements {
		if r.Version != want[r.Release] {
			t.Fatalf("%s %s in %s is %q, want %q", nameOf(r.Level), r.ObjectKey, r.Release, r.Version, want[r.Release])
		}
		for _, tc := range r.TestedBy {
			if tc.Version != want[tc.Release] {
				t.Fatalf("testcase %s in %s is %q, want %q", tc.ObjectKey, tc.Release, tc.Version, want[tc.Release])
			}
		}
		checked++
	}
	t.Logf("%d requirements in %v", checked, want)
}
