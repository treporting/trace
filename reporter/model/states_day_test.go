//go:build unit

package model

import (
	"fmt"
	"testing"

	model "github.com/treporting/trace/storage"
)

// dayLibrary is one library of the view over time by day: the subsystem that
// delivered it, its name, the release it went into, when it ended, and how
// many requirements of SWE.3 it holds - a power of two each, so a sum says
// which libraries it was made of.
type dayLibrary struct {
	project, name, release, end string
	requirements               int
}

// byDay is an rproject "r" with the subsystems "a" and "b" and the libraries
// given, each holding its approved requirements of SWE.3.
type byDay struct {
	model.Memory
	libraries []dayLibrary
}

func (d byDay) Hierarchy() ([]model.Organization, error) {
	return []model.Organization{{Name: "o", RProjects: []model.RProject{{Name: "r",
		LProjects: []model.LProject{{Name: "a"}, {Name: "b"}}}}}}, nil
}

func (d byDay) Baselines() ([]*model.EdgedbBaseline, error) {
	var baselines []*model.EdgedbBaseline
	releases := map[string]*model.EdgedbBaseline{}
	for _, l := range d.libraries {
		library := &model.EdgedbBaseline{Organization: "o", Project: l.project, Name: l.name,
			Category: "library", StartAt: "2026-11-01T00:00:00", EndAt: l.end}
		baselines = append(baselines, library)
		if releases[l.release] == nil {
			releases[l.release] = &model.EdgedbBaseline{Organization: "o", Project: "r", Name: l.release,
				Category: "release", StartAt: "2026-11-01", EndAt: "2026-12-31"}
			baselines = append(baselines, releases[l.release])
		}
		releases[l.release].ParentOf = append(releases[l.release].ParentOf, library)
	}
	return baselines, nil
}

func (d byDay) ScopedReduced(model.FilterTrace, model.ReadTypes) (model.SyntheticDataModel, error) {
	var data model.SyntheticDataModel
	id := int64(0)
	for _, l := range d.libraries {
		for range l.requirements {
			id++
			data.Requirements = append(data.Requirements, &model.EdgedbRequirement{Organization: "o",
				Project: l.project, ModuleID: "module-" + l.project, ObjectID: id,
				ObjectKey: fmt.Sprintf("SR_%d", id), Level: "SWE.3", Release: l.release, Library: l.name,
				MStatus: "approved"})
		}
	}
	return data, nil
}

// statesByDayOf asks the view over time of SWE.3 in the libraries given, for
// the subsystem named, and answers name and count of each entry in order.
func statesByDayOf(t *testing.T, lproject string, libraries ...dayLibrary) []string {
	t.Helper()

	was := model.Data
	model.Data = byDay{libraries: libraries}
	t.Cleanup(func() { model.Data = was })

	head := model.SyntheticHead()
	states, err := GetStates(model.FilterTrace{Organization: "o", RProject: "r", LProject: lproject,
		Level: head.KeyOf("SWE.3"), Header: head})
	if err != nil {
		t.Fatalf("GetStates() error = %v", err)
	}
	var got []string
	for _, e := range states {
		got = append(got, fmt.Sprintf("%s %s=%d", e.Kind, e.Name, e.Approved))
	}
	return got
}

// wantEntries holds the entries answered against those wanted, in order.
func wantEntries(t *testing.T, got []string, want ...string) {
	t.Helper()

	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("entries\n got %q\nwant %q", got, want)
	}
}

// Every subsystem, libraries of two subsystems that ended on two days: one
// entry per day, in the order of the days, each counting both subsystems.
//
// @implements TC_232@1.1.1
func Test_GetStatesUnderEverySubsystemAnswersOneEntryPerDay(t *testing.T) {

	got := statesByDayOf(t, "*",
		dayLibrary{"b", "L.1", "R1", "2026-12-02T09:00:00", 2},
		dayLibrary{"a", "L.0", "R1", "2026-12-01T10:00:00", 1},
		dayLibrary{"b", "L.0", "R1", "2026-12-01T12:00:00", 4},
		dayLibrary{"a", "L.1", "R1", "2026-12-02T15:00:00", 8})

	//	12-01: a in L.0 and b in L.0; 12-02: a in L.1 and b in L.1
	wantEntries(t, got, "day 2026-12-01=5", "day 2026-12-02=10")
}

// Every subsystem, a day on which one subsystem delivered a library and the
// other none: the entry of that day counts the other in the newest library it
// had delivered before - in a release of its own as well.
//
// @implements TC_233@1.1.1
func Test_GetStatesUnderEverySubsystemCountsASubsystemInItsNewestLibrary(t *testing.T) {

	got := statesByDayOf(t, "*",
		dayLibrary{"a", "P1.0", "P1", "2026-12-01T10:00:00", 1},
		dayLibrary{"b", "P1.0", "P1", "2026-12-01T11:00:00", 2},
		dayLibrary{"a", "P2.0", "P2", "2026-12-03T10:00:00", 4})

	//	12-03: a in P2.0 of P2, b still in P1.0 of P1 - not left out because
	//	it delivered no library of the name P2.0
	wantEntries(t, got, "day 2026-12-01=3", "day 2026-12-03=6")
}

// Every subsystem, two libraries of one subsystem that ended on the same day:
// one entry for that day, counting that subsystem in the later of them.
//
// @implements TC_234@1.1.1
func Test_GetStatesUnderEverySubsystemCountsTheLaterLibraryOfADay(t *testing.T) {

	got := statesByDayOf(t, "*",
		dayLibrary{"a", "L.1", "R1", "2026-12-02T17:00:00", 2},
		dayLibrary{"a", "L.0", "R1", "2026-12-02T08:00:00", 1},
		dayLibrary{"b", "L.0", "R1", "2026-12-02T12:00:00", 4})

	wantEntries(t, got, "day 2026-12-02=6")
}

// Every subsystem, a library that ended in the last minute of a day and one in
// the first minute of the next: two entries.
//
// @implements TC_235@1.1.1
func Test_GetStatesUnderEverySubsystemSplitsTheDaysAtMidnight(t *testing.T) {

	got := statesByDayOf(t, "*",
		dayLibrary{"a", "L.0", "R1", "2026-12-01T23:59:00", 1},
		dayLibrary{"b", "L.0", "R1", "2026-12-02T00:00:00", 2})

	//	the first day has b in none yet
	wantEntries(t, got, "day 2026-12-01=1", "day 2026-12-02=3")
}

// One subsystem named, two of its libraries that ended on the same day: one
// entry per library.
//
// @implements TC_236@1.1.1
func Test_GetStatesForOneSubsystemStaysPerLibrary(t *testing.T) {

	got := statesByDayOf(t, "a",
		dayLibrary{"a", "L.0", "R1", "2026-12-02T08:00:00", 1},
		dayLibrary{"a", "L.1", "R1", "2026-12-02T17:00:00", 2},
		dayLibrary{"b", "L.0", "R1", "2026-12-02T12:00:00", 4})

	wantEntries(t, got, "library L.0=1", "library L.1=2")
}
