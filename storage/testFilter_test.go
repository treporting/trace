//go:build unit

package storage

import (
	"strconv"
	"testing"
)

//
//	The empty string these tests pass for the priority is the object's own,
//	not the filter's: each of them is about one of the other filters and says
//	nothing about the priority. An object without one is kept, which is the
//	rule for an unset value throughout this function.
//
// usage:
// execute all tests: go test -v
// execute all tests (including packages):
//	go test -v ./...
// execute selected test:
//	go test -v -run Test_Filter_Requirements_Anlauf_Present
//	go test -v -run Test_Filter_Requirements_Anlauf_NotPresent
// execute all tests with coverage result:
//	go test -v ./... -cover
//

// filter on state
func Test_Filter_State_SingleEntry(t *testing.T) {

	level := ""
	states := "freigegeben"
	filterState := ""
	expectedMappedState := "freigegeben"

	mappedState := FilterOnState(false, level, states, filterState)

	if mappedState != expectedMappedState {
		t.Error("Assert: want = '" + expectedMappedState + "' <-> got = '" + mappedState + "'")
	}
}
func Test_Filter_State_MultipleEntries_Match(t *testing.T) {

	level := ""
	states := "state1 = offen\nstate2 = freigegeben"
	filterState := "state2"
	expectedMappedState := "freigegeben"

	mappedState := FilterOnState(false, level, states, filterState)

	if mappedState != expectedMappedState {
		t.Error("Assert: want = '" + expectedMappedState + "' <-> got = '" + mappedState + "'")
	}
}
func Test_Filter_State_MultipleEntries_NoMatch(t *testing.T) {

	level := ""
	states := "state1 = offen\nstate2 = freigegeben"
	filterState := "state3"
	expectedMappedState := ""

	mappedState := FilterOnState(false, level, states, filterState)

	if mappedState != expectedMappedState {
		t.Error("Assert: want = '" + expectedMappedState + "' <-> got = '" + mappedState + "'")
	}
}
func Test_Filter_State_MultipleEntries_NoFilter(t *testing.T) {

	level := ""
	states := "state1 = offen\nstate2 = freigegeben"
	filterState := ""
	expectedMappedState := "state1 = offen\nstate2 = freigegeben"

	mappedState := FilterOnState(false, level, states, filterState)

	if mappedState != expectedMappedState {
		t.Error("Assert: want = '" + expectedMappedState + "' <-> got = '" + mappedState + "'")
	}
}

// filter requirements on state
func Test_Filter_Requirements_State_Present(t *testing.T) {

	level := "r1"
	state := "some"
	anlauf := "anlaufA,anlaufB,anlaufC"
	coverage := "Design,Review,UnitTest"

	var filterTrace FilterTrace
	filterTrace.Launch = "anlaufB"
	filterTrace.Coverage = "UnitTest"

	expectedResult := true
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}
func Test_Filter_Requirements_State_NotPresent(t *testing.T) {

	level := "r1"
	state := "some"
	anlauf := "anlaufA,anlaufB,anlaufC"
	coverage := "Design,Review,UnitTest"

	var filterTrace FilterTrace
	filterTrace.Platform = "anlaufB"
	filterTrace.Coverage = "UnitTest"

	expectedResult := true
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}
func Test_Filter_Requirements_State_Present_NA(t *testing.T) {

	level := "r1"
	state := "n/a"
	anlauf := "anlaufA,anlaufB,anlaufC"
	coverage := "Design,Review,UnitTest"

	var filterTrace FilterTrace
	filterTrace.Platform = "anlaufB"
	filterTrace.Coverage = "UnitTest"

	expectedResult := false
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}

// filter requirements on anlauf
func Test_Filter_Requirements_Anlauf_Present(t *testing.T) {

	level := "r1"
	state := "some"
	anlauf := "anlaufA,anlaufB,anlaufC"
	coverage := "Design,Review,UnitTest"

	var filterTrace FilterTrace
	filterTrace.Launch = "anlaufB"
	filterTrace.Coverage = "UnitTest"

	expectedResult := true
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}
func Test_Filter_Requirements_Anlauf_NotPresent(t *testing.T) {

	level := "r5"
	state := "present"
	anlauf := "anlaufA,anlaufB,anlaufC"
	coverage := ""

	var filterTrace FilterTrace
	filterTrace.Launch = "anlaufD"

	expectedResult := false
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}
func Test_Filter_Requirements_NoFilter_SYS(t *testing.T) {

	level := "r5"
	state := "present"
	anlauf := "anlaufA,anlaufB,anlaufC"
	coverage := ""

	var filterTrace FilterTrace

	expectedResult := true
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}
func Test_Filter_Requirements_NoFilter_SWE1(t *testing.T) {

	level := "r5"
	state := "present"
	anlauf := "anlaufA,anlaufB,anlaufC"
	coverage := ""

	var filterTrace FilterTrace

	expectedResult := true
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}

// filter requirements on coverage
func Test_Filter_Requirements_Coverage_EMPTY(t *testing.T) {

	level := "r7"
	state := "some"
	anlauf := ""
	coverage := "Design"

	var filterTrace FilterTrace

	expectedResult := true
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}
func Test_Filter_Requirements_StateMatch_AnlaufNoMatch_CoverageMatch(t *testing.T) {

	level := "r7"
	state := "some"
	anlauf := "anlaufA,anlaufB,anlaufC"
	coverage := "Design,Review,UnitTest"

	var filterTrace FilterTrace
	filterTrace.Launch = "anlaufD"
	filterTrace.Coverage = "UnitTest"

	expectedResult := false
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}
func Test_Filter_Requirements_StateMatch_AnlaufEmpty_CoverageMatch(t *testing.T) {

	level := "r7"
	state := "some"
	anlauf := ""
	coverage := "Design,Review,UnitTest"

	var filterTrace FilterTrace
	filterTrace.Launch = "anlaufA"
	filterTrace.Coverage = "UnitTest"

	expectedResult := true
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}
func Test_Filter_Requirements_StateMatch_AnlaufMatch_CoverageEmpty(t *testing.T) {

	level := "r7"
	state := "some"
	anlauf := "anlaufA,anlaufB,anlaufC"
	coverage := ""

	var filterTrace FilterTrace
	filterTrace.Launch = "anlaufA"
	filterTrace.Coverage = "UnitTest"

	expectedResult := true
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}
func Test_Filter_Requirements_StateMatch_AnlaufNoMatch_CoverageNoMatch(t *testing.T) {

	level := "r7"
	state := "some"
	anlauf := "anlaufA,anlaufB,anlaufC"
	coverage := "Design"

	var filterTrace FilterTrace
	filterTrace.Launch = "anlaufD"
	filterTrace.Coverage = "UnitTest"

	expectedResult := false
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}
func Test_Filter_Requirements_StateNoMatch_AnlaufMatch_CoverageMatch(t *testing.T) {

	level := "r2"
	state := "n/a"
	anlauf := "anlaufA,anlaufB,anlaufC"
	coverage := "Design,UnitTest"

	var filterTrace FilterTrace
	filterTrace.Platform = "anlaufB"
	filterTrace.Coverage = "UnitTest"

	expectedResult := false
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}

// @implements TC_22@1.1.1
func Test_Filter_Requirements__VernetzungAndAnlaufMatch(t *testing.T) {

	level := "r2"
	state := "some"
	anlauf := "vernetzungA = anlaufA,anlaufB,anlaufC\nvernetzungB = anlaufA,anlaufB,anlaufC"
	coverage := ""

	var filterTrace FilterTrace
	filterTrace.Platform = "vernetzungA"
	filterTrace.Launch = "anlaufA"

	expectedResult := true
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}
func Test_Filter_Requirements__Vernetzung_Match(t *testing.T) {

	level := "r1"
	state := "some"
	anlauf := "vernetzungA"
	coverage := ""

	var filterTrace FilterTrace

	expectedResult := true
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}
func Test_Filter_Requirements__Vernetzung_NoMatch(t *testing.T) {

	level := ""
	state := ""
	anlauf := "vernetzungA"
	coverage := ""

	var filterTrace FilterTrace
	filterTrace.Platform = "vernetzungB"

	expectedResult := false
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}

// @implements TC_22@1.1.1
func Test_Filter_Requirements__VernetzungAndAnlauf_NoMatch(t *testing.T) {

	level := ""
	state := ""
	anlauf := "vernetzungA=anlaufA,anlaufB,anlaufC"
	coverage := ""

	var filterTrace FilterTrace
	filterTrace.Platform = "vernetzungB"

	expectedResult := false
	result := processFilterOnRequirements(level, state, anlauf, coverage, "", "", filterTrace)

	if result != expectedResult {
		t.Error("Assert: want = '" + strconv.FormatBool(expectedResult) + "' <-> got = '" + strconv.FormatBool(result) + "'")
	}
}

// a vernetzung that stands alone in the field is the one asked for, not one it
// is a prefix of
//
//	The field of an object is "vernetzung = anlauf", and where it holds no "="
//	it is the vernetzung alone - then the anlauf is not a question that field
//	can answer, and the platform decides by itself.
//
//	It decided with strings.Contains until 2026-10-11, so a filter of "P12"
//	took "P120" with it: the prefix fault that stream, function and feature
//	were freed of on 2026-10-08, left standing in this one branch.
//
//	What had held it were three tests named SWE2_Anlauf, which passed a field
//	of "stream-1_vernetzungA" and asked for the platform "vernetzungA". That
//	was the special case where a SWE.2 field read as stream_vernetzung instead,
//	and this function has not had it for a while - the three went on passing
//	with the level set to anything and filterTrace.Stream deleted, so what they
//	held in place was the substring comparison alone. They are gone, and after
//	that no test reached this branch at all. Hence this one.
//
//	Both of the band's entries are set, because the branch is the one for a
//	platform and a launch together.
func Test_Filter_Requirements_AVernetzungAloneIsNotAPrefix(t *testing.T) {

	cases := []struct {
		name     string
		anlauf   string
		platform string
		want     bool
	}{
		{"the vernetzung itself", "P12", "P12", true},
		{"the filter is a prefix of it", "P120", "P12", false},
		{"it is a prefix of the filter", "P12", "P120", false},
		{"another one entirely", "P5", "P12", false},
		{"with blanks around it", " P12 ", "P12", true},
	}

	for _, oneCase := range cases {
		t.Run(oneCase.name, func(t *testing.T) {

			var filterTrace FilterTrace
			filterTrace.Platform = oneCase.platform
			filterTrace.Launch = "anlaufA"

			got := processFilterOnRequirements("r1", "some", oneCase.anlauf, "", "", "", filterTrace)
			if got != oneCase.want {
				t.Errorf("a field of %q asked for platform %q is %v, want %v",
					oneCase.anlauf, oneCase.platform, got, oneCase.want)
			}
		})
	}
}

// a star on platform or launch is every one of them
//
//	"*" went into the comparisons as a value until 2026-12-09: no field names
//	a platform "*", so a star dropped every object that names a platform at
//	all, and kept only those that name none - the opposite of every one.
//
// @implements TC_25@1.1.1
func Test_Filter_Requirements_AStarIsEveryPlatformAndLaunch(t *testing.T) {

	anlauf := "vernetzungA = anlaufA,anlaufB\nvernetzungB = anlaufC"

	tests := []struct {
		name             string
		platform, launch string
	}{
		{name: "platform", platform: "*"},
		{name: "launch", launch: "*"},
		{name: "both", platform: "*", launch: "*"},
		{name: "platform chosen, every launch", platform: "vernetzungB", launch: "*"},
		{name: "every platform, launch chosen", platform: "*", launch: "anlaufC"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var filterTrace FilterTrace
			filterTrace.Platform = tt.platform
			filterTrace.Launch = tt.launch

			if !processFilterOnRequirements("r2", "some", anlauf, "", "", "", filterTrace) {
				t.Errorf("platform %q, launch %q: dropped an object of vernetzungB = anlaufC", tt.platform, tt.launch)
			}
		})
	}
}
