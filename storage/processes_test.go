//go:build unit

package storage

import (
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
