//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	model "github.com/treporting/trace/storage"
)

//
// api tests for the maturity endpoint.
//
// GetMaturity derives the list of state attributes it asks the model for from
// the level, the function and the feature of the request, so the cases below
// walk through every one of those combinations.
//

// parameter validation
func Test_GetMaturity_ParameterValidation(t *testing.T) {

	newSyntheticData(t)

	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantBody   string
	}{
		{name: "missing format", query: "", wantStatus: http.StatusUnprocessableEntity, wantBody: "unknown on parameter=format"},
		{name: "unsupported format", query: "format=xml", wantStatus: http.StatusUnprocessableEntity, wantBody: "unknown on parameter=format"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			status, body := get(t, "/api/v1/maturity/features", GetMaturity, tt.query)

			if status != tt.wantStatus {
				t.Fatalf("GetMaturity() = status %d, want %d", status, tt.wantStatus)
			}
			if body != tt.wantBody {
				t.Errorf("GetMaturity() = body %q, want %q", body, tt.wantBody)
			}
		})
	}
}

// get maturity
//
//	the level is the key of the column the trace starts at - the viewer sends
//	the topmost requirement column of the view it shows, r1 for SYS and for
//	both, r4 for SWE - and the header of the table is always filled
func Test_GetMaturity_Levels(t *testing.T) {

	newSyntheticData(t)

	tests := []struct {
		name       string
		level      string
		wantStatus int
	}{
		{name: "the top of SYS", level: "r1", wantStatus: http.StatusOK},
		{name: "the top of SWE", level: "r4", wantStatus: http.StatusOK},
		//	a missing level is a bad request since 2026-10-08, not an answer
		//
		//	It used to come back as the roots of SYS.1 plus the orphans of
		//	every level - "everything that has nothing above it", which is a
		//	question of its own and not a level. A trace has to start
		//	somewhere, so the level is one of the keys the route cannot
		//	answer without.
		{name: "no level", level: "", wantStatus: http.StatusUnprocessableEntity},
		{
			// This was the known defect. "SWE" was mapped to level SWE.1 and
			// only requirements of level SYS.1 carry a feature, so with no
			// feature named ProcessRequirements opened no row and then
			// indexed the empty row list, which panicked and came back as a
			// 500 through the recover middleware. A requirement with no
			// feature now belongs to the row "EMPTY", so it answers.
			name: "level SWE.1 with no feature", level: "r5", wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			// the level must be escaped, a raw "+" would arrive as a blank
			query := "format=json&level=" + url.QueryEscape(tt.level) +
				"&" + testFilterQuery

			status, body := get(t, "/api/v1/maturity/features", GetMaturity, query)
			if status != tt.wantStatus {
				t.Fatalf("GetMaturity(level=%q) = status %d, want %d", tt.level, status, tt.wantStatus)
			}

			if tt.wantStatus != http.StatusOK {
				return
			}

			var table map[string]interface{}
			if err := json.Unmarshal([]byte(body), &table); err != nil {
				t.Fatalf("response is not an object: %v", err)
			}
			if _, ok := table["header"]; !ok {
				t.Errorf("response has no header: %s", body)
			}
		})
	}
}

// get maturity
//
//	without a function the state attributes are derived from the prefix of
//	the feature, with a function from the function itself
func Test_GetMaturity_StateSelection(t *testing.T) {

	newSyntheticData(t)

	tests := []struct {
		name     string
		function string
		feature  string
	}{
		{name: "no function, feature EA", feature: "EA feature"},
		{name: "no function, feature TA", feature: "TA feature"},
		{name: "no function, feature aLDW", feature: "aLDW feature"},
		{name: "no function, other feature", feature: "feature-1.1"},
		{name: "no function, no feature", feature: ""},
		{name: "function EA", function: "EA"},
		{name: "function TA", function: "TA"},
		{name: "function aLDW", function: "aLDW"},
		{name: "other function", function: "function-1"},
		{name: "function and feature", function: "EA", feature: "EA feature"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			query := "format=json&level=r1" +
				"&function=" + url.QueryEscape(tt.function) +
				"&feature=" + url.QueryEscape(tt.feature) +
				"&" + testFilterQuery

			status, _ := get(t, "/api/v1/maturity/features", GetMaturity, query)
			if status != http.StatusOK {
				t.Errorf("GetMaturity(function=%q, feature=%q) = status %d, want %d",
					tt.function, tt.feature, status, http.StatusOK)
			}
		})
	}
}

// get maturity as csv
func Test_GetMaturity_Csv(t *testing.T) {

	newSyntheticData(t)

	query := "format=csv&level=r1&" + testFilterQuery

	status, body := get(t, "/api/v1/maturity/features", GetMaturity, query)
	if status != http.StatusOK {
		t.Fatalf("GetMaturity(csv) = status %d, want %d", status, http.StatusOK)
	}

	lines := strings.Split(body, "\n")
	if !strings.HasPrefix(lines[0], "id;object_key;feature;row;method;") {
		t.Errorf("first line = %q, want it to start with %q", lines[0], "id;object_key;feature;row;method;")
	}
}

// get maturity
//
//	a release that cannot be cloned is logged, the answer stays valid
func Test_GetMaturity_CloneError(t *testing.T) {

	newCyclicSyntheticData(t)

	query := "format=json&level=r1&" + testFilterQuery

	status, _ := get(t, "/api/v1/maturity/features", GetMaturity, query)
	if status != http.StatusOK {
		t.Fatalf("GetMaturity() = status %d, want %d", status, http.StatusOK)
	}
}

// the csv of a trace table: id, mode and method, a column per entry of the
// header by its name, and the summary last
//
//	maturityAsCsv until 2026-12-09, which wrote the table from a csv form of
//	its own, headed the first column "feature" and left the summary out.
func Test_tableCsv(t *testing.T) {

	columns := []model.EdgedbHeader{{Key: "r1", Name: "SYS.1"}, {Key: "r2", Name: "SYS.2"}}

	tests := []struct {
		name  string
		table model.ReactTraceTable
		want  string
	}{
		{
			name: "an empty table is the heading only",
			want: "id;object_key;feature;row;method",
		},
		{
			name: "rows by the key of each column, the summary last",
			table: model.ReactTraceTable{
				Header: []string{"SYS.1", "SYS.2"},
				Rows: []model.ReactTraceRow{
					{ID: 1, ObjectKey: "R1F1:1", Method: "test,inspection",
						Cells: map[string]string{"r1": "approved=1", "r2": "draft=1, review=2"}},
				},
				Summary: &model.ReactTraceRow{Row: 1, Cells: map[string]string{"r1": "approved=1"}},
			},
			want: "id;object_key;feature;row;method;SYS.1;SYS.2\n" +
				"1;R1F1:1;;;test,inspection;approved=1;draft=1, review=2\n" +
				";;;1;;approved=1;",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tableCsv(tt.table, columns)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("tableCsv() = %q, want %q", got, tt.want)
			}
		})
	}
}

//
// api tests for the feature and the priority on the two tabs that now carry
// both selects: requirements and testcases.
//
// The table of the testcases tab is /maturity/requirements with a TC level,
// and the chart of both is /maturity/states. Before this, the chart read
// neither key and the table filtered the feature on the requirement that opens
// the row - which is a SWE.3 for a SWE.4 TC, and SWE.3 carries no feature at
// all.
//

// a feature and a priority that the generated data actually has at this level
//
//	Read out of the model rather than written down: the names come from the
//	generator, and a test that hard-codes one passes or fails for the wrong
//	reason the day the generator is handed different ones.
func firstTestcaseOn(t *testing.T, level string) *model.EdgedbTest {
	t.Helper()

	seen := map[*model.EdgedbRequirement]bool{}
	var search func(r *model.EdgedbRequirement) *model.EdgedbTest
	search = func(r *model.EdgedbRequirement) *model.EdgedbTest {
		if r == nil || seen[r] {
			return nil
		}
		seen[r] = true
		for _, tc := range r.TestedBy {
			if tc != nil && model.SyntheticHead().KeyOf(tc.Level) == model.SyntheticHead().KeyOf(level) &&
				tc.MFeature != "" && tc.MPriority != "" {
				return tc
			}
		}
		for _, k := range r.ParentOf {
			if found := search(k); found != nil {
				return found
			}
		}
		return nil
	}

	for _, org := range model.SyntheticData.Organizations {
		for _, rp := range org.RProjects {
			for i := range rp.Releases {
				for _, r := range rp.Releases[i].Requirements {
					if found := search(r); found != nil {
						return found
					}
				}
			}
		}
	}

	t.Fatalf("no %s with a feature and a priority in the generated data", level)
	return nil
}

// the testcases tab narrows on the feature of the testcase
//
//	SWE.4 TC hangs from SWE.3, which carries no feature, so this can only work
//	by asking the testcase itself.
func Test_TestcaseLevelNarrowsOnFeature(t *testing.T) {

	newSyntheticData(t)

	tc := firstTestcaseOn(t, "SWE.4 TC")

	//	one feature, as the gui sends it: a testcase below a shared
	//	requirement carries the features of every parent, one to a line,
	//	and the list as a whole is no feature a filter can match
	feature := model.ListOf(tc.MFeature)[0]

	base := "format=json&level=" + "r7tc" +
		"&" + testFilterQuery

	status, body := get(t, "/api/v1/maturity/requirements", GetRequirements, base)
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, body)
	}
	without := len(rowsOf(t, body))
	if without == 0 {
		t.Fatal("no row without a feature; the rest of this test would pass on nothing")
	}

	status, body = get(t, "/api/v1/maturity/requirements", GetRequirements,
		base+"&feature="+url.QueryEscape(feature))
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, body)
	}
	with := len(rowsOf(t, body))

	if with == 0 {
		t.Errorf("feature=%q selects no row at all, out of %d", feature, without)
	}
	if with > without {
		t.Errorf("feature=%q selects %d rows, more than the %d without it",
			feature, with, without)
	}
}

// the chart reads the feature and the priority, and narrows by them
//
//	It read neither, so the picture stood for the whole level while the table
//	beside it showed one feature. A key the gui sets and the reporter does not
//	read is a filter nothing acts on.
//
// @implements TC_39@1.1.1, TC_40@1.1.1
func Test_StatesNarrowOnFeatureAndPriority(t *testing.T) {

	newSyntheticData(t)

	tc := firstTestcaseOn(t, "SWE.4 TC")

	//	one feature, as the gui sends it: a testcase below a shared
	//	requirement carries the features of every parent, one to a line,
	//	and the list as a whole is no feature a filter can match
	feature := model.ListOf(tc.MFeature)[0]

	base := "format=json&level=" + "r7tc" +
		"&organization=" + testOrganization +
		"&rproject=" + testRProject +
		"&lproject=" + testLProject

	totalOf := func(query string) int {
		t.Helper()

		status, body := get(t, "/api/v1/maturity/states", GetStates, query)
		if status != http.StatusOK {
			t.Fatalf("status %d: %s", status, body)
		}
		var answer []struct {
			Total int `json:"total"`
		}
		if err := json.Unmarshal([]byte(body), &answer); err != nil {
			t.Fatalf("no states in the answer: %v", err)
		}
		sum := 0
		for _, e := range answer {
			sum += e.Total
		}
		return sum
	}

	without := totalOf(base)
	if without == 0 {
		t.Fatal("nothing counted without a filter; the rest of this test would pass on nothing")
	}

	//	"*" is every priority, so it has to count the same as no priority
	if all := totalOf(base + "&priority=*"); all != without {
		t.Errorf("priority=* counts %d, want the %d of no priority", all, without)
	}

	withFeature := totalOf(base + "&feature=" + url.QueryEscape(feature))
	if withFeature == 0 {
		t.Errorf("feature=%q counts nothing, out of %d", feature, without)
	}
	if withFeature > without {
		t.Errorf("feature=%q counts %d, more than the %d without it",
			feature, withFeature, without)
	}

	//	the three priorities together cannot be more than everything, and the
	//	one this testcase carries has to be in there
	withPriority := totalOf(base + "&priority=" + url.QueryEscape(tc.MPriority))
	if withPriority == 0 {
		t.Errorf("priority=%q counts nothing, out of %d", tc.MPriority, without)
	}
	if withPriority > without {
		t.Errorf("priority=%q counts %d, more than the %d without it",
			tc.MPriority, withPriority, without)
	}
}

// a key no column has is refused before anything is read
//
//	It read all three tables and threw every row away until 2026-10-15, so a
//	name sent where a key belongs answered 200 with an empty chart - which
//	reads as a project without data. The names are the case the guard is for:
//	a client that was not moved to keys.
//
// @implements TC_120@3.1.1
func Test_StatesRefuseAKeyNoColumnHas(t *testing.T) {

	newSyntheticData(t)

	for _, level := range []string{"SYS.1", "SWE.4 TC", "SYS", "r9", "*"} {
		query := "format=json&level=" + url.QueryEscape(level) +
			"&organization=" + testOrganization +
			"&rproject=" + testRProject +
			"&lproject=" + testLProject

		status, body := get(t, "/api/v1/maturity/states", GetStates, query)
		if status != http.StatusUnprocessableEntity {
			t.Errorf("GetStates(level=%q) = status %d, want %d", level, status, http.StatusUnprocessableEntity)
			continue
		}
		if body != "unknown on parameter=level" {
			t.Errorf("GetStates(level=%q) = %q, want the key named", level, body)
		}
	}
}
