//go:build unit

package extract

import (
	"testing"

	configuration "github.com/treporting/connector/configuration"
	storages "github.com/treporting/trace/storage"
)

// A configuration that names no priorities and no safety classes hands the
// defaults for the project, in their order, lowest first.
//
// @implements TC_8@1.1.1
func Test_AProjectTakesTheDefaultRankings(t *testing.T) {

	e := &extractor{organization: "treporting", config: &configuration.Configuration{}}
	project := e.projectNamed("process & tools", "rproject")
	if project.Priorities != "low\nmedium\nhigh" {
		t.Errorf("priorities %q, want low, medium, high", project.Priorities)
	}
	if project.Safeties != "EMPTY\nQM\nA\nB\nC\nD" {
		t.Errorf("safeties %q, want EMPTY, QM, A, B, C, D", project.Safeties)
	}
}

// A configuration that names its safety classes hands those, in its order.
//
// @implements TC_9@1.1.1
func Test_AProjectTakesTheRankingsOfItsConfiguration(t *testing.T) {

	content := []byte(`
organization: treporting
rproject:
  name: process & tools
  repositories:
    - name: tools
      head:
        - key: r1
          name: SYS.1
safety: [QM, ASIL A, ASIL B]
releases: {}
`)
	config, err := configuration.Parse(content)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	e := &extractor{organization: "treporting", config: config}
	for _, category := range []string{"rproject", "lproject"} {
		project := e.projectNamed("any", category)
		if project.Safeties != "QM\nASIL A\nASIL B" {
			t.Errorf("%s: safeties %q, want QM, ASIL A, ASIL B", category, project.Safeties)
		}
		if project.Priorities != "low\nmedium\nhigh" {
			t.Errorf("%s: priorities %q, want the defaults where none are named", category, project.Priorities)
		}
	}
}

// The safety class and the priority come down from the parents, the highest
// in the order of the configuration where they differ, and an own one stays.
//
// @implements TC_1@1.2.1, TC_2@1.2.1, TC_3@1.2.1, TC_10@1.1.1
func Test_TheHighestComesDownInTheOrderOfTheConfiguration(t *testing.T) {

	run := func(config *configuration.Configuration) map[string]*storages.EdgedbRequirement {
		t.Helper()
		requirements := map[string]*storages.EdgedbRequirement{
			"SYS_A": {ObjectKey: "SYS_A", MSafety: "A", MPriority: "low"},
			"SYS_B": {ObjectKey: "SYS_B", MSafety: "B", MPriority: "medium"},
			"SYS_C": {ObjectKey: "SYS_C", MSafety: "C", MPriority: "high"},
			//	one parent of class B
			"SR_1": {ObjectKey: "SR_1"},
			//	two parents, A and C - and priority low and high
			"SR_2": {ObjectKey: "SR_2"},
			//	its own class
			"SR_3": {ObjectKey: "SR_3", Safety: "A", MSafety: "A"},
		}
		sources := map[string][]string{
			"SR_1": {"SYS_B@1.1.1"},
			"SR_2": {"SYS_A@1.1.1", "SYS_C@1.1.1"},
			"SR_3": {"SYS_C@1.1.1"},
		}
		e := &extractor{found: map[string]*storages.EdgedbRequirement{}, config: config}
		if err := e.carryMapped(nil, requirements, sources, "T050"); err != nil {
			t.Fatal(err)
		}
		return requirements
	}

	//	the defaults
	got := run(nil)
	if got["SR_1"].MSafety != "B" {
		t.Errorf("one parent of class B: %q", got["SR_1"].MSafety)
	}
	if got["SR_2"].MSafety != "C" {
		t.Errorf("parents of class A and C: %q, want C", got["SR_2"].MSafety)
	}
	if got["SR_2"].MPriority != "high" {
		t.Errorf("parents of priority low and high: %q, want high", got["SR_2"].MPriority)
	}
	if got["SR_3"].MSafety != "A" {
		t.Errorf("its own class A: %q", got["SR_3"].MSafety)
	}

	//	and a configuration that ranks the other way round
	got = run(&configuration.Configuration{Priorities: []string{"high", "medium", "low"},
		Safety: []string{"C", "B", "A"}})
	if got["SR_2"].MSafety != "A" || got["SR_2"].MPriority != "low" {
		t.Errorf("ranked the other way round: %q and %q, want A and low", got["SR_2"].MSafety, got["SR_2"].MPriority)
	}
}
