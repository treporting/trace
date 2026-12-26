//go:build unit

package storage

import (
	"encoding/json"
	"testing"
)

// the head of these tests: one level of the rproject above the levels of the
// lprojects
const headerWithSys = "SYS.2,SWE.3,SWE.4 TC,SWE.4 TR MiL,SWE.5 TC"

// a requirement of the project named, its key and its tests' keys the same
// in every project, as each lproject numbers its keys itself
func requirementOf(project, level string) *EdgedbRequirement {

	requirement := requirementWithTests()
	requirement.ObjectKey = "SR_2"
	requirement.Level = level
	requirement.Project = project
	for _, test := range requirement.TestedBy {
		test.Project = project
		for _, result := range test.ResultOf {
			result.Project = project
		}
	}
	return requirement
}

// lprojectsOf are the lprojects of the rows the first column names, in their
// order, each with its key.
func lprojectsOf(out EdgedbTraceTable) [][2]string {

	var rows [][2]string
	for _, row := range out.Rows {
		if row.Mode != "" {
			rows = append(rows, [2]string{row.Mode, row.LProject})
		}
	}
	return rows
}

// The rows of two lprojects that carry the same key each carry the lproject
// of their object; a row of an object of the rproject carries none. So it is
// for the requirements and for the test cases, and the row handed to the
// viewer names it lproject.
//
// @implements TC_84@1.1.1
func Test_EachRowCarriesTheLProjectOfItsObject(t *testing.T) {

	cases := []struct {
		name         string
		mode         string
		testLevel    string
		requirements []*EdgedbRequirement
		want         [][2]string
	}{
		{name: "SR of two lprojects", mode: "requirements",
			requirements: []*EdgedbRequirement{requirementOf("connector/jira", "SWE.3"), requirementOf("connector/bitbucket", "SWE.3")},
			want:         [][2]string{{"SR_2", "connector/jira"}, {"SR_2", "connector/bitbucket"}}},
		{name: "SYS of the rproject", mode: "requirements",
			requirements: []*EdgedbRequirement{requirementOf("P0521", "SYS.2")},
			want:         [][2]string{{"SR_2", ""}}},
		{name: "test cases of two lprojects", mode: "testcases", testLevel: "r7tc",
			requirements: []*EdgedbRequirement{requirementOf("connector/jira", "SWE.3"), requirementOf("connector/bitbucket", "SWE.3")},
			want: [][2]string{{"TC.1", "connector/jira"}, {"TC.2", "connector/jira"}, {"TC.3", "connector/jira"},
				{"TC.1", "connector/bitbucket"}, {"TC.2", "connector/bitbucket"}, {"TC.3", "connector/bitbucket"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {

			filterTrace := filterForTests(t)
			filterTrace.Header = headerOf(t, headerWithSys)
			filterTrace.RProject = "P0521"
			filterTrace.LProject = "*"
			if c.testLevel != "" {
				filterTrace.TestcaseLevel = filterTrace.Header.KeyOf("SWE.4 TC")
			}
			var out EdgedbTraceTable
			out.Header = filterTrace.Header

			ProcessRequirements(false, &out, c.requirements, filterTrace, c.mode)

			got := lprojectsOf(out)
			if len(got) != len(c.want) {
				t.Fatalf("rows %v, want %v", got, c.want)
			}
			for i := range c.want {
				if got[i] != c.want[i] {
					t.Errorf("row %d is %v, want %v", i, got[i], c.want[i])
				}
			}

			//	and the row the viewer reads names it lproject, or leaves it out
			react := WriteMaturityToObjectJson(&out, out.Header, ShapeSingleRequirements)
			at := 0
			for _, row := range react.Rows {
				data, err := json.Marshal(row)
				if err != nil {
					t.Fatal(err)
				}
				var flat map[string]interface{}
				if err := json.Unmarshal(data, &flat); err != nil {
					t.Fatal(err)
				}
				lproject, named := flat["lproject"]
				if row.ObjectKey == "" {
					if named {
						t.Errorf("a row below a subject hands lproject %v, want none", lproject)
					}
					continue
				}
				want := c.want[at][1]
				at++
				if want == "" {
					if named {
						t.Errorf("the row of %s hands lproject %v, want none", row.ObjectKey, lproject)
					}
					continue
				}
				if lproject != want {
					t.Errorf("the row of %s hands lproject %v, want %q", row.ObjectKey, lproject, want)
				}
			}
		})
	}
}

// A feature is no object: its row carries no lproject, also where its
// requirements are of lprojects.
//
// @implements TC_84@1.1.1
func Test_TheRowOfAFeatureCarriesNoLProject(t *testing.T) {

	filterTrace := filterForTests(t)
	filterTrace.RProject = "P0521"
	filterTrace.LProject = "*"
	var out EdgedbTraceTable
	out.Header = filterTrace.Header

	requirement := requirementOf("connector/jira", "SWE.3")
	requirement.MFeature = "feature-1"
	ProcessRequirements(false, &out, []*EdgedbRequirement{requirement}, filterTrace, "feature")

	rows := lprojectsOf(out)
	if len(rows) == 0 {
		t.Fatal("no row of the feature")
	}
	for _, row := range rows {
		if row[1] != "" {
			t.Errorf("the row of the feature %s carries the lproject %q, want none", row[0], row[1])
		}
	}
}
