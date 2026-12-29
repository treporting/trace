//go:build unit

package storage

import (
	"strings"
	"testing"
)

// the three narrowings an object carries, each with the field it is held
// against and two values of it
var carriedNarrowings = []struct {
	named        string
	set          func(f *FilterTrace, value string)
	carry        func(r *EdgedbRequirement, value string)
	value, other string
}{
	{"function", func(f *FilterTrace, v string) { f.Function = v }, func(r *EdgedbRequirement, v string) { r.MFunction = v },
		"function-1", "function-2"},
	{"feature", func(f *FilterTrace, v string) { f.Feature = v }, func(r *EdgedbRequirement, v string) { r.MFeature = v },
		"feature-1", "feature-2"},
	{"priority", func(f *FilterTrace, v string) { f.Priority = v }, func(r *EdgedbRequirement, v string) { r.MPriority = v },
		"high", "low"},
}

// the names of the trace entered at these requirements, each row's names of
// every level in one string
func namesOfTrace(t *testing.T, filterTrace FilterTrace, requirements ...*EdgedbRequirement) string {
	t.Helper()

	var out EdgedbTraceTable
	out.Header = filterTrace.Header
	ProcessRequirements(false, &out, requirements, filterTrace, "requirements")
	var names []string
	for _, row := range out.Rows {
		for _, cell := range row.Names {
			names = append(names, cell)
		}
	}
	return strings.Join(names, ",")
}

// an object that carries no function, feature or priority of its own, below
// a parent that carries them: it is narrowed by those of its parent
//
//	SWE 3.1 carries none of the three and hangs from SWE 2.1, which carries
//	the first value: asked for that value it is in the trace, asked for the
//	other it is not.
//
// @implements TC_110@1.1.1
func Test_AnObjectCarryingNoneIsNarrowedByItsParent(t *testing.T) {

	for _, narrowing := range carriedNarrowings {
		t.Run(narrowing.named, func(t *testing.T) {

			child := &EdgedbRequirement{ObjectKey: "SWE 3.1", ModuleID: "module-SWE.3", ObjectID: 1, Level: "SWE.3",
				MStatus: "approved"}
			parent := &EdgedbRequirement{ObjectKey: "SWE 2.1", ModuleID: "module-SWE.2", ObjectID: 1, Level: "SWE.2",
				MStatus: "approved", ParentOf: []*EdgedbRequirement{child}}
			narrowing.carry(parent, narrowing.value)

			for _, c := range []struct {
				asked string
				want  bool
			}{{narrowing.value, true}, {narrowing.other, false}} {
				filterTrace := filterForTests(t)
				filterTrace.Header = headerOf(t, "SWE.2,SWE.3")
				narrowing.set(&filterTrace, c.asked)
				if got := strings.Contains(namesOfTrace(t, filterTrace, parent), "SWE 3.1"); got != c.want {
					t.Errorf("%s %q asked: SWE 3.1 in the trace %v, want %v", narrowing.named, c.asked, got, c.want)
				}
			}
		})
	}
}

// an object that carries a function, feature and priority of its own: it is
// narrowed by its own
//
//	The trace entered at its level: asked for its own value it is there,
//	asked for another it is not.
//
// @implements TC_111@1.1.1
func Test_AnObjectIsNarrowedByWhatItCarries(t *testing.T) {

	for _, narrowing := range carriedNarrowings {
		t.Run(narrowing.named, func(t *testing.T) {

			own := &EdgedbRequirement{ObjectKey: "SWE 3.1", ModuleID: "module-SWE.3", ObjectID: 1, Level: "SWE.3",
				MStatus: "approved"}
			narrowing.carry(own, narrowing.value)

			for _, c := range []struct {
				asked string
				want  bool
			}{{narrowing.value, true}, {narrowing.other, false}} {
				filterTrace := filterForTests(t)
				filterTrace.Header = headerOf(t, "SWE.2,SWE.3")
				narrowing.set(&filterTrace, c.asked)
				if got := strings.Contains(namesOfTrace(t, filterTrace, own), "SWE 3.1"); got != c.want {
					t.Errorf("%s %q asked: SWE 3.1 in the trace %v, want %v", narrowing.named, c.asked, got, c.want)
				}
			}
		})
	}
}
