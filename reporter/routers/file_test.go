//go:build unit

package routers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/trace/storage"
)

// every route answers the same from the set read back from its file as from
// the set generated
//
// The user's reason for the file, 2026-10-23: a deployment without gel
// answers from it, and the tests of such a deployment cover it. So the
// routes are held against it to the byte - the configuration, the charts,
// the tables entered at a requirement, a test and a hazard, the compliance
// and the version's counts. A link the file lost would empty a column, a
// copy where there was one object would count it twice.
//
// @implements TC_105@1.3.1
func Test_EveryRouteAnswersTheSameFromTheFile(t *testing.T) {

	newSyntheticData(t)
	generated := model.SyntheticData

	path := filepath.Join(t.TempDir(), "synthetic.json")
	if err := generated.Write(path); err != nil {
		t.Fatalf("Write: %v", err)
	}
	var read model.SyntheticDataModel
	if err := read.Read(path); err != nil {
		t.Fatalf("Read: %v", err)
	}

	t.Cleanup(func() {
		countsMutex.Lock()
		countsTaken = nil
		countsMutex.Unlock()
	})
	fromGenerated := answers(t, func() { model.SyntheticData = generated })
	fromFile := answers(t, func() { model.SyntheticData = read })
	compareAnswers(t, "the file", fromGenerated, fromFile, false)
}

// answer is what one route answered, and which one.
type answer struct {
	name string
	body string
}

// answers is what every route answers once install has set the data up: the
// configuration, the charts, the tables entered at a requirement, a test and
// a hazard, the compliance, and the version with its counts last.
func answers(t *testing.T, install func()) []answer {
	t.Helper()

	scope := "organization=" + testOrganization + "&rproject=" + testRProject
	routes := []struct {
		route   string
		handler fiber.Handler
		query   string
	}{
		{"/api/v1/configuration/artefacts", GetArtefacts, "format=json&" + scope + "&lproject=*"},
		{"/api/v1/configuration/projects", GetProjects, "format=json&" + scope},
		{"/api/v1/configuration/baselines", GetBaselines, "format=json&" + scope},
		{"/api/v1/configuration/functions", GetFunctions, "format=json&" + testFilterQuery},
		{"/api/v1/configuration/safety", GetSafety, "format=json&" + testFilterQuery},
		{"/api/v1/configuration/components", GetComponentList, "format=json&" + testFilterQuery},
		{"/api/v1/configuration/features", GetFeatures, "format=json&" + testFilterQuery},
		{"/api/v1/configuration/priorities", GetPriorities, "format=json&" + testFilterQuery},
		{"/api/v1/configuration/systems", GetSystems, "format=json&organization=" + testOrganization},
		{"/api/v1/requirements/features", GetRequirementsForFeature, "format=json&" + testFilterQuery + "&feature=feature-1.1"},
		{"/api/v1/maturity/features", GetMaturity, "format=json&" + testFilterQuery + "&level=r1"},
		{"/api/v1/maturity/states", GetStates, "format=json&" + testFilterQuery + "&level=r7tc"},
		{"/api/v1/maturity/states", GetStates, "format=json&" + testFilterQuery + "&level=h1"},
		{"/api/v1/maturity/components", GetComponentStates, "format=json&" + scope + "&release=*&lproject=*&library=*&kind=TR"},
		{"/api/v1/maturity/requirements", GetRequirements, "format=json&" + testFilterQuery + "&level=r1"},
		{"/api/v1/maturity/requirements", GetRequirements, "format=json&" + testFilterQuery + "&level=r5tc"},
		{"/api/v1/maturity/requirements", GetRequirements, "format=json&" + testFilterQuery + "&level=h1"},
		{"/api/v1/maturity/compliance", GetCompliance, "format=json&" + testFilterQuery},
		{"/api/v1/maturity/compliance/states", GetComplianceStates, "format=json&" + scope + "&lproject=*&library=*"},
	}

	install()
	countsMutex.Lock()
	countsTaken = nil
	countsMutex.Unlock()

	var out []answer
	for _, r := range routes {
		status, body := get(t, r.route, r.handler, r.query)
		if status != http.StatusOK {
			t.Fatalf("%s?%s: status %d - %s", r.route, r.query, status, body)
		}
		out = append(out, answer{r.route + "?" + r.query, body})
	}

	//	the configuration, a PUT, and the version with its counts
	app := newApp(http.MethodPut, "/api/v1/configuration", GetConfiguration)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/configuration?format=json",
		strings.NewReader(`{"organization":"`+testOrganization+`","rproject":"`+testRProject+`"}`))
	req.Header.Set("Content-Type", "application/json")
	_, body := do(t, app, req)
	out = append(out, answer{"PUT /api/v1/configuration", body})
	_, body = get(t, "/api/v1/version", GetVersion, "")
	out = append(out, answer{"/api/v1/version", body})
	return out
}

// compareAnswers holds two sets of answers to each other. Without the
// version, which says which data answered, where the sources differ.
func compareAnswers(t *testing.T, other string, want, got []answer, withoutVersion bool) {
	t.Helper()

	for i := range want {
		if withoutVersion && want[i].name == "/api/v1/version" {
			continue
		}
		if len(want[i].body) < 3 {
			t.Errorf("%s answered %q from the generated set - the comparison would pass on nothing", want[i].name, want[i].body)
		}
		if want[i].body != got[i].body {
			t.Errorf("%s answers differently from %s: %d bytes against %d", want[i].name, other, len(got[i].body), len(want[i].body))
		}
	}
}
