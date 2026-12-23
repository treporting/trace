//go:build unit

package storage

import "testing"

// create sub tree
//
//	requirements of the selected level are collected once, duplicates
//	(same function and name) are skipped
func Test_createSubTree(t *testing.T) {

	tests := []struct {
		name         string
		level        string
		requirements []*EdgedbRequirement
		expected     int
	}{
		{
			name:         "no requirements",
			level:        "r1",
			requirements: nil,
			expected:     0,
		},
		{
			name:  "flat list on level",
			level: "r1",
			requirements: []*EdgedbRequirement{
				{Level: "SYS.1", Function: "f-1", ModuleID: "module-SYS.1", ObjectID: 1, Version: "version-1"},
				{Level: "SYS.1", Function: "f-1", ModuleID: "module-SYS.1", ObjectID: 2, Version: "version-1"},
			},
			expected: 2,
		},
		{
			//	one object, whatever function field it is reached with - the
			//	key is module and number since 2026-10-17, and the function it
			//	held until then made two of this one
			name:  "duplicates are skipped",
			level: "r1",
			requirements: []*EdgedbRequirement{
				{Level: "SYS.1", Function: "f-1", ModuleID: "module-SYS.1", ObjectID: 1, Version: "version-1"},
				{Level: "SYS.1", Function: "f-1", ModuleID: "module-SYS.1", ObjectID: 1, Version: "version-1"},
				{Level: "SYS.1", Function: "f-2", ModuleID: "module-SYS.1", ObjectID: 1, Version: "version-1"},
			},
			expected: 1,
		},
		{
			//	the same number in another module is another requirement, and
			//	another version of the same object is not
			name:  "the module tells apart, the version does not",
			level: "r1",
			requirements: []*EdgedbRequirement{
				{Level: "SYS.1", Function: "f-1", ModuleID: "module-SYS.1:function-1", ObjectID: 1, Version: "version-1"},
				{Level: "SYS.1", Function: "f-1", ModuleID: "module-SYS.1:function-2", ObjectID: 1, Version: "version-1"},
				{Level: "SYS.1", Function: "f-1", ModuleID: "module-SYS.1:function-1", ObjectID: 1, Version: "version-2"},
			},
			expected: 2,
		},
		{
			name:  "level is found one step down",
			level: "r5",
			requirements: []*EdgedbRequirement{
				{
					Level: "SYS.1", Function: "f-1", ModuleID: "module-SYS.1", ObjectID: 1, Version: "version-1",
					ParentOf: []*EdgedbRequirement{
						{Level: "SWE.1", Function: "f-1", ModuleID: "module-SWE.1", ObjectID: 1, Version: "version-1"},
					},
				},
			},
			expected: 1,
		},
		{
			name:  "no match and no children",
			level: "r9",
			requirements: []*EdgedbRequirement{
				{Level: "SYS.1", Function: "f-1", ModuleID: "module-SYS.1", ObjectID: 1, Version: "version-1"},
			},
			expected: 0,
		},
	}

	//	the level is a key and the requirements carry names - the two sides
	//	the comparison resolves between
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			subTree := subTree{Level: tt.level, Head: SyntheticHead()}
			createSubTree(&subTree, tt.requirements)

			if len(subTree.Requirements) != tt.expected {
				t.Errorf("createSubTree(%q) = %d requirements, want %d", tt.level, len(subTree.Requirements), tt.expected)
			}
		})
	}
}

// the trace starts at the level the request names by its key
//
//	A key of each kind the trace starts at: a requirement level at the top,
//	one in the middle and the last, and a testcase level, which starts at the
//	requirement its test case was written for.
//
// @implements TC_4@1.2.1
func Test_OnLevel_TheTraceStartsAtTheLevelOfTheKey(t *testing.T) {

	tc := &EdgedbTest{Level: "SWE.4 TC", ObjectKey: "TC-1"}
	swe3 := &EdgedbRequirement{Level: "SWE.3", ModuleID: "module-SWE.3", ObjectID: 3, ObjectKey: "SWE3-1",
		TestedBy: []*EdgedbTest{tc}}
	sys2 := &EdgedbRequirement{Level: "SYS.2", ModuleID: "module-SYS.2", ObjectID: 2, ObjectKey: "SYS2-1",
		ParentOf: []*EdgedbRequirement{swe3}}
	sys1 := &EdgedbRequirement{Level: "SYS.1", ModuleID: "module-SYS.1", ObjectID: 1, ObjectKey: "SYS1-1",
		ParentOf: []*EdgedbRequirement{sys2}}
	roots := []*EdgedbRequirement{sys1}

	for _, tt := range []struct {
		key  string
		want string
	}{
		{key: "r1", want: "SYS1-1"},
		{key: "r2", want: "SYS2-1"},
		{key: "r7", want: "SWE3-1"},
		{key: "r7tc", want: "SWE3-1"},
		//	no level: the trace starts where the tree does
		{key: "", want: "SYS1-1"},
	} {
		got := OnLevel(SyntheticHead(), tt.key, roots)
		if len(got) != 1 || got[0].ObjectKey != tt.want {
			var keys []string
			for _, r := range got {
				keys = append(keys, r.ObjectKey)
			}
			t.Errorf("OnLevel(%q) = %v, want [%s]", tt.key, keys, tt.want)
		}
	}
}
