//go:build unit

package extract

import (
	"testing"

	storages "github.com/treporting/trace/storage"
)

// A requirement without platforms and launches of its own holds wherever any
// of its parents holds, also through a parent that has none of its own; one
// with its own keeps it.
//
// @implements TC_6@1.2.1, TC_7@1.2.1
func Test_CarryPlatformLaunch(t *testing.T) {

	requirement := func(key, launch string) *storages.EdgedbRequirement {
		return &storages.EdgedbRequirement{ObjectKey: key, MPlatformLaunch: launch}
	}
	requirements := map[string]*storages.EdgedbRequirement{
		"TOOL_01": requirement("TOOL_01", "treporting=1_tools"),
		"TOOL_02": requirement("TOOL_02", "treporting=2_tools"),
		"TOOL_03": requirement("TOOL_03", "other=1_x"),
		"SR_01":   requirement("SR_01", ""),
		"SR_02":   requirement("SR_02", ""),
		"SR_03":   requirement("SR_03", ""),
	}
	sources := map[string][]string{
		"SR_01": {"TOOL_01@1.1.1", "TOOL_02@1.1.1"},
		"SR_02": {"SR_01@1.1.1"},
		"SR_03": {"TOOL_01@1.1.1"},
		// a requirement with its own value keeps it
		"TOOL_03": {"TOOL_01@1.1.1"},
	}

	e := &extractor{found: map[string]*storages.EdgedbRequirement{}}
	if err := e.carryMapped(nil, requirements, sources, "T046"); err != nil {
		t.Fatal(err)
	}

	for key, want := range map[string]string{
		"SR_01":   "treporting=1_tools,2_tools",
		"SR_02":   "treporting=1_tools,2_tools",
		"SR_03":   "treporting=1_tools",
		"TOOL_03": "other=1_x",
	} {
		if got := requirements[key].MPlatformLaunch; got != want {
			t.Errorf("%s: %q, want %q", key, got, want)
		}
	}
}

// Feature, function, priority and safety come down the same way, each on its
// own: a requirement takes from its parents only those it has none of its
// own for, and its originals stay as they were. Since 2026-12-03.
//
// @implements TC_4@1.2.1, TC_48@1.1.1
func Test_CarryFeatureFunctionPrioritySafety(t *testing.T) {

	requirements := map[string]*storages.EdgedbRequirement{
		"SYS_1": {ObjectKey: "SYS_1", Feature: "trace", MFeature: "trace", MFunction: "report",
			MPriority: "medium", MSafety: "QM", MPlatformLaunch: "treporting=1_demo"},
		"SYS_2": {ObjectKey: "SYS_2", MFeature: "filters", MFunction: "report", MPriority: "high",
			MPlatformLaunch: "treporting=1_demo"},
		//	nothing of its own: all from both parents
		"SR_1": {ObjectKey: "SR_1"},
		//	its own feature, the rest from the parent
		"SR_2": {ObjectKey: "SR_2", Feature: "export", MFeature: "export"},
		//	from SR_1, which has nothing of its own either
		"SR_3": {ObjectKey: "SR_3"},
	}
	sources := map[string][]string{
		"SR_1": {"SYS_1@1.1.1", "SYS_2@1.1.1"},
		"SR_2": {"SYS_1@1.1.1"},
		"SR_3": {"SR_1@1.1.1"},
	}

	e := &extractor{found: map[string]*storages.EdgedbRequirement{}}
	if err := e.carryMapped(nil, requirements, sources, "P048"); err != nil {
		t.Fatal(err)
	}

	type want struct{ feature, function, priority, safety string }
	for key, w := range map[string]want{
		"SR_1": {"trace\nfilters", "report", "high", "QM"},
		"SR_2": {"export", "report", "medium", "QM"},
		"SR_3": {"trace\nfilters", "report", "high", "QM"},
	} {
		r := requirements[key]
		if r.MFeature != w.feature || r.MFunction != w.function || r.MPriority != w.priority || r.MSafety != w.safety {
			t.Errorf("%s: mfeature %q mfunction %q mpriority %q msafety %q, want %q %q %q %q", key,
				r.MFeature, r.MFunction, r.MPriority, r.MSafety, w.feature, w.function, w.priority, w.safety)
		}
		if r.Feature != "" && key != "SR_2" || r.Function != "" || r.Priority != "" || r.Safety != "" {
			t.Errorf("%s: an original was written: %+v", key, r)
		}
	}
}

// The mapped value of a file's own platform_launch is written as the
// generator writes it, without the spaces around "="
func Test_OwnPlatformLaunchMapped(t *testing.T) {
	if got := storages.MergedPlatformLaunch("treporting = 1_tools, 2_tools", ""); got != "treporting=1_tools,2_tools" {
		t.Errorf("%q", got)
	}
}

// A test case takes the values of every requirement it verifies, and a test
// procedure those of every test case it carries out: the union of their
// functions and features, the highest priority. It took those of the first
// alone until 2026-12-09.
func Test_ATestTakesFromEveryParent(t *testing.T) {

	requirements := []*storages.EdgedbRequirement{
		{ObjectKey: "SR_1", MFeature: "feature-X", MFunction: "report", MPriority: "low", MSafety: "QM"},
		{ObjectKey: "SR_2", MFeature: "feature-Y", MFunction: "report", MPriority: "high"},
	}
	tc := &storages.EdgedbTest{ObjectKey: "TC_1"}
	inheritFromRequirements(tc, requirements, rankingsOf(nil))
	if tc.MFeature != "feature-X\nfeature-Y" || tc.MFunction != "report" || tc.MPriority != "high" || tc.MSafety != "QM" {
		t.Errorf("test case: mfeature %q mfunction %q mpriority %q msafety %q", tc.MFeature, tc.MFunction, tc.MPriority, tc.MSafety)
	}
	if tc.Feature != "" || tc.Function != "" || tc.Priority != "" || tc.Safety != "" {
		t.Errorf("test case: an original was written: %+v", tc)
	}

	other := &storages.EdgedbTest{ObjectKey: "TC_2", MFeature: "feature-Z", MPriority: "medium"}
	tp := &storages.EdgedbTest{ObjectKey: "a_test.go@Test_1"}
	inheritFromTests(tp, []*storages.EdgedbTest{tc, other}, rankingsOf(nil))
	if tp.MFeature != "feature-X\nfeature-Y\nfeature-Z" || tp.MPriority != "high" {
		t.Errorf("test procedure: mfeature %q mpriority %q", tp.MFeature, tp.MPriority)
	}

	//	one parent with a priority the three do not name keeps it
	alone := &storages.EdgedbTest{ObjectKey: "TC_3"}
	inheritFromRequirements(alone, []*storages.EdgedbRequirement{{ObjectKey: "SR_3", MPriority: "Medium"}}, rankingsOf(nil))
	if alone.MPriority != "Medium" {
		t.Errorf("one parent: mpriority %q, want Medium", alone.MPriority)
	}
}
