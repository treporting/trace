//go:build unit

package generator

import (
	"maps"
	"math"
	"math/big"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// countTree counts what a release holds, by level.
func countTree(release *storage.Release) map[string]int {
	per := map[string]int{}
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		per[nameOf(r.Level)]++
		for _, tc := range r.TestedBy {
			per[nameOf(tc.Level)]++
			for _, tr := range tc.ResultOf {
				per[nameOf(tr.Level)]++
			}
		}
		for _, c := range r.ParentOf {
			walk(c)
		}
	}
	for _, r := range release.Requirements {
		walk(r)
	}
	return per
}

// Test_BuildFromLevelsFollowsTheTable is the builder against its own table.
//
//	Every level with a PerItem above zero is built, every level with zero is
//	not, and the count of each is its multiplier times the number of roots -
//	which is the arithmetic a size target rests on, now on real output rather
//	than on the table alone.
//
// @implements TC_63@1.1.1
func Test_BuildFromLevelsFollowsTheTable(t *testing.T) {

	byTotal := GovernedByTotal()

	//	the third revision, which has both testcases and testresults
	shape := RevisionAt(3)

	for _, roots := range []int{1, 4, 40} {

		var data storage.SyntheticDataModel
		var release storage.Release
		var objectID int64

		ctx := buildContext{
			sizes:        sizesOf(t, "tiny"),
			organization: "organization-1", project: "release-1.1.1",
			baseline: "baseline-1", revision: "revision-1", version: "version-1",
			function: "function-1", feature: "feature-1.1",
			stream: 1, lproject: 1,
			shape: shape,
		}
		BuildFromLevels(&data, &release, ctx, &objectID, roots)

		built := countTree(&release)
		mult := MultipliersFor(shape)

		names := make([]string, 0, len(Levels))
		for _, l := range Levels {
			names = append(names, l.Name)
		}
		sort.Strings(names)

		for _, l := range Levels {
			expected := float64(roots) * mult[l.Name]
			builtN := float64(built[l.Name])

			//	a level with a count of its own, and everything under it
			//
			//	The multipliers are ratios and cannot describe a level that
			//	stops at a number: SWE.2 is the components and twenty more,
			//	and SWE.5 under it follows that rather than the tree.
			if byTotal[l.Name] {
				continue
			}

			if mult[l.Name] == 0 {
				if builtN != 0 {
					t.Errorf("%d roots: %q has multiplier 0 and %v came out",
						roots, l.Name, builtN)
				}
				continue
			}

			//	the carry rounds, so one item either way is the grain
			if math.Abs(builtN-expected) > 1 {
				t.Errorf("%d roots: %q built %v, the multiplier %v says %v",
					roots, l.Name, builtN, mult[l.Name], expected)
			}
		}

		//	and no key names two objects
		//
		//	The key and not the id: an id counts per DOORS module from 1, so
		//	every module has a 1. PREFIX:ID is what is unique.
		seen := map[string]bool{}
		var check func(r *storage.EdgedbRequirement)
		check = func(r *storage.EdgedbRequirement) {
			if seen[r.ObjectKey] {
				t.Errorf("%d roots: ObjectKey %s twice", roots, r.ObjectKey)
			}
			seen[r.ObjectKey] = true
			for _, tc := range r.TestedBy {
				if seen[tc.ObjectKey] {
					t.Errorf("%d roots: ObjectKey %s twice", roots, tc.ObjectKey)
				}
				seen[tc.ObjectKey] = true
				for _, tr := range tc.ResultOf {
					seen[tr.ObjectKey] = true
				}
			}
			for _, c := range r.ParentOf {
				check(c)
			}
		}
		for _, r := range release.Requirements {
			check(r)
		}
	}
}

// Test_BuildFromLevelsBuildsSWE5 is the two levels that were never built.
//
//	SWE.5 TC and SWE.5 TR SiL sat in the table with a PerItem of 0 - rows the
//	generator walked past. They now carry the same PerItem as SWE.4 and
//	SWE.6, and this reads the table as it stands rather than patching it.
//
// @implements TC_63@1.1.1
func Test_BuildFromLevelsBuildsSWE5(t *testing.T) {

	//	with sizes, because both counts now come from one
	//
	//	SWE.2 stops at twenty plus the components and SWE.3 at the units times
	//	maxCountRequirementsPerUnitSwe3. Left at the bare defaults - two
	//	components of one unit each, one requirement per unit - the design comes
	//	out at two and the architecture at twenty-two, and the relation this
	//	asserts is upside down for want of a size rather than for a reason.
	var data storage.SyntheticDataModel
	var release storage.Release
	var objectID int64
	BuildFromLevels(&data, &release, buildContext{
		sizes:        sizesOf(t, "small"),
		organization: "organization-1", project: "p", baseline: "b", revision: "r", version: "v",
		function: "function-1", feature: "feature-1.1", stream: 1, lproject: 1,
		shape: RevisionAt(3),
	}, &objectID, 4)

	built := countTree(&release)
	for _, name := range []string{"SWE.5 TC", "SWE.5 TR SiL"} {
		if built[name] == 0 {
			t.Errorf("%q is in the table with a PerItem and nothing was built", name)
		}
	}

	//	how the two compare is asked of the whole data, not of one tree
	//
	//	BuildFromLevels makes a builder of its own per call, so a test that
	//	walks the trees here gives each of them its own budget and every count
	//	comes out multiplied by the number of trees. See
	//	Test_TheUnitTestsOutnumberTheIntegrationTests.
	t.Logf("SWE.5 TC %d, SWE.5 TR SiL %d, beside SWE.4 TC %d and SWE.4 TR MiL %d",
		built["SWE.5 TC"], built["SWE.5 TR SiL"],
		built["SWE.4 TC"], built["SWE.4 TR MiL"])
}

// Test_ABaselineIsHandedOutOnce holds the rule the artifacts table shows:
// a baseline names one revision of a module, so no module carries the same
// baseline at two revisions. A module revised again before the next release
// passed through a state no release labelled, and that artifact has none.
// @implements TC_22@1.1.1
func Test_ABaselineIsHandedOutOnce(t *testing.T) {
	data := *sharedDataOf(t, heavyPreset(t))

	if len(data.Artifacts) == 0 {
		t.Fatal("no artifacts were built")
	}

	revisions := map[string]map[string]bool{}
	for _, a := range data.Artifacts {
		if a.Baseline == "" {
			continue
		}
		key := a.Organization + "|" + a.Project + "|" + a.ModuleID + "|" +
			a.Baseline + "|" + a.Name
		if revisions[key] == nil {
			revisions[key] = map[string]bool{}
		}
		revisions[key][a.Revision] = true
	}

	for key, revs := range revisions {
		if len(revs) > 1 {
			t.Errorf("%s carries %d revisions under one baseline, %v",
				key, len(revs), revs)
		}
	}

	//	and a revision no release labels stands in no baseline: a revision of
	//	a module is labelled or not, never both
	labelled := map[string]bool{}
	for _, a := range data.Artifacts {
		if a.Baseline != "" {
			labelled[a.Organization+"|"+a.Project+"|"+a.ModuleID+"|"+a.Revision] = true
		}
	}
	unlabelled := 0
	for _, a := range data.Artifacts {
		if a.Baseline != "" {
			continue
		}
		unlabelled++
		if labelled[a.Organization+"|"+a.Project+"|"+a.ModuleID+"|"+a.Revision] {
			t.Errorf("%s %s at %s stands in no baseline and in one", a.Project, a.ModuleID, a.Revision)
		}
	}
	if unlabelled == 0 {
		t.Error("every revision stands in a baseline - none was revised between two releases")
	}
	t.Logf("%d artifacts, %d module-baseline pairs, each at one revision, %d in no baseline",
		len(data.Artifacts), len(revisions), unlabelled)
}

// Test_AModuleHasOneRevisionPerBaseline holds the other half of it: a
// revision is a state of the whole module, so the objects a module has in
// one baseline are all at the same revision - not split over the revisions
// the module happened to gain while they were being built.
//
// A baseline is the release, or the library where the module is delivered
// per library: each library is a revision on since 2026-10-19, the user's
// rule, so the objects of one release stand at as many revisions as it has
// libraries - one per library.
// @implements TC_23@1.1.1
func Test_AModuleHasOneRevisionPerBaseline(t *testing.T) {
	data := *sharedDataOf(t, heavyPreset(t))

	revisions := map[string]map[string]bool{}
	add := func(organization, project, module, release, library, revision string) {
		key := organization + "|" + project + "|" + module + "|" + release + "|" + library
		if revisions[key] == nil {
			revisions[key] = map[string]bool{}
		}
		revisions[key][revision] = true
	}
	for _, r := range data.Requirements {
		add(r.Organization, r.Project, r.ModuleID, r.Release, r.Library, r.Revision)
	}
	//	the test cases and procedures as well, and the results a baseline
	//	holds - an earlier run of a repeated test stands in none
	//
	//	By their requirement: the lists of the data set do not hold every copy
	//	of a library.
	seenTest := map[*storage.EdgedbTest]bool{}
	seenResult := map[*storage.EdgedbTestresult]bool{}
	for _, r := range data.Requirements {
		for _, tc := range r.TestedBy {
			if tc == nil || seenTest[tc] {
				continue
			}
			seenTest[tc] = true
			add(tc.Organization, tc.Project, tc.ModuleID, tc.Release, tc.Library, tc.Revision)
			for _, tr := range tc.ResultOf {
				if tr == nil || seenResult[tr] {
					continue
				}
				seenResult[tr] = true
				if tr.Library == "" && LevelByName()[nameOf(tr.Level)].PerLibrary {
					continue
				}
				add(tr.Organization, tr.Project, tr.ModuleID, tr.Release, tr.Library, tr.Revision)
			}
		}
	}

	if len(revisions) == 0 {
		t.Fatal("no requirements were built")
	}
	for key, revs := range revisions {
		if len(revs) > 1 {
			t.Errorf("%s holds requirements at %d revisions, %v",
				key, len(revs), revs)
		}
	}
	t.Logf("%d module-baseline pairs, each at one revision", len(revisions))
}

// Test_TheSysRequirementsAreApprovedInTheLastRelease holds what the level
// table marks with SettledAtTheEnd: the SYS requirements are done by the
// end, whatever share the revision hands the rest. SYS.3=SWE.1 is not one of
// them - it sits on the software side, in store s-2.
// @implements TC_106@1.1.1
func Test_TheSysRequirementsAreApprovedInTheLastRelease(t *testing.T) {
	data := *sharedDataOf(t, heavyPreset(t))

	//	the last release of each rproject
	//
	//	Read off the two fields the row carries, not cut out of the baseline
	//	name: "R150" named the release and the organization and nothing else
	//	until 2026-12-03, and release-1.1.5 holding the numbers of its
	//	rproject is no reason to read them out of it.
	last := map[string]string{}
	for _, r := range data.Requirements {
		key := r.Organization + "/" + r.Project
		if r.Release > last[key] {
			last[key] = r.Release
		}
	}

	marked := map[string]bool{}
	for _, lvl := range Levels {
		if lvl.SettledAtTheEnd {
			marked[lvl.Name] = true
		}
	}
	if len(marked) == 0 {
		t.Fatal("no level is marked SettledAtTheEnd")
	}

	counted := map[string]int{}
	for _, r := range data.Requirements {
		if r.Release != last[r.Organization+"/"+r.Project] {
			continue
		}
		if !marked[nameOf(r.Level)] {
			continue
		}
		counted[nameOf(r.Level)]++
		if r.MStatus != "approved" {
			t.Errorf("%s in the last release %s is %q, want approved",
				nameOf(r.Level), r.Release, r.MStatus)
		}
	}

	for name := range marked {
		if counted[name] == 0 {
			t.Errorf("level %q is marked but built nothing in a last release", name)
		}
	}
	t.Logf("levels approved at the end: %v", counted)
}

// Test_TheOrphansHangFromNothing holds what the level table asks for with
// Orphans: a count of requirements per release that have no parent, so a
// report about traceability has something to find.
// @implements TC_15@1.1.1
func Test_TheOrphansHangFromNothing(t *testing.T) {
	data := *sharedDataOf(t, heavyPreset(t))

	//	which requirements are somebody's child
	kind := map[*storage.EdgedbRequirement]bool{}
	for _, r := range data.Requirements {
		for _, c := range r.ParentOf {
			kind[c] = true
		}
	}

	//	the roots have no parent either and are not orphans - they are the
	//	level the table hangs nothing above
	roots := map[string]bool{}
	for _, lvl := range Levels {
		if lvl.Under == "" {
			roots[lvl.Name] = true
		}
	}

	without := map[string]int{}
	//	by release, project and level, the texts - a copy in every library is
	//	one requirement
	perRelease := map[[3]string]map[string]bool{}
	for _, r := range data.Requirements {
		if kind[r] || roots[nameOf(r.Level)] {
			continue
		}
		without[nameOf(r.Level)]++
		at := [3]string{r.Release, r.Project, nameOf(r.Level)}
		if perRelease[at] == nil {
			perRelease[at] = map[string]bool{}
		}
		perRelease[at][r.ObjectText] = true
		if r.MPriority != "" || r.MSafety != "" {
			t.Errorf("%s %q has priority %q and safety %q - an orphan has no tree to hand them down",
				nameOf(r.Level), r.ObjectKey, r.MPriority, r.MSafety)
		}

		//	an orphan differs from its siblings in one way only
		if r.MFunction != "" || r.MFeature != "" {
			t.Errorf("%s %q has function %q and feature %q - those come down "+
				"the tree, and an orphan has no tree above it",
				nameOf(r.Level), r.ObjectKey, r.MFunction, r.MFeature)
		}
		if r.Release == "" || r.Revision == "" || r.ModuleID == "" {
			t.Errorf("%s %q is missing baseline, revision or module: %q %q %q",
				nameOf(r.Level), r.ObjectKey, r.Release, r.Revision, r.ModuleID)
		}
	}

	for _, lvl := range Levels {
		if lvl.Orphans <= 0 {
			if without[lvl.Name] != 0 {
				t.Errorf("%s asks for no orphans and %d requirements have no parent",
					lvl.Name, without[lvl.Name])
			}
			continue
		}
		if without[lvl.Name] == 0 {
			t.Errorf("%s asks for %d orphans per release and none were built",
				lvl.Name, lvl.Orphans)
		}
		if without[lvl.Name]%lvl.Orphans != 0 {
			t.Errorf("%s asks for %d orphans per release and built %d, which is "+
				"not a whole number of releases", lvl.Name, lvl.Orphans, without[lvl.Name])
		}
	}
	//	exactly the count of the file in every release and project that holds
	//	the level
	for at, texts := range perRelease {
		if want := LevelByName()[at[2]].Orphans; len(texts) != want {
			t.Errorf("%s %s: %d %s without a parent, want %d", at[0], at[1], len(texts), at[2], want)
		}
	}
	t.Logf("requirements without a parent, the roots aside: %v", without)
}

// Test_TheStatusMovesFromLibraryToLibrary holds what the libraries of a
// release are for: they are the steps from one revision towards the next, so
// over them the writing matures and the testing catches up rather than
// jumping at the release boundary.
// @implements TC_98@1.1.1, TC_104@1.1.1
func Test_TheStatusMovesFromLibraryToLibrary(t *testing.T) {
	data := *sharedDataOf(t, heavyPreset(t))

	//	the libraries of one release of one subsystem, in order
	share := map[string]map[string]int{}
	result := map[string]map[string]int{}
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if r.Library != "" && r.Release == "release-1.1.3" && r.Project == "lproject-1.1.1" {
			if share[r.Library] == nil {
				share[r.Library] = map[string]int{}
			}
			share[r.Library][r.MStatus]++
		}
		for _, c := range r.TestedBy {
			for _, x := range c.ResultOf {
				if x.Library == "" || x.Release != "release-1.1.3" || x.Project != "lproject-1.1.1" {
					continue
				}
				if result[x.Library] == nil {
					result[x.Library] = map[string]int{}
				}
				result[x.Library][x.MStatus]++
			}
		}
		for _, c := range r.ParentOf {
			walk(c)
		}
	}
	for _, r := range data.Requirements {
		walk(r)
	}

	if len(share) < 2 {
		t.Fatalf("%d libraries hold requirements, too few to show a move", len(share))
	}

	//	in the order the libraries were made, read off the subsystem
	//
	//	It sorted on a numberAtEnd helper, now deleted, which read the 7 out of
	//	"o-1.rp-1.lp-1.l-7". A library was called "v1.24.33.1" from 2026-10-11
	//	to 2026-11-10, and the number at the end was the counter within its
	//	week, so it was 1 for almost every one of them: every key sorted equal,
	//	sort.Slice is not stable, and which library came out first and last was the order of a
	//	map. The test went on passing for a day on that - until a change to the
	//	stream names shifted the iteration enough to put the last library
	//	first.
	//
	//	The subsystem holds them in the order it made them, so that is the
	//	order. Nothing is sorted here at all any more.
	var names []string
	for _, o := range data.Organizations {
		for _, rp := range o.RProjects {
			for _, lp := range rp.LProjects {
				if lp.Name != "lproject-1.1.1" {
					continue
				}
				for _, l := range lp.Libraries {
					if share[l.Name] != nil {
						names = append(names, l.Name)
					}
				}
			}
		}
	}
	if len(names) != len(share) {
		t.Fatalf("%d libraries hold requirements and %d of them are the subsystem's; "+
			"a library that is in neither list would make this test read the wrong two",
			len(share), len(names))
	}

	first, last := names[0], names[len(names)-1]

	//	the writing matures
	if share[last]["approved"] <= share[first]["approved"] {
		t.Errorf("approved goes from %d in %s to %d in %s - it has to grow",
			share[first]["approved"], first, share[last]["approved"], last)
	}
	if share[last]["draft"] >= share[first]["draft"] {
		t.Errorf("draft goes from %d in %s to %d in %s - it has to shrink",
			share[first]["draft"], first, share[last]["draft"], last)
	}

	//	and the testing catches up
	quote := func(name string) float64 {
		f, p := result[name]["failed"], result[name]["passed"]
		if f+p == 0 {
			return 0
		}
		return float64(f) / float64(f+p)
	}
	if quote(last) >= quote(first) {
		t.Errorf("the failure rate goes from %.2f in %s to %.2f in %s - it has to fall",
			quote(first), first, quote(last), last)
	}
	t.Logf("%s: draft %d approved %d, failed %.0f%%   %s: draft %d approved %d, failed %.0f%%",
		first, share[first]["draft"], share[first]["approved"], 100*quote(first),
		last, share[last]["draft"], share[last]["approved"], 100*quote(last))
}

// Test_ATestGoesWhereItsRequirementWent holds the delivery together: a
// testcase and its results belong to the library its requirement was
// delivered in.
//
//	Dealt out on their own they landed somewhere else, and filtering on a
//	library then kept a requirement without its tests - whole libraries came
//	out with no testcase at all.
//
// @implements TC_71@1.1.1
func Test_ATestGoesWhereItsRequirementWent(t *testing.T) {
	data := *sharedDataOf(t, heavyPreset(t))

	checked := 0
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		for _, tc := range r.TestedBy {
			if r.Library != "" {
				checked++
				if tc.Library != r.Library {
					t.Errorf("requirement %s is in %q and its testcase %s in %q",
						r.ObjectKey, r.Library, tc.ObjectKey, tc.Library)
				}
			}
			//	a delivered run goes where its testcase went
			//
			//	Only a delivered one. A library is a baseline taken at one
			//	revision of the artifact, so of several runs of a testcase
			//	only the last is in it; the earlier ones are in the system and
			//	in no delivery, which is said by having no library.
			//	InNoBaseline tells that apart from a level that has no
			//	libraries at all.
			for _, tr := range tc.ResultOf {
				if storage.InNoBaseline(nameOf(tr.Level), tr.Library) {
					continue
				}
				if tc.Library != "" && tr.Library != tc.Library {
					t.Errorf("testcase %s is in %q and its delivered result %s in %q",
						tc.ObjectKey, tc.Library, tr.ObjectKey, tr.Library)
				}
			}
		}
		for _, k := range r.ParentOf {
			walk(k)
		}
	}
	for _, r := range data.Requirements {
		walk(r)
	}

	if checked == 0 {
		t.Fatal("no requirement with a library carries a testcase")
	}
	t.Logf("%d testcases hang from a requirement with a library, each in the same one", checked)
}

// data with the repeat runs switched on
//
//	RepeatRuns is off in every preset, so a test about two runs of a testcase
//	turns it on. Six tests only read such data, so they share one copy, held
//	like the rest of readOnlyData: each generated it for itself until
//	2026-12-23, 10 to 13 s apiece without -race.
func readOnlyRepeating(t *testing.T, format string) {
	t.Helper()

	readOnlyDataWith(t, format+", repeating", format, func(s *storage.SyntheticSizeSet) { s.RepeatRuns = true })
}

// how many results the table allows per testcase of this level
//
// The same arithmetic countFor does: the level's PerItem times the runs the
// revision asks for, capped at one while RepeatRuns is off.
func resultsAllowedPerTestcase(level string, repeating bool) map[int][]string {

	below := LevelByName()[level]
	allowed := map[int][]string{}

	for i, revision := range allRevisions() {
		runs := revision.TestresultsPerTestcase
		if !repeating && runs > 1 {
			runs = 1
		}
		n := int(below.PerItem * runs)
		allowed[n] = append(allowed[n], strconv.Itoa(i+1))
	}

	return allowed
}

// the generated data follows the revision, not the level table alone
//
//	countFor multiplies a test level's PerItem by the shape of the revision:
//	TestcasesPerRequirement for a testcase level, TestresultsPerTestcase for a
//	results level. So the table's PerItem is a base factor for those two kinds
//	and not the count, and reading the table alone says the wrong thing - 1
//	result per testcase where the data has 2.
//
//	MultipliersFor in multipliers_test.go is that arithmetic on the table.
//	Nothing checked that the data obeys it, which is why the question
//	"where does the second result come from" had to be dug out of the
//	generator rather than read off a test.
//
// @implements TC_64@2.1.1, TC_95@1.1.1
func Test_TheDataFollowsTheRevisionShape(t *testing.T) {

	for _, repeated := range []bool{false, true} {
		t.Run(map[bool]string{false: "one run", true: "repeating"}[repeated], func(t *testing.T) {

			if repeated {
				readOnlyRepeating(t, "small")
			} else {
				readOnlyData(t, "small")
			}

			const level = "SWE.4 TC"

			perLibrary := map[string]map[int]int{}
			walkFromRoots(func(r *storage.EdgedbRequirement) {
				for _, tc := range r.TestedBy {
					if nameOf(tc.Level) != level || tc.Library == "" {
						continue
					}
					if perLibrary[tc.Library] == nil {
						perLibrary[tc.Library] = map[int]int{}
					}
					perLibrary[tc.Library][len(tc.ResultOf)]++
				}
			})

			if len(perLibrary) == 0 {
				t.Fatalf("no %s with a library; the rest of this test would pass on nothing", level)
			}

			allowed := resultsAllowedPerTestcase("SWE.4 TR MiL", repeated)

			for lib, counts := range perLibrary {

				//	one library, one count
				//
				//	A library is a snapshot, and every testcase in it was run
				//	as often as the revision of that snapshot says. A mix
				//	would mean the count comes from somewhere else as well.
				if len(counts) != 1 {
					t.Errorf("%s has testcases with %v results each; a library has one revision", lib, counts)
					continue
				}
				for n := range counts {
					if _, ok := allowed[n]; !ok {
						t.Errorf("%s has %d results per testcase, which no revision allows: %v", lib, n, allowed)
					}
				}
			}

			//	and every other test level the same way: per test case the
			//	results, one count per library - or per release where the level
			//	is not delivered per library - and one some revision gives
			resultLevel := map[string]string{}
			for _, l := range configured().Levels {
				if l.Category == "Testreport" {
					resultLevel[l.Under] = l.Name
				}
			}
			type at struct{ level, baseline string }
			results := map[at]map[int]int{}
			walkFromRoots(func(r *storage.EdgedbRequirement) {
				for _, tc := range r.TestedBy {
					name := nameOf(tc.Level)
					if _, tested := resultLevel[name]; !tested {
						continue
					}
					k := at{name, tc.Library}
					if k.baseline == "" {
						k.baseline = tc.Release
					}
					if results[k] == nil {
						results[k] = map[int]int{}
					}
					results[k][len(tc.ResultOf)]++
				}
			})
			for k, counts := range results {
				allowed := resultsAllowedPerTestcase(resultLevel[k.level], repeated)
				if len(counts) != 1 {
					t.Errorf("%s in %s: test cases with %v results each, want one count", k.level, k.baseline, counts)
					continue
				}
				for n := range counts {
					if _, ok := allowed[n]; !ok {
						t.Errorf("%s in %s: %d results per test case, which no revision gives: %v", k.level, k.baseline, n, allowed)
					}
				}
			}
			t.Logf("%d test levels and baselines held to one count of results", len(results))

			//	the ladder, in the log so the next reader does not measure it
			for _, lib := range []string{
				"library-1.1.1.1", "library-1.1.1.3", "library-1.1.1.6", "library-1.1.1.10",
			} {
				for n := range perLibrary[lib] {
					t.Logf("%-20s %d results per %s   (revisions %s)",
						lib, n, level, strings.Join(allowed[n], ", "))
				}
			}
		})
	}
}

// RepeatRuns decides whether a testcase is run more than once
//
//	Off, every testcase has one run whatever the revision asks for, which is
//	what keeps the result levels from being built twice for runs that are in
//	no baseline. On, it has as many as the revision says.
//
// @implements TC_94@1.1.1, TC_95@1.1.1
func Test_RepeatRunsDecidesTheNumberOfRuns(t *testing.T) {

	countThem := func(t *testing.T) map[int]int {
		t.Helper()
		out := map[int]int{}
		walkFromRoots(func(r *storage.EdgedbRequirement) {
			for _, tc := range r.TestedBy {
				if nameOf(tc.Level) == "SWE.4 TC" && tc.Library != "" {
					out[len(tc.ResultOf)]++
				}
			}
		})
		return out
	}

	t.Run("off", func(t *testing.T) {
		readOnlyData(t, "small")
		for n := range countThem(t) {
			if n > 1 {
				t.Errorf("%d results on one testcase with the repeats switched off", n)
			}
		}
		t.Logf("results per testcase: %v", countThem(t))
	})

	t.Run("on", func(t *testing.T) {
		readOnlyRepeating(t, "small")
		more := 0
		for n, howOften := range countThem(t) {
			if n > 1 {
				more += howOften
			}
		}
		if more == 0 {
			t.Error("not one testcase was run twice with the repeats switched on")
		}
		t.Logf("results per testcase: %v", countThem(t))

		//	each run one revision on from the run before
		minor := func(revision string) int {
			n, _ := strconv.Atoi(revision[strings.LastIndex(revision, ".")+1:])
			return n
		}
		runs, wrong := 0, 0
		walkFromRoots(func(r *storage.EdgedbRequirement) {
			for _, tc := range r.TestedBy {
				if nameOf(tc.Level) != "SWE.4 TC" || tc.Library == "" || len(tc.ResultOf) < 2 {
					continue
				}
				revisions := []int{}
				for _, tr := range tc.ResultOf {
					revisions = append(revisions, minor(tr.Revision))
				}
				slices.Sort(revisions)
				runs++
				for i := 1; i < len(revisions); i++ {
					if revisions[i] != revisions[i-1]+1 {
						wrong++
						if wrong <= 3 {
							t.Errorf("%s in %s: its runs stand at the revisions %v, want each one on", tc.ObjectKey, tc.Library, revisions)
						}
						break
					}
				}
			}
		})
		if wrong > 0 {
			t.Errorf("%d of %d test cases run more than once skip a revision", wrong, runs)
		}
	})
}

// an artifact holds one result per revision and system
//
//	A requirement, a testcase and a test result each sit in an artifact, and
//	the artifact has a revision with which it is stored in a system. So there
//	cannot be two results of one testcase in the same artifact at the same
//	revision in the same system - the two would not be tellable apart.
//
//	That is what the generator did: all 14400 pairs of -synthetic small were
//	the same module at revision 0.1 in system s-7 in the same library, one
//	passed and one failed, and the trace table showed "failed=1, passed=1"
//	with no way to say which one counted.
//
//	Asked with the repeats on, because that is where pairs exist at all. Two
//	runs are two revisions of the artifact now - see runOffset.
//
// @implements TC_28@1.1.1, TC_95@1.1.1
func Test_AnArtifactHoldsOneResultPerRevision(t *testing.T) {

	readOnlyRepeating(t, "small")

	violated := 0
	pairs := 0

	walkFromRoots(func(r *storage.EdgedbRequirement) {
		for _, tc := range r.TestedBy {
			for i := range tc.ResultOf {
				for j := i + 1; j < len(tc.ResultOf); j++ {
					pairs++
					a, b := tc.ResultOf[i], tc.ResultOf[j]
					if a.ModuleID == b.ModuleID && a.Revision == b.Revision && a.System == b.System {
						violated++
						if violated <= 3 {
							t.Errorf("%s and %s are both in %s at revision %s in %s",
								a.ObjectKey, b.ObjectKey, a.ModuleID, a.Revision, a.System)
						}
					}
				}
			}
		}
	})

	if pairs == 0 {
		t.Fatal("no testcase with two runs; the rest of this test would pass on nothing")
	}
	if violated != 0 {
		t.Errorf("%d of %d pairs of runs share artifact, revision and system", violated, pairs)
	}
	t.Logf("%d pairs of runs, all tellable apart", pairs)
}

// only the last run of a testcase is in a baseline
//
//	A library is a baseline, taken at one revision of the artifact. The tests
//	were run, some failed, something was changed and they were run again -
//	and the last run is the one the baseline holds. The earlier ones are in
//	the system and in no delivery.
//
// @implements TC_96@1.1.1
func Test_OnlyTheLastRunIsInABaseline(t *testing.T) {

	readOnlyRepeating(t, "small")

	earlierWithLibrary, lastWithoutLibrary := 0, 0
	checked := 0

	walkFromRoots(func(r *storage.EdgedbRequirement) {
		for _, tc := range r.TestedBy {
			//	only the levels that are delivered per library have one
			if !LevelByName()[nameOf(tc.Level)].PerLibrary || len(tc.ResultOf) < 2 {
				continue
			}
			checked++
			//	the last of each platform: a procedure holds the runs of
			//	the case of every platform, one platform after the other
			for i, tr := range tc.ResultOf {
				last := i == len(tc.ResultOf)-1 || tc.ResultOf[i+1].Stream != tr.Stream
				if last && tr.Library == "" {
					lastWithoutLibrary++
				}
				if !last && tr.Library != "" {
					earlierWithLibrary++
				}
			}
		}
	})

	if checked == 0 {
		t.Fatal("no testcase delivered per library with two runs")
	}
	if earlierWithLibrary != 0 {
		t.Errorf("%d earlier runs carry a library; only the last is in a baseline", earlierWithLibrary)
	}
	if lastWithoutLibrary != 0 {
		t.Errorf("%d last runs carry no library; that one is the delivery", lastWithoutLibrary)
	}
	t.Logf("%d testcases with two runs, the last one delivered", checked)
}

// the two meanings of an empty library are told apart
//
//	On a level that has no libraries at all - everything above SWE.3 and the
//	SYS and vehicle tests - an empty one is the normal state and the object
//	belongs to every view. On a level delivered per library it means the
//	object is in no baseline. Both used to be kept by the library filter, so
//	a run that was never delivered showed up under every library there is.
//
// @implements TC_96@1.1.1
func Test_InNoBaseline(t *testing.T) {

	for _, tt := range []struct {
		level   string
		library string
		want    bool
	}{
		//	delivered per library, and not delivered
		{level: "SWE.4 TR MiL", library: "", want: true},
		{level: "SWE.4 TC", library: "", want: true},
		{level: "SWE.3", library: "", want: true},
		//	delivered per library, and delivered
		{level: "SWE.4 TR MiL", library: "library-1.1.1.7", want: false},
		//	no libraries on this level at all
		{level: "SYS.4 TR HiL", library: "", want: false},
		{level: "VAL.1 TC", library: "", want: false},
		{level: "SYS.1", library: "", want: false},
		//	a level the table does not know says nothing
		{level: "SWE.9", library: "", want: false},
	} {
		if got := storage.InNoBaseline(tt.level, tt.library); got != tt.want {
			t.Errorf("InNoBaseline(%q, %q) = %v, want %v", tt.level, tt.library, got, tt.want)
		}
	}
}

// the delivered runs carry the failure share of their revision
//
//	This is the property that broke twice while the runs were given their own
//	revisions. The share is the library's own and walks from this revision
//	towards the next, so the early libraries of a release still fail at the
//	old rate and the late ones have nearly reached the new one.
//
//	It is measured on the delivered runs alone, because that is what a view
//	with a library filter shows. One counter for both runs made the crossing
//	alternate between them - they are consecutive calls - so every first run
//	passed and every second failed, and taking the baselined one gave l-7 at
//	2400 failed and 0 passed where its share asks for half.
//
// @implements TC_98@1.1.1
func Test_TheDeliveredRunsCarryTheFailureShare(t *testing.T) {

	for _, repeated := range []bool{false, true} {
		t.Run(map[bool]string{false: "one run", true: "repeating"}[repeated], func(t *testing.T) {

			if repeated {
				readOnlyRepeating(t, "small")
			} else {
				readOnlyData(t, "small")
			}

			all, failed := map[string]int{}, map[string]int{}

			//	every result once
			//
			//	The results of a SWE.6 procedure hang from it and from its test
			//	cases alike, so the walk meets them twice. Counted per
			//	meeting, the failures of stream-1 weighed double and three
			//	libraries of small read 0.53 where the results fail at exactly
			//	half - trace#105.
			seen := map[*storage.EdgedbTestresult]bool{}
			walkFromRoots(func(r *storage.EdgedbRequirement) {
				for _, tc := range r.TestedBy {
					for _, tr := range tc.ResultOf {
						if tr.Library == "" || seen[tr] {
							continue
						}
						seen[tr] = true
						all[tr.Library]++
						if tr.MStatus == "failed" {
							failed[tr.Library]++
						}
					}
				}
			})

			if len(all) == 0 {
				t.Fatal("no delivered run at all; the rest of this test would pass on nothing")
			}

			//	the share of each library exactly: from that of its release's
			//	revision in the first library towards that of the next in the
			//	last, within one result
			rproject := storage.SyntheticData.Organizations[0].RProjects[0]
			worst, held := 0.0, 0
			for _, lproject := range rproject.LProjects {
				for r, release := range rproject.Releases {
					libraries := librariesOfRelease(lproject, release)
					for i, library := range libraries {
						n := all[library.Name]
						if n == 0 {
							continue
						}
						f := shareBetween(RevisionAt(r+1).FailedShare, RevisionAt(r+2).FailedShare, i, len(libraries))
						want := float64(n) * float64(f.num) / float64(f.den)
						off := math.Abs(float64(failed[library.Name]) - want)
						worst = max(worst, off)
						held++
						if off >= 1 {
							t.Errorf("%s: %d of %d failed, its share %d/%d asks for %.1f", library.Name, failed[library.Name], n, f.num, f.den, want)
						}
					}
				}
			}
			if held == 0 {
				t.Error("no library held to its share")
			}
			t.Logf("%d libraries held to their share, at most %.1f results off", held, worst)

			//	the share a library may carry lies between the two revisions it
			//	sits between, so the window is the whole range the table names
			smallest, largest := 1.0, 0.0
			for _, revision := range allRevisions() {
				smallest = min(smallest, revision.FailedShare)
				largest = max(largest, revision.FailedShare)
			}

			for lib, n := range all {
				share := float64(failed[lib]) / float64(n)
				if share > largest+0.01 {
					t.Errorf("%s fails at %.3f, above every share the table names (%.3f)", lib, share, largest)
				}
				if share < smallest-0.01 {
					t.Errorf("%s fails at %.3f, below every share the table names (%.3f)", lib, share, smallest)
				}
			}

			//	and the later libraries of a release are not worse than the earlier
			//
			//	The testing catches up as work goes on. A library at a higher
			//	share than the one before it would mean the counter is showing
			//	through.
			//	the names come from the subsystem, in the order it made them
			made := storage.SyntheticData.Organizations[0].RProjects[0].LProjects[0].Libraries
			if len(made) < 12 {
				t.Fatalf("the first subsystem made %d libraries, and this test reads 12", len(made))
			}
			for i := 4; i <= 12; i++ {
				before := made[i-2].Name
				now := made[i-1].Name
				if all[before] == 0 || all[now] == 0 {
					continue
				}
				a := float64(failed[before]) / float64(all[before])
				b := float64(failed[now]) / float64(all[now])
				if b > a+0.01 {
					t.Errorf("%s fails at %.3f and %s before it at %.3f; the share should not climb", now, b, before, a)
				}
				t.Logf("%-22s %6d delivered, failed %.3f", now, all[now], b)
			}
		})
	}
}

// the two runs of a testcase are not copies of one another
//
//	Two counters walking the testcases in the same order fail on the same
//	ones, and the second run came out an exact copy of the first: 17662
//	passed/passed and 7566 failed/failed, not one mixed pair. A second run
//	that says the same thing as the first carries nothing but its revision.
//
// @implements TC_100@1.1.1
func Test_TheTwoRunsAreNotCopies(t *testing.T) {

	readOnlyRepeating(t, "small")

	pairs := map[string]int{}
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		for _, tc := range r.TestedBy {
			if len(tc.ResultOf) != 2 {
				continue
			}
			pairs[tc.ResultOf[0].MStatus+"->"+tc.ResultOf[1].MStatus]++
		}
	})

	sum := 0
	for _, n := range pairs {
		sum += n
	}
	if sum == 0 {
		t.Fatal("no testcase with two runs; the rest of this test would pass on nothing")
	}

	//	read against the failures, not against all the pairs
	//
	//	A share of the pairs is a share of the failure rate: outcome counts
	//	rather than draws, the two runs count separately and offset, so at a
	//	rate of s the first run fails s of them, the second fails s of them
	//	elsewhere, and the mixed pairs are about 2s of all. "A third of all
	//	pairs" therefore asked for a mean failure rate of a sixth, which is a
	//	size of the preset and not a property of the generator: at three
	//	releases small answered 15133 of 25228 and at five releases 17350 of
	//	76969 - the same number of changes against four times the deliveries,
	//	because the later revisions fail less.
	//
	//	What copying would look like is the overlap: a second run that fails
	//	where the first failed. That is failed->failed, and it was 7566 of
	//	25228 when the two counters walked in step.
	mixed := pairs["passed->failed"] + pairs["failed->passed"]
	both := pairs["passed->failed"] > 0 && pairs["failed->passed"] > 0
	if !both {
		t.Errorf("the runs change in one direction only, of %d pairs: %v", sum, pairs)
	}
	//	the runs may overlap on a quarter of their failures, no more
	if pairs["failed->failed"]*3 >= mixed {
		t.Errorf("the runs fail together on %d and apart on %d of %d pairs: %v",
			pairs["failed->failed"], mixed, sum, pairs)
	}
	t.Logf("%d pairs, %d changed, %d failed twice: %v",
		sum, mixed, pairs["failed->failed"], pairs)
}

// Test_TestcasesCarryFeatureFunctionAndPriority is the propagation onto the tests.
//
//	A testcase has no feature, no function and no priority of its own - it
//	belongs to whatever the requirement it was written for belongs to. The
//	requirements and the testcases tab both filter on all three, and the filter
//	runs where the row is made, which is before the link back up the tree is
//	available. So the testcase holds a copy.
//
//	Two of the six testcase levels are the reason this is a test and not a
//	line: SWE.5 TC hangs from SWE.2 and SWE.4 TC from SWE.3, and neither of
//	those levels carries a feature, so reading the parent alone leaves both
//	empty and no feature filter can ever select them.
//
// @implements TC_57@1.1.1
func Test_TestcasesCarryFeatureFunctionAndPriority(t *testing.T) {

	var data storage.SyntheticDataModel
	var release storage.Release
	var objectID int64

	ctx := buildContext{
		sizes:        sizesOf(t, "tiny"),
		organization: "organization-1", project: "release-1.1.1",
		baseline: "baseline-1", revision: "revision-1", version: "version-1",
		function: "function-1", feature: "feature-1.1",
		priority: "high",
		stream:   1, lproject: 1,
		shape: RevisionAt(3),
	}
	BuildFromLevels(&data, &release, ctx, &objectID, 4)

	//	every testcase in the tree, by level
	byLevel := map[string][]*storage.EdgedbTest{}
	seen := map[*storage.EdgedbRequirement]bool{}
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true
		for _, tc := range r.TestedBy {
			if tc != nil {
				byLevel[nameOf(tc.Level)] = append(byLevel[nameOf(tc.Level)], tc)
			}
		}
		for _, k := range r.ParentOf {
			walk(k)
		}
	}
	for _, r := range release.Requirements {
		walk(r)
	}

	if len(byLevel) == 0 {
		t.Fatal("no testcases built at all")
	}

	//	all six of them, not only the four whose parent carries a feature
	for _, level := range []string{"VAL.1 TC", "SYS.5 TC", "SYS.4 TC",
		"SWE.6 TC", "SWE.5 TC", "SWE.4 TC"} {

		tests := byLevel[level]
		if len(tests) == 0 {
			t.Errorf("%s: no testcase built", level)
			continue
		}

		for _, tc := range tests {
			if !storage.FilterWanted(tc.MFeature, ctx.feature) {
				t.Errorf("%s %s: feature = %q, want %q in it",
					level, tc.ObjectKey, tc.MFeature, ctx.feature)
				break
			}
			if !storage.InList(tc.MFunction, ctx.function) {
				t.Errorf("%s %s: function = %q, want %q in it",
					level, tc.ObjectKey, tc.MFunction, ctx.function)
				break
			}
			if !storage.IsPriority(tc.MPriority) {
				t.Errorf("%s %s: mpriority = %q, want one of %v",
					level, tc.ObjectKey, tc.MPriority, storage.Priorities)
				break
			}
			//	the decorated form beside the bare one, as status and
			//	mstatus stand beside each other on the same object
			if tc.Priority != "Priority = "+tc.MPriority {
				t.Errorf("%s %s: priority = %q, mpriority = %q - the two disagree",
					level, tc.ObjectKey, tc.Priority, tc.MPriority)
				break
			}
		}
	}

	//	and in the generated data, every testcase the three of the requirement
	//	it tests - also below a shared SYS.2, which gains them after the tree
	//	was built
	readOnlyData(t, "small")

	sameList := func(a, b string) bool {
		x, y := storage.ListOf(a), storage.ListOf(b)
		if len(x) != len(y) {
			return false
		}
		for _, v := range x {
			if !storage.InList(b, v) {
				return false
			}
		}
		return true
	}
	tested, wrong := map[string]int{}, 0
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		for _, tc := range r.TestedBy {
			if tc == nil {
				continue
			}
			tested[nameOf(tc.Level)]++
			if sameList(tc.MFeature, r.MFeature) && sameList(tc.MFunction, r.MFunction) && tc.MPriority == r.MPriority {
				continue
			}
			wrong++
			if wrong <= 3 {
				t.Errorf("%s %s tests %s: feature %q, function %q, priority %q - it carries %q, %q, %q",
					nameOf(tc.Level), tc.ObjectKey, r.ObjectKey, r.MFeature, r.MFunction, r.MPriority,
					tc.MFeature, tc.MFunction, tc.MPriority)
			}
		}
	})
	for _, level := range []string{"VAL.1 TC", "SYS.5 TC", "SYS.4 TC", "SWE.6 TC", "SWE.5 TC", "SWE.4 TC"} {
		if tested[level] == 0 {
			t.Errorf("%s: no testcase in the data", level)
		}
	}
	if wrong > 0 {
		t.Errorf("%d testcases differ from their requirement - by level: %v", wrong, tested)
	}
}

// Test_TinyCarriesASettledStateAndBothVerdicts holds what the smallest preset
// has to contain, which is not obvious from its size.
//
//	tiny had one release until 2026-10-14, and a release that has only written
//	its requirements has nothing to run yet: the first revision asks for no
//	result per testcase and the shares hand out draft and review but nothing
//	settled. So the preset held 338 testcases without one stable among them
//	and not a single testresult - and the three arms of the switch in
//	GetStates that count stable, passed and failed could not be reached by any
//	test on it. The TP/TC/TR switch of the tests tab draws exactly those.
//
//	A second release fixed it through the generator's own maturing rather than
//	by writing a state in for this preset, so the numbers below come out of
//	the same shares every other preset follows.
//
//	No level is named here on purpose. Which one carries what is the
//	generator's business and moves with the shares; that each state exists
//	somewhere is what a test may rely on.
//
// @implements TC_105@1.1.1
func Test_TinyCarriesASettledStateAndBothVerdicts(t *testing.T) {

	var data storage.SyntheticDataModel
	CreateSyntheticData("tiny", &data)

	testcaseStates := map[string]int{}
	testresultStates := map[string]int{}

	//	walked and not taken from the flat lists
	//
	//	SyntheticDataModel.Testcases and .Testresults are empty for a
	//	generated tree - the testcases hang on their requirements under
	//	TestedBy and the results under ResultOf. Counting the flat lists
	//	answers zero and reads as "the preset has none".
	seenRequirement := map[*storage.EdgedbRequirement]bool{}
	seenTestcase := map[*storage.EdgedbTest]bool{}
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if seenRequirement[r] {
			return
		}
		seenRequirement[r] = true
		for _, testcase := range r.TestedBy {
			if seenTestcase[testcase] {
				continue
			}
			seenTestcase[testcase] = true
			testcaseStates[testcase.MStatus]++
			for _, result := range testcase.ResultOf {
				testresultStates[result.MStatus]++
			}
		}
		for _, child := range r.ParentOf {
			walk(child)
		}
	}
	for o := range data.Organizations {
		for p := range data.Organizations[o].RProjects {
			for r := range data.Organizations[o].RProjects[p].Releases {
				for _, requirement := range data.Organizations[o].RProjects[p].Releases[r].Requirements {
					walk(requirement)
				}
			}
		}
	}

	for _, want := range []struct {
		what  string
		state string
		found map[string]int
	}{
		{"a testcase", "approved", testcaseStates},
		{"a testresult", "passed", testresultStates},
		{"a testresult", "failed", testresultStates},
	} {
		if want.found[want.state] < 1 {
			t.Errorf("tiny holds no %s in %q - %v", want.what, want.state, want.found)
		}
	}
	t.Logf("testcases %v, testresults %v", testcaseStates, testresultStates)
}

// every function writes its SYS.1 into a module of its own
//
//	The level table lists three modules on SYS.1. Until 2026-12-03 a function
//	past the third fell back to the module of function-1, so in large and big
//	the SYS.1 of function-4 stood in the document of function-1. tiny with
//	five functions, which is what big has.
//
// @implements TC_42@1.3.1
func Test_EveryFunctionHasASys1ModuleOfItsOwn(t *testing.T) {

	freshDataWith(t, "tiny", func(s *storage.SyntheticSizeSet) { s.Functions = 5 })

	modules := map[string]bool{}
	for _, r := range storage.SyntheticData.Requirements {
		if r.Level != "r1" || r.MFunction == "" { // SYS.1
			continue
		}
		modules[r.ModuleID] = true
		if want := "module-r1:" + r.MFunction; r.ModuleID != want {
			t.Errorf("%s of %s is in %s, want %s", r.ObjectKey, r.MFunction, r.ModuleID, want)
		}
	}
	if len(modules) != 5 {
		t.Errorf("SYS.1 is written into %d modules, want one per function, 5: %v", len(modules), modules)
	}
}

// byLibraryNumber orders libraries by their running number, library-1.1.1.2
// before library-1.1.1.10.
func byLibraryNumber(a, b string) int {
	number := func(l string) int {
		n, _ := strconv.Atoi(l[strings.LastIndex(l, ".")+1:])
		return n
	}
	return number(a) - number(b)
}

// Test_AnOldObjectStandsInEveryLibrary: what the release before
// held stands in every library of this one, and only what it did not hold
// enters one library at a time.
//
//	New was decided by the position of an object among those of its level in
//	the release. When the trees before it grew, an object the release before
//	had moved beyond that count and entered late like a new one - in small, 11
//	to 15 SWE.3 per release stood in the last library only (trace#107).
//
// @implements TC_69@1.1.1
func Test_AnOldObjectStandsInEveryLibrary(t *testing.T) {
	data := *sharedDataOf(t, heavyPreset(t))

	old, fresh := 0, 0
	for _, o := range data.Organizations {
		for _, rp := range o.RProjects {
			var before map[string]bool //	project|text the release before held
			for _, release := range rp.Releases {
				//	the libraries each object stands in, and those of its lproject
				in := map[string]map[string]bool{}
				libraries := map[string]map[string]bool{}
				var walk func(r *storage.EdgedbRequirement)
				walk = func(r *storage.EdgedbRequirement) {
					if r.Library != "" {
						at := r.Project + "|" + r.ObjectText
						if in[at] == nil {
							in[at] = map[string]bool{}
						}
						in[at][r.Library] = true
						if libraries[r.Project] == nil {
							libraries[r.Project] = map[string]bool{}
						}
						libraries[r.Project][r.Library] = true
					}
					for _, c := range r.ParentOf {
						walk(c)
					}
				}
				for _, r := range release.Requirements {
					walk(r)
				}

				held := map[string]bool{}
				for at, ls := range in {
					held[at] = true
					project, _, _ := strings.Cut(at, "|")
					if !before[at] {
						fresh++
						//	from the library it enters on, in every one after
						//	it
						order := slices.SortedFunc(maps.Keys(libraries[project]), byLibraryNumber)
						first := slices.IndexFunc(order, func(l string) bool { return ls[l] })
						if first >= 0 && len(ls) != len(order)-first {
							t.Errorf("%s %s: enters in %s and stands in %d of the %d libraries from there",
								release.Name, at, order[first], len(ls), len(order)-first)
						}
						continue
					}
					old++
					if len(ls) != len(libraries[project]) {
						t.Errorf("%s %s: held by the release before, stands in %d of the %d libraries",
							release.Name, at, len(ls), len(libraries[project]))
					}
				}
				before = held
			}
		}
	}
	if old == 0 || fresh == 0 {
		t.Fatalf("%d old and %d new objects - the test needs both", old, fresh)
	}
	t.Logf("%d old objects in every library, %d new", old, fresh)
}

// Test_ATestcaseIsTheSameInEveryLibrary, below SWE.3: a testcase
// under a requirement of a level per library is one object, with one key and
// one text in every library its requirement stands in.
//
//	The children were built again under every copy of their requirement, and
//	the counter that numbers them ran on over the copies: the same SWE.4
//	testcase was TC.1 in the first library, TC.3 in the second and TC.5 in the
//	third, each with a key of its own.
//
// @implements TC_70@1.1.1
func Test_ATestcaseIsTheSameInEveryLibrary(t *testing.T) {
	data := *sharedDataOf(t, heavyPreset(t))

	//	what each copy of a requirement carries, by the requirement
	carried := map[string]map[string]string{} //	release|project|text -> library -> testcases
	textOf := map[string]string{}             //	release|key -> text
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if r.Library != "" && len(r.TestedBy) > 0 {
			var tcs []string
			for _, tc := range r.TestedBy {
				tcs = append(tcs, tc.ObjectKey+" "+tc.ObjectText)
				at := tc.Release + "|" + tc.ObjectKey
				if text, seen := textOf[at]; seen && text != tc.ObjectText {
					t.Errorf("%s %s is %q in one library and %q in another",
						tc.Release, tc.ObjectKey, text, tc.ObjectText)
				}
				textOf[at] = tc.ObjectText
			}
			sort.Strings(tcs)
			at := r.Release + "|" + r.Project + "|" + r.ObjectText
			if carried[at] == nil {
				carried[at] = map[string]string{}
			}
			carried[at][r.Library] = strings.Join(tcs, ", ")
		}
		for _, c := range r.ParentOf {
			walk(c)
		}
	}
	for _, r := range data.Requirements {
		walk(r)
	}

	copies := 0
	for at, libraries := range carried {
		var first string
		for _, tcs := range libraries {
			first = tcs
			break
		}
		for library, tcs := range libraries {
			copies++
			if tcs != first {
				t.Errorf("%s carries other testcases in %s: %s, elsewhere %s", at, library, tcs, first)
				break
			}
		}
	}
	if copies == 0 {
		t.Fatal("no requirement of a level per library carries a testcase")
	}
	t.Logf("%d requirements, %d copies, each carrying the same testcases", len(carried), copies)
}

// Test_TheTestcasesOfARequirementAreNumberedOverEveryStream: the
// testcases of one level under one requirement are numbered 1 to n over every
// stream and platform together, so no two of them share a text.
//
//	Numbered per stream, the first testcase of each stream was TC.1, and
//	the two objects under one requirement read the same.
//
// @implements TC_46@3.1.1
func Test_TheTestcasesOfARequirementAreNumberedOverEveryStream(t *testing.T) {
	data := *sharedDataOf(t, heavyPreset(t))
	number := regexp.MustCompile(`[0-9]+$`)
	numbers := map[string]map[int]string{} //	release|project|requirement|level -> number -> stream

	checked := 0
	walk := func(r *storage.EdgedbRequirement) {
		streams := map[string]map[string]bool{} //	level -> streams
		texts := map[string]bool{}
		for _, tc := range r.TestedBy {
			if streams[tc.Level] == nil {
				streams[tc.Level] = map[string]bool{}
			}
			streams[tc.Level][tc.Stream] = true
			//	per library: a testcase of a level per library stands under
			//	a requirement once for every library it is delivered in
			at := tc.Library + "|" + tc.ObjectText
			if texts[at] {
				t.Errorf("%s %s carries %q twice in %q", r.Release, r.ObjectText, tc.ObjectText, tc.Library)
			}
			texts[at] = true

			//	the number, over every copy of the requirement: a test case
			//	enters a library at a time, so one library alone can
			//	miss some
			n, err := strconv.Atoi(number.FindString(tc.ObjectText))
			if err != nil {
				t.Errorf("%s carries no number", tc.ObjectText)
				continue
			}
			k := r.Release + "|" + r.Project + "|" + r.ObjectText + "|" + tc.Level
			if numbers[k] == nil {
				numbers[k] = map[int]string{}
			}
			if other, there := numbers[k][n]; there && other != tc.Stream {
				t.Errorf("%s stands on %s and on %s", tc.ObjectText, other, tc.Stream)
			}
			numbers[k][n] = tc.Stream
		}
		for _, s := range streams {
			if len(s) > 1 {
				checked++
			}
		}
	}
	//	every requirement once: the list holds the whole tree, every copy
	for _, r := range data.Requirements {
		walk(r)
	}
	if checked == 0 {
		t.Fatal("no requirement carries testcases of one level on two streams")
	}
	//	1 to n over every stream and platform, without a gap
	for k, ns := range numbers {
		for i := 1; i <= len(ns); i++ {
			if _, there := ns[i]; !there {
				t.Errorf("%s: the test cases are numbered %v, want 1 to %d", k, slices.Sorted(maps.Keys(ns)), len(ns))
				break
			}
		}
	}
	//	the i-th of each stream before the (i+1)-th of any stream
	inOrder := 0
	for k, ns := range numbers {
		of := map[string][]int{} //	stream -> its numbers, ascending
		for _, n := range slices.Sorted(maps.Keys(ns)) {
			of[ns[n]] = append(of[ns[n]], n)
		}
		if len(of) < 2 {
			continue
		}
		inOrder++
		for a, as := range of {
			for b, bs := range of {
				for i := 0; i < len(as) && i+1 < len(bs); i++ {
					if as[i] > bs[i+1] {
						t.Errorf("%s: test case %d of %s is number %d, after number %d, test case %d of %s", k, i+1, a, as[i], bs[i+1], i+2, b)
					}
				}
			}
		}
	}
	if inOrder == 0 {
		t.Fatal("no requirement and level numbered over two streams")
	}
	if len(numbers) == 0 {
		t.Fatal("no test case held to its number")
	}
	t.Logf("%d requirements and levels numbered 1 to n over their streams, %d of them over two or more", len(numbers), inOrder)
	t.Logf("%d requirement copies carry testcases of one level on more than one stream", checked)
}

// Test_ARootIsNumberedOverEveryLprojectOfItsRelease: a root is
// numbered within its release over all its lprojects, so the roots of one
// level in two lprojects of a release never share a text.
//
//	Numbered in each lproject anew, every lproject of a release began at
//	SWE 1.1, and the texts below them read the same (trace#121).
//
// @implements TC_47@1.1.1
func Test_ARootIsNumberedOverEveryLprojectOfItsRelease(t *testing.T) {
	data := *twoRprojectsData(t)

	root := regexp.MustCompile(`^[A-Z]+ [0-9]+\.[0-9]+$`)
	projects := map[string]string{} //	release|library|text -> lproject
	shared := 0
	for _, r := range data.Requirements {
		if !root.MatchString(r.ObjectText) {
			continue
		}
		at := r.Release + "|" + r.Library + "|" + r.ObjectText
		if other, known := projects[at]; known && other != r.Project {
			t.Errorf("%s %s stands in %s and in %s", r.Release, r.ObjectText, other, r.Project)
		}
		projects[at] = r.Project
	}
	releases := map[string]map[string]bool{} //	release|level -> lprojects
	for _, r := range data.Requirements {
		if root.MatchString(r.ObjectText) {
			at := r.Release + "|" + r.Level
			if releases[at] == nil {
				releases[at] = map[string]bool{}
			}
			releases[at][r.Project] = true
		}
	}
	for _, lprojects := range releases {
		if len(lprojects) > 1 {
			shared++
		}
	}
	if shared == 0 {
		t.Fatal("no release holds roots of one level in two lprojects")
	}

	//	numbered over every lproject: 1 to n in the release, each lproject a
	//	run of its own, the next one going on where the one before stopped -
	//	SWE 1.6 for the first of the second when the first holds five
	type run struct{ from, to, count int }
	runs := map[string]map[string]*run{} //	release|library|level -> lproject -> run
	for _, r := range data.Requirements {
		if !root.MatchString(r.ObjectText) {
			continue
		}
		_, digits, _ := strings.Cut(r.ObjectText, ".")
		n, _ := strconv.Atoi(digits)
		at := r.Release + "|" + r.Library + "|" + r.Level
		if runs[at] == nil {
			runs[at] = map[string]*run{}
		}
		x := runs[at][r.Project]
		if x == nil {
			x = &run{from: n, to: n}
			runs[at][r.Project] = x
		}
		x.from, x.to, x.count = min(x.from, n), max(x.to, n), x.count+1
	}
	for at, byProject := range runs {
		lprojects := slices.Collect(maps.Keys(byProject))
		slices.SortFunc(lprojects, func(a, b string) int { return byProject[a].from - byProject[b].from })
		next := 1
		for _, p := range lprojects {
			x := byProject[p]
			if x.from != next || x.to-x.from+1 != x.count {
				t.Errorf("%s: %s numbers its roots %d to %d (%d of them), want from %d without a gap",
					at, p, x.from, x.to, x.count, next)
			}
			next = x.to + 1
		}
	}
	t.Logf("%d levels of a release hold roots in more than one lproject", shared)
}

// Test_AComponentIsLinkedToNoRequirement: a component and a unit
// carry no link to a requirement; a requirement names them in its fields.
//
//	A link both ways is a cycle, and a requirement answered as JSON could
//	not be written.
//
// @implements TC_75@1.1.1
func Test_AComponentIsLinkedToNoRequirement(t *testing.T) {
	data := *sharedDataOf(t, heavyPreset(t))

	if len(data.Components) == 0 {
		t.Fatal("no component in the data")
	}
	for _, c := range data.Components {
		if len(c.AssignedFrom) > 0 {
			t.Errorf("%s %s is linked to %d requirements", c.Category, c.Name, len(c.AssignedFrom))
		}
	}
}

// Test_TheChangeIsAgainstTheLastRevision, for source code: a
// function is new where the last revision of its file, the library before,
// does not hold it - the first time and again after it was deleted - changed
// where it implements other requirements than there, unchanged else.
//
//	Compared against wherever a function last stood, two functions of small
//	that were missing from two releases came back changed (trace#119).
//
// @implements TC_107@1.1.1
func Test_TheChangeIsAgainstTheLastRevision(t *testing.T) {

	readOnlyData(t, "small")

	//	the libraries of each lproject in the order they were delivered
	before := map[string]string{} //	project|library -> the library before
	for _, o := range storage.SyntheticData.Organizations {
		for _, rp := range o.RProjects {
			for _, lp := range rp.LProjects {
				last := ""
				for _, l := range lp.Libraries {
					before[lp.Name+"|"+l.Name] = last
					last = l.Name
				}
			}
		}
	}

	implemented := func(c *storage.EdgedbCode) string {
		var texts []string
		for _, r := range c.Implements {
			texts = append(texts, r.ObjectText)
		}
		sort.Strings(texts)
		return strings.Join(texts, "\n")
	}
	stood := map[string]string{} //	project|key|library -> what it implemented
	everStood := map[string]bool{}
	for _, c := range storage.SyntheticData.Codes {
		stood[c.Project+"|"+c.ObjectKey+"|"+c.Library] = implemented(c)
	}

	backAgain := 0
	for _, c := range storage.SyntheticData.Codes {
		prev, known := before[c.Project+"|"+c.Library]
		if !known {
			t.Fatalf("%s stands in %s, which is no library of %s", c.ObjectKey, c.Library, c.Project)
		}
		was, inPrev := stood[c.Project+"|"+c.ObjectKey+"|"+prev]
		want := storage.ChangeUnchanged
		switch {
		case !inPrev:
			want = storage.ChangeNew
		case was != implemented(c):
			want = storage.ChangeChanged
		}
		if c.MStatus != want {
			t.Errorf("%s in %s is %q, want %q", c.ObjectKey, c.Library, c.MStatus, want)
		}
		if !inPrev && everStood[c.Project+"|"+c.ObjectKey] {
			backAgain++
		}
		everStood[c.Project+"|"+c.ObjectKey] = true
	}
	if backAgain == 0 {
		t.Error("no function is back after it was deleted - the case is not in the data")
	}
	t.Logf("%d functions, %d of them back after they were deleted", len(storage.SyntheticData.Codes), backAgain)
}

// Test_ATestProcedureChangesAtTheShareOfItsRevision, for test
// procedures: a procedure is new where the library before does not hold it,
// and of those it holds, a library changes the share its revision gives,
// unchanged the rest.
//
//	Changed where the requirement it tests had another text, not one
//	procedure ever changed: its title holds that text, so another one is
//	another procedure (trace#123).
//
// @implements TC_108@1.1.1
func Test_ATestProcedureChangesAtTheShareOfItsRevision(t *testing.T) {

	readOnlyData(t, "small")

	before := map[string]string{} //	project|library -> the library before
	for _, o := range storage.SyntheticData.Organizations {
		for _, rp := range o.RProjects {
			for _, lp := range rp.LProjects {
				last := ""
				for _, l := range lp.Libraries {
					before[lp.Name+"|"+l.Name] = last
					last = l.Name
				}
			}
		}
	}

	var procedures []*storage.EdgedbTest
	seen := map[*storage.EdgedbTest]bool{}
	for _, r := range storage.SyntheticData.Requirements {
		for _, tc := range r.TestedBy {
			if !seen[tc] && storage.KindOfKey(tc.Level) == storage.LevelTestprocedure {
				seen[tc] = true
				procedures = append(procedures, tc)
			}
		}
	}
	if len(procedures) == 0 {
		t.Fatal("no test procedure in small")
	}
	stood := map[string]bool{} //	project|key|library
	for _, tp := range procedures {
		stood[tp.Project+"|"+tp.ObjectKey+"|"+tp.Library] = true
	}

	type count struct{ compared, changed int }
	perLibrary := map[string]*count{}
	release := map[string]string{} //	project|library -> its release
	for _, tp := range procedures {
		at := tp.Project + "|" + tp.Library
		prev, known := before[at]
		if !known {
			t.Fatalf("%s stands in %s, which is no library of %s", tp.ObjectKey, tp.Library, tp.Project)
		}
		if !stood[tp.Project+"|"+tp.ObjectKey+"|"+prev] {
			if tp.MStatus != storage.ChangeNew {
				t.Errorf("%s in %s is %q, the library before does not hold it", tp.ObjectKey, tp.Library, tp.MStatus)
			}
			continue
		}
		if perLibrary[at] == nil {
			perLibrary[at] = &count{}
		}
		perLibrary[at].compared++
		release[at] = tp.Release
		switch tp.MStatus {
		case storage.ChangeChanged:
			perLibrary[at].changed++
		case storage.ChangeUnchanged:
		default:
			t.Errorf("%s in %s is %q, the library before holds it", tp.ObjectKey, tp.Library, tp.MStatus)
		}
	}

	changed := 0
	for at, c := range perLibrary {
		nr, err := strconv.Atoi(release[at][strings.LastIndex(release[at], ".")+1:])
		if err != nil {
			t.Fatalf("release %q has no number", release[at])
		}
		share, ok := new(big.Rat).SetString(strconv.FormatFloat(RevisionAt(nr).ChangedShare, 'f', -1, 64))
		if !ok {
			t.Fatalf("release %q has no share", release[at])
		}
		want := new(big.Rat).Mul(share, big.NewRat(int64(c.compared), 1))
		whole := new(big.Int).Quo(want.Num(), want.Denom()).Int64()
		if int64(c.changed) != whole {
			t.Errorf("%s: %d of %d procedures changed, want %d", at, c.changed, c.compared, whole)
		}
		changed += c.changed
	}
	if changed == 0 {
		t.Fatal("no test procedure changed in small")
	}
	t.Logf("%d test procedures, %d changed in %d libraries", len(procedures), changed, len(perLibrary))
}

// Test_ATestProcedureStandsWithTheCasesItCarries: a new
// test procedure enters the first library a case it carries enters, so in
// every library each SWE.6 case has its procedure and each procedure a case,
// the i-th procedure of a requirement carrying the i-th case of each stream.
//
//	Counted on their own, procedures and cases entered apart: small held
//	1,655 cases without their procedure and 948 procedures without a case,
//	and pairing by place in a library then gave TP.1 the case of TP.2
//	(trace#125).
//
// @implements TC_72@1.1.1
func Test_ATestProcedureStandsWithTheCasesItCarries(t *testing.T) {

	readOnlyData(t, "small")

	number := func(text string) int {
		n, _ := strconv.Atoi(text[strings.LastIndex(text, ".")+1:])
		return n
	}

	procedures, cases := 0, 0
	seen := map[*storage.EdgedbTest]bool{}
	for _, r := range storage.SyntheticData.Requirements {

		//	the rank of each case in its stream, by its number
		numbers := map[string][]int{} //	stream -> numbers of its cases
		known := map[string]bool{}
		for _, tc := range r.TestedBy {
			at := tc.Stream + "|" + strconv.Itoa(number(tc.ObjectText))
			if tc.Level == "r5tc" && !known[at] {
				known[at] = true
				numbers[tc.Stream] = append(numbers[tc.Stream], number(tc.ObjectText))
			}
		}
		for _, n := range numbers {
			sort.Ints(n)
		}
		rank := func(tc *storage.EdgedbTest) int {
			return sort.SearchInts(numbers[tc.Stream], number(tc.ObjectText)) + 1
		}

		for _, tc := range r.TestedBy {
			if seen[tc] {
				continue
			}
			seen[tc] = true
			switch tc.Level {
			case "r5tc":
				cases++
				if len(tc.ImplementedBy) != 1 {
					t.Errorf("%s in %s is carried by %d procedures", tc.ObjectKey, tc.Library, len(tc.ImplementedBy))
				}
			case "r5tp":
				procedures++
				if len(tc.Implements) == 0 {
					t.Errorf("%s stands in %s without a case", tc.ObjectKey, tc.Library)
				}
				for _, c := range tc.Implements {
					if c.Library != tc.Library {
						t.Errorf("%s in %s carries %s of %s", tc.ObjectKey, tc.Library, c.ObjectKey, c.Library)
					}
					if rank(c) != number(tc.ObjectText) {
						t.Errorf("%s (TP.%d) in %s carries %s, the case %d of %s",
							tc.ObjectKey, number(tc.ObjectText), tc.Library, c.ObjectKey, rank(c), c.Stream)
					}
				}
			}
		}
	}
	if procedures == 0 || cases == 0 {
		t.Fatalf("%d procedures and %d cases at SWE.6", procedures, cases)
	}
	t.Logf("%d SWE.6 procedures, %d cases, each with its partner", procedures, cases)
}

// Test_TheMethodsComeFromTheFile: every generated requirement names the
// verification method and every test case the design technique the
// configuration file gives; a test procedure names none.
//
//	Generated without them, the second column of the requirements and the
//	tests tab stood empty on every generated stack (2026-12-07).
//
// @implements TC_62@1.1.1
func Test_TheMethodsComeFromTheFile(t *testing.T) {

	freshData(t, "tiny")

	requirements, cases, procedures := 0, 0, 0
	seen := map[*storage.EdgedbTest]bool{}
	for _, r := range storage.SyntheticData.Requirements {
		requirements++
		if r.VerificationMethod != "test" {
			t.Fatalf("%s %s names %q", r.Level, r.ObjectKey, r.VerificationMethod)
		}
		for _, tc := range r.TestedBy {
			if seen[tc] {
				continue
			}
			seen[tc] = true
			want := "equivalence partitioning"
			if storage.KindOfKey(tc.Level) == storage.LevelTestprocedure {
				want = ""
				procedures++
			} else {
				cases++
			}
			if tc.DesignTechnique != want {
				t.Fatalf("%s %s names %q, want %q", tc.Level, tc.ObjectKey, tc.DesignTechnique, want)
			}
		}
	}
	if requirements == 0 || cases == 0 || procedures == 0 {
		t.Fatalf("%d requirements, %d test cases, %d procedures", requirements, cases, procedures)
	}
}
