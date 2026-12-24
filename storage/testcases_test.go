//go:build unit

package storage_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// every testcase names the requirement it was written for
//
// The generator only ever set the way down - requirement.TestedBy - so a
// testcase asked what it tests answered with nothing, and the testcases tab
// had no requirement to show. The real data has both directions: write.go
// sets testFor and flat.go reads it.
func Test_EveryTestcaseNamesItsRequirement(t *testing.T) {

	readOnlyData(t, "small")

	perLevel := map[string]int{}
	without := 0
	fremd := 0

	walkFromRoots(func(r *storage.EdgedbRequirement) {
		for _, tc := range r.TestedBy {
			perLevel[nameOf(tc.Level)]++

			if len(tc.TestFor) == 0 {
				without++
				continue
			}
			//	the one it hangs from has to be among them
			gefunden := false
			for _, back := range tc.TestFor {
				if back == r {
					gefunden = true
				}
			}
			if !gefunden {
				fremd++
			}
		}
	})

	if len(perLevel) == 0 {
		t.Fatal("no testcase at all - the walk found nothing to check")
	}
	if without != 0 {
		t.Errorf("%d testcases name no requirement", without)
	}
	if fremd != 0 {
		t.Errorf("%d testcases name requirements but not the one they hang from", fremd)
	}

	//	the six levels the testcases tab offers, each one present
	for _, lvl := range []string{
		"SWE.4 TC", "SWE.5 TC", "SWE.6 TC", "SYS.4 TC", "SYS.5 TC", "VAL.1 TC",
	} {
		if perLevel[lvl] == 0 {
			t.Errorf("level %q has no testcase; the tab would offer an empty choice", lvl)
		}
	}
	for lvl, n := range perLevel {
		t.Logf("%-12s %6d testcases", lvl, n)
	}
}

// the backward link stays out of the JSON
//
// With json:"testFor" a router handing out a whole requirement would walk
// requirement -> testedBy -> testFor -> requirement until the stack is gone.
// This asks the struct tag itself, because the crash only shows up in a route
// nobody runs in a unit test.
func Test_TestForIsNotSerialised(t *testing.T) {

	tag, ok := fieldTagOf(&storage.EdgedbTest{}, "TestFor")
	if !ok {
		t.Fatal("EdgedbTest has no TestFor field any more")
	}
	if !strings.Contains(tag, `json:"-"`) {
		t.Errorf("TestFor is serialised (%s); requirement -> testcase -> requirement is a cycle", tag)
	}
}

// the struct tag of one field, so a test can ask how it is serialised
func fieldTagOf(v any, name string) (string, bool) {
	f, ok := reflect.TypeOf(v).Elem().FieldByName(name)
	if !ok {
		return "", false
	}
	return string(f.Tag), true
}
