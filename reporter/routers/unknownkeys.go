package routers

import (
	"slices"
	"sort"

	"github.com/gofiber/fiber/v2"
)

// routeKeys are the query keys each route reads, and no other.
//
//	The keys of its swagger block, which tools/swaggerkeys holds to the keys
//	its handler reads; Test_RouteKeysAreTheSwaggerKeys holds this map to the
//	blocks. A route not named here is refused by fiber itself.
//
//	Since 2026-12-09. A key a route did not read was ignored until
//	then: a client that misspelt a filter, or sent one the route does not
//	take, got the unnarrowed answer and no word that its key was not read.
var routeKeys = map[string][]string{
	"/api/v1/health":                  {},
	"/api/v1/version":                 {},
	"/api/v1/configuration":           {"format"},
	"/api/v1/configuration/artefacts": {"format", "organization", "rproject", "lproject", "process"},
	"/api/v1/configuration/projects":  {"format", "organization"},
	"/api/v1/configuration/baselines": {"format", "organization", "rproject", "lproject"},
	"/api/v1/configuration/functions": {"format", "organization", "rproject", "release", "lproject", "library",
		"level", "process"},
	"/api/v1/configuration/safety":     {"format", "organization", "rproject", "release", "lproject", "library"},
	"/api/v1/configuration/components": {"format", "organization", "rproject", "release", "lproject"},
	"/api/v1/configuration/features": {"format", "organization", "rproject", "release", "lproject", "library",
		"level", "process"},
	"/api/v1/configuration/priorities": {"format", "organization", "rproject", "release", "lproject", "library",
		"level", "process"},
	"/api/v1/configuration/systems": {"format", "organization", "process"},
	"/api/v1/requirements/features": {"format", "organization", "rproject", "release", "lproject", "library",
		"launch", "platform", "stream", "function", "feature", "priority", "safety"},
	"/api/v1/maturity/features": {"format", "organization", "rproject", "release", "lproject", "library",
		"level", "launch", "platform", "stream", "function", "feature", "priority", "safety", "process", "below"},
	"/api/v1/maturity/states": {"format", "organization", "rproject", "lproject",
		"level", "launch", "platform", "stream", "function", "feature", "priority", "safety",
		"component", "unit", "process"},
	"/api/v1/maturity/components": {"format", "organization", "rproject", "release", "lproject", "library",
		"kind", "process"},
	"/api/v1/maturity/requirements": {"format", "organization", "rproject", "release", "lproject", "library",
		"level", "launch", "platform", "stream", "function", "feature", "priority", "safety",
		"component", "unit", "process", "above", "keys", "key", "below"},
	"/api/v1/maturity/compliance": {"format", "organization", "rproject", "release", "lproject", "library",
		"process"},
	"/api/v1/maturity/compliance/states": {"format", "organization", "rproject", "lproject", "library",
		"process"},
	//	the routes of an import, the keys of every method of each together
	"/api/v1/import/projects":                      {"organization", "name"},
	"/api/v1/import/systems":                       {"organization", "name"},
	"/api/v1/import/baselines":                     {"organization", "project", "level", "name"},
	"/api/v1/import/components":                    {"organization", "project", "release", "level", "name"},
	"/api/v1/import/artifacts":                     {"organization", "project", "level", "name"},
	"/api/v1/import/requirements":                  {"organization", "project", "release", "library", "key", "level"},
	"/api/v1/import/testcases":                     {"organization", "project", "release", "library", "key", "level"},
	"/api/v1/import/testprocedures":                {"organization", "project", "release", "library", "key", "level"},
	"/api/v1/import/testresults":                   {"organization", "project", "release", "library", "key", "level"},
	"/api/v1/import/hazards":                       {"organization", "project", "release", "library", "key", "level"},
	"/api/v1/import/normatives":                    {"organization", "project", "release", "library", "key", "level"},
	"/api/v1/import/code":                          {"organization", "project", "release", "library", "key", "level"},
	"/api/v1/import/head":                          {"organization", "project", "name"},
	"/api/v1/import/baselines/filters":             {"organization", "project", "release"},
	"/api/v1/import/requirements/unit":             {},
	"/api/v1/import/code/coverage":                 {},
	"/api/v1/import/links/project-project":         {},
	"/api/v1/import/links/system-project":          {},
	"/api/v1/import/links/baseline-project":        {},
	"/api/v1/import/links/baseline-baseline":       {},
	"/api/v1/import/links/component-component":     {},
	"/api/v1/import/links/component-requirement":   {},
	"/api/v1/import/links/artifact-baseline":       {},
	"/api/v1/import/links/artifact-system":         {},
	"/api/v1/import/links/requirement-requirement": {},
	"/api/v1/import/links/requirement-testcase":    {},
	"/api/v1/import/links/testprocedure-testcase":  {},
	"/api/v1/import/links/testcase-testresult":     {},
	"/api/v1/import/links/requirement-code":        {},
	"/api/v1/import/links/objectcode-sourcecode":   {},
	"/api/v1/import/links/hazard-hazard":           {},
	"/api/v1/import/links/hazard-requirement":      {},
	"/api/v1/import/links/normative-requirement":   {},
}

// Operations are the routes of the REST API, sorted - the ones routeKeys
// names, which are those of the swagger blocks.
func Operations() []string {
	routes := make([]string, 0, len(routeKeys))
	for route := range routeKeys {
		routes = append(routes, route)
	}
	sort.Strings(routes)
	return routes
}

// RefuseAnUnknownKey answers 422 for a request with a query key its route
// does not read, naming the key - see routeKeys.
//
//	Middleware, as RefuseAStarRelease is: before the handler, so a refused
//	request reads no objects. The first unknown key in the order sent.
//
// @implements SR_63@2.1.1
func RefuseAnUnknownKey(c *fiber.Ctx) error {

	keys, known := routeKeys[c.Path()]
	if !known {
		return c.Next()
	}

	unknown := ""
	c.Context().QueryArgs().VisitAll(func(key, _ []byte) {
		if unknown == "" && !slices.Contains(keys, string(key)) {
			unknown = string(key)
		}
	})
	if unknown != "" {
		return c.Status(422).SendString("unknown parameter=" + unknown)
	}
	return c.Next()
}
