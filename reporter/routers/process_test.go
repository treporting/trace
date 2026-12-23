//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// the components route counts the kind it is asked for, in json and csv, in
// the column it chooses off the head
//
// Until 2026-10-18 the route itself was tested for its required keys alone;
// what it counts was held in the model only. The caller named the column as
// level until 2026-11-25.
func Test_GetComponentStates_CountsTheKindAsked(t *testing.T) {

	newSyntheticData(t)

	base := "organization=" + testOrganization + "&rproject=" + testRProject +
		"&release=*&lproject=*&library=*"

	for _, tt := range []struct{ kind, noun, counted string }{
		{"R", "requirements", "SWE.3"},
		{"TC", "test cases", "SWE.4 TC"},
		{"TR", "test results", "SWE.4 TR MiL"},
		{"SC", "code", "SC"},
	} {
		status, body := get(t, "/api/v1/maturity/components", GetComponentStates,
			"format=json&"+base+"&kind="+tt.kind)
		if status != http.StatusOK {
			t.Fatalf("%s: status %d - %s", tt.kind, status, body)
		}
		var rows []struct {
			Text    string `json:"text"`
			Total   int    `json:"total"`
			Counted string `json:"counted"`
		}
		if err := json.Unmarshal([]byte(body), &rows); err != nil {
			t.Fatalf("%s: %v", tt.kind, err)
		}
		if len(rows) == 0 {
			t.Fatalf("%s: no component", tt.kind)
		}
		for _, row := range rows {
			if len(row.Text) < len(tt.noun) || row.Text[:len(tt.noun)] != tt.noun {
				t.Fatalf("%s: a row says %q, want it to begin with %q", tt.kind, row.Text, tt.noun)
			}
			if row.Counted != tt.counted {
				t.Fatalf("%s: a row counted %q, want %q", tt.kind, row.Counted, tt.counted)
			}
		}
	}

	//	the csv, with its header
	status, body := get(t, "/api/v1/maturity/components", GetComponentStates, "format=csv&"+base+"&kind=R")
	if status != http.StatusOK || !strings.HasPrefix(body, "name;") {
		t.Errorf("csv: status %d, begins %.40q", status, body)
	}

	//	what is no kind, a column key among them
	for _, kind := range []string{"r7", "XY"} {
		if status, _ := get(t, "/api/v1/maturity/components", GetComponentStates,
			"format=json&"+base+"&kind="+kind); status != http.StatusUnprocessableEntity {
			t.Errorf("kind %s: status %d, want 422", kind, status)
		}
	}
}

// the states and the components answer as the process the request names
//
// Read as medical the chart of SwReq (r5) counts what it counts as automotive -
// the data is one set - and the components carry medical's name for r7. An
// unknown process is refused.
//
// @implements TC_65@1.2.1, TC_70@2.2.1
func Test_TheChartsAnswerAsTheProcess(t *testing.T) {

	newSyntheticData(t)

	states := func(process string) []byte {
		status, body := get(t, "/api/v1/maturity/states", GetStates,
			"format=json&organization="+testOrganization+"&rproject="+testRProject+
				"&lproject="+testLProject+"&level=r5&process="+process)
		if status != http.StatusOK {
			t.Fatalf("states as %s: status %d - %s", process, status, body)
		}
		return []byte(body)
	}
	if automotive, medical := states("automotive"), states("medical"); string(automotive) != string(medical) {
		t.Errorf("SwReq counts differently read as medical:\n%s\n%s", automotive, medical)
	}

	status, body := get(t, "/api/v1/maturity/components", GetComponentStates,
		"format=json&organization="+testOrganization+"&rproject="+testRProject+
			"&release=*&lproject=*&library=*&kind=R&process=medical")
	if status != http.StatusOK {
		t.Fatalf("components as medical: status %d - %s", status, body)
	}
	var rows []struct {
		Level string `json:"level"`
	}
	if err := json.Unmarshal([]byte(body), &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Level != "SwDD" {
			t.Fatalf("a component read as medical is at level %q, want SwDD", row.Level)
		}
	}

	for _, route := range []struct {
		path    string
		handler func(*fiber.Ctx) error
		query   string
	}{
		{"/api/v1/maturity/states", GetStates, "format=json&organization=" + testOrganization +
			"&rproject=" + testRProject + "&lproject=" + testLProject + "&level=r5"},
		{"/api/v1/maturity/components", GetComponentStates, "format=json&organization=" + testOrganization +
			"&rproject=" + testRProject + "&release=*&lproject=*&library=*&kind=R"},
	} {
		if status, _ := get(t, route.path, route.handler, route.query+"&process=aerospace"); status != http.StatusUnprocessableEntity {
			t.Errorf("%s with process=aerospace: status %d, want 422", route.path, status)
		}
	}
}
