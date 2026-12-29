//go:build unit

package storage

import (
	"slices"
	"strings"
	"testing"
)

// every head of a process is a head: its keys are columns, its names are its
// own, and each test level verifies a level the head has
//
//	The heads were held against the standards on 2026-10-18 and four of them
//	changed: medical gained the architecture and its integration test,
//	railway and airborne the names of their standards, industrial came in.
//	A test level whose requirement the head does not have would stand in the
//	table with nothing to the left of it.
func Test_EveryProcessHeadIsAHead(t *testing.T) {

	if Processes[0].Name != "automotive" {
		t.Errorf("the default process is %q, want automotive first", Processes[0].Name)
	}

	seen := map[string]bool{}
	for _, process := range Processes {
		t.Run(process.Name, func(t *testing.T) {

			if seen[process.Name] {
				t.Fatalf("process %s is listed twice", process.Name)
			}
			seen[process.Name] = true

			if _, err := ColumnsOfHeader(process.Header); err != nil {
				t.Fatalf("ColumnsOfHeader: %v", err)
			}

			keys, names := map[string]bool{}, map[string]string{}
			for _, column := range process.Header {
				if keys[column.Key] {
					t.Errorf("key %s twice", column.Key)
				}
				keys[column.Key] = true
				if other, twice := names[column.Name]; twice {
					t.Errorf("name %q for %s and %s", column.Name, other, column.Key)
				}
				names[column.Name] = column.Key
			}

			for key := range keys {
				for _, suffix := range []string{"tp", "tc", "tr"} {
					verified, isTest := strings.CutSuffix(key, suffix)
					if isTest && !keys[verified] {
						t.Errorf("%s verifies %s, which the head does not have", key, verified)
					}
				}
			}
			if !keys["r7"] {
				t.Error("no r7 - the generated data's deepest requirements have no column")
			}
		})
	}
}

// one data set read as each process reference model: each answers the levels
// its head names, over the same objects
//
//	The chain of five requirement levels, read with the head of each model
//	over the keys the chain carries: every column of that head names the
//	object of its key, under the name the model gives the level.
//
// @implements TC_112@1.1.1
func Test_OneDataSetReadsAsEachProcess(t *testing.T) {

	carried := []string{"r1", "r2", "r3", "r4", "r5"}
	objectOf := map[string]string{"r2": "LH-1", "r3": "PH-1", "r4": "CR-1", "r5": "SR-1"}

	for _, process := range Processes {
		t.Run(process.Name, func(t *testing.T) {

			over := HeaderOver(process.Header, carried)
			head, err := ColumnsOfHeader(over)
			if err != nil {
				t.Fatal(err)
			}
			if len(head) < 2 {
				t.Fatalf("%d columns over the data set, too few to read a chain through", len(head))
			}
			for _, column := range head {
				if !slices.Contains(carried, column.Key) {
					t.Errorf("column %s is no level of the data set", column.Key)
				}
				own, _ := ProcessHeader(process.Name)
				if !slices.ContainsFunc(own, func(c NamedColumn) bool { return c.Key == column.Key && c.Name == column.Name }) {
					t.Errorf("column %s is named %q, not as %s names it", column.Key, column.Name, process.Name)
				}
			}

			filterTrace := filterForTests(t)
			filterTrace.Header = head
			filterTrace.Platform = ""
			var out EdgedbTraceTable
			out.Header = head
			ProcessRequirements(false, &out, []*EdgedbRequirement{chainOverFiveLevels()}, filterTrace, "requirements")
			row, there := rowsBySubject(out)["KF-1"]
			if !there {
				t.Fatalf("no row for KF-1")
			}
			for _, column := range head {
				if name, below := objectOf[column.Key]; below && !hasName(row.Names[column.Key], name) {
					t.Errorf("KF-1 names %q under %s, want %s", row.Names[column.Key], column.Key, name)
				}
			}
		})
	}
}

// the process reference models held: automotive, airborne, railway, medical,
// industrial and software, each with its head
//
// @implements TC_113@1.1.1
func Test_TheSixProcessesAreHeld(t *testing.T) {

	want := []string{"automotive", "airborne", "railway", "medical", "industrial", "software"}
	var names []string
	for _, process := range Processes {
		names = append(names, process.Name)
	}
	if !slices.Equal(names, want) {
		t.Errorf("the processes held are %v, want %v", names, want)
	}
	for _, name := range want {
		if head, known := ProcessHeader(name); !known || len(head) == 0 {
			t.Errorf("%s: known %v with %d columns, want a head", name, known, len(head))
		}
	}
}
