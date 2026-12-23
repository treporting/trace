//go:build unit

package generator

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// a SYS.1 module of seven revisions over five releases: the releases reaching
// 0.1, 0.3, 0.4, 0.6 and 0.7, their baselines holding 0.1, 0.2, 0.4, 0.5 and
// 0.7, release 2 holding 0.3 in none
//
//	Read off the artifacts of each SYS.1 module of small: a release reaches
//	round(M·r/R) and at least one on, the first revision it passes stands in
//	its baseline and the others in none. An artifact names no release, so
//	the one without a baseline belongs to the release of the baseline before
//	it.
//
// @implements TC_25@2.1.1
func Test_ASys1ModuleRunsThroughItsRevisions(t *testing.T) {
	readOnlyData(t, "small")
	data := storage.SyntheticData
	releases := data.Sizes.Releases
	given := configuredLevel("r1").ModuleRevisions

	type passed struct {
		revision int
		baseline string
	}
	modules := map[string][]passed{} //	project|module -> the revisions it passed
	for _, a := range data.Artifacts {
		if a.Level != "r1" {
			continue
		}
		_, n, _ := strings.Cut(a.Revision, ".")
		revision, err := strconv.Atoi(n)
		if !strings.HasPrefix(a.Revision, "0.") || err != nil {
			t.Errorf("%s stands at revision %q", a.ModuleID, a.Revision)
			continue
		}
		modules[a.Project+"|"+a.ModuleID] = append(modules[a.Project+"|"+a.ModuleID], passed{revision, a.Baseline})
	}
	if len(modules) == 0 {
		t.Fatal("no SYS.1 module in small")
	}

	example := false
	for k, ps := range modules {
		slices.SortFunc(ps, func(a, b passed) int { return a.revision - b.revision })
		_, module, _ := strings.Cut(k, "|")
		f, err := strconv.Atoi(strings.TrimPrefix(module, "module-r1:function-"))
		if err != nil {
			t.Errorf("%s names no function", module)
			continue
		}
		m := given[len(given)-1] + f - len(given)
		if f <= len(given) {
			m = given[f-1]
		}

		//	the releases: the revisions from one baseline to the next
		var ends, baselines []int
		for i, p := range ps {
			if p.revision != i+1 {
				t.Errorf("%s: revision 0.%d where 0.%d is due", k, p.revision, i+1)
			}
			if p.baseline != "" {
				baselines = append(baselines, p.revision)
				ends = append(ends, p.revision)
			} else if len(ends) > 0 {
				ends[len(ends)-1] = p.revision
			} else {
				t.Errorf("%s: 0.%d stands in no baseline, and no release before it", k, p.revision)
			}
		}

		var wantEnds, wantBaselines []int
		reached := 0
		for r := 1; r <= releases; r++ {
			end := max(int(math.Round(float64(m*r)/float64(releases))), reached+1)
			wantBaselines = append(wantBaselines, reached+1)
			wantEnds = append(wantEnds, end)
			reached = end
		}
		if !slices.Equal(ends, wantEnds) || !slices.Equal(baselines, wantBaselines) {
			t.Errorf("%s of %d revisions: the releases reach %v, their baselines hold %v; want %v and %v", k, m, ends, baselines, wantEnds, wantBaselines)
		}
		if m == 7 && releases == 5 {
			example = true
			if !slices.Equal(ends, []int{1, 3, 4, 6, 7}) || !slices.Equal(baselines, []int{1, 2, 4, 5, 7}) {
				t.Errorf("%s: seven over five releases reach %v with %v in the baselines, want 1, 3, 4, 6, 7 and 1, 2, 4, 5, 7", k, ends, baselines)
			}
		}
	}
	if !example {
		t.Error("no SYS.1 module of small runs through seven revisions over five releases")
	}
}

// a hazard and a clause of release r: revision-r
//
// @implements TC_26@1.1.1
func Test_AHazardAndAClauseCarryTheirRelease(t *testing.T) {
	readOnlyData(t, "small")
	data := storage.SyntheticData

	want := func(release string) string {
		return "revision-" + release[strings.LastIndex(release, ".")+1:]
	}
	for _, h := range data.Hazards {
		if h.Revision != want(h.Release) {
			t.Errorf("%s of %s carries %q, want %q", h.ObjectText, h.Release, h.Revision, want(h.Release))
		}
	}
	for _, c := range data.Normatives {
		if c.Revision != want(c.Release) {
			t.Errorf("%s of %s carries %q, want %q", c.ObjectText, c.Release, c.Revision, want(c.Release))
		}
	}
	if len(data.Hazards) == 0 || len(data.Normatives) == 0 {
		t.Fatalf("%d hazards and %d clauses in small", len(data.Hazards), len(data.Normatives))
	}
}
