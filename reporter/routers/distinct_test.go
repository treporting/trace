//go:build unit

package routers

import (
	"testing"

	model "github.com/treporting/trace/storage"
)

// what one requirement is, as far as the dedup is concerned
type requirementKey struct {
	function string
	module   string
	objectID int64
	version  string
}

// what the list looks like going in
func requirementsNamed(keys []requirementKey) []*model.EdgedbRequirement {

	var in []*model.EdgedbRequirement
	for _, k := range keys {
		in = append(in, &model.EdgedbRequirement{Function: k.function, ModuleID: k.module, ObjectID: k.objectID, Version: k.version})
	}
	return in
}

// the key is module and object id, and nothing shorter
//
//	The module since 2026-10-17: an id counts within its DOORS module, so two
//	modules each have a 5 - see the case of that name. Not the version: what
//	is counted is the object, once - see the case of that name. It read the ObjectKey
//	for a day, which the reduced read of a branch did not carry. The function
//	was part of it from 2025-01-18 on, when the id was a label like "SYS 1.3"
//	that every function's tree counted afresh; module and id say which object
//	it is without it.
//
//	The substring test this replaced dropped a requirement whose key began
//	another one already taken, which is the "prefix" case below. It is not a
//	corner: the small preset has object ids of three and four digits in one
//	module, and two rows went missing there - one on SWE.1, one on SWE.3 -
//	with no sign of it, because a row that is not in the answer looks like a
//	row the filter removed.
func Test_DistinctRequirements(t *testing.T) {

	tests := []struct {
		name string
		in   []requirementKey
		want []requirementKey
	}{
		{
			name: "nothing",
			in:   nil,
			want: nil,
		},
		{
			name: "the same object twice",
			in:   []requirementKey{{"function-1", "module-SWE.3", 7, "version-1"}, {"function-1", "module-SWE.3", 7, "version-1"}},
			want: []requirementKey{{"function-1", "module-SWE.3", 7, "version-1"}},
		},
		{
			//	the fault this test was written for
			name: "a shorter id beginning a longer one",
			in:   []requirementKey{{"function-1", "module-SWE.3", 3266, "version-1"}, {"function-1", "module-SWE.3", 326, "version-1"}},
			want: []requirementKey{{"function-1", "module-SWE.3", 3266, "version-1"}, {"function-1", "module-SWE.3", 326, "version-1"}},
		},
		{
			//	and the other way round, which the substring test survived
			name: "the longer one first",
			in:   []requirementKey{{"function-1", "module-SWE.3", 326, "version-1"}, {"function-1", "module-SWE.3", 3266, "version-1"}},
			want: []requirementKey{{"function-1", "module-SWE.3", 326, "version-1"}, {"function-1", "module-SWE.3", 3266, "version-1"}},
		},
		{
			//	what the object id cannot tell apart: every module counts from 1
			name: "the same id in two modules",
			in:   []requirementKey{{"function-1", "unit-1-1-1-1.c", 5, "version-1"}, {"function-1", "unit-1-1-1-2.c", 5, "version-1"}},
			want: []requirementKey{{"function-1", "unit-1-1-1-1.c", 5, "version-1"}, {"function-1", "unit-1-1-1-2.c", 5, "version-1"}},
		},
		{
			//	the parts are joined by a character neither holds, so a module
			//	that begins another and an id that ends it spell no key twice
			name: "a module beginning another module",
			in:   []requirementKey{{"function-1", "module-SWE.3", 15, "version-1"}, {"function-1", "module-SWE.31", 5, "version-1"}},
			want: []requirementKey{{"function-1", "module-SWE.3", 15, "version-1"}, {"function-1", "module-SWE.31", 5, "version-1"}},
		},
		{
			//	one object is one object, whatever its function field says -
			//	a shared requirement carries its functions newline-joined
			name: "the function does not make a second requirement",
			in:   []requirementKey{{"function-1\nfunction-2", "module-SWE.2", 5, "version-1"}, {"function-1", "module-SWE.2", 5, "version-1"}},
			want: []requirementKey{{"function-1\nfunction-2", "module-SWE.2", 5, "version-1"}},
		},
		{
			//	one object is counted once, whatever version a read hands it in -
			//	two versions in one release are a fault of the assignment,
			//	and the first one read stands
			name: "the same object in two versions",
			in:   []requirementKey{{"function-1", "module-SWE.3", 5, "version-1"}, {"function-1", "module-SWE.3", 5, "version-2"}},
			want: []requirementKey{{"function-1", "module-SWE.3", 5, "version-1"}},
		},
		{
			name: "the order is the order it arrived in",
			in:   []requirementKey{{"function-2", "module-SWE.3", 9, "version-1"}, {"function-1", "module-SWE.3", 4, "version-1"}, {"function-2", "module-SWE.3", 9, "version-1"}},
			want: []requirementKey{{"function-2", "module-SWE.3", 9, "version-1"}, {"function-1", "module-SWE.3", 4, "version-1"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			out := model.DistinctRequirements(requirementsNamed(tt.in))

			if len(out) != len(tt.want) {
				t.Fatalf("DistinctRequirements kept %d rows, want %d", len(out), len(tt.want))
			}
			for i := range tt.want {
				if out[i].Function != tt.want[i].function || out[i].ModuleID != tt.want[i].module ||
					out[i].ObjectID != tt.want[i].objectID || out[i].Version != tt.want[i].version {
					t.Errorf("row %d is %q %s %d %s, want %q %s %d %s",
						i, out[i].Function, out[i].ModuleID, out[i].ObjectID, out[i].Version,
						tt.want[i].function, tt.want[i].module, tt.want[i].objectID, tt.want[i].version)
				}
			}
		})
	}
}
