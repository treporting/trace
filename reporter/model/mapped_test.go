//go:build unit

package model

import (
	"testing"

	model "github.com/treporting/trace/storage"
)

// the states of the release bar of SYS.1 in tiny's first release
func releaseBarOf(t *testing.T) StatesPerLibrary {
	t.Helper()

	scope := tinyFilter()
	scope.Level = "r1"
	bars, err := GetStates(scope)
	if err != nil {
		t.Fatalf("GetStates: %v", err)
	}
	for _, bar := range bars {
		if bar.Name == scope.Release {
			return *bar
		}
	}
	t.Fatalf("no bar of %s among %d", scope.Release, len(bars))
	return StatesPerLibrary{}
}

// two draft requirements of SYS.1 in the release the bar counts
func twoDraft(t *testing.T) (*model.EdgedbRequirement, *model.EdgedbRequirement) {
	t.Helper()

	var found []*model.EdgedbRequirement
	for _, r := range model.SyntheticData.Requirements {
		if r.Level == "r1" && r.Release == "release-1.1.1" && r.MStatus == "draft" && r.Status == "Status = draft" {
			found = append(found, r)
		}
	}
	if len(found) < 2 {
		t.Fatalf("%d draft requirements of SYS.1, want two", len(found))
	}
	return found[0], found[1]
}

// an object whose value as read is `im Review` and whose mapped value is
// `review`: it is answered and counted as review
//
// @implements TC_179@1.2.1
func Test_AnObjectIsCountedByItsMappedState(t *testing.T) {

	freshData(t, "tiny")
	before := releaseBarOf(t)

	mapped, _ := twoDraft(t)
	mapped.Status, mapped.MStatus = "im Review", "review"
	after := releaseBarOf(t)

	if after.Review != before.Review+1 || after.Draft != before.Draft-1 {
		t.Errorf("review %d -> %d, draft %d -> %d: want the one counted as review",
			before.Review, after.Review, before.Draft, after.Draft)
	}
}

// an object with no mapped value: counted in no state, not by its value as
// read
//
// @implements TC_180@2.1.1
func Test_AnObjectWithNoMappedStateIsCountedInNone(t *testing.T) {

	freshData(t, "tiny")
	before := releaseBarOf(t)

	_, unmapped := twoDraft(t)
	unmapped.MStatus = ""
	after := releaseBarOf(t)

	if after.Draft != before.Draft-1 {
		t.Errorf("draft %d -> %d: the one read as draft with no mapped value is still counted as draft",
			before.Draft, after.Draft)
	}
	stated := func(s StatesPerLibrary) int {
		return s.Draft + s.Review + s.Approved + s.Passed + s.Failed + s.New + s.Changed + s.Unchanged + s.Obsolete
	}
	if stated(after) != stated(before)-1 {
		t.Errorf("%d objects in a state before, %d after: want it in none", stated(before), stated(after))
	}
}
