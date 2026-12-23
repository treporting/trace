//go:build unit

package storage_test

import (
	"github.com/treporting/trace/generator"
	"github.com/treporting/trace/storage"
)

// Does the flat form carry everything the report needs?
//
//	The question behind the whole exercise: if the graph is read flat and put
//	together here, does the trace come out the same as it does from the nested
//	shape the query returns today.
//
//	These run on synthetic data, so they need no instance and belong in the
//	gate. The same round trip against a real instance is in
//	flatquery_online_test.go.

import (
	"reflect"
	"sort"
	"testing"
)

// the nested requirements the synthetic data builds, which have the same shape
// the report query returns
func syntheticRequirements(t *testing.T, format string) []*storage.EdgedbRequirement {
	t.Helper()

	var sd storage.SyntheticDataModel
	generator.CreateSyntheticData(format, &sd)

	if len(sd.Requirements) == 0 {
		t.Fatalf("the %q preset produced no requirements", format)
	}
	return sd.Requirements
}

// one entry per distinct name, and nothing invented
func Test_Flatten_KeepsEveryNodeOnce(t *testing.T) {

	requirements := syntheticRequirements(t, "small")
	g, warnings := storage.Flatten(requirements)

	for _, w := range warnings {
		t.Logf("warning: %s", w)
	}

	names := map[string]bool{}
	var walk func(rs []*storage.EdgedbRequirement)
	walk = func(rs []*storage.EdgedbRequirement) {
		for i := range rs {
			names[storage.KeyOfRequirement(*rs[i])] = true
			walk(rs[i].ParentOf)
			walk(rs[i].ChildOf)
		}
	}
	walk(requirements)

	if len(g.Requirements) != len(names) {
		t.Errorf("want %d requirements, got %d", len(names), len(g.Requirements))
	}
	for i := range g.Requirements {
		if !names[storage.KeyOfRequirement(g.Requirements[i].Requirement)] {
			t.Errorf("%q is in the flat graph but not in the nested one",
				storage.KeyOfRequirement(g.Requirements[i].Requirement))
		}
	}

	t.Logf("nested: %d requirements at the top level", len(requirements))
	t.Logf("flat:   %d requirements, %d testcases, %d testresults",
		len(g.Requirements), len(g.Testcases), len(g.Testresults))
}

// the scalars survive the round trip
func Test_Flatten_KeepsTheScalars(t *testing.T) {

	requirements := syntheticRequirements(t, "small")
	g, _ := storage.Flatten(requirements)

	byKey := map[string]storage.EdgedbRequirement{}
	for i := range requirements {
		byKey[storage.KeyOfRequirement(*requirements[i])] = *requirements[i]
	}

	for i := range g.Requirements {
		flat := g.Requirements[i].Requirement
		original, ok := byKey[storage.KeyOfRequirement(flat)]
		if !ok {
			continue // it sits below the top level, checked by the trace comparison
		}
		if !reflect.DeepEqual(storage.ScalarsOfRequirement(original), flat) {
			t.Errorf("%q: the scalars changed on the way through", flat.ObjectKey)
		}
	}
}

// the number of nodes, against the number of instances the nested shape carries
func Test_Flatten_ShowsWhatTheNestingCosts(t *testing.T) {

	for _, format := range []string{"tiny", "small"} {
		t.Run(format, func(t *testing.T) {
			requirements := syntheticRequirements(t, format)
			g, _ := storage.Flatten(requirements)

			var instances func(rs []*storage.EdgedbRequirement) int
			instances = func(rs []*storage.EdgedbRequirement) int {
				n := len(rs)
				for i := range rs {
					n += instances(rs[i].ParentOf)
					n += instances(rs[i].ChildOf)
				}
				return n
			}

			total := instances(requirements)
			distinct := len(g.Requirements)
			t.Logf("distinct requirements: %d", distinct)
			t.Logf("instances in the nested shape: %d", total)
			if distinct > 0 {
				t.Logf("-> each one is carried %.1f times", float64(total)/float64(distinct))
			}
		})
	}
}

// the trace over the rebuilt graph is the trace over the original
func Test_Flatten_TheReportComesOutTheSame(t *testing.T) {

	for _, format := range []string{"tiny", "small"} {
		t.Run(format, func(t *testing.T) {

			requirements := syntheticRequirements(t, format)

			g, warnings := storage.Flatten(requirements)
			for _, w := range warnings {
				t.Logf("warning: %s", w)
			}

			// five, because that is what the report query writes out
			rebuilt := g.Nest(5, "down")

			filterTrace := storage.FilterTrace{}

			var fromNested storage.EdgedbTraceTable
			storage.ProcessRequirements(false, &fromNested, requirements, filterTrace, "requirements")

			var fromFlat storage.EdgedbTraceTable
			storage.ProcessRequirements(false, &fromFlat, rebuilt, filterTrace, "requirements")

			t.Logf("rows: nested=%d flat=%d", len(fromNested.Rows), len(fromFlat.Rows))

			if len(fromFlat.Rows) != len(fromNested.Rows) {
				t.Fatalf("want %d rows as from the nested shape, got %d",
					len(fromNested.Rows), len(fromFlat.Rows))
			}
			// Compared as a set. The order does not come from here: the report
			// query ends in "order by .level", and Flatten sorts by key so that
			// two runs over the same data agree. Whether the order matches on
			// top of that is reported, not asserted.
			nested, flat := storage.RenderedRows(fromNested), storage.RenderedRows(fromFlat)
			inOrder := reflect.DeepEqual(nested, flat)

			sort.Strings(nested)
			sort.Strings(flat)
			if !reflect.DeepEqual(nested, flat) {
				for i := range nested {
					if nested[i] != flat[i] {
						t.Errorf("the rows are not the same set, first difference:\n  nested: %s\n  flat:   %s",
							nested[i], flat[i])
						break
					}
				}
				return
			}
			t.Logf("the same %d rows; in the same order: %v", len(nested), inOrder)
		})
	}
}

// the depth is a number now, not five levels written out in a string
func Test_Nest_DepthDecidesHowFarItGoes(t *testing.T) {

	requirements := syntheticRequirements(t, "small")
	g, _ := storage.Flatten(requirements)

	var deepest func(rs []*storage.EdgedbRequirement) int
	deepest = func(rs []*storage.EdgedbRequirement) int {
		d := 0
		for i := range rs {
			if below := 1 + deepest(rs[i].ParentOf); below > d {
				d = below
			}
		}
		return d
	}

	for _, depth := range []int{0, 1, 2, 5} {
		// deepest counts the roots as one level, so depth d gives at most d+1
		got := deepest(g.Nest(depth, "down"))
		if got > depth+1 {
			t.Errorf("Nest(%d): went %d levels deep, want at most %d", depth, got, depth+1)
		}
		t.Logf("Nest(%d) -> %d levels including the roots", depth, got)
	}
}

// asking upwards follows childOf instead of parentOf
func Test_Nest_UpFollowsChildOf(t *testing.T) {

	requirements := syntheticRequirements(t, "small")
	g, _ := storage.Flatten(requirements)

	up := g.Nest(3, "up")

	var parents, children int
	for i := range up {
		parents += len(up[i].ParentOf)
		children += len(up[i].ChildOf)
	}
	if parents != 0 {
		t.Errorf("asking upwards should attach nothing to parentOf, got %d", parents)
	}
	t.Logf("upwards: %d entries below childOf", children)
}
