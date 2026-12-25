//go:build unit

package routers

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/trace/storage"
)

//
// What every data route refuses, before it reads anything.
//
// Each one checks the format first and then the keys it cannot answer
// without, and both answer 422 with the name of the parameter at fault. Nine
// of the twenty-six Status(422) in this package were never reached by a test
// until 2026-10-14 - found by crossing the line numbers against the coverage
// profile, which is a question the per-function percentage cannot answer: a
// handler can read 94% and never have refused anything.
//
// One table over all thirteen rather than a case beside each handler. A refusal
// is the same promise everywhere, and a route added without an entry here is
// the gap this file exists to close - the list is held by hand, which is its
// weakness and the reason it is one list and not thirteen.
//

// the thirteen routes that read a filter, with the first key each insists on
var refusingRoutes = []struct {
	name       string
	route      string
	handler    fiber.Handler
	missingKey string
}{
	{"GetProjects", "/api/v1/configuration/projects", GetProjects, "organization"},
	{"GetBaselines", "/api/v1/configuration/baselines", GetBaselines, "organization"},
	{"GetArtefacts", "/api/v1/configuration/artefacts", GetArtefacts, "organization"},
	{"GetFunctions", "/api/v1/configuration/functions", GetFunctions, "organization"},
	{"GetSafety", "/api/v1/configuration/safety", GetSafety, "organization"},
	{"GetComponentList", "/api/v1/configuration/components", GetComponentList, "organization"},
	{"GetFeatures", "/api/v1/configuration/features", GetFeatures, "organization"},
	{"GetPriorities", "/api/v1/configuration/priorities", GetPriorities, "organization"},
	{"GetSystems", "/api/v1/configuration/systems", GetSystems, "organization"},
	{"GetRequirementsForFeature", "/api/v1/requirements/features", GetRequirementsForFeature, "organization"},
	{"GetMaturity", "/api/v1/maturity/features", GetMaturity, "organization"},
	{"GetStates", "/api/v1/maturity/states", GetStates, "organization"},
	{"GetComponentStates", "/api/v1/maturity/components", GetComponentStates, "organization"},
	{"GetRequirements", "/api/v1/maturity/requirements", GetRequirements, "organization"},
}

// an unknown format is refused by name, before anything is read
//
//	"xml" and not the empty string: a missing format is the same branch and
//	is already asked of the configuration routes, and a value that is simply
//	not json says more - it is the shape a typo takes. And "csv", which the
//	routes answered until 2026-12-25.
//
// @implements TC_120@3.1.1, TC_132@3.2.1
func Test_EveryRouteRefusesAnUnknownFormat(t *testing.T) {

	newSyntheticData(t)

	for _, r := range refusingRoutes {
		for _, format := range []string{"xml", "csv"} {
			t.Run(r.name+"/"+format, func(t *testing.T) {

				status, body := get(t, r.route, r.handler, "format="+format)
				if status != http.StatusUnprocessableEntity {
					t.Fatalf("%s(format=%s) = status %d, want %d", r.name, format, status,
						http.StatusUnprocessableEntity)
				}
				if body != "unknown on parameter=format" {
					t.Errorf("%s(format=%s) = %q, want the format to be named", r.name, format, body)
				}
			})
		}
	}
}

// and a key it cannot answer without is refused by its own name
//
//	format=json alone, so the format passes and the first missing key is what
//	comes back. The name matters: a 422 that does not say which parameter is
//	at fault leaves the caller to guess among nine.
//
// @implements TC_117@2.1.1
func Test_EveryRouteNamesTheKeyItIsMissing(t *testing.T) {

	newSyntheticData(t)

	for _, r := range refusingRoutes {
		t.Run(r.name, func(t *testing.T) {

			status, body := get(t, r.route, r.handler, "format=json")
			if status != http.StatusUnprocessableEntity {
				t.Fatalf("%s(no keys) = status %d, want %d", r.name, status,
					http.StatusUnprocessableEntity)
			}
			if body != "unknown on parameter="+r.missingKey {
				t.Errorf("%s(no keys) = %q, want %q named", r.name, body, r.missingKey)
			}
		})
	}
}

// and the level guard of GetRequirements, which is neither of the two above
//
//	Its own 422, after the switch that turns SYS, SWE and SYS+SWE into a
//	level: what is left has to be a requirement level or one of the six
//	testcase levels. Anything else - a testresult level, or a typo - walks
//	the tree, matches nothing, and used to come back 200 with the columns and
//	no rows.
//
//	level_test.go holds the two predicates behind this against the levels the
//	gui offers, which is a question about the lists. This is the route
//	answering, and it was the one Status(422) in the package that neither
//	table above reaches.
//
// @implements TC_120@3.1.1
func Test_GetRequirementsRefusesALevelItCannotAnswer(t *testing.T) {

	newSyntheticData(t)

	for _, level := range []struct {
		name  string
		level string
	}{
		{"the wrong case", "R7C"},
		{"a name where a key belongs", "SWE.4 TC"},
		{"the star, which names no level", "*"},
	} {
		t.Run(level.name, func(t *testing.T) {

			//	escaped, because a level has spaces in it
			//
			//	"SWE.4 TR MiL" put in raw ends the request line at the first
			//	space: httptest.NewRequest panics with
			//	malformed HTTP version "TR MiL HTTP/1.0", which reads as a
			//	fault in the test harness rather than in the url.
			status, body := get(t, "/api/v1/maturity/requirements", GetRequirements,
				"format=json&"+testFilterQuery+"&level="+url.QueryEscape(level.level))
			if status != http.StatusUnprocessableEntity {
				t.Fatalf("GetRequirements(level=%q) = status %d, want %d",
					level.level, status, http.StatusUnprocessableEntity)
			}
			if body != "unknown value on parameter=level" {
				t.Errorf("GetRequirements(level=%q) = %q, want the level to be named",
					level.level, body)
			}
		})
	}
}

// noReads is a source any read of which fails the request: a route that
// reads before it refuses answers 500, and not 422.
type noReads struct{ model.Source }

// A value the route cannot answer is refused before anything is read, also
// with a star on the lproject or the library - which reads the hierarchy and
// every baseline to resolve it, and was done first until 2026-12-11.
//
// @implements TC_120@3.1.1
func Test_AValueItCannotAnswerIsRefusedBeforeAnyRead(t *testing.T) {

	was := model.Data
	model.Data = noReads{}
	t.Cleanup(func() { model.Data = was })

	scope := "format=json&organization=o&rproject=p&release=r&lproject=*&library=*"
	for _, c := range []struct {
		name, route string
		handler     fiber.Handler
		query       string
		says        string
	}{
		{"above", "/api/v1/maturity/requirements", GetRequirements,
			scope + "&level=r1&launch=*&platform=*&stream=*&above=maybe", "unknown value on parameter=above"},
		{"keys", "/api/v1/maturity/requirements", GetRequirements,
			scope + "&level=r1&launch=*&platform=*&stream=*&keys=maybe", "unknown value on parameter=keys"},
		{"kind", "/api/v1/maturity/components", GetComponentStates,
			scope + "&kind=bogus", "unknown value on parameter=kind"},
	} {
		t.Run(c.name, func(t *testing.T) {
			status, body := get(t, c.route, c.handler, c.query)
			if status != http.StatusUnprocessableEntity || body != c.says {
				t.Errorf("%s = %d %q, want 422 %q and nothing read", c.name, status, body, c.says)
			}
		})
	}
}
