package routers

import (
	"encoding/json"
	"net/http"
	"testing"

	model "github.com/treporting/trace/storage"
)

// A function of the library that implements no requirement is a row of the
// code tab too, with nothing above it: the user's call of 2026-11-18.
func Test_GetRequirements_TheCodeTabShowsWhatImplementsNothing(t *testing.T) {

	newSyntheticData(t)

	rows := func() map[string]map[string]any {
		t.Helper()
		status, body := get(t, "/api/v1/maturity/requirements", GetRequirements, "format=json&level=sc1&"+testFilterQuery)
		if status != http.StatusOK {
			t.Fatalf("status %d: %s", status, body)
		}
		var table struct {
			Rows []map[string]any `json:"rows"`
		}
		if err := json.Unmarshal([]byte(body), &table); err != nil {
			t.Fatal(err)
		}
		byMode := map[string]map[string]any{}
		for _, row := range table.Rows {
			mode, _ := row["mode"].(string)
			byMode[mode] = row
		}
		return byMode
	}

	before := rows()
	if len(before) == 0 {
		t.Fatal("no function at all - the rest would pass on nothing")
	}
	model.SyntheticData.Codes = append(model.SyntheticData.Codes, &model.EdgedbCode{
		Organization: testOrganization, Project: testLProject, Release: testRelease, Library: testLibrary,
		ModuleID: "src/orphan.c", ObjectKey: "src/orphan.c@orphan", Level: "sc1", MStatus: model.ChangeNew,
	})
	after := rows()

	if len(after) != len(before)+1 {
		t.Errorf("%d rows, want %d: the one that implements nothing added", len(after), len(before)+1)
	}
	row, found := after["src/orphan.c@orphan"]
	if !found {
		t.Fatal("no row for the function that implements nothing")
	}
	if row["sc1"] != "new=1" {
		t.Errorf("its cell is %v, want new=1", row["sc1"])
	}
	for key := range row {
		if key != "id" && key != "mode" && key != "sc1" {
			t.Errorf("it has %s = %v, want nothing above it", key, row[key])
		}
	}
}

// The rows of the code tab stand in the order of their names, file@function,
// so a function stands beside the others of its file: the user's call of
// 2026-11-18.
//
// @implements TC_97@1.3.1
func Test_GetRequirements_TheCodeTabIsSortedByName(t *testing.T) {

	newSyntheticData(t)
	model.SyntheticData.Codes = append(model.SyntheticData.Codes, &model.EdgedbCode{
		Organization: testOrganization, Project: testLProject, Release: testRelease, Library: testLibrary,
		ModuleID: "0/first.c", ObjectKey: "0/first.c@first", Level: "sc1", MStatus: model.ChangeNew,
	})
	status, body := get(t, "/api/v1/maturity/requirements", GetRequirements, "format=json&level=sc1&"+testFilterQuery)
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, body)
	}
	var table struct {
		Rows []struct {
			Mode string `json:"mode"`
		} `json:"rows"`
	}
	if err := json.Unmarshal([]byte(body), &table); err != nil {
		t.Fatal(err)
	}
	if len(table.Rows) < 2 {
		t.Fatalf("%d rows - the rest would pass on nothing", len(table.Rows))
	}
	for i := 1; i < len(table.Rows); i++ {
		if table.Rows[i-1].Mode > table.Rows[i].Mode {
			t.Fatalf("row %d %q stands before %q", i-1, table.Rows[i-1].Mode, table.Rows[i].Mode)
		}
	}
	if table.Rows[0].Mode != "0/first.c@first" {
		t.Errorf("the first row is %q, want 0/first.c@first", table.Rows[0].Mode)
	}
}
