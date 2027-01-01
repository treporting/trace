//go:build unit

package model

import (
	"errors"
	"slices"
	"testing"

	generator "github.com/treporting/trace/generator"
	model "github.com/treporting/trace/storage"
)

// one generated set, read as each process
//
// The design of 2026-10-17: the generated data carries keys and exists once,
// and a request names the process it reads it as. The configuration answers
// that process's head and the processes there are, the artifacts carry its
// names, and a level the process does not have is in no answer - while the
// trace walks through it, so the requirements below it are still reached.
//
// @implements TC_65@1.2.1, TC_66@1.2.1, TC_69@2.2.1
func Test_TheGeneratedSetReadsAsEachProcess(t *testing.T) {

	readOnlyData(t, "small")

	//	the six the requirement names, and no other: the loop below reads each process
	//	there is, so a missing one would pass unseen - software did until
	//	2026-12-09
	var offered []string
	for _, process := range model.Processes {
		offered = append(offered, process.Name)
	}
	if want := []string{"automotive", "airborne", "railway", "medical", "industrial", "software"}; !slices.Equal(offered, want) {
		t.Errorf("the processes are %v, want %v", offered, want)
	}

	organizations, err := model.Data.Hierarchy()
	if err != nil {
		t.Fatalf("Hierarchy: %v", err)
	}
	rproject := organizations[0].RProjects[0]
	lproject := rproject.LProjects[0]

	for _, process := range model.Processes {
		t.Run(process.Name, func(t *testing.T) {

			scope := model.FilterTrace{
				Organization: organizations[0].Name, RProject: rproject.Name,
				Release:  rproject.Releases[len(rproject.Releases)-1].Name,
				LProject: "*", Library: "*", Process: process.Name,
			}

			//	the configuration: this process's head, and the choice of all
			config, err := GetConfiguration(scope)
			if err != nil {
				t.Fatalf("GetConfiguration: %v", err)
			}
			if config.Process != process.Name || len(config.Processes) != len(model.Processes) {
				t.Errorf("configuration answers process %q of %v", config.Process, config.Processes)
			}
			var names []string
			for _, column := range config.HeaderColumns {
				names = append(names, column.Name)
			}
			//	the process's names for the levels the data carries, and no
			//	column the generator makes nothing of
			var generated []string
			for _, column := range generator.Header() {
				generated = append(generated, column.Key)
			}
			var want []string
			for _, column := range model.HeaderOver(process.Header, generated) {
				want = append(want, column.Name)
			}
			if !slices.Equal(names, want) {
				t.Errorf("the head answered is %v, want %v", names, want)
			}
			//	the check the reporter makes at startup, against this head
			counted, err := model.Data.LevelCounts(scope.Organization, rproject.Name)
			if err != nil {
				t.Fatalf("LevelCounts: %v", err)
			}
			if unmapped := model.Head(config.HeaderColumns).UnmappedLevels(counted); len(unmapped) != 0 {
				t.Errorf("unmapped levels %v - a key the process lacks is not one", unmapped)
			}

			//	the artifacts under the process's names, and none of a level it
			//	does not have
			head := model.Head(config.HeaderColumns)
			artifacts, err := GetArtifacts(model.FilterTrace{
				Organization: scope.Organization, RProject: rproject.Name, LProject: lproject.Name,
				Process: process.Name,
			})
			if err != nil {
				t.Fatalf("GetArtifacts: %v", err)
			}
			for _, a := range artifacts {
				//	a name of the head, and not the key the data carries
				key := head.KeyOf(a.Level)
				if key == "" || key == a.Level {
					t.Fatalf("artifact %q is at level %q, which %s does not name", a.Name, a.Level, process.Name)
				}
				//	and its own name as it is kept, the one the generator
				//	gives it with the key
				if a.Name != model.ArtifactName(a.Category, key) {
					t.Fatalf("artifact %q at level %q is not listed with the name it is kept with", a.Name, a.Level)
				}
			}
			if len(artifacts) == 0 {
				t.Fatal("no artifact at all")
			}

			//	the requirements of the deepest requirement column the process
			//	has: reached through every level it does not
			scope.Level = "r7"
			scope.LProject = lproject.Name
			scope.Header = head
			requirements, err := GetRequirements(scope)
			if err != nil {
				t.Fatalf("GetRequirements: %v", err)
			}
			if len(requirements) == 0 {
				t.Errorf("no requirement at r7 read as %s", process.Name)
			}
			t.Logf("%-10s %2d columns, %4d artifacts, %4d requirements at r7",
				process.Name, len(names), len(artifacts), len(requirements))
		})
	}
}

// a process the source does not know is refused, and none is the project's own
//
// @implements TC_70@2.2.1
func Test_TheProcessIsOneOfTheKnown(t *testing.T) {

	readOnlyData(t, "tiny")

	if ProcessKnown("aerospace") {
		t.Error("aerospace is taken for a process")
	}
	if !ProcessKnown("") || !ProcessKnown("medical") {
		t.Error("the empty process or medical is refused")
	}
	if _, err := HeadOf(model.FilterTrace{Organization: "organization-1", RProject: "rproject-1.1", Process: "aerospace"}); !errors.Is(err, ErrUnknownProcess) {
		t.Errorf("HeadOf an unknown process = %v, want ErrUnknownProcess", err)
	}
}

// a branch is read as the process whose head it carries, and as none for a head of its own
func Test_ProcessOfHead(t *testing.T) {

	for _, process := range model.Processes {
		columns, err := model.ColumnsOfHeader(process.Header)
		if err != nil {
			t.Fatalf("ColumnsOfHeader(%s): %v", process.Name, err)
		}
		if got := ProcessOfHead(columns); got != process.Name {
			t.Errorf("ProcessOfHead(%s's head) = %q", process.Name, got)
		}
	}

	//	a converted project's own head, one column renamed
	columns, _ := model.ColumnsOfHeader(model.HeaderASPICE)
	columns[0].Name = "SYS.1 LH"
	if got := ProcessOfHead(columns); got != "" {
		t.Errorf("ProcessOfHead(a head of its own) = %q, want none", got)
	}
}
