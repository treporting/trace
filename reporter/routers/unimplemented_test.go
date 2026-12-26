//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"slices"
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
			key, _ := row["object_key"].(string)
			byMode[key] = row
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
		if key != "id" && key != "object_key" && key != "lproject" && key != "output" && key != "sc1" {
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
			ObjectKey string `json:"object_key"`
		} `json:"rows"`
	}
	if err := json.Unmarshal([]byte(body), &table); err != nil {
		t.Fatal(err)
	}
	if len(table.Rows) < 2 {
		t.Fatalf("%d rows - the rest would pass on nothing", len(table.Rows))
	}
	for i := 1; i < len(table.Rows); i++ {
		if table.Rows[i-1].ObjectKey > table.Rows[i].ObjectKey {
			t.Fatalf("row %d %q stands before %q", i-1, table.Rows[i-1].ObjectKey, table.Rows[i].ObjectKey)
		}
	}
	if table.Rows[0].ObjectKey != "0/first.c@first" {
		t.Errorf("the first row is %q, want 0/first.c@first", table.Rows[0].ObjectKey)
	}
}

// The code tab at one code column has the functions of that column as its
// rows and no others: the object code of a function is no row of the source
// code, nor the other way round, though both stand under the same key. It
// stands in the row of its source code as a cell, beside it.
//
// @implements TC_4@1.4.1
func Test_GetRequirements_TheCodeTabHasTheRowsOfItsColumn(t *testing.T) {

	newSyntheticData(t)

	//	the generator makes no object code, so its head has no OC: put one
	//	after SC, as the import writes it
	var head []model.NamedColumn
	for _, organization := range model.SyntheticData.Organizations {
		for _, rproject := range organization.RProjects {
			if organization.Name == testOrganization && rproject.Name == testRProject {
				for _, column := range rproject.Header {
					head = append(head, column)
					if column.Key == "sc1" {
						head = append(head, model.NamedColumn{Key: "oc1", Name: "OC"})
					}
				}
			}
		}
	}
	setHeaderOfRProject(t, head)

	rows := func(level string) map[string]map[string]any {
		t.Helper()
		status, body := get(t, "/api/v1/maturity/requirements", GetRequirements, "format=json&level="+level+"&"+testFilterQuery)
		if status != http.StatusOK {
			t.Fatalf("%s: status %d: %s", level, status, body)
		}
		var table struct {
			Rows []map[string]any `json:"rows"`
		}
		if err := json.Unmarshal([]byte(body), &table); err != nil {
			t.Fatal(err)
		}
		byMode := map[string]map[string]any{}
		for _, row := range table.Rows {
			key, _ := row["object_key"].(string)
			byMode[key] = row
		}
		return byMode
	}

	source := rows("sc1")
	var built *model.EdgedbCode
	for _, code := range model.SyntheticData.Codes {
		if _, shown := source[code.ObjectKey]; shown && code.Level == "sc1" {
			built = code
			break
		}
	}
	if built == nil {
		t.Fatal("no function of the source code shown - the rest would pass on nothing")
	}

	//	the object code of a function the tree reaches, built from its source
	//	code and under its requirements as the read derives it - see
	//	ThroughSourceCode -, and of one it does not
	object := *built
	object.Level, object.MStatus = "oc1", model.ChangeUnchanged
	object.Implements, object.BuiltFrom, object.BuiltInto = nil, []*model.EdgedbCode{built}, nil
	built.BuiltInto = append(built.BuiltInto, &object)
	for _, requirement := range model.SyntheticData.Requirements {
		if slices.Contains(requirement.ImplementedBy, built) {
			requirement.ImplementedBy = append(requirement.ImplementedBy, &object)
		}
	}
	model.SyntheticData.Codes = append(model.SyntheticData.Codes, &object, &model.EdgedbCode{
		Organization: testOrganization, Project: testLProject, Release: testRelease, Library: testLibrary,
		ModuleID: "src/orphan.c", ObjectKey: "src/orphan.c@orphan", Level: "oc1", MStatus: model.ChangeNew,
	})

	if after := rows("sc1"); len(after) != len(source) {
		t.Errorf("sc1: %d rows, want the %d of the source code alone", len(after), len(source))
	} else {
		for mode, row := range after {
			want := ""
			if mode == built.ObjectKey {
				want = "unchanged=1"
			}
			if got, _ := row["oc1"].(string); got != want {
				t.Errorf("sc1: the object code cell of %s is %q, want %q", mode, got, want)
			}
		}
	}

	objects := rows("oc1")
	if len(objects) != 2 {
		t.Errorf("oc1: %d rows, want the 2 of the object code", len(objects))
	}
	for mode, want := range map[string]string{built.ObjectKey: "unchanged=1", "src/orphan.c@orphan": "new=1"} {
		if row, found := objects[mode]; !found || row["oc1"] != want {
			t.Errorf("oc1: the row of %s is %v, want oc1 %s", mode, row, want)
		}
	}
}
