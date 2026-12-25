//go:build unit

package routers

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// sheet is a csv read back: its heading and a map per row.
func sheet(t *testing.T, body string) ([]string, []map[string]string) {
	t.Helper()

	r := csv.NewReader(strings.NewReader(body))
	r.Comma = ';'
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("the csv does not read: %v", err)
	}
	if len(records) == 0 {
		return nil, nil
	}
	heading := records[0]
	var rows []map[string]string
	for i, record := range records[1:] {
		if len(record) != len(heading) {
			t.Fatalf("row %d has %d fields, the heading %d", i+1, len(record), len(heading))
		}
		row := map[string]string{}
		for j, value := range record {
			row[heading[j]] = value
		}
		rows = append(rows, row)
	}
	return heading, rows
}

// cellWant is how a json value stands in its cell: a text or a number as
// written, a list of names a name per line, anything deeper as its json.
func cellWant(v any) string {
	switch value := v.(type) {
	case nil:
		return ""
	case string:
		return value
	case json.Number:
		return value.String()
	case bool:
		return fmt.Sprint(value)
	case []any:
		names := []string{}
		for _, item := range value {
			switch item.(type) {
			case map[string]any, []any:
				raw, _ := json.Marshal(value)
				return string(raw)
			}
			names = append(names, cellWant(item))
		}
		return strings.Join(names, "\n")
	}
	raw, _ := json.Marshal(v)
	return string(raw)
}

// csvHoldsTheJson says that the csv of an answer holds what its json holds:
// as many rows as objects, a column per field, and in each cell the field's
// value. A tree is read one row per object, as the csv lays it out.
func csvHoldsTheJson(t *testing.T, asJSON, asCsv string) {
	t.Helper()

	d := json.NewDecoder(strings.NewReader(asJSON))
	d.UseNumber()
	var root any
	if err := d.Decode(&root); err != nil {
		t.Fatalf("the json does not read: %v", err)
	}

	var objects []map[string]any
	switch value := root.(type) {
	case []any:
		for _, item := range value {
			object, ok := item.(map[string]any)
			if !ok {
				//	a list of names: one per line, in the same order
				var names []string
				for _, name := range value {
					names = append(names, cellWant(name))
				}
				if got := strings.Join(names, "\n"); got != asCsv {
					t.Errorf("the csv is %q, the json names %q", asCsv, got)
				}
				return
			}
			objects = append(objects, object)
		}
	case map[string]any:
		var walk func(node map[string]any)
		walk = func(node map[string]any) {
			children, _ := node["parentOf"].([]any)
			flat := map[string]any{}
			for key, v := range node {
				if key != "parentOf" {
					flat[key] = v
				}
			}
			objects = append(objects, flat)
			for _, child := range children {
				if o, ok := child.(map[string]any); ok {
					walk(o)
				}
			}
		}
		walk(value)
	}

	_, rows := sheet(t, asCsv)
	if len(rows) != len(objects) {
		t.Fatalf("the csv has %d rows, the json %d objects", len(rows), len(objects))
	}
	for i, object := range objects {
		keys := make([]string, 0, len(object))
		for key := range object {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			cell, there := rows[i][key]
			if !there {
				t.Fatalf("row %d: no column %s", i+1, key)
			}
			if want := cellWant(object[key]); cell != want {
				t.Fatalf("row %d, %s: the csv says %q, the json %q", i+1, key, cell, want)
			}
		}
	}
}

// csvHoldsTheTable says the same of a trace table: a row per row of the json
// and the summary last, each with its mode, its method and the values of its
// cells.
func csvHoldsTheTable(t *testing.T, asJSON, asCsv string) {
	t.Helper()

	var table struct {
		Header  []string         `json:"header"`
		Rows    []map[string]any `json:"rows"`
		Summary map[string]any   `json:"summary"`
	}
	if err := json.Unmarshal([]byte(asJSON), &table); err != nil {
		t.Fatalf("the json does not read: %v", err)
	}
	heading, rows := sheet(t, asCsv)
	if want := append([]string{"id", "object_key", "feature", "row", "method"}, table.Header...); strings.Join(heading, ";") != strings.Join(want, ";") {
		t.Fatalf("the heading is %v, want %v", heading, want)
	}
	all := table.Rows
	if table.Summary != nil {
		all = append(all, table.Summary)
	}
	if len(rows) != len(all) {
		t.Fatalf("the csv has %d rows, the json %d with its summary", len(rows), len(all))
	}
	for i, row := range all {
		var want, got []string
		for key, v := range row {
			switch key {
			case "id", "row":
				if fmt.Sprint(v) != rows[i][key] {
					t.Fatalf("row %d: %s %q, the json %v", i+1, key, rows[i][key], v)
				}
			case "object_key", "feature", "method":
				if v != rows[i][key] {
					t.Fatalf("row %d: %s %q, the json %v", i+1, key, rows[i][key], v)
				}
			default:
				want = append(want, fmt.Sprint(v))
			}
		}
		for _, name := range table.Header {
			if cell := rows[i][name]; cell != "" {
				got = append(got, cell)
			}
		}
		sort.Strings(want)
		sort.Strings(got)
		if strings.Join(want, "|") != strings.Join(got, "|") {
			t.Fatalf("row %d: the csv holds %v, the json %v", i+1, got, want)
		}
	}
}

// Every route that answers csv answers the same content as its json: each
// table, each list and the tree, the summary of a trace table included.
//
//	Each route wrote a csv of its own until 2026-12-09 and each had dropped
//	something of its json - the levels of a system, the states of a
//	component, the summary row, the spec of a clause - and the two state
//	charts answered no csv at all.
//
// @implements TC_131@2.1.1
func Test_TheCsvHoldsWhatTheJsonHolds(t *testing.T) {

	newSyntheticData(t)

	scope := "organization=" + testOrganization + "&rproject=" + testRProject
	routes := []struct {
		route   string
		handler fiber.Handler
		query   string
		table   bool
	}{
		{"/api/v1/configuration/artefacts", GetArtefacts, scope + "&lproject=*", false},
		{"/api/v1/configuration/projects", GetProjects, scope, false},
		{"/api/v1/configuration/baselines", GetBaselines, scope, false},
		{"/api/v1/configuration/functions", GetFunctions, testFilterQuery, false},
		{"/api/v1/configuration/safety", GetSafety, testFilterQuery, false},
		{"/api/v1/configuration/components", GetComponentList, testFilterQuery, false},
		{"/api/v1/configuration/features", GetFeatures, testFilterQuery, false},
		{"/api/v1/configuration/priorities", GetPriorities, testFilterQuery, false},
		{"/api/v1/configuration/systems", GetSystems, "organization=" + testOrganization, false},
		{"/api/v1/requirements/features", GetRequirementsForFeature, testFilterQuery + "&feature=feature-1.1", false},
		{"/api/v1/maturity/states", GetStates, testFilterQuery + "&level=r7tc", false},
		{"/api/v1/maturity/components", GetComponentStates, scope + "&release=*&lproject=*&library=*&kind=TR", false},
		{"/api/v1/maturity/compliance", GetCompliance, testFilterQuery, false},
		{"/api/v1/maturity/compliance/states", GetComplianceStates, scope + "&lproject=*&library=*", false},
		{"/api/v1/maturity/features", GetMaturity, testFilterQuery + "&level=r1", true},
		{"/api/v1/maturity/requirements", GetRequirements, testFilterQuery + "&level=r1", true},
		{"/api/v1/maturity/requirements", GetRequirements, testFilterQuery + "&level=r5tc", true},
		{"/api/v1/maturity/requirements", GetRequirements, testFilterQuery + "&level=h1", true},
		{"/api/v1/maturity/requirements", GetRequirements, testFilterQuery + "&level=sc1", true},
	}

	for _, r := range routes {
		t.Run(r.route+"?"+r.query, func(t *testing.T) {

			status, asJSON := get(t, r.route, r.handler, "format=json&"+r.query)
			if status != http.StatusOK {
				t.Fatalf("json: status %d - %s", status, asJSON)
			}
			status, asCsv := get(t, r.route, r.handler, "format=csv&"+r.query)
			if status != http.StatusOK {
				t.Fatalf("csv: status %d - %s", status, asCsv)
			}
			if len(asJSON) < 10 {
				t.Fatalf("the json is %q, so the comparison says nothing", asJSON)
			}
			if r.table {
				csvHoldsTheTable(t, asJSON, asCsv)
			} else {
				csvHoldsTheJson(t, asJSON, asCsv)
			}
		})
	}
}
