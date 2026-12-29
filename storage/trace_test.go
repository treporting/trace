//go:build unit

package storage_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// every testcase and every test result carries a stream
//
//	The trace filters them on it: a testcase whose stream is not the platform
//	asked for is dropped, and strings.Contains("", "stream-1") is false, so one
//	with no stream at all is dropped too. SWE.4 TC came out empty for a while
//	and was missing from the maturity table altogether, with SWE.4 TR MiL after
//	it - a result hangs under the testcase that was thrown away.
//
//	A requirement written per unit does have none: SWE.3 is written once and
//	the platforms share it. That is the one place the emptiness belongs.
func Test_EveryTestcaseAndResultCarriesAStream(t *testing.T) {

	readOnlyData(t, "small")

	testcases, results := 0, 0
	var without []string

	var walk func(r *storage.EdgedbRequirement)
	seen := map[*storage.EdgedbRequirement]bool{}
	walk = func(r *storage.EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true

		for _, tc := range r.TestedBy {
			testcases++
			if tc.Stream == "" {
				without = append(without, nameOf(tc.Level)+" "+tc.ObjectKey)
			}
			for _, tr := range tc.ResultOf {
				results++
				if tr.Stream == "" {
					without = append(without, nameOf(tr.Level)+" "+tr.ObjectKey)
				}
			}
		}
		for _, k := range r.ParentOf {
			walk(k)
		}
	}
	for _, r := range storage.SyntheticData.Requirements {
		walk(r)
	}

	if testcases == 0 || results == 0 {
		t.Fatalf("no testcases or no results in the data: %d and %d", testcases, results)
	}

	if len(without) > 0 {
		shown := without
		if len(shown) > 5 {
			shown = shown[:5]
		}
		t.Errorf("%d of %d testcases and results carry no stream, among them %v",
			len(without), testcases+results, shown)
	}
}

// and the design's own artifact carries none
//
//	The other half of the same rule. Without it, "everything carries a stream"
//	would be met by giving SWE.3 one, which is not what a stream means: the
//	design of a unit is written once and the platforms share it.
func Test_TheDesignArtifactCarriesNoStream(t *testing.T) {

	readOnlyData(t, "small")

	perLevel := map[string]int{}
	withStream := map[string]int{}
	for _, a := range storage.SyntheticData.Artifacts {
		perLevel[nameOf(a.Level)]++
		if a.Stream != "" {
			withStream[nameOf(a.Level)]++
		}
	}

	if perLevel["SWE.3"] == 0 {
		t.Fatal("no SWE.3 artifact in the data")
	}
	if withStream["SWE.3"] > 0 {
		t.Errorf("%d of %d SWE.3 artifacts carry a stream",
			withStream["SWE.3"], perLevel["SWE.3"])
	}

	if perLevel["SWE.4 TC"] == 0 {
		t.Fatal("no SWE.4 TC artifact in the data")
	}
	if withStream["SWE.4 TC"] != perLevel["SWE.4 TC"] {
		t.Errorf("%d of %d SWE.4 TC artifacts carry a stream, want all of them",
			withStream["SWE.4 TC"], perLevel["SWE.4 TC"])
	}
}

// a testcase of another platform is filtered away
//
//	The filter is what makes the stream matter, and a filter that lets
//	everything through is no filterTrace.
//
// @implements TC_23@1.1.1
func Test_ATestcaseOfAnotherPlatformIsFilteredAway(t *testing.T) {

	requirement := &storage.EdgedbRequirement{
		ObjectKey: "SYS 3.1",
		Level:     "SYS.3",
		MStatus:   "approved",
		TestedBy: []*storage.EdgedbTest{
			{ObjectKey: "SYS 4.1", Level: "SYS.4 TC",
				MStatus: "stable", Stream: "platform-2"},
		},
	}

	var out storage.EdgedbTraceTable
	out.Header = storage.HeaderOf(t, "SYS.3,SYS.4 TC")

	var filterTrace storage.FilterTrace
	filterTrace.Status = "Status"
	//	the filter below the rows as well, which is what is asked here
	filterTrace.Below = true
	filterTrace.Header = storage.HeaderOf(t, "SYS.3,SYS.4 TC")
	filterTrace.Platform = "platform-1"
	filterTrace.Stream = "stream-1"

	storage.ProcessRequirements(false, &out, []*storage.EdgedbRequirement{requirement}, filterTrace, "feature")

	for _, row := range out.Rows {
		if row.States[storage.ColumnKey("SYS.4 TC")] != "" {
			t.Errorf("a testcase of platform-2 reached a table asked for platform-1: %q",
				row.States[storage.ColumnKey("SYS.4 TC")])
		}
	}
}

// and one of the platform asked for reaches the table
func Test_ATestcaseOfThePlatformReachesTheTable(t *testing.T) {

	requirement := &storage.EdgedbRequirement{
		ObjectKey: "SWE 3.1",
		Level:     "SWE.3",
		MStatus:   "approved",
		TestedBy: []*storage.EdgedbTest{
			{ObjectKey: "SWE 4.1", Level: "SWE.4 TC",
				MStatus: "stable", Stream: "stream-1",
				ResultOf: []*storage.EdgedbTestresult{
					{ObjectKey: "SWE 4.1 R", Level: "SWE.4 TR MiL",
						MStatus: "passed", Stream: "stream-1"},
				}},
		},
	}

	var out storage.EdgedbTraceTable
	out.Header = storage.HeaderOf(t, "SWE.3,SWE.4 TC,SWE.4 TR MiL")

	var filterTrace storage.FilterTrace
	filterTrace.Status = "Status"
	filterTrace.Header = storage.HeaderOf(t, "SWE.3,SWE.4 TC,SWE.4 TR MiL")
	filterTrace.Platform = "platform-1"
	filterTrace.Stream = "stream-1"

	storage.ProcessRequirements(false, &out, []*storage.EdgedbRequirement{requirement}, filterTrace, "feature")

	reached := map[string]bool{}
	for _, row := range out.Rows {
		for level, state := range row.States {
			if state != "" {
				reached[level] = true
			}
		}
	}

	//	by key, because that is what the cells are keyed on - the level name
	//	is resolved once, where the trace is built
	for _, level := range []string{"SWE.3", "SWE.4 TC", "SWE.4 TR MiL"} {
		if !reached[storage.ColumnKey(level)] {
			t.Errorf("%s did not reach the table", level)
		}
	}
}

// a result is on the platform its testcase is written for
//
//	Both used to be chosen where they are built, and the testcase was written
//	once for all platforms. With a testcase of its own per platform, choosing
//	again would multiply - a testcase of the first stream carrying results of
//	the second, and the share the level table asks for taken twice.
//
// @implements TC_23@1.1.1
func Test_AResultIsOnItsTestcasesPlatform(t *testing.T) {

	readOnlyData(t, "small")

	checked, wrong := 0, 0

	var walk func(r *storage.EdgedbRequirement)
	seen := map[*storage.EdgedbRequirement]bool{}
	walk = func(r *storage.EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true
		for _, tc := range r.TestedBy {
			for _, tr := range tc.ResultOf {
				checked++
				//	a procedure is written once and carries the case of
				//	each platform, so its result is on one of theirs
				if len(tc.Implements) > 0 {
					if !slices.ContainsFunc(tc.Implements, func(c *storage.EdgedbTest) bool { return c.Stream == tr.Stream }) {
						wrong++
						t.Errorf("%s of %s is on %q, none of its cases is", tr.ObjectKey, tc.ObjectKey, tr.Stream)
					}
					continue
				}
				if tr.Stream != tc.Stream {
					wrong++
					if wrong <= 3 {
						t.Errorf("%s of %s is on %q, its testcase on %q",
							tr.ObjectKey, tc.ObjectKey, tr.Stream, tc.Stream)
					}
				}
			}
		}
		for _, k := range r.ParentOf {
			walk(k)
		}
	}
	for _, r := range storage.SyntheticData.Requirements {
		walk(r)
	}

	if checked == 0 {
		t.Fatal("no test result in the data at all")
	}
	if wrong > 0 {
		t.Errorf("%d of %d results are on another platform than their testcase", wrong, checked)
	}
}

// a requirement with two features is found under both
//
//	The trace filtered with HasPrefix over the whole field, so a requirement
//	carrying "EA Fahren\nEA Bremsen" was found under "EA Fahren" - because that
//	is where the field begins - and not under "EA Bremsen". In the real data
//	1823 of 5300 requirements in one baseline carry more than one, and in the
//	generated data none does, which is why it never showed.
//
// @implements TC_14@1.1.1, TC_20@1.1.1, TC_55@1.1.1
func Test_ARequirementWithTwoFeaturesIsFoundUnderBoth(t *testing.T) {

	build := func() []*storage.EdgedbRequirement {
		return []*storage.EdgedbRequirement{{
			ObjectKey: "SYS 1.1",
			Level:     "SYS.1",
			MFeature:  "EA Fahren\nEA Bremsen",
			MStatus:   "approved",
		}}
	}

	for _, chosen := range []string{"EA Fahren", "EA Bremsen"} {

		var out storage.EdgedbTraceTable
		out.Header = storage.HeaderOf(t, "SYS.1")

		var filterTrace storage.FilterTrace
		filterTrace.Status = "Status"
		filterTrace.Header = storage.HeaderOf(t, "SYS.1")
		filterTrace.Feature = chosen

		storage.ProcessRequirements(false, &out, build(), filterTrace, "feature")

		if len(out.Rows) == 0 {
			t.Errorf("feature %q found nothing", chosen)
			continue
		}
		//	the row is named from the requirement, not from the filter
		//
		//	It used to be named after the value asked for, on the reading that
		//	every row under a feature filter is that feature. The filter now
		//	lets an object through that carries none, so such a row would have
		//	claimed a feature its requirement does not have. The whole field
		//	names the row instead, which for this requirement is both of them.
		const beide = "EA Fahren, EA Bremsen"
		if out.Rows[0].Mode != beide {
			t.Errorf("feature %q names its row %q, want %q",
				chosen, out.Rows[0].Mode, beide)
		}
	}
}

// and a feature that only looks like one of them finds nothing
//
//	feature-1.1 is a prefix of feature-1.10, and the generated data holds both.
//
// @implements TC_19@1.1.1
func Test_APrefixOfAFeatureFindsNothing(t *testing.T) {

	requirement := &storage.EdgedbRequirement{
		ObjectKey: "SYS 1.1",
		Level:     "SYS.1",
		MFeature:  "feature-1.10",
		MStatus:   "approved",
	}

	var out storage.EdgedbTraceTable
	out.Header = storage.HeaderOf(t, "SYS.1")

	var filterTrace storage.FilterTrace
	filterTrace.Status = "Status"
	filterTrace.Header = storage.HeaderOf(t, "SYS.1")
	filterTrace.Feature = "feature-1.1"

	storage.ProcessRequirements(false, &out, []*storage.EdgedbRequirement{requirement}, filterTrace, "feature")

	if len(out.Rows) != 0 {
		t.Errorf("feature-1.1 selected a requirement carrying feature-1.10: %d rows", len(out.Rows))
	}
}

// a SWE testcase of another stream is filtered out at the first level too
//
//	ProcessRequirements asked only about SYS and vehicle levels, against
//	Platform, and let every SWE testcase through whatever stream was chosen.
//	printRequirement, which walks everything below the first level, asked about
//	both - so the root row of the table showed testcases of the other stream
//	and the rows under it did not. Two answers to one question, 86 per cent of
//	the two loops being the same text.
//
// @implements TC_23@1.1.1
func Test_ASweTestcaseOfAnotherStreamIsFilteredAtTheRoot(t *testing.T) {

	//	a SWE.1 at the first level, with a SWE.6 TC of the other stream
	requirement := &storage.EdgedbRequirement{
		ObjectKey: "SWE 1.1",
		Level:     "SWE.1",
		MStatus:   "approved",
		TestedBy: []*storage.EdgedbTest{
			{ObjectKey: "SWE 6.1", Level: "SWE.6 TC",
				MStatus: "stable", Stream: "stream-2"},
		},
	}

	var out storage.EdgedbTraceTable
	out.Header = storage.HeaderOf(t, "SWE.1,SWE.6 TC")

	var filterTrace storage.FilterTrace
	filterTrace.Status = "Status"
	//	the filter below the rows as well, which is what is asked here
	filterTrace.Below = true
	filterTrace.Header = storage.HeaderOf(t, "SWE.1,SWE.6 TC")
	filterTrace.Platform = "platform-1"
	filterTrace.Stream = "stream-1"

	storage.ProcessRequirements(false, &out, []*storage.EdgedbRequirement{requirement}, filterTrace, "feature")

	for _, row := range out.Rows {
		if row.States[storage.ColumnKey("SWE.6 TC")] != "" {
			t.Errorf("a SWE testcase of stream-2 reached a table asked for stream-1: %q",
				row.States[storage.ColumnKey("SWE.6 TC")])
		}
	}
}

// and one of the stream asked for reaches it
func Test_ASweTestcaseOfTheStreamReachesTheRoot(t *testing.T) {

	requirement := &storage.EdgedbRequirement{
		ObjectKey: "SWE 1.1",
		Level:     "SWE.1",
		MStatus:   "approved",
		TestedBy: []*storage.EdgedbTest{
			{ObjectKey: "SWE 6.1", Level: "SWE.6 TC",
				MStatus: "stable", Stream: "stream-1"},
		},
	}

	var out storage.EdgedbTraceTable
	out.Header = storage.HeaderOf(t, "SWE.1,SWE.6 TC")

	var filterTrace storage.FilterTrace
	filterTrace.Status = "Status"
	filterTrace.Header = storage.HeaderOf(t, "SWE.1,SWE.6 TC")
	filterTrace.Platform = "platform-1"
	filterTrace.Stream = "stream-1"

	storage.ProcessRequirements(false, &out, []*storage.EdgedbRequirement{requirement}, filterTrace, "feature")

	erreicht := false
	for _, row := range out.Rows {
		if row.States[storage.ColumnKey("SWE.6 TC")] != "" {
			erreicht = true
		}
	}
	if !erreicht {
		t.Error("the SWE.6 TC of stream-1 did not reach the table")
	}
}

// the code a requirement is implemented by is in the SC column, whichever
// level the table starts at
//
//	ProcessRequirements fills the first level and printRequirement everything
//	below it. Only printRequirement wrote the code, so the SC column stood
//	empty in a table asked for SWE.3 and filled in one asked for SYS.1 - found
//	on 2026-11-11 in the requirements tab.
func Test_TheCodeReachesTheTableAtEveryLevel(t *testing.T) {

	code := func(key string) []*storage.EdgedbCode {
		return []*storage.EdgedbCode{{ObjectKey: key, Level: "sc1", MStatus: storage.ChangeChanged}}
	}

	for _, test := range []struct {
		named        string
		requirements []*storage.EdgedbRequirement
	}{
		{"the first level", []*storage.EdgedbRequirement{
			{ObjectKey: "SWE 3.1", Level: "SWE.3", MStatus: "approved",
				ImplementedBy: code("SC 1")},
		}},
		{"a level below it", []*storage.EdgedbRequirement{
			{ObjectKey: "SWE 2.1", Level: "SWE.2", MStatus: "approved",
				ParentOf: []*storage.EdgedbRequirement{
					{ObjectKey: "SWE 3.1", Level: "SWE.3", MStatus: "approved",
						ImplementedBy: code("SC 1")},
				}},
		}},
	} {
		t.Run(test.named, func(t *testing.T) {

			var out storage.EdgedbTraceTable
			out.Header = storage.HeaderOf(t, "SWE.2,SWE.3,SC")

			var filterTrace storage.FilterTrace
			filterTrace.Status = "Status"
			filterTrace.Header = out.Header
			filterTrace.Platform = "platform-1"
			filterTrace.Stream = "stream-1"

			storage.ProcessRequirements(false, &out, test.requirements, filterTrace, "feature")

			var names, states []string
			for _, row := range out.Rows {
				names = append(names, row.Names["sc1"])
				states = append(states, row.States["sc1"])
			}
			if !slices.ContainsFunc(names, func(n string) bool { return strings.Contains(n, "SC 1,") }) {
				t.Errorf("SC 1 is in no row's SC column: %q", names)
			}
			if !slices.ContainsFunc(states, func(s string) bool { return strings.Contains(s, storage.ChangeChanged) }) {
				t.Errorf("no row shows the change %q: %q", storage.ChangeChanged, states)
			}
		})
	}
}

// SWE.3 never misses a link; without code it misses its implementation
//
//	At the first level of the table and below it alike - see gapBelow.
//
// @implements TC_11@1.1.1
func Test_SWE3MissesItsImplementationAndNeverALink(t *testing.T) {

	for _, test := range []struct {
		named string
		code  []*storage.EdgedbCode
		want  string
	}{
		{"with code", []*storage.EdgedbCode{{ObjectKey: "SC 1", Level: "sc1", MStatus: storage.ChangeNew}}, ""},
		{"without code", nil, "missingImplementation"},
	} {
		for _, start := range []string{"SWE.3", "SWE.2"} {
			t.Run(test.named+", the table at "+start, func(t *testing.T) {

				design := &storage.EdgedbRequirement{ObjectKey: "SWE 3.1", Level: "SWE.3",
					MStatus: "approved", ImplementedBy: test.code}
				requirements := []*storage.EdgedbRequirement{design}
				if start == "SWE.2" {
					requirements = []*storage.EdgedbRequirement{{ObjectKey: "SWE 2.1", Level: "SWE.2",
						MStatus: "approved", ParentOf: []*storage.EdgedbRequirement{design}}}
				}

				var out storage.EdgedbTraceTable
				out.Header = storage.HeaderOf(t, "SWE.2,SWE.3,SC")
				var filterTrace storage.FilterTrace
				filterTrace.Status = "Status"
				filterTrace.Header = out.Header
				filterTrace.Platform = "platform-1"
				filterTrace.Stream = "stream-1"

				storage.ProcessRequirements(false, &out, requirements, filterTrace, "feature")

				found := false
				for _, row := range out.Rows {
					if strings.Contains(row.States["r7"], "missingLink") {
						t.Errorf("SWE.3 counts a missingLink: %q", row.States["r7"])
					}
					if strings.Contains(row.States["r7"], "missingImplementation") {
						found = true
					}
				}
				if found != (test.want != "") {
					t.Errorf("missingImplementation counted %v, want %v", found, test.want != "")
				}
			})
		}
	}
}

// the last requirement level of the head misses its implementation, whichever
// rN it is
//
//	The tools' head ends its requirements at r5, and an r5 without code
//	counted nothing until 2026-11-25 - see gapBelow. An r5 above an r7
//	misses a link instead.
//
// @implements TC_96@1.1.1
func Test_TheLastRequirementLevelMissesItsImplementation(t *testing.T) {

	for _, test := range []struct {
		head string
		code []*storage.EdgedbCode
		want string
	}{
		{"SYS.2,SWE.1,SC", nil, "missingImplementation"},
		{"SYS.2,SWE.1,SC", []*storage.EdgedbCode{{ObjectKey: "SC 1", Level: "sc1", MStatus: storage.ChangeNew}}, ""},
		{"SWE.1,SWE.3,SC", nil, "missingLink"},
	} {
		t.Run(fmt.Sprintf("%s, %d code", test.head, len(test.code)), func(t *testing.T) {

			var out storage.EdgedbTraceTable
			out.Header = storage.HeaderOf(t, test.head)
			requirements := []*storage.EdgedbRequirement{{ObjectKey: "SWE 1", Level: "SWE.1",
				MStatus: "approved", ImplementedBy: test.code}}
			var filterTrace storage.FilterTrace
			filterTrace.Status = "Status"
			filterTrace.Header = out.Header
			filterTrace.Platform = "platform-1"
			filterTrace.Stream = "stream-1"

			storage.ProcessRequirements(false, &out, requirements, filterTrace, "feature")

			var gaps []string
			for _, gap := range []string{"missingImplementation", "missingLink"} {
				for _, row := range out.Rows {
					if strings.Contains(row.States["r5"], gap) {
						gaps = append(gaps, gap)
						break
					}
				}
			}
			if got := strings.Join(gaps, ","); got != test.want {
				t.Errorf("r5 misses %q, want %q", got, test.want)
			}
		})
	}
}

// a requirement misses a link only where the head has a level below it
//
//	The tools' head ends its requirements at r5; every SR counted a
//	missingLink there - see gapBelow.
//
// @implements TC_91@1.1.1, TC_92@1.1.1
func Test_NoMissingLinkWithoutALevelBelowInTheHead(t *testing.T) {

	for _, test := range []struct {
		head  string
		want  bool
		level string
	}{
		{"SWE.1,SWE.2", false, "SWE.2"},
		{"SWE.1,SWE.2,SWE.3", true, "SWE.2"},
		//	a level between left out: SWE.1 at r5, SWE.3 at r7
		{"SWE.1,SWE.3", true, "SWE.1"},
	} {
		t.Run(test.head, func(t *testing.T) {

			var out storage.EdgedbTraceTable
			out.Header = storage.HeaderOf(t, test.head)
			key := out.Header.KeyOf(test.level)
			requirements := []*storage.EdgedbRequirement{{ObjectKey: "SWE 1", Level: test.level, MStatus: "approved"}}
			var filterTrace storage.FilterTrace
			filterTrace.Status = "Status"
			filterTrace.Header = out.Header
			filterTrace.Platform = "platform-1"
			filterTrace.Stream = "stream-1"

			storage.ProcessRequirements(false, &out, requirements, filterTrace, "feature")

			found := false
			for _, row := range out.Rows {
				found = found || strings.Contains(row.States[key], "missingLink")
			}
			if found != test.want {
				t.Errorf("missingLink at %s counted %v, want %v", key, found, test.want)
			}
		})
	}
}

// a requirement misses a test case only where its method asks for a test
//
//	See needsATest: test or nothing named counts, demonstration or
//	inspection alone does not.
//
// @implements TC_93@1.1.1, TC_94@1.1.1, TC_95@1.1.1
func Test_MissingTestcaseFollowsTheVerificationMethod(t *testing.T) {

	for _, test := range []struct {
		method string
		want   bool
	}{
		{"", true},
		{"test", true},
		{"inspection,test", true},
		{"demonstration", false},
		{"inspection", false},
	} {
		for _, start := range []string{"SWE.1", "SWE.2"} {
			t.Run(test.method+", the table at "+start, func(t *testing.T) {

				var out storage.EdgedbTraceTable
				out.Header = storage.HeaderOf(t, "SWE.1,SWE.2")
				key := out.Header.KeyOf("SWE.2")
				r := &storage.EdgedbRequirement{ObjectKey: "SWE 2.1", Level: "SWE.2",
					MStatus: "approved", VerificationMethod: test.method}
				requirements := []*storage.EdgedbRequirement{r}
				if start == "SWE.1" {
					requirements = []*storage.EdgedbRequirement{{ObjectKey: "SWE 1.1", Level: "SWE.1",
						MStatus: "approved", VerificationMethod: "demonstration",
						ParentOf: []*storage.EdgedbRequirement{r}}}
				}
				var filterTrace storage.FilterTrace
				filterTrace.Status = "Status"
				filterTrace.Header = out.Header
				filterTrace.Platform = "platform-1"
				filterTrace.Stream = "stream-1"

				storage.ProcessRequirements(false, &out, requirements, filterTrace, "feature")

				found := false
				for _, row := range out.Rows {
					found = found || strings.Contains(row.States[key], "missingTestcase")
				}
				if found != test.want {
					t.Errorf("missingTestcase at %s counted %v, want %v", key, found, test.want)
				}
			})
		}
	}
}

// a column the configuration says is not verified misses no test
//
//	PROC, the rules, are approved by their merge; their verification_method
//	is empty, which alone would count a missingTestcase - see needsATest.
func Test_NoMissingTestcaseInAColumnThatIsNotVerified(t *testing.T) {

	for _, verified := range []bool{true, false} {
		t.Run(fmt.Sprint("verified ", verified), func(t *testing.T) {

			var out storage.EdgedbTraceTable
			out.Header = storage.HeaderOf(t, "SWE.1,SWE.2")
			key := out.Header.KeyOf("SWE.1")
			for i := range out.Header {
				if out.Header[i].Key == key {
					out.Header[i].VerificationMethod = verified
				}
			}
			requirements := []*storage.EdgedbRequirement{{ObjectKey: "SWE 1", Level: "SWE.1", MStatus: "approved"}}
			var filterTrace storage.FilterTrace
			filterTrace.Status = "Status"
			filterTrace.Header = out.Header
			filterTrace.Platform = "platform-1"
			filterTrace.Stream = "stream-1"

			storage.ProcessRequirements(false, &out, requirements, filterTrace, "feature")

			found := false
			for _, row := range out.Rows {
				found = found || strings.Contains(row.States[key], "missingTestcase")
			}
			if found != verified {
				t.Errorf("missingTestcase at %s counted %v, want %v", key, found, verified)
			}
		})
	}
}

// a test case without a test result is marked as a missing test result, and
// one with a result is not
//
// @implements TC_97@1.1.1
func Test_ATestcaseWithoutAResultMissesItsResult(t *testing.T) {

	for _, test := range []struct {
		named   string
		results []*storage.EdgedbTestresult
		want    bool
	}{
		{"with a result", []*storage.EdgedbTestresult{{ObjectKey: "SWE 4.1 R", Level: "SWE.4 TR MiL",
			MStatus: "passed", Stream: "stream-1"}}, false},
		{"without a result", nil, true},
	} {
		t.Run(test.named, func(t *testing.T) {

			requirement := &storage.EdgedbRequirement{ObjectKey: "SWE 3.1", Level: "SWE.3", MStatus: "approved",
				TestedBy: []*storage.EdgedbTest{{ObjectKey: "SWE 4.1", Level: "SWE.4 TC", MStatus: "approved",
					Stream: "stream-1", ResultOf: test.results}}}

			var out storage.EdgedbTraceTable
			out.Header = storage.HeaderOf(t, "SWE.3,SWE.4 TC,SWE.4 TR MiL")
			var filterTrace storage.FilterTrace
			filterTrace.Status = "Status"
			filterTrace.Header = out.Header
			filterTrace.Platform = "platform-1"
			filterTrace.Stream = "stream-1"

			storage.ProcessRequirements(false, &out, []*storage.EdgedbRequirement{requirement}, filterTrace, "feature")

			key := storage.ColumnKey("SWE.4 TC")
			found := false
			for _, row := range out.Rows {
				found = found || strings.Contains(row.States[key], "missingTestresult")
			}
			if found != test.want {
				t.Errorf("missingTestresult at %s counted %v, want %v", key, found, test.want)
			}
		})
	}
}
