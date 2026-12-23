//go:build unit

package generator

import (
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// both platforms have testcases and results, on every test level
//
//	They did not: a testcase was written once, in the context of the first
//	stream, so the second platform had no testcase at all - and no result
//	either, because a result hangs from a testcase. Asking the maturity table
//	for the second stream answered with empty columns all the way down.
//
//	How many each platform gets is the level table's business - FullStream
//	names the one that runs everything, and the other runs half. This asks only
//	that neither is empty, which is what was wrong.
//
// @implements TC_92@2.1.1
func Test_BothPlatformsHaveTestsOnEveryLevel(t *testing.T) {

	readOnlyData(t, "small")

	perLevel := map[string]map[string]int{}
	count := func(level, stream string) {
		if perLevel[level] == nil {
			perLevel[level] = map[string]int{}
		}
		perLevel[level][stream]++
	}

	var walk func(r *storage.EdgedbRequirement)
	seen := map[*storage.EdgedbRequirement]bool{}
	walk = func(r *storage.EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true
		for _, tc := range r.TestedBy {
			count(nameOf(tc.Level), tc.Stream)
			for _, tr := range tc.ResultOf {
				count(nameOf(tr.Level), tr.Stream)
			}
		}
		for _, k := range r.ParentOf {
			walk(k)
		}
	}
	for _, r := range storage.SyntheticData.Requirements {
		walk(r)
	}

	if len(perLevel) == 0 {
		t.Fatal("no testcase in the data at all")
	}

	for _, lvl := range Levels {
		if lvl.Kind != KindTestcase && lvl.Kind != KindTestresult {
			continue
		}
		if streamsOf(lvl, storage.SyntheticData.Sizes.Streams) <= 1 {
			continue
		}

		//	the names are built where they are produced - a SYS test is
		//	named by its platform, a SWE test by its stream - so this cannot
		//	end up asserting a name nothing writes
		for _, nummer := range []int{1, 2} {
			stream := streamNameOf(lvl, nummer)
			if perLevel[lvl.Name][stream] == 0 {
				t.Errorf("%s has nothing on %s: %v", lvl.Name, stream, perLevel[lvl.Name])
			}
		}
	}
}

// a size of one stream: the SYS.1 still one line for platform-1 and one for
// platform-2
//
// @implements TC_53@1.1.1
func Test_OneStreamStillLaunchesOnBothPlatforms(t *testing.T) {
	freshData(t, "tiny")
	if n := storage.SyntheticData.Sizes.Streams; n != 1 {
		t.Fatalf("tiny has %d streams, the test is written for one", n)
	}

	sys1 := 0
	for _, r := range storage.SyntheticData.Requirements {
		if nameOf(r.Level) != "SYS.1" {
			continue
		}
		sys1++
		lines := strings.Split(r.MPlatformLaunch, "\n")
		if len(lines) != 2 || !strings.HasPrefix(lines[0], "platform-1=") || !strings.HasPrefix(lines[1], "platform-2=") {
			t.Errorf("%s %s launches %q, want one line for platform-1 and one for platform-2", r.Release, r.ObjectText, r.MPlatformLaunch)
		}
	}
	if sys1 == 0 {
		t.Fatal("no SYS.1 in tiny")
	}
}

// a size of one stream: every test case run on it
//
//	On two streams the one further from the full stream runs only the
//	requirements of an even running number. With one, whatever the full
//	stream of the level, every requirement under a test level has its test
//	cases on the one stream - platform-1 or stream-1.
//
// @implements TC_93@1.1.1
func Test_OneStreamRunsEveryTestcase(t *testing.T) {
	freshData(t, "tiny")
	if n := storage.SyntheticData.Sizes.Streams; n != 1 {
		t.Fatalf("tiny has %d streams, the test is written for one", n)
	}

	//	a test level per component passes by what describes none: SWE.5
	//	integrates components, and the twenty further SWE.2 describe none
	testLevels := map[string][]Level{} //	level -> the test levels under it
	for _, l := range Levels {
		if l.PerStream && strings.HasSuffix(l.Name, " TC") {
			testLevels[l.Under] = append(testLevels[l.Under], l)
		}
	}

	tested := 0
	for _, r := range storage.SyntheticData.Requirements {
		on := map[string]bool{} //	test level -> tested here
		for _, tc := range r.TestedBy {
			name := nameOf(tc.Level)
			if tc.Stream != "platform-1" && tc.Stream != "stream-1" {
				t.Errorf("%s %s: %s %s runs on %q", r.Release, r.ObjectText, name, tc.ObjectText, tc.Stream)
			}
			on[name] = true
		}
		for _, level := range testLevels[nameOf(r.Level)] {
			if level.PerComponent && r.Component == "" {
				continue
			}
			if !on[level.Name] {
				t.Errorf("%s %s in %s: no %s", r.Release, r.ObjectText, r.Library, level.Name)
				continue
			}
			tested++
		}
	}
	if tested == 0 {
		t.Fatal("no requirement under a test level")
	}
	t.Logf("%d requirements and test levels, each run on the one stream", tested)
}
