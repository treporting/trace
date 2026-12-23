//go:build unit

package storage

import (
	"testing"
)

//
// usage:
// execute all tests:
//	go test -v
// execute all tests (including packages):
//	go test -v ./...
// execute selected test:
//	go test -v -run Test_StateToFeature_CaseI
//	go test -v -run Test_StateToFeature_CaseII
//	go test -v -run Test_StateToFeature_CaseIII
// execute all tests with coverage result:
//	go test -v ./... -cover
//

// for all cases
func Test_StateToFeature_Empty_RequirementState(t *testing.T) {

	currentFeatureState := "neu=1"
	requirementState := ""
	filterState := "StatusA"
	expectedNewFeatureState := "neu=1"

	newFeatureState := addStateToFeatureRow(currentFeatureState, requirementState, filterState)

	if newFeatureState != expectedNewFeatureState {
		t.Error("Assert: want = '" + expectedNewFeatureState + "' <-> got = '" + newFeatureState + "'")
	}
}

// case I
func Test_StateToFeature_CaseI_CurrentFeatureState_Empty(t *testing.T) {

	currentFeatureState := ""
	requirementState := "StatusA = neu"
	filterState := "StatusA"
	expectedNewFeatureState := "neu=1"

	newFeatureState := addStateToFeatureRow(currentFeatureState, requirementState, filterState)

	if newFeatureState != expectedNewFeatureState {
		t.Error("Assert: want = '" + expectedNewFeatureState + "' <-> got = '" + newFeatureState + "'")
	}
}
func Test_StateToFeature_CaseI_CurrentFeatureState_HasOneEntry(t *testing.T) {

	currentFeatureState := "neu=1"
	requirementState := "StatusA = neu"
	filterState := "StatusA"
	expectedNewFeatureState := "neu=2"

	newFeatureState := addStateToFeatureRow(currentFeatureState, requirementState, filterState)

	if newFeatureState != expectedNewFeatureState {
		t.Error("Assert: want = '" + expectedNewFeatureState + "' <-> got = '" + newFeatureState + "'")
	}
}
func Test_StateToFeature_CaseI_CurrentFeatureState_HasMultipleEntry(t *testing.T) {

	currentFeatureState := "verworfen=2,neu=1,freigegeben=4"
	requirementState := "StatusA = neu"
	filterState := "StatusA"
	expectedNewFeatureState := "verworfen=2,neu=2,freigegeben=4"

	newFeatureState := addStateToFeatureRow(currentFeatureState, requirementState, filterState)

	if newFeatureState != expectedNewFeatureState {
		t.Error("Assert: want = '" + expectedNewFeatureState + "' <-> got = '" + newFeatureState + "'")
	}
}
func Test_StateToFeature_CaseI_CurrentFeatureState_HasMultipleEntries_MultipleFilterState(t *testing.T) {

	currentFeatureState := "verworfen=2,neu=2,freigegeben=4"
	requirementState := "StatusB = neu"
	filterState := "StatusA,StatusB,StatusC"
	expectedNewFeatureState := "verworfen=2,neu=3,freigegeben=4"

	newFeatureState := addStateToFeatureRow(currentFeatureState, requirementState, filterState)

	if newFeatureState != expectedNewFeatureState {
		t.Error("Assert: want = '" + expectedNewFeatureState + "' <-> got = '" + newFeatureState + "'")
	}
}

// case II
func Test_StateToFeature_CaseII_CurrentFeatureState_Empty(t *testing.T) {

	currentFeatureState := ""
	requirementState := "neu"
	filterState := ""
	expectedNewFeatureState := "neu=1"

	newFeatureState := addStateToFeatureRow(currentFeatureState, requirementState, filterState)

	if newFeatureState != expectedNewFeatureState {
		t.Error("Assert: want = '" + expectedNewFeatureState + "' <-> got = '" + newFeatureState + "'")
	}
}

func Test_StateToFeature_CaseII_CurrentFeatureState_HasOneEntry(t *testing.T) {

	currentFeatureState := "neu=1"
	requirementState := "neu"
	filterState := ""
	expectedNewFeatureState := "neu=2"

	newFeatureState := addStateToFeatureRow(currentFeatureState, requirementState, filterState)

	if newFeatureState != expectedNewFeatureState {
		t.Error("Assert: want = '" + expectedNewFeatureState + "' <-> got = '" + newFeatureState + "'")
	}
}
func Test_StateToFeature_CaseII_CurrentFeatureState_HasMultipleEntries(t *testing.T) {

	currentFeatureState := "verworfen=3,neu=1,changed=2"
	requirementState := "neu"
	filterState := ""
	expectedNewFeatureState := "verworfen=3,neu=2,changed=2"

	newFeatureState := addStateToFeatureRow(currentFeatureState, requirementState, filterState)

	if newFeatureState != expectedNewFeatureState {
		t.Error("Assert: want = '" + expectedNewFeatureState + "' <-> got = '" + newFeatureState + "'")
	}
}

// case III
func Test_StateToFeature_CaseIII_CurrentFeatureState_Empty_SameRequirementStates(t *testing.T) {

	currentFeatureState := ""
	requirementState := "stable,stable,stable"
	filterState := ""
	expectedNewFeatureState := "stable=3"

	newFeatureState := addStateToFeatureRow(currentFeatureState, requirementState, filterState)

	if newFeatureState != expectedNewFeatureState {
		t.Error("Assert: want = '" + expectedNewFeatureState + "' <-> got = '" + newFeatureState + "'")
	}
}
func Test_StateToFeature_CaseIII_CurrentFeatureState_Empty(t *testing.T) {

	currentFeatureState := ""
	requirementState := "stable,stable,approved"
	filterState := ""
	expectedNewFeatureState := "stable=2,approved=1"

	newFeatureState := addStateToFeatureRow(currentFeatureState, requirementState, filterState)

	if newFeatureState != expectedNewFeatureState {
		t.Error("Assert: want = '" + expectedNewFeatureState + "' <-> got = '" + newFeatureState + "'")
	}
}
func Test_StateToFeature_CaseIII_CurrentFeatureState_HasOneEntry(t *testing.T) {

	currentFeatureState := "stable=3"
	requirementState := "stable,stable,approved"
	filterState := ""
	expectedNewFeatureState := "stable=5,approved=1"

	newFeatureState := addStateToFeatureRow(currentFeatureState, requirementState, filterState)

	if newFeatureState != expectedNewFeatureState {
		t.Error("Assert: want = '" + expectedNewFeatureState + "' <-> got = '" + newFeatureState + "'")
	}
}
func Test_StateToFeature_CaseIII_CurrentFeatureState_HasMultipleEntries(t *testing.T) {

	currentFeatureState := "stable=3,approved=1"
	requirementState := "stable,stable,approved"
	filterState := ""
	expectedNewFeatureState := "stable=5,approved=2"

	newFeatureState := addStateToFeatureRow(currentFeatureState, requirementState, filterState)

	if newFeatureState != expectedNewFeatureState {
		t.Error("Assert: want = '" + expectedNewFeatureState + "' <-> got = '" + newFeatureState + "'")
	}
}
