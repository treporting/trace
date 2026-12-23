//go:build unit

package routers

// Does the trace table's head come from the project that was asked for?
//
//	It came from a constant until 2026-10-14: both trace routes set
//	filterTrace.Header = model.HeaderASPICE, so the head of the
//	rproject in the request was never looked at. Nothing said so, because every
//	project carried that same constant - a test that set one project's head
//	and read the answer would have passed either way.
//
//	So these set a head that is not the constant. Against the old code the
//	answer is the nineteen columns whatever the project says.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/trace/storage"
)

// seven of the nineteen, which is what a project whose software branch has
// no test level of its own looks like - see the comment at HeaderASPICE
//
//	a head of its own, by key
var headerOfSevenColumns = []model.NamedColumn{
	{Key: "r1", Name: "SYS.1"}, {Key: "r2", Name: "SYS.2"}, {Key: "r3", Name: "SYS.3"},
	{Key: "r4", Name: "SYS.3=SWE.1"}, {Key: "r5", Name: "SWE.1"}, {Key: "r6", Name: "SWE.2"},
	{Key: "r7", Name: "SWE.3"},
}

// the two routes that answer a trace table, and a question each can answer
var traceRoutes = []struct {
	name    string
	route   string
	handler fiber.Handler
	query   string
}{
	{"GetRequirements", "/api/v1/maturity/requirements", GetRequirements,
		"format=json&level=r1&function=*&feature=*&" + testFilterQuery},
	{"GetMaturity", "/api/v1/maturity/features", GetMaturity,
		"format=json&level=r1&function=*&feature=*&" + testFilterQuery},
}

// setHeaderOfRProject puts a head on the rproject the tests ask for.
func setHeaderOfRProject(t *testing.T, header []model.NamedColumn) {
	t.Helper()

	for o := range model.SyntheticData.Organizations {
		if model.SyntheticData.Organizations[o].Name != testOrganization {
			continue
		}
		for p := range model.SyntheticData.Organizations[o].RProjects {
			if model.SyntheticData.Organizations[o].RProjects[p].Name == testRProject {
				model.SyntheticData.Organizations[o].RProjects[p].Header = header
				return
			}
		}
	}
	t.Fatalf("no rproject %s of organization %s in the tree", testRProject, testOrganization)
}

// headerOfAnswer is the header array of a trace table answer.
func headerOfAnswer(t *testing.T, body string) []string {
	t.Helper()

	var answered model.ReactTraceTable
	if err := json.Unmarshal([]byte(body), &answered); err != nil {
		t.Fatalf("response is not a trace table: %v", err)
	}
	return answered.Header
}

// The head the configuration answers is the head the rows are built with.
//
//	The viewer names its columns from /configuration and fills them from the
//	trace routes, so two heads mean cells under the wrong names.
//	/configuration read RProject.Header directly and the routes read a
//	constant: the same value by accident, out of two places.
func Test_TheConfigurationAndTheTableAgreeOnTheHead(t *testing.T) {

	newSyntheticData(t)
	setHeaderOfRProject(t, headerOfSevenColumns)

	//	a PUT with the filter in the body, which is how this route is asked
	route := "/api/v1/configuration"
	request := httptest.NewRequest(http.MethodPut, route+"?format=json",
		strings.NewReader(`{"organization":"`+testOrganization+`","rproject":"`+testRProject+
			`","release":"*","lproject":"*"}`))
	request.Header.Set("Content-Type", "application/json")

	status, body := do(t, newApp(http.MethodPut, route, GetConfiguration), request)
	if status != http.StatusOK {
		t.Fatalf("GetConfiguration() = status %d, want %d (body %q)", status, http.StatusOK, body)
	}

	var configuration model.ConfigurationModel
	if err := json.Unmarshal([]byte(body), &configuration); err != nil {
		t.Fatalf("response is not a configuration: %v", err)
	}
	if wanted := "SYS.1,SYS.2,SYS.3,SYS.3=SWE.1,SWE.1,SWE.2,SWE.3"; configuration.Header != wanted {
		t.Fatalf("GetConfiguration() = header %q, want %q", configuration.Header, wanted)
	}

	for _, route := range traceRoutes {
		status, body := get(t, route.route, route.handler, route.query)
		if status != http.StatusOK {
			t.Fatalf("%s() = status %d, want %d", route.name, status, http.StatusOK)
		}

		if header := headerOfAnswer(t, body); len(header) != 7 {
			t.Errorf("%s() answered %d columns, /configuration names 7", route.name, len(header))
		}
	}
}
