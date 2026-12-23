//go:build unit

package storage_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/treporting/trace/storage"
)

// the same request twice to the same data set, with the same binary: both
// answers are equal in content and order
//
//	Five times and not two: an answer that depends on the order a map is
//	walked in comes out the same twice often enough to pass.
//
// @implements TC_38@1.1.1
func Test_TheSameRequestGetsTheSameAnswer(t *testing.T) {

	freshData(t, "tiny")
	scope := storage.FilterTrace{Organization: "organization-1", RProject: "rproject-1.1", Release: "release-1.1.1"}

	//	the tree, every object in the order it is reached
	treeOf := func() []string {
		t.Helper()
		roots, err := storage.Data.Tree(scope)
		if err != nil {
			t.Fatal(err)
		}
		var keys []string
		var walk func([]*storage.EdgedbRequirement)
		walk = func(rs []*storage.EdgedbRequirement) {
			for _, r := range rs {
				keys = append(keys, r.Level+" "+r.ObjectKey)
				for _, tc := range r.TestedBy {
					keys = append(keys, tc.Level+" "+tc.ObjectKey)
				}
				walk(r.ParentOf)
			}
		}
		walk(roots)
		return keys
	}

	//	the trace table entered at SYS.1, as its json, with and without the keys
	tableOf := func() string {
		t.Helper()
		header, err := storage.Data.Header(scope.Organization, scope.RProject)
		if err != nil {
			t.Fatal(err)
		}
		roots, err := storage.Data.Tree(scope)
		if err != nil {
			t.Fatal(err)
		}
		filterTrace := scope
		filterTrace.Header = header
		filterTrace.Status = "Status"

		var out storage.EdgedbTraceTable
		out.Header = header
		storage.ProcessRequirements(false, &out, storage.OnLevel(header, "r1", roots), filterTrace, "requirements")

		var answer []byte
		for _, shape := range []storage.MaturityShape{storage.ShapeTotals, storage.ShapeKeys} {
			data, err := json.Marshal(storage.WriteMaturityToObjectJson(&out, header, shape))
			if err != nil {
				t.Fatal(err)
			}
			answer = append(answer, data...)
		}
		return string(answer)
	}

	firstTree, firstTable := treeOf(), tableOf()
	if len(firstTree) == 0 || len(firstTable) < 100 {
		t.Fatalf("%d objects in the tree, %d bytes of table; the rest would pass on nothing", len(firstTree), len(firstTable))
	}
	for run := 2; run <= 5; run++ {
		if tree := treeOf(); !slices.Equal(tree, firstTree) {
			t.Errorf("run %d: the tree differs from the first", run)
		}
		if table := tableOf(); table != firstTable {
			t.Errorf("run %d: the table differs from the first", run)
		}
	}
}
