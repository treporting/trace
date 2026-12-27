//go:build unit

package storage

import (
	"encoding/json"
	"strings"
	"testing"
)

// a title longer than 100 characters, as an extractor may write one from the
// file: the storage hands it as written and cuts nothing
var longTitle = "the reporter answers the trace of every release " + strings.Repeat("and every library ", 5)

// a requirement and its tests, each with the title the extractor wrote
func requirementWithTitles() *EdgedbRequirement {

	requirement := requirementWithTests()
	requirement.ObjectTitle = longTitle
	for _, test := range requirement.TestedBy {
		test.ObjectTitle = "title of " + test.ObjectKey
		for _, result := range test.ResultOf {
			result.ObjectTitle = "title of " + result.ObjectKey
		}
	}
	return requirement
}

// titlesOf are the titles of the rows the first column names, by their key.
func titlesOf(out EdgedbTraceTable) map[string]string {

	titles := map[string]string{}
	for _, row := range out.Rows {
		if row.Mode != "" {
			titles[row.Mode] = row.ObjectTitle
		}
	}
	return titles
}

// The row of each object the trace starts from carries its title unchanged,
// from a level of requirements and from the levels of tests, and the row
// handed to the viewer names it object_title.
//
// @implements TC_73@1.1.1
func Test_TheRowOfAnObjectCarriesItsTitle(t *testing.T) {

	filterTrace := filterForTests(t)

	cases := []struct {
		name  string
		mode  string
		level string
		want  map[string]string
	}{
		{name: "requirements", mode: "requirements",
			want: map[string]string{"SWE 3.1": longTitle}},
		{name: "test cases", mode: "testcases", level: "r7tc",
			want: map[string]string{"TC.1": "title of TC.1", "TC.2": "title of TC.2", "TC.3": "title of TC.3"}},
		{name: "test results", mode: "testcases", level: filterTrace.Header.KeyOf("SWE.4 TR MiL"),
			want: map[string]string{"TR.1": "title of TR.1", "TR.2": "title of TR.2"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {

			filterTrace := filterForTests(t)
			filterTrace.TestcaseLevel = c.level
			var out EdgedbTraceTable
			out.Header = headerOf(t, headerForTests)

			ProcessRequirements(false, &out, []*EdgedbRequirement{requirementWithTitles()}, filterTrace, c.mode)

			got := titlesOf(out)
			if len(got) != len(c.want) {
				t.Fatalf("%d rows, want %d: %v", len(got), len(c.want), got)
			}
			for key, want := range c.want {
				if got[key] != want {
					t.Errorf("the row of %s carries the title %q, want %q", key, got[key], want)
				}
			}

			//	and the row the viewer reads names it object_title
			react := WriteMaturityToObjectJson(&out, out.Header, ShapeSingleRequirements)
			for _, row := range react.Rows {
				data, err := json.Marshal(row)
				if err != nil {
					t.Fatal(err)
				}
				var flat map[string]interface{}
				if err := json.Unmarshal(data, &flat); err != nil {
					t.Fatal(err)
				}
				title, named := flat["object_title"]
				if row.ObjectKey == "" {
					//	a row below a subject names no object of its own
					if named {
						t.Errorf("a row below a subject hands object_title %v, want none", title)
					}
					continue
				}
				if title != c.want[row.ObjectKey] {
					t.Errorf("the row of %s hands object_title %v, want %q", row.ObjectKey, title, c.want[row.ObjectKey])
				}
			}
		})
	}
}

// A feature is no object: its row carries no title.
//
// @implements TC_73@1.1.1
func Test_TheRowOfAFeatureCarriesNoTitle(t *testing.T) {

	filterTrace := filterForTests(t)
	var out EdgedbTraceTable
	out.Header = headerOf(t, headerForTests)

	requirement := requirementWithTitles()
	requirement.MFeature = "feature-1"
	ProcessRequirements(false, &out, []*EdgedbRequirement{requirement}, filterTrace, "feature")

	for key, title := range titlesOf(out) {
		if title != "" {
			t.Errorf("the row of the feature %s carries the title %q, want none", key, title)
		}
	}
}

// The row of a function of the source code and the row of a hazard carry
// the title the extractor wrote, unchanged.
//
// @implements TC_90@1.1.1
func Test_TheRowOfAFunctionAndOfAHazardCarriesItsTitle(t *testing.T) {

	var code EdgedbTraceTable
	code.Header = headerOf(t, "SYS.1,SWE.2,SWE.3,SC")
	ProcessCode(false, &code, []*CodeInTrace{{Code: &EdgedbCode{ObjectKey: "SC 1", Level: "sc1",
		MStatus: ChangeNew, ObjectTitle: longTitle}}}, FilterTrace{Status: "Status", Header: code.Header})
	if got := titlesOf(code)["SC 1"]; got != longTitle {
		t.Errorf("the row of the function carries the title %q, want %q", got, longTitle)
	}

	hazards, requirements := hazardsWithMeasures()
	hazards[0].ObjectTitle = "title of HZ-1"
	below := map[string]*EdgedbRequirement{}
	for _, r := range requirements {
		below[RequirementIdentity(r)] = r
	}
	filterTrace := filterForTests(t)
	filterTrace.Header = headerOf(t, headerWithHazards)
	var out EdgedbTraceTable
	out.Header = filterTrace.Header
	ProcessHazards(false, &out, hazards, "h1", below, false, filterTrace)
	titles := titlesOf(out)
	if got := titles["HZ-1"]; got != "title of HZ-1" {
		t.Errorf("the row of HZ-1 carries the title %q, want title of HZ-1", got)
	}
	if got := titles["HZ-2"]; got != "" {
		t.Errorf("the row of HZ-2, written without a title, carries %q", got)
	}
}
