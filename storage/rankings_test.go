//go:build unit

package storage

import (
	"slices"
	"testing"
)

// a project whose configuration gives the safety classes QM, A and B: the
// safety classes answered in that order
//
//	The classes as a release carries them, in the order they were met, put in
//	the order of the project's configuration; one the configuration does not
//	name comes after those it does. The priorities the same way, with a
//	configuration that turns the default round.
//
// @implements TC_65@1.1.1
func Test_TheRankingOfTheProjectOrdersItsLists(t *testing.T) {

	project := EdgedbProject{Safeties: "QM\nA\nB", Priorities: "high\nmedium\nlow"}

	classes := InRanking([]string{"B", "X", "QM", "A"}, RankingOf(project.Safeties, DefaultSafeties))
	if want := []string{"QM", "A", "B", "X"}; !slices.Equal(classes, want) {
		t.Errorf("the classes are answered as %v, want %v", classes, want)
	}

	priorities := InRanking([]string{"low", "high", "medium"}, RankingOf(project.Priorities, DefaultPriorities))
	if want := []string{"high", "medium", "low"}; !slices.Equal(priorities, want) {
		t.Errorf("the priorities are answered as %v, want %v", priorities, want)
	}

	//	a project whose configuration names none: the default
	none := InRanking([]string{"high", "low"}, RankingOf("", DefaultPriorities))
	if want := []string{"low", "high"}; !slices.Equal(none, want) {
		t.Errorf("without a configuration the priorities are %v, want %v", none, want)
	}
}
