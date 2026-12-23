//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	model "github.com/treporting/trace/storage"

	"github.com/gofiber/fiber/v2"
)

//
// api tests for the requirements-per-feature endpoint.
//

// parameter validation shared by both endpoints
func Test_Features_ParameterValidation(t *testing.T) {

	newSyntheticData(t)

	handlers := []struct {
		name    string
		route   string
		handler fiber.Handler
	}{
		{name: "GetRequirementsForFeature", route: "/api/v1/requirements/features", handler: GetRequirementsForFeature},
	}

	cases := []struct {
		name       string
		query      string
		wantStatus int
		wantBody   string
	}{
		{name: "missing format", query: "", wantStatus: http.StatusUnprocessableEntity, wantBody: "unknown on parameter=format"},
		{name: "unsupported format", query: "format=xml", wantStatus: http.StatusUnprocessableEntity, wantBody: "unknown on parameter=format"},
	}

	for _, h := range handlers {
		for _, tc := range cases {
			t.Run(h.name+"/"+tc.name, func(t *testing.T) {

				status, body := get(t, h.route, h.handler, tc.query)

				if status != tc.wantStatus {
					t.Fatalf("%s = status %d, want %d", h.name, status, tc.wantStatus)
				}
				if body != tc.wantBody {
					t.Errorf("%s = body %q, want %q", h.name, body, tc.wantBody)
				}
			})
		}
	}
}

// get requirements for a feature
func Test_GetRequirementsForFeature(t *testing.T) {

	newSyntheticData(t)

	tests := []struct {
		name        string
		query       string
		wantFeature string
		wantEmpty   bool
		//	every requirement that came back carries no feature of its own
		wantFeatureless bool
	}{
		{
			name:        "known feature",
			query:       "format=json&feature=feature-1.1&" + testFilterQuery,
			wantFeature: "feature-1.1",
			wantEmpty:   false,
		},
		{
			//	empty again since 2026-10-10: a name means that name
			//
			//	Between 2026-10-08 and then, an object carrying no feature was
			//	kept whatever was asked for, so a typo answered with the
			//	requirements written without a link upwards - and a real
			//	feature answered with its own rows plus those. EMPTY is the
			//	entry that asks for them, which is the case below.
			name:        "unknown feature answers with nothing",
			query:       "format=json&feature=no-such-feature&" + testFilterQuery,
			wantFeature: "no-such-feature",
			wantEmpty:   true,
		},
		{
			//	and where the ones that carry none went
			name:            "EMPTY answers with the ones that carry none",
			query:           "format=json&feature=" + model.EntryEmpty + "&" + testFilterQuery,
			wantFeature:     model.EntryEmpty,
			wantEmpty:       false,
			wantFeatureless: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			status, body := get(t, "/api/v1/requirements/features", GetRequirementsForFeature, tt.query)
			if status != http.StatusOK {
				t.Fatalf("GetRequirementsForFeature() = status %d, want %d", status, http.StatusOK)
			}

			var requirement model.EdgedbRequirement
			if err := json.Unmarshal([]byte(body), &requirement); err != nil {
				t.Fatalf("response is not a requirement: %v", err)
			}
			if requirement.Feature != tt.wantFeature {
				t.Errorf("feature = %q, want %q", requirement.Feature, tt.wantFeature)
			}
			if requirement.Level != "feature" {
				t.Errorf("level = %q, want %q", requirement.Level, "feature")
			}
			if tt.wantEmpty && len(requirement.ParentOf) != 0 {
				t.Errorf("ParentOf = %d requirements, want 0", len(requirement.ParentOf))
			}
			if !tt.wantEmpty && len(requirement.ParentOf) == 0 {
				t.Error("ParentOf = 0 requirements, want at least one")
			}
			if tt.wantFeatureless {
				for _, child := range requirement.ParentOf {
					if child.Feature != "" {
						t.Errorf("%s carries feature %q - a name that exists nowhere "+
							"may only answer with the ones that carry none",
							child.ObjectKey, child.Feature)
						break
					}
				}
			}
		})
	}
}

// get requirements for a feature as csv
func Test_GetRequirementsForFeature_Csv(t *testing.T) {

	newSyntheticData(t)

	tests := []struct {
		name      string
		direction string
		wantLines int
	}{
		{name: "direction down writes the tree", direction: "down", wantLines: 2},
		{name: "another direction writes the header only", direction: "up", wantLines: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			query := "format=csv&direction=" + tt.direction +
				"&feature=feature-1.1&level=r1&" + testFilterQuery

			status, body := get(t, "/api/v1/requirements/features", GetRequirementsForFeature, query)
			if status != http.StatusOK {
				t.Fatalf("GetRequirementsForFeature(csv) = status %d, want %d", status, http.StatusOK)
			}

			//	the tree's json, a row per object, since 2026-12-09
			_, asJSON := get(t, "/api/v1/requirements/features", GetRequirementsForFeature,
				strings.Replace(query, "format=csv", "format=json", 1))
			csvHoldsTheJson(t, asJSON, body)
			lines := strings.Split(body, "\n")
			if len(lines) < tt.wantLines {
				t.Errorf("got %d lines, want at least %d", len(lines), tt.wantLines)
			}
		})
	}
}

// get requirements for a feature
//
//	a release that cannot be cloned is logged, the answer stays valid
func Test_GetRequirementsForFeature_CloneError(t *testing.T) {

	newCyclicSyntheticData(t)

	query := "format=json&feature=feature-1.1&" + testFilterQuery

	status, body := get(t, "/api/v1/requirements/features", GetRequirementsForFeature, query)
	if status != http.StatusOK {
		t.Fatalf("GetRequirementsForFeature() = status %d, want %d", status, http.StatusOK)
	}

	var requirement model.EdgedbRequirement
	if err := json.Unmarshal([]byte(body), &requirement); err != nil {
		t.Fatalf("response is not a requirement: %v", err)
	}
	if len(requirement.ParentOf) != 0 {
		t.Errorf("ParentOf = %d requirements, want 0 after the error", len(requirement.ParentOf))
	}
}

// the tree and the table answer the same filter the same way
//
//	Reported on 2026-10-10 from the band: function-1 with feature-2.1 gave an
//	empty table and a drawn tree, out of the same two selects. The function was
//	held against the requirements in ProcessRequirements alone, which is the
//	table's way through the model and not the tree's - /requirements/features
//	reads GetRequirements and nothing else, so it answered the tree of the
//	feature whatever function was asked.
//
//	Measured over these combinations before the fix: ten of them had one view
//	empty and the other not.
//
//	Emptiness and not the counts: the two answer different shapes - the table
//	is rows per feature or per requirement, the tree is one root with its
//	children - so there is no number they could share. What they cannot
//	disagree about is whether the filter selects anything at all.
func Test_TheTreeAndTheTableAgreeOnEmptiness(t *testing.T) {

	newSyntheticData(t)

	for _, function := range []string{"*", "function-1", "function-2", model.EntryEmpty} {
		for _, feature := range []string{"*", "feature-1.1", "feature-2.1", model.EntryEmpty} {
			name := "function=" + function + " feature=" + feature
			t.Run(name, func(t *testing.T) {

				query := "format=json&level=r1" +
					"&function=" + url.QueryEscape(function) +
					"&feature=" + url.QueryEscape(feature) +
					"&" + testFilterQuery

				status, body := get(t, "/api/v1/maturity/features", GetMaturity, query)
				if status != http.StatusOK {
					t.Fatalf("GetMaturity() = status %d, want %d", status, http.StatusOK)
				}
				var table struct {
					Rows []map[string]any `json:"rows"`
				}
				if err := json.Unmarshal([]byte(body), &table); err != nil {
					t.Fatalf("the table is not json: %v", err)
				}

				status, body = get(t, "/api/v1/requirements/features", GetRequirementsForFeature, query)
				if status != http.StatusOK {
					t.Fatalf("GetRequirementsForFeature() = status %d, want %d", status, http.StatusOK)
				}
				var tree model.EdgedbRequirement
				if err := json.Unmarshal([]byte(body), &tree); err != nil {
					t.Fatalf("the tree is not a requirement: %v", err)
				}

				if (len(table.Rows) == 0) != (len(tree.ParentOf) == 0) {
					t.Errorf("the table has %d rows and the tree %d children - "+
						"one of them says this filter selects nothing and the other does not",
						len(table.Rows), len(tree.ParentOf))
				}
			})
		}
	}
}

// direction is not a key any more, and the csv carries rows whatever is sent
//
//	It was a required key of this route that the json path never read: down, up
//	and a misspelling all answered the same downward tree. The only live branch
//	on it was in the csv path, where "up" answered the header line and nothing
//	else with status 200 - an empty answer that looks like an answer.
//
//	Two halves, because the two paths failed differently. The json half holds
//	that nothing changed for it: it answered downwards and still does. The csv
//	half holds what did change: "up" used to be 54 bytes of header and is the
//	table now.
//
//	The handler alone: through the router the key is refused before it is
//	reached, since 2026-12-09 - see RefuseAnUnknownKey.
func Test_GetRequirementsForFeature_DirectionIsNotAKey(t *testing.T) {

	newSyntheticData(t)

	query := "feature=feature-1.1&" + testFilterQuery

	t.Run("json answers the same whatever is sent", func(t *testing.T) {

		status, want := get(t, "/api/v1/requirements/features", GetRequirementsForFeature,
			"format=json&"+query)
		if status != http.StatusOK {
			t.Fatalf("GetRequirementsForFeature() = status %d, want %d - %s",
				status, http.StatusOK, want)
		}
		if len(want) < 1000 {
			t.Fatalf("the tree is %d bytes, so the comparison below says nothing", len(want))
		}

		for _, direction := range []string{"down", "up", "does-not-exist"} {
			status, body := get(t, "/api/v1/requirements/features", GetRequirementsForFeature,
				"format=json&direction="+direction+"&"+query)
			if status != http.StatusOK {
				t.Fatalf("direction=%s = status %d, want %d - %s",
					direction, status, http.StatusOK, body)
			}
			if body != want {
				t.Errorf("direction=%s answers differently from no direction at all", direction)
			}
		}
	})

	t.Run("csv carries rows and not only its header", func(t *testing.T) {

		status, want := get(t, "/api/v1/requirements/features", GetRequirementsForFeature,
			"format=csv&"+query)
		if status != http.StatusOK {
			t.Fatalf("GetRequirementsForFeature(csv) = status %d, want %d", status, http.StatusOK)
		}

		//	more than the header, which is the whole point of the change
		rows := strings.Count(want, "\n")
		if rows < 2 {
			t.Fatalf("the csv has %d line break(s), so it is the header alone: %q", rows, want)
		}

		for _, direction := range []string{"down", "up", "does-not-exist"} {
			status, body := get(t, "/api/v1/requirements/features", GetRequirementsForFeature,
				"format=csv&direction="+direction+"&"+query)
			if status != http.StatusOK {
				t.Fatalf("csv direction=%s = status %d, want %d", direction, status, http.StatusOK)
			}
			if body != want {
				t.Errorf("csv direction=%s answers %d bytes, want the same %d",
					direction, len(body), len(want))
			}
		}
	})
}
