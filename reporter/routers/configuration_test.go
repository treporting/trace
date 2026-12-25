//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	localmodel "github.com/treporting/trace/reporter/model"
	model "github.com/treporting/trace/storage"

	"github.com/gofiber/fiber/v2"
)

//
// api tests for the configuration endpoints.
//
// Every endpoint validates format before it touches the model, so each one is
// tested for the rejection plus the successful json answer.
//

// parameter validation shared by all configuration endpoints
//
//	format must be json
func Test_Configuration_ParameterValidation(t *testing.T) {

	newSyntheticData(t)

	handlers := []struct {
		name    string
		route   string
		handler fiber.Handler
	}{
		{name: "GetArtefacts", route: "/api/v1/configuration/artefacts", handler: GetArtefacts},
		{name: "GetFunctions", route: "/api/v1/configuration/functions", handler: GetFunctions},
		{name: "GetFeatures", route: "/api/v1/configuration/features", handler: GetFeatures},
		{name: "GetPriorities", route: "/api/v1/configuration/priorities", handler: GetPriorities},
		//	GetSystems rejects the two cases below the same way the others do. It was in neither this table nor
		//	a test of its own until 2026-10-14: both it and the model function
		//	behind it read 0.0% in the coverage html, while the route is
		//	registered and the viewer has a tab on it.
		{name: "GetSystems", route: "/api/v1/configuration/systems", handler: GetSystems},
	}

	cases := []struct {
		name       string
		query      string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "missing format",
			query:      "",
			wantStatus: http.StatusUnprocessableEntity,
			wantBody:   "unknown on parameter=format",
		},
		{
			name:       "unsupported format",
			query:      "format=xml",
			wantStatus: http.StatusUnprocessableEntity,
			wantBody:   "unknown on parameter=format",
		},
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

// get configuration
func Test_GetConfiguration(t *testing.T) {

	newSyntheticData(t)

	route := "/api/v1/configuration"

	tests := []struct {
		name        string
		query       string
		contentType string
		body        string
		wantStatus  int
	}{
		{
			name:       "unsupported format",
			query:      "format=xml",
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:        "body cannot be parsed",
			query:       "format=json",
			contentType: "text/plain",
			body:        "not a filter",
			wantStatus:  http.StatusInternalServerError,
		},
		{
			name:        "malformed json body",
			query:       "format=json",
			contentType: "application/json",
			body:        "{not json",
			wantStatus:  http.StatusInternalServerError,
		},
		{
			name:        "filter selects the generated data",
			query:       "format=json",
			contentType: "application/json",
			body:        `{"organization":"*","rproject":"*","release":"*","lproject":""}`,
			wantStatus:  http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			app := newApp(http.MethodPut, route, GetConfiguration)

			req := httptest.NewRequest(http.MethodPut, route+"?"+tt.query, strings.NewReader(tt.body))
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}

			status, body := do(t, app, req)

			if status != tt.wantStatus {
				t.Fatalf("PUT %s = status %d, want %d (body %q)", route, status, tt.wantStatus, body)
			}

			if tt.wantStatus != http.StatusOK {
				return
			}

			var config model.ConfigurationModel
			if err := json.Unmarshal([]byte(body), &config); err != nil {
				t.Fatalf("response is not a ConfigurationModel: %v", err)
			}
			if config.Organization != testOrganization {
				t.Errorf("organization = %q, want %q", config.Organization, testOrganization)
			}
			//	the newest library of the release, where none is named
			if len(config.Libraries) == 0 || config.Library != config.Libraries[len(config.Libraries)-1] {
				t.Errorf("library = %q, want the newest of %v", config.Library, config.Libraries)
			}
		})
	}
}

// get artefacts
func Test_GetArtefacts(t *testing.T) {

	newSyntheticData(t)

	tests := []struct {
		name      string
		query     string
		wantEmpty bool
	}{
		{
			name:      "filter selects the generated data",
			query:     "format=json&" + testFilterQuery,
			wantEmpty: false,
		},
		{
			//	the rest of the scope comes along, or the 422 would be for the
			//	missing rproject and this case would not test what it names
			name: "unknown organization",
			query: "format=json&organization=does-not-exist" +
				"&rproject=*&release=*&lproject=*&library=*",
			wantEmpty: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			status, body := get(t, "/api/v1/configuration/artefacts", GetArtefacts, tt.query)
			if status != http.StatusOK {
				t.Fatalf("GetArtefacts() = status %d, want %d", status, http.StatusOK)
			}

			var artifacts []*model.EdgedbArtifact
			if err := json.Unmarshal([]byte(body), &artifacts); err != nil {
				t.Fatalf("response is not a list of artifacts: %v", err)
			}
			if tt.wantEmpty && len(artifacts) != 0 {
				t.Errorf("GetArtefacts() = %d artifacts, want 0", len(artifacts))
			}
			if !tt.wantEmpty && len(artifacts) == 0 {
				t.Error("GetArtefacts() = 0 artifacts, want at least one")
			}
		})
	}
}

// the systems of one organization
func Test_GetSystems(t *testing.T) {

	newSyntheticData(t)

	t.Run("json answers the systems of the organization", func(t *testing.T) {

		status, body := get(t, "/api/v1/configuration/systems", GetSystems,
			"format=json&organization="+testOrganization)
		if status != http.StatusOK {
			t.Fatalf("GetSystems() = status %d, want %d", status, http.StatusOK)
		}

		var systems []*localmodel.SystemState
		if err := json.Unmarshal([]byte(body), &systems); err != nil {
			t.Fatalf("response is not a list of systems: %v", err)
		}
		if len(systems) == 0 {
			t.Fatal("GetSystems() = 0 systems, want at least one")
		}
		for _, system := range systems {
			if system.Name == "" {
				t.Error("a system came back without a name")
			}
		}
	})

	t.Run("an unknown organization is empty and not an error", func(t *testing.T) {

		status, body := get(t, "/api/v1/configuration/systems", GetSystems,
			"format=json&organization=does-not-exist")
		if status != http.StatusOK {
			t.Fatalf("GetSystems() = status %d, want %d", status, http.StatusOK)
		}

		var systems []*localmodel.SystemState
		if err := json.Unmarshal([]byte(body), &systems); err != nil {
			t.Fatalf("response is not a list of systems: %v", err)
		}
		if len(systems) != 0 {
			t.Errorf("GetSystems() = %d systems, want 0", len(systems))
		}
	})

	t.Run("without an organization it refuses", func(t *testing.T) {

		status, body := get(t, "/api/v1/configuration/systems", GetSystems, "format=json")
		if status != http.StatusUnprocessableEntity {
			t.Fatalf("GetSystems() = status %d, want %d", status, http.StatusUnprocessableEntity)
		}
		if body != "unknown on parameter=organization" {
			t.Errorf("GetSystems() = %q, want the organization to be named", body)
		}
	})
}

// get functions
//
//	the answer is sorted
func Test_GetFunctions(t *testing.T) {

	newSyntheticData(t)

	status, body := get(t, "/api/v1/configuration/functions", GetFunctions,
		"format=json&"+testFilterQuery)

	if status != http.StatusOK {
		t.Fatalf("GetFunctions() = status %d, want %d", status, http.StatusOK)
	}

	var functions []string
	if err := json.Unmarshal([]byte(body), &functions); err != nil {
		t.Fatalf("response is not a list of strings: %v", err)
	}
	if len(functions) == 0 {
		t.Fatal("GetFunctions() = 0 functions, want at least one")
	}
	assertSorted(t, "GetFunctions", functions)
}

// the safety classes the preset gives its hazards
//
//	EMPTY first, for the SYS.1 no measure controls and the orphans, then the
//	classes of the hazards in the order they come: the preset hands out B, QM,
//	D, A, C in turn, and tiny has three hazards. A list and not null, because
//	the viewer puts "*" in front of it.
func Test_GetSafety(t *testing.T) {

	newSyntheticData(t)

	status, body := get(t, "/api/v1/configuration/safety", GetSafety,
		"format=json&"+testFilterQuery)

	if status != http.StatusOK {
		t.Fatalf("GetSafety() = status %d, want %d", status, http.StatusOK)
	}
	//	in the order of the project's ranking, lowest first - the defaults, as
	//	the generated projects hold none - since 2026-12-10; in the
	//	order the hazards named them before, EMPTY, B, QM, D
	if strings.TrimSpace(body) != `["EMPTY","QM","B","D"]` {
		t.Errorf("GetSafety() = %s, want [\"EMPTY\",\"QM\",\"B\",\"D\"]", body)
	}
}

// the components of the subsystem, each with its units
//
//	What the code tab's two selects offer: sorted, every component with at
//	least one unit, and a unit belonging to the component it is listed under.
//	The code tab narrowed to one of them answers only its functions.
//
// @implements TC_82@1.1.1
func Test_GetComponentList(t *testing.T) {

	newSyntheticData(t)

	status, body := get(t, "/api/v1/configuration/components", GetComponentList,
		"format=json&"+testFilterQuery)
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, body)
	}
	var list []localmodel.ComponentUnits
	if err := json.Unmarshal([]byte(body), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) == 0 {
		t.Fatal("no component - the rest would pass on nothing")
	}
	for i, entry := range list {
		if i > 0 && list[i-1].Name >= entry.Name {
			t.Errorf("not sorted: %s after %s", entry.Name, list[i-1].Name)
		}
		if len(entry.Units) == 0 {
			t.Errorf("%s has no unit", entry.Name)
		}
	}

	//	the table of the code tab, narrowed to the first component and then
	//	to its first unit
	table := func(filter string) []map[string]any {
		t.Helper()
		status, body := get(t, "/api/v1/maturity/requirements", GetRequirements,
			"format=json&"+testFilterQuery+"&level=sc1"+filter)
		if status != http.StatusOK {
			t.Fatalf("table%s: status %d: %s", filter, status, body)
		}
		var answer struct {
			Rows []map[string]any `json:"rows"`
		}
		if err := json.Unmarshal([]byte(body), &answer); err != nil {
			t.Fatal(err)
		}
		return answer.Rows
	}
	every := table("")
	ofComponent := table("&component=" + list[0].Name)
	ofUnit := table("&component=" + list[0].Name + "&unit=" + list[0].Units[0])
	t.Logf("%d functions, %d in %s, %d in %s", len(every), len(ofComponent), list[0].Name,
		len(ofUnit), list[0].Units[0])
	if len(ofUnit) == 0 || len(ofUnit) > len(ofComponent) || len(ofComponent) >= len(every) {
		t.Errorf("the filters do not narrow: %d, %d, %d", len(every), len(ofComponent), len(ofUnit))
	}
	if rows := table("&unit=no-such-unit"); len(rows) != 0 {
		t.Errorf("an unknown unit answers %d rows", len(rows))
	}
}

// get features
//
//	the answer is sorted
func Test_GetFeatures(t *testing.T) {

	newSyntheticData(t)

	status, body := get(t, "/api/v1/configuration/features", GetFeatures,
		"format=json&"+testFilterQuery)

	if status != http.StatusOK {
		t.Fatalf("GetFeatures() = status %d, want %d", status, http.StatusOK)
	}

	var features []string
	if err := json.Unmarshal([]byte(body), &features); err != nil {
		t.Fatalf("response is not a list of strings: %v", err)
	}
	if len(features) == 0 {
		t.Fatal("GetFeatures() = 0 features, want at least one")
	}
	assertSorted(t, "GetFeatures", features)
}

// source is not a key any more, and an unknown key changes nothing
//
//	The key was validated as file|edgedb|db on every route from the day the
//	service was written until 2026-10-12, and branched on nowhere but on that
//	one afternoon - when the generated data was compared against the same data
//	read back out of a gel branch. A reporter has one source now, chosen at
//	startup, so there is nothing for a request to pick.
//
//	What this holds is that it did not come back as a filter. A key the handler
//	no longer reads has to be answered the same as no key at all; the opposite
//	failure - the key read again, quietly selecting something - would show as
//	one of these four answers differing. All four, because "file" passing and
//	the rest failing is exactly the shape the old validation had.
//
//	The handler alone: through the router the key is refused before it is
//	reached, since 2026-12-09 - see RefuseAnUnknownKey.
func Test_Configuration_SourceIsNotAKey(t *testing.T) {

	newSyntheticData(t)

	status, want := get(t, "/api/v1/configuration/functions", GetFunctions,
		"format=json&"+testFilterQuery)
	if status != http.StatusOK {
		t.Fatalf("GetFunctions() = status %d, want %d - %s", status, http.StatusOK, want)
	}
	if want == "" || want == "null" {
		t.Fatalf("the answer is %q, so the comparison below says nothing", want)
	}

	for _, source := range []string{"file", "edgedb", "db", "does-not-exist"} {
		t.Run("source "+source, func(t *testing.T) {

			status, body := get(t, "/api/v1/configuration/functions", GetFunctions,
				"format=json&source="+source+"&"+testFilterQuery)

			if status != http.StatusOK {
				t.Fatalf("GetFunctions(source=%s) = status %d, want %d - %s",
					source, status, http.StatusOK, body)
			}
			if body != want {
				t.Errorf("GetFunctions(source=%s) answers differently from no source at all",
					source)
			}
		})
	}
}

// get the configuration
//
//	json only, csv is refused like any other format
//
// @implements TC_132@3.2.1
func Test_GetConfiguration_CsvIsRejected(t *testing.T) {

	newSyntheticData(t)

	route := "/api/v1/configuration"
	app := newApp(http.MethodPut, route, GetConfiguration)

	req := httptest.NewRequest(http.MethodPut, route+"?format=csv", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")

	status, body := do(t, app, req)

	if status != http.StatusUnprocessableEntity {
		t.Fatalf("GetConfiguration(csv) = status %d, want %d", status, http.StatusUnprocessableEntity)
	}
	if body != "unknown on parameter=format" {
		t.Errorf("GetConfiguration(csv) = body %q, want %q", body, "unknown on parameter=format")
	}
}

// the projects of an organization as json, each rproject followed by its
// subsystems
//
// @implements TC_130@1.3.1
func Test_GetProjects_AnswersJson(t *testing.T) {

	newSyntheticData(t)

	status, body := get(t, "/api/v1/configuration/projects", GetProjects,
		"format=json&organization="+testOrganization)
	if status != http.StatusOK {
		t.Fatalf("GetProjects(json) = status %d, want %d - %s", status, http.StatusOK, body)
	}
	var projects []map[string]any
	if err := json.Unmarshal([]byte(body), &projects); err != nil {
		t.Fatalf("the answer is no json list: %v", err)
	}

	//	an rproject has no childOf and a subsystem has one - the relation
	//	this tab was added for, which was in the name until 2026-10-11 and in
	//	no field until 2026-10-12
	rproject, lproject := 0, 0
	for _, project := range projects {
		childOf, _ := project["childOf"].(string)
		switch project["category"] {
		case "rproject":
			rproject++
			if childOf != "" {
				t.Errorf("the rproject %v is childOf %q", project["name"], childOf)
			}
		case "lproject":
			lproject++
			if childOf == "" {
				t.Errorf("the subsystem %v is childOf nothing", project["name"])
			}
		default:
			t.Errorf("%v is category %v, want rproject or lproject", project["name"], project["category"])
		}
	}
	if rproject == 0 || lproject == 0 {
		t.Fatalf("%d rprojects and %d subsystems; both are needed here",
			rproject, lproject)
	}
}

// assertSorted fails the test if the list is not sorted ascending.
func assertSorted(t *testing.T, name string, values []string) {
	t.Helper()

	for i := 1; i < len(values); i++ {
		if values[i-1] > values[i] {
			t.Errorf("%s is not sorted: %q before %q", name, values[i-1], values[i])
			return
		}
	}
}
