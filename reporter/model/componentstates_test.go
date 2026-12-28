//go:build unit

package model

import (
	"sort"
	"testing"

	model "github.com/treporting/trace/storage"
)

// the components chart counts what its R, SC, TP, TC and TR ask for
//
// One level key per question since 2026-10-17: the requirements of the
// detailed design (r7), or the tests of them - r7tc the implementations, r7tr
// the results, sc1 the functions since 2026-11-11, each once and in the unit
// of the design it implements. A component is the sum of its units whatever
// is counted, the states are the level's own, and a result component is red
// the moment one result has failed.
//
// @implements TC_215@1.1.1
func Test_GetComponentStatesCountsWhatTheLevelAsksFor(t *testing.T) {

	readOnlyData(t, "small")

	organizations, err := model.Data.Hierarchy()
	if err != nil {
		t.Fatalf("Hierarchy: %v", err)
	}
	rproject := organizations[0].RProjects[0]

	for _, tt := range []struct {
		level  string
		states []string
		noun   string
	}{
		{"r7", []string{"approved", "draft", "obsolete", "review"}, "requirements"},
		{"r7tc", []string{"approved", "draft", "obsolete", "review"}, "test cases"},
		{"r7tr", []string{"failed", "passed"}, "test results"},
		{"sc1", []string{"changed", "new", "unchanged"}, "code"},
	} {
		t.Run(tt.level, func(t *testing.T) {

			scope := model.FilterTrace{
				Organization: organizations[0].Name,
				RProject:     rproject.Name,
				Release:      "*",
				LProject:     "*",
				Library:      "*",
				Level:        tt.level,
				Header:       model.SyntheticHead(),
			}
			rows, err := GetComponentStates(scope)
			if err != nil {
				t.Fatalf("GetComponentStates: %v", err)
			}

			sumOfUnits := map[string]int{}
			total := 0
			for _, row := range rows {

				var states []string
				for state := range row.States {
					states = append(states, state)
				}
				sort.Strings(states)
				if len(states) != len(tt.states) {
					t.Fatalf("%s carries the states %v, want %v", row.Name, states, tt.states)
				}
				for i := range states {
					if states[i] != tt.states[i] {
						t.Fatalf("%s carries the states %v, want %v", row.Name, states, tt.states)
					}
				}
				if row.Text[:len(tt.noun)] != tt.noun {
					t.Errorf("%s says %q, want it to begin with %q", row.Name, row.Text, tt.noun)
				}

				if row.Category == "unit" {
					sumOfUnits[row.Parent] += row.Total
				} else {
					total += row.Total
				}

				//	failed the moment one result has
				if tt.level == "r7tr" && row.States["failed"] > 0 && row.MStatus != "failed" {
					t.Errorf("%s has %d failed results and is %q, want failed",
						row.Name, row.States["failed"], row.MStatus)
				}
			}

			for _, row := range rows {
				if row.Category != "unit" && row.Total != sumOfUnits[row.Name] {
					t.Errorf("%s counts %d, its units %d", row.Name, row.Total, sumOfUnits[row.Name])
				}
			}
			if total == 0 {
				t.Fatalf("nothing of %s was counted", tt.level)
			}
			t.Logf("%s: %d over %d rows", tt.level, total, len(rows))
		})
	}
}

// The code of the newest library alone, also where the head has no SWE.3
//
// The tools repo writes its design at SWE.1 and no r7. The newest library was
// looked for among the r7 requirements, found none, and the components tab
// summed the code of every library: T046.0 and T046.1 both, 2026-11-16. The
// generated data with r7 taken out of the head is that shape. Asked without a
// library the tab answers as for the newest one, and a library chosen answers
// for that one.
func Test_GetComponentStates_CodeOfTheNewestLibraryWithoutSWE3(t *testing.T) {

	readOnlyData(t, "small")

	var head model.Head
	for _, column := range model.SyntheticHead() {
		if column.Key != "r7" {
			head = append(head, column)
		}
	}
	organizations, err := model.Data.Hierarchy()
	if err != nil {
		t.Fatalf("Hierarchy: %v", err)
	}
	rproject := organizations[0].RProjects[0]
	lproject := rproject.LProjects[0].Name

	//	the libraries of the subsystem holding code, and the newest of them
	end := map[string]string{}
	for _, b := range model.SyntheticData.Baselines {
		if b.Category == "library" {
			end[b.Name] = b.EndAt
		}
	}
	holding := map[string]bool{}
	newest := ""
	for _, code := range model.SyntheticData.Codes {
		if code.Organization == organizations[0].Name && code.Project == lproject && code.Library != "" {
			holding[code.Library] = true
			if newest == "" || end[code.Library] > end[newest] {
				newest = code.Library
			}
		}
	}
	if len(holding) < 2 {
		t.Fatalf("%s holds code in %d libraries, the test needs two", lproject, len(holding))
	}

	total := func(library string) int {
		rows, err := GetComponentStates(model.FilterTrace{
			Organization: organizations[0].Name,
			RProject:     rproject.Name,
			Release:      "*",
			LProject:     lproject,
			Library:      library,
			Level:        "sc1",
			Header:       head,
		})
		if err != nil {
			t.Fatalf("GetComponentStates(%s): %v", library, err)
		}
		sum := 0
		for _, row := range rows {
			if row.Category != "unit" {
				sum += row.Total
			}
		}
		return sum
	}

	all := 0
	for library := range holding {
		all += total(library)
	}
	if got, want := total("*"), total(newest); got != want || got == 0 {
		t.Errorf("without a library %d pieces of code, the newest library %s holds %d", got, newest, want)
	}
	if total(newest) >= all {
		t.Errorf("the newest library %s holds %d of %d, the libraries do not tell apart", newest, total(newest), all)
	}
}

// A requirement counts under the units the import derived for it, every one,
// and under its module where there are none, as generated data has it.
func Test_UnitsOfRequirement_DerivedOrItsModule(t *testing.T) {

	tools := &model.EdgedbRequirement{ModuleID: "software-requirements.yaml",
		Unit: "annotation/check/check.go\nannotation/cmd/annotationcheck/main.go"}
	if got := unitsOfRequirement(tools); len(got) != 2 || got[0] != "annotation/check/check.go" {
		t.Errorf("units of a requirement of tools = %v", got)
	}
	generated := &model.EdgedbRequirement{ModuleID: "unit-1-1-1-1.c"}
	if got := unitsOfRequirement(generated); len(got) != 1 || got[0] != "unit-1-1-1-1.c" {
		t.Errorf("units of a generated requirement = %v", got)
	}
	if got := unitsOfRequirement(&model.EdgedbRequirement{}); got != nil {
		t.Errorf("units of a requirement with neither = %v", got)
	}
}

// An obsolete requirement has a column and counts in the total, but not in the
// state: it left ci in review at 19 approved of 20. A state the level shows no
// column for counts nowhere, and so does one whose state has no mapped value:
// none of them counts as passed.
//
// @implements TC_91@3.2.1, TC_93@3.2.1
func Test_CountedStates_ObsoleteIsShownNotJudged(t *testing.T) {

	columns := countOfKind(model.LevelRequirement).states
	counted := countedStates{}
	for i := 0; i < 19; i++ {
		counted.add("ci", "approved", columns)
	}
	counted.add("ci", "obsolete", columns)

	ci := counted["ci"]
	if ci.total != 20 || ci.states["approved"] != 19 || ci.states["obsolete"] != 1 {
		t.Fatalf("ci counts %d, states %v, want 19 approved and 1 obsolete", ci.total, ci.states)
	}
	if state := stateOfComponent(model.LevelRequirement, ci.states, ci.total); state != "approved" {
		t.Errorf("ci is %q, want approved", state)
	}
	if state := stateOfComponent(model.LevelRequirement, map[string]int{"obsolete": 1}, 1); state != "" {
		t.Errorf("a unit with only an obsolete requirement is %q, want no state", state)
	}

	counted.add("cd", "rejected", columns)
	if counted["cd"] != nil {
		t.Errorf("a state without a column counts %v", counted["cd"])
	}

	for i := 0; i < 3; i++ {
		counted.add("cb", "", columns)
	}
	if counted["cb"] != nil {
		t.Errorf("objects with no mapped state count %v, want nothing", counted["cb"])
	}
	counted.add("cb", "approved", columns)
	if cb := counted["cb"]; cb.total != 1 || cb.states["approved"] != 1 || cb.states["passed"] != 0 {
		t.Errorf("cb counts %d, states %v, want 1 approved of 1 and none passed", cb.total, cb.states)
	}
}
