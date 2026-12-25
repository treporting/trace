//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

//
// api tests for the requirements endpoint of the maturity group.
//
// The handler collects the requirements of the selected level, removes
// duplicates by function and object id and hands the result to the trace
// processing of the central model.
//

// parameter validation
func Test_GetRequirements_ParameterValidation(t *testing.T) {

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

			status, body := get(t, "/api/v1/maturity/requirements", GetRequirements, tt.query)

			if status != tt.wantStatus {
				t.Fatalf("GetRequirements() = status %d, want %d", status, tt.wantStatus)
			}
			if body != tt.wantBody {
				t.Errorf("GetRequirements() = body %q, want %q", body, tt.wantBody)
			}
		})
	}
}

// get requirements
func Test_GetRequirements_Levels(t *testing.T) {

	newSyntheticData(t)

	tests := []struct {
		name  string
		level string
	}{
		//	keys, since 2026-10-15 - SYS, SWE and SYS+SWE are views of the
		//	viewer and were turned into SYS.1 and SWE.1 here by name until then
		{name: "the top requirement column", level: "r1"},
		{name: "a requirement column further down", level: "r5"},
		{name: "a testcase column", level: "r7tc"},
	}

	//	a missing level is a bad request since 2026-10-08, not an answer
	//
	//	It used to come back as the roots of SYS.1 plus the orphans of every
	//	level - "everything that has nothing above it", which is a question of
	//	its own and not a level. A trace has to start somewhere, so the level is
	//	one of the keys this route cannot answer without.
	t.Run("no level", func(t *testing.T) {

		query := "format=json&level=&" + testFilterQuery

		status, body := get(t, "/api/v1/maturity/requirements", GetRequirements, query)
		if status != http.StatusUnprocessableEntity {
			t.Fatalf("GetRequirements(level=\"\") = status %d, want %d",
				status, http.StatusUnprocessableEntity)
		}
		if body != "unknown on parameter=level or key" {
			t.Errorf("answered %q, want the key named", body)
		}
	})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			// the level must be escaped, a raw "+" would arrive as a blank
			query := "format=json&level=" + url.QueryEscape(tt.level) +
				"&" + testFilterQuery

			status, body := get(t, "/api/v1/maturity/requirements", GetRequirements, query)
			if status != http.StatusOK {
				t.Fatalf("GetRequirements(level=%q) = status %d, want %d", tt.level, status, http.StatusOK)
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

// get requirements
//
//	the state attributes are derived from the prefix of the feature
func Test_GetRequirements_StateSelection(t *testing.T) {

	newSyntheticData(t)

	tests := []struct {
		name    string
		feature string
	}{
		{name: "feature EA", feature: "EA feature"},
		{name: "feature TA", feature: "TA feature"},
		{name: "feature aLDW", feature: "aLDW feature"},
		{name: "other feature", feature: "feature-1.1"},
		{name: "no feature", feature: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			query := "format=json&level=r1" +
				"&feature=" + url.QueryEscape(tt.feature) + "&" + testFilterQuery

			status, _ := get(t, "/api/v1/maturity/requirements", GetRequirements, query)
			if status != http.StatusOK {
				t.Errorf("GetRequirements(feature=%q) = status %d, want %d", tt.feature, status, http.StatusOK)
			}
		})
	}
}

// get requirements as csv
func Test_GetRequirements_Csv(t *testing.T) {

	newSyntheticData(t)

	query := "format=csv&level=r1&" + testFilterQuery

	status, body := get(t, "/api/v1/maturity/requirements", GetRequirements, query)
	if status != http.StatusOK {
		t.Fatalf("GetRequirements(csv) = status %d, want %d", status, http.StatusOK)
	}
	if !strings.HasPrefix(body, "id;object_key;feature;row;method;") {
		t.Errorf("body = %q, want it to start with %q", body, "id;object_key;feature;row;method;")
	}
}

// get requirements
//
//	a release that cannot be cloned is logged, the answer stays valid
func Test_GetRequirements_CloneError(t *testing.T) {

	newCyclicSyntheticData(t)

	query := "format=json&level=r1&" + testFilterQuery

	status, _ := get(t, "/api/v1/maturity/requirements", GetRequirements, query)
	if status != http.StatusOK {
		t.Fatalf("GetRequirements() = status %d, want %d", status, http.StatusOK)
	}
}
