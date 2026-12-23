//go:build unit

package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/treporting/trace/generator/configuration"
	"github.com/treporting/trace/storage"
)

//
// Tests for the preset selection.
//
// PresetSizes only answers the sizes, it does not build any data. That is
// why even the largest preset can be checked here in no time, while
// generating it takes more than an hour (see the README of this service).
//

// the sizes of a preset are those configuration.yaml gives it
//
//	The values themselves are not written out here: they are the file's, and
//	a test that repeated them would have to change with every size changed
//	in it. What is checked is that a name answers its entry, whole, and that
//	a name no entry has answers tiny and says so.
//
// @implements TC_1@1.1.1, TC_2@1.1.1, TC_3@2.1.1
func Test_PresetSizes(t *testing.T) {

	c := configured()
	for name, entry := range c.Sizes {
		t.Run(name, func(t *testing.T) {
			sizes, known := PresetSizes(name)
			if !known {
				t.Errorf("PresetSizes(%q) does not know a name configuration.yaml has", name)
			}
			got := configuration.Size{
				Organizations: sizes.Organizations, RProjects: sizes.RProjects,
				LProjects: sizes.LProjects, Releases: sizes.Releases,
				LibrariesPerRelease: sizes.LibrariesPerRelease,
				Functions:           sizes.Functions, Features: sizes.Features, Streams: sizes.Streams,
				Components: sizes.ComponentsSwe3, UnitsPerComponent: sizes.UnitsPerComponentSwe3,
				RequirementsPerUnit: sizes.RequirementsPerUnitSwe3,
				Standards:           sizes.Standards, ClausesPerStandard: sizes.ClausesPerStandard,
				RepeatRuns: sizes.RepeatRuns,
			}
			if !reflect.DeepEqual(got, entry) {
				t.Errorf("PresetSizes(%q) = %+v,\nconfiguration.yaml says %+v", name, got, entry)
			}
			if !reflect.DeepEqual(sizes.Safety, c.SafetyRanking) ||
				!reflect.DeepEqual(sizes.SafetyOfHazards, c.SafetyClasses) {
				t.Errorf("PresetSizes(%q) ranks %v and classes %v, configuration.yaml %v and %v",
					name, sizes.Safety, sizes.SafetyOfHazards, c.SafetyRanking, c.SafetyClasses)
			}
		})
	}

	//	tiny, and said so - it was "the current sizes" until 2026-10-15,
	//	which were whatever ran before
	t.Run("an unknown name is tiny", func(t *testing.T) {
		sizes, known := PresetSizes("does-not-exist")
		tiny, _ := PresetSizes("tiny")
		if known {
			t.Error("PresetSizes(\"does-not-exist\") knows it")
		}
		if !reflect.DeepEqual(sizes, tiny) {
			t.Errorf("an unknown name gave %+v, tiny is %+v", sizes, tiny)
		}
	})
}

// the library counts a preset asks for are the ones the data has
//
//	LibrariesPerRelease is the only thing that decides how many libraries there
//	are. A maxCountLibraries stood beside it until 2026-10-10, set by all four
//	presets to a number of its own - 7, 7, 4, 8 - and read by nothing, so the
//	presets said one thing about this and the data said another. Nothing
//	compared the two, which is why this test is here and not a comment.
//
//	Counted off the generated data, per release, rather than off the table
//	again: a library belongs to the release its start falls into, and that is
//	what the gui groups by.
//
// @implements TC_9@1.1.1
func Test_PresetSizes_LibrariesPerReleaseReachTheData(t *testing.T) {

	tests := []struct {
		format   string
		releases int
		list     []int
		want     []int
	}{
		//	two releases, so two entries - the first subsystem delivers two
		//	libraries in the first and four in the second
		{format: "tiny", want: []int{2, 4}},
		{format: "small", want: []int{2, 3, 4, 5, 6}},
		{format: "medium", want: []int{2, 4, 6, 8, 10}},
		//	past the list the last entry, in every release
		{format: "tiny", releases: 4, list: []int{2, 4}, want: []int{2, 4, 4, 4}},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s-%d", tt.format, len(tt.want)), func(t *testing.T) {

			sizes := sizesOf(t, tt.format)
			if tt.releases > 0 {
				sizes.Releases = tt.releases
			}
			if tt.list != nil {
				sizes.LibrariesPerRelease = tt.list
			}

			//	the first subsystem of the first rproject is the one
			//	that delivers at a rising rate; every other one delivers
			//	other_lproject_libraries of configuration.yaml in every release
			lproject := storage.LProject{
				Name:      "lproject-1.1.1",
				Libraries: librariesPerRelease(sizes, "1.1.1"),
			}

			if len(tt.want) != sizes.Releases {
				t.Fatalf("the preset has %d releases and the test names %d",
					sizes.Releases, len(tt.want))
			}

			for r := 0; r < sizes.Releases; r++ {
				from, to := timeSpan(r, configured().ReleaseDays)
				release := storage.Release{
					Name:    releaseName(1, 1, r+1),
					StartAt: from,
					EndAt:   to,
				}

				if got := len(librariesOfRelease(lproject, release)); got != tt.want[r] {
					t.Errorf("%s has %d libraries, want %d", release.Name, got, tt.want[r])
				}
			}
		})
	}
}

// A preset builds the same data whatever was built before it.
//
//	The fault this file was rewritten for: the presets set package variables
//	and tiny set none, so tiny built after small built small's sizes under
//	tiny's name. A test of the router asked for small, and every test after it
//	that asked for tiny got small. The sizes are the preset's own now.
//
// @implements TC_4@1.1.1
func Test_APresetIsTheSameWhateverRanBefore(t *testing.T) {

	count := func(m *storage.SyntheticDataModel) [3]int {
		return [3]int{len(m.Requirements), len(m.Testcases), len(m.Testresults)}
	}

	var alone storage.SyntheticDataModel
	CreateSyntheticData("tiny", &alone)

	var before, after storage.SyntheticDataModel
	CreateSyntheticData("small", &before)
	CreateSyntheticData("tiny", &after)

	if count(&after) != count(&alone) {
		t.Errorf("tiny after small built %v, tiny alone %v", count(&after), count(&alone))
	}
	if after.Sizes.Releases != alone.Sizes.Releases || after.Sizes.Features != alone.Sizes.Features {
		t.Errorf("tiny after small carries the sizes %+v, tiny alone %+v", after.Sizes, alone.Sizes)
	}

	//	alike in every value and every date, not only in the counts
	if !reflect.DeepEqual(after, alone) {
		t.Error("tiny after small differs from tiny alone in some value")
	}
}

// withSize is the delivered configuration with one more size in it.
func withSize(t *testing.T, name, entry string) string {
	t.Helper()
	const sizes = "sizes:\n"
	delivered := string(configuration.Delivered)
	if !strings.Contains(delivered, sizes) {
		t.Fatal("configuration.yaml has no sizes")
	}
	return strings.Replace(delivered, sizes, sizes+"  "+name+": "+entry+"\n", 1)
}

// the file named on the command line takes the place of configuration.yaml
// @implements TC_5@1.1.1
func Test_UseConfigurationFile(t *testing.T) {

	path := filepath.Join(t.TempDir(), "configuration.yaml")
	own := withSize(t, "perf", "{organizations: 1, rprojects: 1, lprojects: 1, releases: 7, "+
		"libraries_per_release: [2], functions: 2, features: 2, streams: 1, components: 2, "+
		"units_per_component: 1, requirements_per_unit: 1, standards: 3, clauses_per_standard: 5}")
	own = strings.Replace(own, "release_days: 90", "release_days: 30", 1)
	own = strings.Replace(own, "per_parent: 2, orphans: 3,", "per_parent: 2, orphans: 4,", 1)
	if err := os.WriteFile(path, []byte(own), 0o600); err != nil {
		t.Fatal(err)
	}

	//	back to the built-in file for every test after this one
	t.Cleanup(func() {
		if err := UseConfiguration(configuration.UseDelivered()); err != nil {
			t.Fatal(err)
		}
	})

	if err := UseConfigurationFile(path); err != nil {
		t.Fatalf("UseConfigurationFile() error = %v", err)
	}
	if perf, known := PresetSizes("perf"); !known || perf.Releases != 7 {
		t.Errorf("perf = %d releases, known %v; want 7 from the named file", perf.Releases, known)
	}
	if from, to := timeSpan(0, configured().ReleaseDays); from != "2024-01-08" || to != "2024-02-06" {
		t.Errorf("the first release spans %s to %s, want 30 days from 2024-01-08", from, to)
	}
	if from, _ := timeSpan(1, configured().ReleaseDays); from != "2024-02-07" {
		t.Errorf("the second release starts %s, want the day after the first, 2024-02-07", from)
	}

	//	the levels of the named file are those the storage reads with
	if sys2 := LevelByName()["SYS.2"]; sys2.Orphans != 4 {
		t.Errorf("SYS.2 has %d orphans, want 4 from the named file", sys2.Orphans)
	}

	if err := UseConfigurationFile(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Error("a file that is not there was taken")
	}
}

// a size handed out is the caller's own
//
//	The lists come out of one file read once. A test that scales the
//	libraries of its copy must not scale them for every test after it, which
//	is the fault PresetSizes was rewritten for on 2026-10-15.
//
// @implements TC_4@1.1.1
func Test_PresetSizes_HandsOutACopy(t *testing.T) {

	first, _ := PresetSizes("small")
	first.LibrariesPerRelease[0] = 99
	first.Safety[0] = "X"

	second, _ := PresetSizes("small")
	if second.LibrariesPerRelease[0] == 99 || second.Safety[0] == "X" {
		t.Errorf("a change to one copy reached the next: %v, %v", second.LibrariesPerRelease, second.Safety)
	}
}

// a function carries its share of the features
//
//	The weights of configuration.yaml: function n the features of the size
//	times its weight, rounded; a function past the list the size's count; and
//	never none. Moved here from the storage on 2026-12-04 with the
//	weights, which only the generator read.
//
// @implements TC_11@1.1.1, TC_12@1.1.1
func Test_TheFunctionsCarryTheirShareOfTheFeatures(t *testing.T) {

	weights := configured().FunctionWeights
	for i, weight := range weights {
		want := max(1, int(10*weight+0.5))
		if got := featuresForFunction(10, i+1); got != want {
			t.Errorf("function %d of weight %v carries %d of 10 features, want %d", i+1, weight, got, want)
		}
	}
	if got := featuresForFunction(10, len(weights)+1); got != 10 {
		t.Errorf("a function past the weights carries %d features, want the size's 10", got)
	}

	//	the example of the test case: 1.5, 1.0 and 0.5 and a size of two
	//	features give three, two and one, and a function past the list two
	if !slices.Equal(weights, []float64{1.5, 1.0, 0.5}) {
		t.Fatalf("the file weighs the functions %v, the example is written for 1.5, 1.0 and 0.5", weights)
	}
	for n, want := range []int{3, 2, 1, 2} {
		if got := featuresForFunction(2, n+1); got != want {
			t.Errorf("function %d of a size of two features carries %d, want %d", n+1, got, want)
		}
	}
	//	a weight whose product with the features rounds to zero: the file
	//	holds none, 0.5 of one feature rounds up, so the test brings its own
	for _, c := range []struct {
		weight   float64
		features int
	}{{0.4, 1}, {0.04, 10}, {0, 10}} {
		if got := featuresWeighted([]float64{c.weight}, c.features, 1); got != 1 {
			t.Errorf("a weight of %v and %d features gives %d, want one feature", c.weight, c.features, got)
		}
	}
}

// every artifact sits where the file says: its module and its path are the
// file's, the placeholders filled
//
//	A placeholder stands for what fills it - a number, the name of a
//	component or of a unit, an extension of one of the two languages - so
//	the file's module and path are read as a pattern. Which extension goes
//	with which unit is Test_TheTestsSitInTheUnitTheyTest's.
//
// @implements TC_37@1.3.1
func Test_EveryArtifactSitsWhereTheFileSays(t *testing.T) {

	//	an extension of the languages of the file, one of the two
	extensionOf := func(of func(configuration.Language) string) string {
		var each []string
		for _, l := range configured().Languages {
			each = append(each, regexp.QuoteMeta(of(l)))
		}
		return "(" + strings.Join(each, "|") + ")"
	}

	//	the placeholders as QuoteMeta leaves them, and what may stand there
	var fills []string
	for placeholder, stands := range map[string]string{
		"rp": `\d+`, "lp": `\d+`, "p": `\d+`, "s": `\d+`, "f": `\d+`, "standard": `\d+`,
		"component": `component-[\d-]+`, "unit": `unit-[\d-]+`,
		"unit_ext":   extensionOf(func(l configuration.Language) string { return l.Unit }),
		"test_ext":   extensionOf(func(l configuration.Language) string { return l.Test }),
		"source_ext": extensionOf(func(l configuration.Language) string { return l.Source }),
	} {
		fills = append(fills, regexp.QuoteMeta("{"+placeholder+"}"), stands)
	}
	filled := strings.NewReplacer(fills...)
	pattern := func(template string) *regexp.Regexp {
		return regexp.MustCompile("^" + filled.Replace(regexp.QuoteMeta(template)) + "$")
	}
	type place struct{ module, path *regexp.Regexp }
	byKey := map[string]place{}
	for _, l := range configured().Levels {
		byKey[l.Key] = place{pattern(l.Module), pattern(l.Path)}
	}

	data := sharedDataOf(t, "small")
	checked := 0
	for _, a := range data.Artifacts {
		p, ok := byKey[a.Level]
		if !ok {
			t.Errorf("artifact %s of level %s, which the file does not have", a.Name, a.Level)
			continue
		}
		if !p.module.MatchString(a.ModuleID) || !p.path.MatchString(a.ModulePath) {
			t.Errorf("%s: module %s at %s, the file says %s at %s",
				a.Level, a.ModuleID, a.ModulePath, p.module, p.path)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no artifact checked")
	}
}

// a revision is the entry of the file, the last for every release past it
// @implements TC_67@1.1.1
func Test_RevisionAt(t *testing.T) {

	revisions := configured().Revisions
	for i, r := range revisions {
		got := RevisionAt(i + 1)
		if got.Roots != r.Sys1PerFeature || got.TestcasesPerRequirement != float64(r.TestCasesPerRequirement) ||
			got.TestresultsPerTestcase != float64(r.RunsPerTestCase) || got.FailedShare != r.Failed ||
			got.DraftShare != r.Draft || got.ReviewShare != r.Review || got.SettledShare != r.Approved {
			t.Errorf("RevisionAt(%d) = %+v, the file says %+v", i+1, got, r)
		}
	}
	if RevisionAt(len(revisions)+3) != RevisionAt(len(revisions)) {
		t.Error("a release past the list does not take the last revision")
	}
	if RevisionAt(0) != RevisionAt(1) {
		t.Error("revision 0 is not the first")
	}

	//	and in the data: every feature as many SYS.1 in a release as the
	//	revision of that release gives
	readOnlyData(t, "small")
	for o := range storage.SyntheticData.Organizations {
		for p := range storage.SyntheticData.Organizations[o].RProjects {
			for i, release := range storage.SyntheticData.Organizations[o].RProjects[p].Releases {
				perFeature := map[string]map[string]bool{}
				for _, r := range release.Requirements {
					if nameOf(r.Level) != "SYS.1" {
						continue
					}
					if perFeature[r.MFeature] == nil {
						perFeature[r.MFeature] = map[string]bool{}
					}
					perFeature[r.MFeature][r.ObjectText] = true
				}
				if len(perFeature) == 0 {
					t.Errorf("%s holds no SYS.1", release.Name)
				}
				want := RevisionAt(i + 1).Roots
				for feature, texts := range perFeature {
					if len(texts) != want {
						t.Errorf("%s: %s has %d SYS.1, revision %d gives %d", release.Name, feature, len(texts), i+1, want)
					}
				}
			}
		}
	}
}
