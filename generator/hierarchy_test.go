//go:build unit

package generator

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/treporting/trace/storage"
)

// more libraries of the days the file gives than fit into their release: each
// the days of the release divided by its libraries, the last ending inside
// the release
//
//	tiny with ten libraries in every release: ten of library_days do not fit
//	into release_days, so each gets release_days / 10.
//
// @implements TC_7@1.1.1
func Test_LibrariesThatDoNotFitShareTheirRelease(t *testing.T) {
	const count = 10
	c := configured()
	if count*c.LibraryDays <= c.ReleaseDays {
		t.Fatalf("%d libraries of %d days fit into %d, the test needs more than fit", count, c.LibraryDays, c.ReleaseDays)
	}
	freshDataWith(t, "tiny", func(s *storage.SyntheticSizeSet) { s.LibrariesPerRelease = []int{count} })

	day := func(d string) time.Time {
		x, err := time.Parse("2006-01-02", d)
		if err != nil {
			t.Fatalf("%q is no date", d)
		}
		return x
	}
	days := func(from, to string) int { return int(day(to).Sub(day(from)).Hours()/24) + 1 }

	rproject := storage.SyntheticData.Organizations[0].RProjects[0]
	lproject := rproject.LProjects[0]
	for _, release := range rproject.Releases {
		libraries := librariesOfRelease(lproject, release)
		if len(libraries) != count {
			t.Errorf("%s: %s delivers %d libraries, want %d", release.Name, lproject.Name, len(libraries), count)
			continue
		}
		for _, library := range libraries {
			if got := days(library.StartAt, library.EndAt); got != c.ReleaseDays/count {
				t.Errorf("%s: %s spans %d days, want %d / %d = %d", release.Name, library.Name, got, c.ReleaseDays, count, c.ReleaseDays/count)
			}
		}
		if last := libraries[len(libraries)-1]; last.EndAt > release.EndAt {
			t.Errorf("%s ends %s, its release %s on %s", last.Name, last.EndAt, release.Name, release.EndAt)
		}
	}
}

// a size of three lprojects: the first rproject of an organization one
// lproject, every later rproject three
//
// @implements TC_8@1.1.1
func Test_OnlyTheFirstRprojectHasOneLproject(t *testing.T) {
	data := twoRprojectsData(t)
	if data.Sizes.LProjects != 3 {
		t.Fatalf("the data has %d lprojects, the test is written for three", data.Sizes.LProjects)
	}

	later := 0
	for _, organization := range data.Organizations {
		for p, rproject := range organization.RProjects {
			want := 3
			if p == 0 {
				want = 1
			} else {
				later++
			}
			if len(rproject.LProjects) != want {
				t.Errorf("%s has %d lprojects, want %d", rproject.Name, len(rproject.LProjects), want)
			}
		}
	}
	if later == 0 {
		t.Fatal("no organization of the data has a second rproject")
	}
}

// every other lproject: in each release the libraries the configuration file
// gives, e.g. six
//
// @implements TC_10@1.1.1
func Test_EveryOtherLprojectDeliversTheFilesLibraries(t *testing.T) {
	want := configured().OtherLProjectLibraries
	if want != 6 {
		t.Errorf("the file gives %d libraries per release, the example of the test case six", want)
	}
	data := twoRprojectsData(t)

	other := 0
	for o, organization := range data.Organizations {
		for p, rproject := range organization.RProjects {
			for l, lproject := range rproject.LProjects {
				if o == 0 && p == 0 && l == 0 {
					continue //	the first, by its size
				}
				other++
				for _, release := range rproject.Releases {
					if got := len(librariesOfRelease(lproject, release)); got != want {
						t.Errorf("%s delivers %d libraries in %s, want %d", lproject.Name, got, release.Name, want)
					}
				}
			}
		}
	}
	if other == 0 {
		t.Fatal("the data has no lproject but the first")
	}
}

// an rproject of three lprojects: SYS.3 and the levels below in each
// lproject, each carrying it as its project, the levels above in the
// rproject
//
//	The levels in the order of the level table: SYS.3 and every one after it
//	are the lprojects', the test cases and results with them.
//
// @implements TC_68@1.1.1
func Test_FromSys3DownTheLevelsStandInEachLproject(t *testing.T) {
	data := twoRprojectsData(t)

	below := map[string]bool{} //	level name -> SYS.3 or below
	from := false
	for _, l := range Levels {
		from = from || l.Name == "SYS.3"
		below[l.Name] = from
	}
	if !below["SYS.3"] || below["SYS.2"] {
		t.Fatal("the level table holds no SYS.3 after SYS.2")
	}

	lprojectsOf := map[string]map[string]bool{} //	rproject -> its lprojects
	rprojectOf := map[string]string{}           //	release -> rproject
	for _, organization := range data.Organizations {
		for _, rproject := range organization.RProjects {
			lprojectsOf[rproject.Name] = map[string]bool{}
			for _, lproject := range rproject.LProjects {
				lprojectsOf[rproject.Name][lproject.Name] = true
			}
			for _, release := range rproject.Releases {
				rprojectOf[release.Name] = rproject.Name
			}
		}
	}

	carried := map[string]map[string]bool{} //	rproject -> the lprojects its objects carry
	check := func(release, level, text, project string) {
		rproject := rprojectOf[release]
		if !below[nameOf(level)] {
			if project != rproject {
				t.Errorf("%s %s of %s carries %s, want its rproject %s", release, text, nameOf(level), project, rproject)
			}
			return
		}
		if !lprojectsOf[rproject][project] {
			t.Errorf("%s %s of %s carries %s, no lproject of %s", release, text, nameOf(level), project, rproject)
			return
		}
		if carried[rproject] == nil {
			carried[rproject] = map[string]bool{}
		}
		carried[rproject][project] = true
	}
	for _, r := range data.Requirements {
		check(r.Release, r.Level, r.ObjectText, r.Project)
		for _, tc := range r.TestedBy {
			check(tc.Release, tc.Level, tc.ObjectText, tc.Project)
			for _, tr := range tc.ResultOf {
				check(tr.Release, tr.Level, tr.ObjectText, tr.Project)
			}
		}
	}

	//	the example: an rproject of three lprojects, each of them carried
	three := 0
	for rproject, lprojects := range lprojectsOf {
		if len(lprojects) != 3 {
			continue
		}
		three++
		if len(carried[rproject]) != 3 {
			t.Errorf("the objects of %s carry %d of its three lprojects", rproject, len(carried[rproject]))
		}
	}
	if three == 0 {
		t.Fatal("the data has no rproject of three lprojects")
	}
}

// a requirement and a test case: the links to their children, test cases
// and results handed; the links back from a result to its test case and
// from a requirement to its parents empty
//
//	The storage sets the links back as it writes; the generator hands over
//	only what points down - and, from a test case, the requirement it tests.
//
// @implements TC_29@1.1.1
func Test_TheLinksAreHandedFromAbove(t *testing.T) {
	readOnlyData(t, "small")

	children, testcases, results := 0, 0, 0
	for _, r := range storage.SyntheticData.Requirements {
		if len(r.ChildOf) > 0 {
			t.Errorf("%s %s names %d parents, want the link back empty", r.Release, r.ObjectText, len(r.ChildOf))
		}
		children += len(r.ParentOf)
		for _, tc := range r.TestedBy {
			testcases++
			if !slices.Contains(tc.TestFor, r) {
				t.Errorf("%s %s does not name %s, the requirement it tests", tc.Release, tc.ObjectText, r.ObjectText)
			}
			for _, tr := range tc.ResultOf {
				results++
				if len(tr.ResultFor) > 0 {
					t.Errorf("%s %s names %d test cases, want the link back empty", tr.Release, tr.ObjectText, len(tr.ResultFor))
				}
			}
		}
	}
	if children == 0 || testcases == 0 || results == 0 {
		t.Fatalf("handed: %d links to children, %d to test cases, %d to results", children, testcases, results)
	}
}

// an lproject of C components in a release: 20 + C SWE.2, one each under the
// first 20 + C SWE.1 with a parent; the other SWE.1 and the SWE.1 without a
// parent none
//
//	The first by their running number, which the data does not
//	carry. The id of a SWE.1 counts in the one module of its lproject in the
//	same order - first generated, kept by the path - so it stands in.
//
// @implements TC_88@1.1.1
func Test_TheFirstSwe1CarryTheSwe2(t *testing.T) {
	readOnlyData(t, "small")
	data := storage.SyntheticData

	child := map[*storage.EdgedbRequirement]bool{}
	for _, r := range data.Requirements {
		for _, c := range r.ParentOf {
			child[c] = true
		}
	}
	type at struct{ release, project string }
	withParent := map[at][]*storage.EdgedbRequirement{}
	seen := map[*storage.EdgedbRequirement]bool{}
	for _, r := range data.Requirements {
		if nameOf(r.Level) != "SWE.1" || seen[r] {
			continue
		}
		seen[r] = true
		swe2 := 0
		for _, c := range r.ParentOf {
			if nameOf(c.Level) == "SWE.2" {
				swe2++
			}
		}
		if !child[r] {
			if swe2 > 0 {
				t.Errorf("%s %s has no parent and %d SWE.2", r.Release, r.ObjectText, swe2)
			}
			continue
		}
		k := at{r.Release, r.Project}
		withParent[k] = append(withParent[k], r)
	}
	if len(withParent) == 0 {
		t.Fatal("no SWE.1 with a parent in small")
	}

	for k, swe1 := range withParent {
		n, err := strconv.Atoi(k.project[strings.LastIndex(k.project, ".")+1:])
		if err != nil {
			t.Fatalf("%s names no lproject number", k.project)
		}
		want := 20 + shapeOfSubsystem(data.Sizes, n).Components
		if len(swe1) < want {
			t.Errorf("%s %s: %d SWE.1 with a parent, fewer than the %d SWE.2", k.release, k.project, len(swe1), want)
		}
		slices.SortFunc(swe1, func(a, b *storage.EdgedbRequirement) int { return int(a.ObjectID - b.ObjectID) })
		total := 0
		for i, r := range swe1 {
			swe2 := 0
			for _, c := range r.ParentOf {
				if nameOf(c.Level) == "SWE.2" {
					swe2++
				}
			}
			total += swe2
			if wantHere := map[bool]int{true: 1, false: 0}[i < want]; swe2 != wantHere {
				t.Errorf("%s %s: %s, SWE.1 %d by its number, has %d SWE.2, want %d", k.release, k.project, r.ObjectText, i+1, swe2, wantHere)
			}
		}
		if total != want {
			t.Errorf("%s %s: %d SWE.2, want 20 + C = %d", k.release, k.project, total, want)
		}
	}
}

// the SWE.1 of a subsystem: two SWE.3 each while the share of its tree lasts,
// then one, every SWE.1 at least one
//
//	The tree of a SWE.1 is the first feature it carries: a SYS.2 shared adds
//	the features of its other parents after it. In the order of
//	their ids - first generated, which is the running number's order - the
//	SWE.1 of a tree have two SWE.3 and then one, never two again. How long
//	the share lasts is the sum of the shares and not this test's.
//
// @implements TC_83@1.1.1
func Test_TheSwe1HaveTwoSwe3WhileTheShareLasts(t *testing.T) {
	readOnlyData(t, "small")

	type tree struct{ release, project, feature string }
	trees := map[tree][]*storage.EdgedbRequirement{}
	seen := map[*storage.EdgedbRequirement]bool{}
	for _, r := range storage.SyntheticData.Requirements {
		if nameOf(r.Level) != "SWE.1" || seen[r] {
			continue
		}
		seen[r] = true
		first, _, _ := strings.Cut(r.MFeature, "\n")
		k := tree{r.Release, r.Project, first}
		trees[k] = append(trees[k], r)
	}

	both := 0
	for k, swe1 := range trees {
		slices.SortFunc(swe1, func(a, b *storage.EdgedbRequirement) int { return int(a.ObjectID - b.ObjectID) })
		var counts []int
		for _, r := range swe1 {
			texts := map[string]bool{} //	a SWE.3 once, not once per library
			for _, c := range r.ParentOf {
				if nameOf(c.Level) == "SWE.3" {
					texts[c.ObjectText] = true
				}
			}
			counts = append(counts, len(texts))
		}
		one := false
		for i, n := range counts {
			if n < 1 || n > 2 || (one && n == 2) {
				t.Errorf("%s %s, tree %q: SWE.1 %d of %d has %d SWE.3, the tree %v", k.release, k.project, k.feature, i+1, len(counts), n, counts)
				break
			}
			one = one || n == 1
		}
		if slices.Contains(counts, 2) && slices.Contains(counts, 1) {
			both++
		}
	}
	if both == 0 {
		t.Fatal("no tree of small gives two SWE.3 and then one")
	}
	t.Logf("%d trees, %d of them two SWE.3 and then one", len(trees), both)
}

// a release: the trees generated first by function and feature, then the
// requirements without a parent, then the later features, each depth first
//
//	The roots of every release in the order the release holds them. Depth
//	first is read off the ids of release 1, where every object is new: an
//	id counts in its module in the order of generation, so walked depth
//	first from the roots, each module meets its ids rising. Objects per
//	library stand once per library and are left out, and so are the links of
//	a shared SYS.2 to its further parents.
//
//	A module holds one level, so what this sees is the order within each
//	level. Generated level by level, in the order of the trees, the ids would
//	rise the same way: the data carries no count over the levels that could
//	tell the two apart.
//
// @implements TC_66@1.1.1
func Test_AReleaseIsGeneratedTreeByTree(t *testing.T) {
	readOnlyData(t, "small")
	rproject := storage.SyntheticData.Organizations[0].RProjects[0]

	inFirst := map[string]bool{}
	for _, r := range rproject.Releases[0].Requirements {
		inFirst[r.Feature] = true
	}
	number := func(s string) int { return numberOf(t, s) }

	later := 0
	for _, release := range rproject.Releases {
		phase, function, feature := 0, 0, 0
		for i, r := range release.Requirements {
			p := 1 //	without a parent
			if nameOf(r.Level) == "SYS.1" {
				p = 0
				if !inFirst[r.Feature] {
					p = 2
					later++
				}
			}
			if p < phase {
				t.Errorf("%s: root %d, %s %s, stands after the %s", release.Name, i+1, nameOf(r.Level), r.ObjectText,
					[]string{"features", "requirements without a parent", "later features"}[phase])
				break
			}
			phase = p
			if p != 0 {
				continue
			}
			f, k := number(r.Function), number(r.Feature)
			if f < function || (f == function && k < feature) {
				t.Errorf("%s: root %d of %s stands after %s", release.Name, i+1, r.Feature, "feature-"+strconv.Itoa(function)+"."+strconv.Itoa(feature))
				break
			}
			function, feature = f, k
		}
	}
	if later == 0 {
		t.Fatal("no later feature in small")
	}

	//	depth first, in release 1
	last := map[string]int64{} //	project|module -> the id met last
	seen := map[*storage.EdgedbRequirement]bool{}
	met := 0
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if seen[r] {
			return
		}
		seen[r] = true
		if r.Library == "" {
			met++
			k := r.Project + "|" + r.ModuleID
			if r.ObjectID <= last[k] {
				t.Errorf("%s %s, id %d, met after id %d of %s", r.Release, r.ObjectText, r.ObjectID, last[k], r.ModuleID)
			}
			last[k] = r.ObjectID
		}
		//	under the parent it was generated under, whose path its text
		//	carries; a SYS.2 shared hangs under others after the
		//	trees are built
		for _, c := range r.ParentOf {
			if strings.HasPrefix(c.ObjectText, r.ObjectText+"_") {
				walk(c)
			}
		}
	}
	for _, r := range rproject.Releases[0].Requirements {
		walk(r)
	}
	if met == 0 {
		t.Fatal("release 1 holds no requirement")
	}
	t.Logf("%d requirements of release 1 met depth first, in %d modules", met, len(last))
}
