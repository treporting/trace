//go:build unit

package model

import (
	"reflect"
	"testing"

	generator "github.com/treporting/trace/generator"
	model "github.com/treporting/trace/storage"
)

// each baseline is counted under its own project
//
// A baseline name need not identify a baseline. From 2026-10-11 to 2026-12-03
// two rprojects of one organization both had a release called "R110":
// the name was R, the organization's number, the release's number and a
// nought. The count was keyed on the name alone and gave both of them the sum
// of the two - 40 artifacts on each where one has 14 and the other 26.
//
// The generated names carry their parents' numbers since 2026-12-03, so every
// name stands for one baseline and this counts each row against the long way
// round only. On "medium", because that is the smallest preset with two
// rprojects under one organization.
//
// @implements TC_76@1.1.1, TC_75@1.1.1
func Test_ABaselineIsCountedUnderItsOwnProject(t *testing.T) {

	//	the quick gate runs on small, where this has nothing to tell apart
	format := heavyPreset(t)
	if sizes, _ := generator.PresetSizes(format); sizes.RProjects < 2 {
		t.Skip(format + " has one rproject, so a name identifies a baseline - the gate runs this on medium")
	}
	readOnlyData(t, format)

	//	what each baseline row should hold, counted here the long way round
	//
	//	A release belongs to the rproject and a library to the
	//	subsystem, so an artifact counts towards a release baseline of the
	//	rproject it sits in, and towards a library baseline of its own
	//	project.
	organizations, err := model.Data.Hierarchy()
	if err != nil {
		t.Fatalf("Hierarchy() error = %v", err)
	}
	rprojectOf := model.RProjectOfProject(organizations)

	want := map[string]int{}
	for _, b := range model.SyntheticData.Baselines {
		for _, a := range model.SyntheticData.Artifacts {
			if a.Baseline != b.Name || a.Organization != b.Organization {
				continue
			}
			switch b.Category {
			case "release":
				if rprojectOf[a.Project] == b.Project {
					want[b.Project+"|"+b.Name]++
				}
			case "library":
				if a.Project == b.Project {
					want[b.Project+"|"+b.Name]++
				}
			}
		}
	}

	rows, err := GetBaselines(model.FilterTrace{Organization: "organization-1", RProject: "*"})
	if err != nil {
		t.Fatalf("GetBaselines() error = %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("no baseline row at all")
	}

	for _, row := range rows {
		if got := row.Artifacts; got != want[row.Project+"|"+row.Name] {
			t.Errorf("%s of %s holds %d artifacts, want %d",
				row.Name, row.Project, got, want[row.Project+"|"+row.Name])
		}
	}
}

// the baselines come back in the order they were delivered in
//
//	A release covers a stretch of time and the libraries of its subsystems tile
//	it, so the span is the order: release-1.1.1, the libraries inside release-1.1.1, release-1.1.2, the
//	libraries inside that. The delivery read downwards.
//
//	It was the storage's order until 2026-10-12, which for a tree built by the
//	generator is creation order - every release of a project as a block, then
//	every library of its subsystems. No column holds that order and a branch
//	has none at all, so a route that answers a list has to say what its order
//	is rather than inherit one.
//
//	What this holds: a library never stands before the release whose stretch it
//	lies in, and a release never stands after one that opens later.
//
// @implements TC_80@1.2.1, TC_97@1.3.1
func Test_GetBaselines_AreInTheOrderTheyWereDeliveredIn(t *testing.T) {

	readOnlyData(t, "small")

	rows, err := GetBaselines(model.FilterTrace{Organization: "organization-1", RProject: "rproject-1.1"})
	if err != nil {
		t.Fatalf("GetBaselines() error = %v", err)
	}
	if len(rows) < 10 {
		t.Fatalf("%d baseline rows, too few to say anything about an order", len(rows))
	}

	//	the spans never go backwards
	for i := 1; i < len(rows); i++ {
		if rows[i].StartAt < rows[i-1].StartAt {
			t.Fatalf("row %d (%s %s, %s) opens before row %d (%s %s, %s)",
				i, rows[i].Project, rows[i].Name, rows[i].StartAt,
				i-1, rows[i-1].Project, rows[i-1].Name, rows[i-1].StartAt)
		}
	}

	//	and a release opens the stretch its libraries fill, which is the tie
	//	a shared startAt has to be broken by: release-1.1.1 and library-1.1.1.1 both open on
	//	the same day
	releases := 0
	for i, row := range rows {
		if row.Category != "release" {
			continue
		}
		releases++
		for j := 0; j < i; j++ {
			if rows[j].Category == "library" && rows[j].StartAt == row.StartAt {
				t.Errorf("library %s stands before release %s, both opening %s",
					rows[j].Name, row.Name, row.StartAt)
			}
		}
	}
	if releases < 2 {
		t.Fatalf("%d release(s) among the rows, so the tiebreak is not exercised", releases)
	}

	//	a library of the first release stands before the second release, which
	//	is the whole difference from the old order
	firstRelease, secondRelease, libraryBetween := -1, -1, false
	for i, row := range rows {
		if row.Category != "release" {
			continue
		}
		if firstRelease < 0 {
			firstRelease = i
			continue
		}
		secondRelease = i
		break
	}
	for i := firstRelease + 1; i < secondRelease; i++ {
		if rows[i].Category == "library" {
			libraryBetween = true
		}
	}
	if !libraryBetween {
		t.Errorf("no library between the first two releases (%d and %d), "+
			"so the releases still stand as a block", firstRelease, secondRelease)
	}
	t.Logf("%d rows, the first two releases at %d and %d with libraries between them",
		len(rows), firstRelease, secondRelease)
}

// the artifacts come back in the order the trace table reads
//
//	The nineteen level values an artifact carries are exactly the nineteen
//	entries of HeaderASPICE, so the level's place in that header is the order -
//	the same order the trace table puts its columns in.
//
//	It was the storage's order until 2026-10-12. The generator writes SYS.1,
//	VAL.1 TC, SYS.2, SYS.5 TC: a level paired with the level that verifies
//	it, which is the V read across. No column holds that pairing, so a branch
//	cannot answer in it - found by asking one route live and generated and
//	comparing, which gave the same 7,885 rows with the same multiset hash in a
//	different order.
//
// @implements TC_97@1.3.1
func Test_GetArtifacts_AreInTheOrderTheTraceTableReads(t *testing.T) {

	readOnlyData(t, "small")

	artifacts, err := GetArtifacts(model.FilterTrace{
		Organization: "organization-1", RProject: "rproject-1.1", LProject: "lproject-1.1.1"})
	if err != nil {
		t.Fatalf("GetArtifacts() error = %v", err)
	}
	if len(artifacts) < 50 {
		t.Fatalf("%d artifacts, too few to say anything about an order", len(artifacts))
	}

	//	the place of each level in the project's head, which is what
	//	SortArtifacts sorts by
	//
	//	It read LevelOrder until 2026-10-15, keyed on the column's key, and
	//	looked it up with the level's name - so every level stood at 0 and the
	//	check below could not fail. The head is what the sort reads, by name.
	head, err := model.Data.Header("organization-1", "rproject-1.1")
	if err != nil {
		t.Fatalf("Header: %v", err)
	}
	order := map[string]int{}
	for _, column := range head {
		order[column.Name] = int(column.At)
	}

	//	every level an artifact carries is one the head names, or the order
	//	below is about a value the sort puts last
	for _, a := range artifacts {
		if _, known := order[a.Level]; !known {
			t.Errorf("artifact %q is at level %q, which the project's head does not name",
				a.Name, a.Level)
		}
	}

	//	within one project the levels never go backwards
	levels := 0
	for i := 1; i < len(artifacts); i++ {
		if artifacts[i].Project != artifacts[i-1].Project {
			continue
		}
		if order[artifacts[i].Level] < order[artifacts[i-1].Level] {
			t.Fatalf("in %s, %q (%s, at %d) stands after %q (%s, at %d)",
				artifacts[i].Project,
				artifacts[i].Name, artifacts[i].Level, order[artifacts[i].Level],
				artifacts[i-1].Name, artifacts[i-1].Level, order[artifacts[i-1].Level])
		}
		if artifacts[i].Level != artifacts[i-1].Level {
			levels++
		}
	}
	if levels < 3 {
		t.Fatalf("%d level changes among %d artifacts, so the order is not exercised",
			levels, len(artifacts))
	}
	t.Logf("%d artifacts over %d level changes, in the header's order",
		len(artifacts), levels)
}

// withSecondLProject is tiny with a second lproject in rproject-1.1, and a
// library of it in the first release
type withSecondLProject struct{ model.Memory }

func (withSecondLProject) Hierarchy() ([]model.Organization, error) {
	organizations, err := model.Memory{}.Hierarchy()
	for o := range organizations {
		for r := range organizations[o].RProjects {
			if organizations[o].RProjects[r].Name == "rproject-1.1" {
				organizations[o].RProjects[r].LProjects = append(organizations[o].RProjects[r].LProjects,
					model.LProject{Name: "lproject-1.1.2"})
			}
		}
	}
	return organizations, err
}

func (withSecondLProject) Baselines() ([]*model.EdgedbBaseline, error) {
	baselines, err := model.Memory{}.Baselines()
	second := &model.EdgedbBaseline{Organization: "organization-1", Project: "lproject-1.1.2",
		Name: "library-1.1.2.1", Category: "library", StartAt: "2024-01-08", EndAt: "2024-02-08"}
	return append(baselines, second), err
}

// the baselines of rproject-1.1 by project, out of rows answered for it
func countedByProject(t *testing.T, lproject string) map[string]int {
	t.Helper()

	rows, err := GetBaselines(model.FilterTrace{Organization: "organization-1", RProject: "rproject-1.1",
		LProject: lproject})
	if err != nil {
		t.Fatalf("GetBaselines(%q): %v", lproject, err)
	}
	counted := map[string]int{}
	for _, row := range rows {
		counted[row.Category+" "+row.Project]++
	}
	return counted
}

// a project with two subsystems, one of them chosen: the releases of the
// project are listed, and the libraries of that subsystem alone
//
// @implements TC_220@1.1.1
func Test_GetBaselines_OfOneLProjectListItsLibrariesAndTheReleases(t *testing.T) {

	readOnlyData(t, "tiny")
	was := model.Data
	model.Data = withSecondLProject{}
	t.Cleanup(func() { model.Data = was })

	every := countedByProject(t, "*")
	if every["library lproject-1.1.1"] == 0 || every["library lproject-1.1.2"] == 0 || every["release rproject-1.1"] == 0 {
		t.Fatalf("the two lprojects and the releases are not all there to begin with: %v", every)
	}

	for _, chosen := range []string{"lproject-1.1.1", "lproject-1.1.2"} {
		other := map[string]string{"lproject-1.1.1": "lproject-1.1.2", "lproject-1.1.2": "lproject-1.1.1"}[chosen]
		got := countedByProject(t, chosen)
		if got["library "+chosen] != every["library "+chosen] {
			t.Errorf("%s chosen: %d of its %d libraries", chosen, got["library "+chosen], every["library "+chosen])
		}
		if got["library "+other] != 0 {
			t.Errorf("%s chosen: %d libraries of %s", chosen, got["library "+other], other)
		}
		if got["release rproject-1.1"] != every["release rproject-1.1"] {
			t.Errorf("%s chosen: %d of the %d releases", chosen, got["release rproject-1.1"], every["release rproject-1.1"])
		}
	}
}

// every subsystem chosen (`*`): the libraries of all subsystems are listed
//
//	And none chosen, which the route answers the same.
//
// @implements TC_221@1.1.1
func Test_GetBaselines_OfEveryLProjectListAllTheirLibraries(t *testing.T) {

	readOnlyData(t, "tiny")
	was := model.Data
	model.Data = withSecondLProject{}
	t.Cleanup(func() { model.Data = was })

	every := countedByProject(t, "*")
	if every["library lproject-1.1.1"] == 0 || every["library lproject-1.1.2"] != 1 {
		t.Errorf("* chosen: %v, want the libraries of both lprojects", every)
	}
	if none := countedByProject(t, ""); !reflect.DeepEqual(none, every) {
		t.Errorf("none chosen: %v, want what * answers: %v", none, every)
	}
}
