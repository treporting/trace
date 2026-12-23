//go:build unit

package generator

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// The names and texts the generator writes, each read off the data and not off the function that writes it:
// a name the data does not carry is no name.

// contiguous says whether the numbers are 1 to n, each once.
func contiguous(numbers []int) bool {
	sorted := slices.Sorted(slices.Values(numbers))
	for i, n := range sorted {
		if n != i+1 {
			return false
		}
	}
	return true
}

// numberOf is the number a name ends in, after its last "-", "." or ":".
func numberOf(t *testing.T, name string) int {
	t.Helper()
	at := strings.LastIndexAny(name, "-.:")
	n, err := strconv.Atoi(name[at+1:])
	if err != nil {
		t.Fatalf("%q ends in no number", name)
	}
	return n
}

// an organization, rproject, lproject, release and library named by its kind
// and the numbers of its parents and its own
//
//	Tiny with a second rproject of three lprojects, see twoRprojectsData. A
//	library is counted over all the releases of its lproject, so its numbers
//	run on from one release to the next in the order they were delivered.
//
// @implements TC_31@1.1.1
func Test_TheHierarchyIsNamedByItsNumbers(t *testing.T) {
	data := twoRprojectsData(t)

	example := map[string]bool{}
	for o, organization := range data.Organizations {
		on := strconv.Itoa(o + 1)
		if organization.Name != "organization-"+on {
			t.Errorf("organization %d is called %s", o+1, organization.Name)
		}
		for p, rproject := range organization.RProjects {
			pn := on + "." + strconv.Itoa(p+1)
			if rproject.Name != "rproject-"+pn {
				t.Errorf("rproject %d of %s is called %s", p+1, organization.Name, rproject.Name)
			}
			example[rproject.Name] = true
			for r, release := range rproject.Releases {
				if want := "release-" + pn + "." + strconv.Itoa(r+1); release.Name != want {
					t.Errorf("release %d of %s is called %s, want %s", r+1, rproject.Name, release.Name, want)
				}
			}
			for l, lproject := range rproject.LProjects {
				ln := pn + "." + strconv.Itoa(l+1)
				if lproject.Name != "lproject-"+ln {
					t.Errorf("lproject %d of %s is called %s", l+1, rproject.Name, lproject.Name)
				}
				example[lproject.Name] = true

				//	counted over all releases, in the order delivered
				libraries := slices.Clone(lproject.Libraries)
				slices.SortStableFunc(libraries, func(a, b storage.Library) int { return strings.Compare(a.StartAt, b.StartAt) })
				for i, library := range libraries {
					if want := "library-" + ln + "." + strconv.Itoa(i+1); library.Name != want {
						t.Errorf("library %d of %s, delivered %s, is called %s, want %s", i+1, lproject.Name, library.StartAt, library.Name, want)
					}
					example[library.Name] = true
				}
			}
		}
	}

	//	the examples of the test case
	for _, name := range []string{"rproject-1.2", "lproject-1.2.3", "library-1.1.1.20"} {
		if !example[name] {
			t.Errorf("the data holds no %s", name)
		}
	}
}

// a function function-f and its features feature-f.k, k counted from 1 within
// the function
//
//	tiny with three features, so that function 2, of weight 1.0, carries
//	three: the example of the test case.
//
// @implements TC_32@1.1.1
func Test_TheFunctionsAndFeaturesAreNamedByTheirNumbers(t *testing.T) {
	freshDataWith(t, "tiny", func(s *storage.SyntheticSizeSet) { s.Features = 3 })

	function := regexp.MustCompile(`^function-([0-9]+)$`)
	feature := regexp.MustCompile(`^feature-([0-9]+)\.([0-9]+)$`)

	features := map[string]map[string][]int{} //	release -> function -> its feature numbers
	for _, r := range storage.SyntheticData.Requirements {
		if r.Function == "" && r.Feature == "" {
			continue
		}
		f := function.FindStringSubmatch(r.Function)
		k := feature.FindStringSubmatch(r.Feature)
		if f == nil || k == nil {
			t.Errorf("%s %s carries %q and %q", r.Release, r.ObjectText, r.Function, r.Feature)
			continue
		}
		if k[1] != f[1] {
			t.Errorf("%s %s: %s carries %s", r.Release, r.ObjectText, r.Function, r.Feature)
		}
		if features[r.Release] == nil {
			features[r.Release] = map[string][]int{}
		}
		n, _ := strconv.Atoi(k[2])
		if !slices.Contains(features[r.Release][r.Function], n) {
			features[r.Release][r.Function] = append(features[r.Release][r.Function], n)
		}
	}
	if len(features) == 0 {
		t.Fatal("no requirement carries a function")
	}
	for release, functions := range features {
		for f, ks := range functions {
			if !contiguous(ks) {
				t.Errorf("%s: the features of %s are numbered %v, want 1 to %d", release, f, slices.Sorted(slices.Values(ks)), len(ks))
			}
		}
		//	the example: function-2 with feature-2.1 to feature-2.3
		if got := slices.Sorted(slices.Values(functions["function-2"])); !slices.Equal(got, []int{1, 2, 3}) {
			t.Errorf("%s: function-2 carries the features %v, want 1 to 3", release, got)
		}
	}
}

// the platforms platform-1 to platform-N and the streams stream-1 to
// stream-N, N the streams of the size
//
// @implements TC_33@1.1.1
func Test_ThePlatformsAndStreamsAreNamedByTheirNumbers(t *testing.T) {
	readOnlyData(t, "small")
	if n := storage.SyntheticData.Sizes.Streams; n != 2 {
		t.Fatalf("small has %d streams, the test is written for two", n)
	}

	//	walked from the requirements: the lists of the data do not hold the
	//	test cases and results of every library
	of := map[string]map[string]bool{} //	platform or stream -> names
	add := func(stream string) {
		kind, _, _ := strings.Cut(stream, "-")
		if of[kind] == nil {
			of[kind] = map[string]bool{}
		}
		of[kind][stream] = true
	}
	for _, r := range storage.SyntheticData.Requirements {
		for _, tc := range r.TestedBy {
			add(tc.Stream)
			for _, tr := range tc.ResultOf {
				add(tr.Stream)
			}
		}
	}
	want := map[string][]string{
		"platform": {"platform-1", "platform-2"},
		"stream":   {"stream-1", "stream-2"},
	}
	for kind, names := range of {
		if got := slices.Sorted(maps.Keys(names)); !slices.Equal(got, want[kind]) {
			t.Errorf("the tests run on %v, want %v", got, want[kind])
		}
	}
	for kind := range want {
		if of[kind] == nil {
			t.Errorf("no test runs on a %s", kind)
		}
	}
}

// a hazard and a measure keyed HL:n, n counted in the hazard log of its
// release, and clause c of standard s N1Ss:c
//
// @implements TC_45@1.1.1
func Test_TheHazardsAndClausesAreKeyedByTheirNumbers(t *testing.T) {
	readOnlyData(t, "small")
	data := storage.SyntheticData

	inLog := map[string][]int{} //	release -> the numbers of its hazards and measures
	for _, h := range data.Hazards {
		if !strings.HasPrefix(h.ObjectKey, "HL:") {
			t.Errorf("%s %s is keyed %s", h.Release, h.ObjectText, h.ObjectKey)
			continue
		}
		inLog[h.Release] = append(inLog[h.Release], numberOf(t, h.ObjectKey))
	}
	if len(inLog) == 0 {
		t.Fatal("no hazard in the data")
	}
	for release, ns := range inLog {
		if !contiguous(ns) {
			t.Errorf("%s: the hazard log is keyed %v, want HL:1 to HL:%d", release, slices.Sorted(slices.Values(ns)), len(ns))
		}
	}

	clause := regexp.MustCompile(`^Standard ([0-9]+) clause ([0-9]+)$`)
	for _, c := range data.Normatives {
		m := clause.FindStringSubmatch(c.ObjectText)
		if m == nil {
			t.Errorf("%s: a clause reads %q", c.Release, c.ObjectText)
			continue
		}
		if want := "N1S" + m[1] + ":" + m[2]; c.ObjectKey != want {
			t.Errorf("%s: %s is keyed %s, want %s", c.Release, c.ObjectText, c.ObjectKey, want)
		}
	}
	if len(data.Normatives) == 0 {
		t.Fatal("no clause in the data")
	}
}

// the texts Hazard Ff.h, Measure Ff.h.m, Standard s clause c and SC.file.n
//
//	f the number of the function of the hazard, and a measure the numbers of
//	its hazard; the file a source file of a unit of the component the code
//	belongs to. How h, m and n are counted no requirement says, and neither
//	does the test.
//
// @implements TC_48@1.1.1
func Test_TheHazardsClausesAndCodeReadTheirNumbers(t *testing.T) {
	readOnlyData(t, "small")
	data := storage.SyntheticData

	hazard := regexp.MustCompile(`^Hazard F([0-9]+)\.([0-9]+)$`)
	measure := regexp.MustCompile(`^Measure F([0-9]+)\.([0-9]+)\.([0-9]+)$`)
	hazards, measures := 0, 0
	for _, h := range data.Hazards {
		if h.Level != "h1" {
			continue //	a measure, read under its hazard
		}
		m := hazard.FindStringSubmatch(h.ObjectText)
		if m == nil {
			t.Errorf("%s: a hazard reads %q", h.Release, h.ObjectText)
			continue
		}
		if h.Function != "function-"+m[1] {
			t.Errorf("%s: %s belongs to %s", h.Release, h.ObjectText, h.Function)
		}
		hazards++
		for _, under := range h.ParentOf {
			mm := measure.FindStringSubmatch(under.ObjectText)
			if mm == nil || mm[1] != m[1] || mm[2] != m[2] {
				t.Errorf("%s: %s holds a measure reading %q", h.Release, h.ObjectText, under.ObjectText)
				continue
			}
			measures++
		}
	}
	if hazards == 0 || measures == 0 {
		t.Fatalf("%d hazards and %d measures in the data", hazards, measures)
	}

	//	a clause: its text and its key say the same, Test_TheHazardsAndClausesAreKeyedByTheirNumbers

	//	the code: SC.file.n, the file a source file of the component's units
	var sources []string
	for _, l := range configured().Languages {
		sources = append(sources, regexp.QuoteMeta(l.Source))
	}
	code := regexp.MustCompile(`^SC\.(unit-([0-9-]+)-[0-9]+(` + strings.Join(sources, "|") + `))\.([0-9]+)$`)
	codes := 0
	for _, c := range data.Codes {
		m := code.FindStringSubmatch(c.ObjectText)
		if m == nil {
			t.Errorf("%s: code reads %q", c.Library, c.ObjectText)
			continue
		}
		if c.Component != "component-"+m[2] {
			t.Errorf("%s: %s belongs to %s", c.Library, c.ObjectText, c.Component)
		}
		codes++
	}
	if codes == 0 {
		t.Fatal("no code in the data")
	}
}
