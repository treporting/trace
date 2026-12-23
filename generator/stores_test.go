//go:build unit

package generator

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// the stores of the levels as the configuration file gives them:
// level key -> the store of each platform, or one store for all
func storesOfLevels() (map[string][]string, map[string][]string) {
	of := map[string][]string{}    //	level key -> stores
	holds := map[string][]string{} //	store -> level names, in the order of the file
	for _, l := range configured().Levels {
		stores := l.StorePerPlatform
		if len(stores) == 0 {
			stores = []string{l.Store}
		}
		of[l.Key] = stores
		for _, s := range stores {
			holds[s] = append(holds[s], l.Name)
		}
	}
	return of, holds
}

// storeOf is the store an object of this level on this platform is kept in.
func storeOf(of map[string][]string, level, platform string) string {
	stores := of[level]
	if len(stores) == 1 {
		return stores[0]
	}
	n, _ := strconv.Atoi(strings.TrimPrefix(platform, "platform-"))
	if n < 1 || n > len(stores) {
		return ""
	}
	return stores[n-1]
}

// each level: in the store the file assigns it, of the category of that
// store, e.g. SYS.1 in s-1 of the category DOORS, the text of the store
// naming its levels, e.g. SYS.1, SYS.2, SYS.3
//
// @implements TC_34@1.1.1
func Test_EachLevelIsKeptInItsStore(t *testing.T) {
	readOnlyData(t, "small")
	data := storage.SyntheticData
	of, holds := storesOfLevels()
	stores := configured().Stores

	//	the objects, walked from the requirements
	objects := 0
	check := func(level, platform, system, text string) {
		objects++
		if want := storeOf(of, level, platform); system != want {
			t.Errorf("%s of %s on %q is kept in %q, want %q", text, nameOf(level), platform, system, want)
		}
	}
	for _, r := range data.Requirements {
		check(r.Level, "", r.System, r.ObjectText)
		for _, tc := range r.TestedBy {
			check(tc.Level, tc.Stream, tc.System, tc.ObjectText)
			for _, tr := range tc.ResultOf {
				check(tr.Level, tr.Stream, tr.System, tr.ObjectText)
			}
		}
	}
	for _, h := range data.Hazards {
		check(h.Level, "", h.System, h.ObjectText)
	}
	for _, c := range data.Normatives {
		check(c.Level, "", c.System, c.ObjectText)
	}
	if objects == 0 || len(data.Artifacts) == 0 {
		t.Fatalf("%d objects and %d artifacts in the data", objects, len(data.Artifacts))
	}
	t.Logf("%d objects and %d artifacts, in %d stores", objects, len(data.Artifacts), len(data.Systems))

	//	the artifacts, and the stores with their category and their text
	for _, a := range data.Artifacts {
		if want := storeOf(of, a.Level, a.Platform); a.System != want {
			t.Errorf("artifact %s of %s on %q is kept in %q, want %q", a.Name, a.Level, a.Platform, a.System, want)
		}
	}
	for _, s := range data.Systems {
		if want := stores[s.Name].Category; s.Category != want {
			t.Errorf("%s is of the category %q, the file gives %q", s.Name, s.Category, want)
		}
		if want := strings.Join(holds[s.Name], ", "); s.Text != want {
			t.Errorf("%s reads %q, want %q", s.Name, s.Text, want)
		}
	}

	//	the example: SYS.1 in s-1 of the category DOORS, which names SYS.1,
	//	SYS.2, SYS.3
	i := slices.IndexFunc(data.Systems, func(s *storage.EdgedbSystem) bool { return s.Name == "s-1" })
	if i < 0 {
		t.Fatal("small keeps nothing in s-1")
	}
	if s := data.Systems[i]; s.Category != "DOORS" || s.Text != "SYS.1, SYS.2, SYS.3" || storeOf(of, configuredLevel("r1").Key, "") != "s-1" {
		t.Errorf("s-1 is of the category %q and reads %q, SYS.1 is kept in %q; want DOORS, SYS.1, SYS.2, SYS.3 and s-1",
			s.Category, s.Text, storeOf(of, "r1", ""))
	}
}

// a size whose data holds nothing of a store: that store left out
//
//	tiny of one release: revision 1 runs no test, so the stores of the
//	results hold nothing.
//
// @implements TC_36@1.1.1
func Test_AStoreThatHoldsNothingIsLeftOut(t *testing.T) {
	freshDataWith(t, "tiny", func(s *storage.SyntheticSizeSet) { s.Releases = 1 })
	data := storage.SyntheticData

	holding := map[string]bool{}
	for _, a := range data.Artifacts {
		holding[a.System] = true
	}
	listed := map[string]bool{}
	for _, s := range data.Systems {
		listed[s.Name] = true
		if !holding[s.Name] {
			t.Errorf("%s holds nothing and is listed", s.Name)
		}
	}
	left := 0
	for name := range configured().Stores {
		if holding[name] && !listed[name] {
			t.Errorf("%s holds something and is not listed", name)
		}
		if !holding[name] {
			left++
		}
	}
	if left == 0 {
		t.Fatal("every store of the file holds something in tiny of one release")
	}
	t.Logf("%d of the %d stores of the file left out", left, len(configured().Stores))
}
