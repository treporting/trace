//go:build unit

package routers

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// every key a route calls required is a key it refuses to answer without
//
//	The promise was in the swagger blocks and nowhere else: fifty-nine
//	parameters said required and two were checked. A client that left one out
//	got a silent empty answer - null from five of six configuration routes, a
//	header with no rows from the maturity ones - and nothing said the key had
//	been ignored.
//
//	Asked of the routes rather than of missingQuery, because the question is
//	what a client sees. tools/swaggerkeys asks the other half, that the block
//	and the handler name the same keys.
//
// @implements TC_117@2.1.1, TC_118@1.1.1
func Test_AMissingRequiredKeyIs422(t *testing.T) {

	newSyntheticData(t)

	routes := []struct {
		route   string
		handler fiber.Handler
		//	the keys this route cannot answer without, beside format and source
		keys []string
	}{
		//	the level or a key to find it by - see Test_GetRequirements_Levels
		{"/api/v1/maturity/requirements", GetRequirements, []string{
			"organization", "rproject", "release", "lproject", "library",
			"launch", "platform", "stream"}},
		{"/api/v1/maturity/features", GetMaturity, []string{
			"organization", "rproject", "release", "lproject", "library",
			"level", "launch", "platform", "stream"}},
		{"/api/v1/requirements/features", GetRequirementsForFeature, []string{
			"organization", "rproject", "release", "lproject", "library",
			"launch", "platform", "stream"}},
		{"/api/v1/maturity/states", GetStates, []string{
			"organization", "rproject", "lproject", "level"}},
		{"/api/v1/maturity/components", GetComponentStates, []string{
			"organization", "rproject", "release", "lproject", "library", "kind"}},
		{"/api/v1/configuration/features", GetFeatures, []string{
			"organization", "rproject", "release", "lproject", "library"}},
		{"/api/v1/configuration/priorities", GetPriorities, []string{
			"organization", "rproject", "release", "lproject", "library"}},
	}

	//	a complete question, from which one key is dropped at a time
	complete := map[string]string{
		"format":       "json",
		"organization": testOrganization, "rproject": testRProject,
		"release": testRelease, "lproject": testLProject, "library": testLibrary,
		"level": "r1", "launch": testLaunch, "platform": testPlatform,
		"stream": testStream, "kind": "R",
	}

	queryWithout := func(dropped string) string {
		var parts []string
		for key, value := range complete {
			if key == dropped {
				continue
			}
			parts = append(parts, key+"="+url.QueryEscape(value))
		}
		return strings.Join(parts, "&")
	}

	for _, r := range routes {
		t.Run(r.route, func(t *testing.T) {

			//	the complete question answers, or the rest of this says nothing
			if status, body := get(t, r.route, r.handler, queryWithout("")); status != http.StatusOK {
				t.Fatalf("the complete query answers %d: %s", status, body)
			}

			for _, key := range r.keys {
				status, body := get(t, r.route, r.handler, queryWithout(key))

				if status != http.StatusUnprocessableEntity {
					t.Errorf("without %s: status %d, want %d",
						key, status, http.StatusUnprocessableEntity)
					continue
				}
				//	and it says which one, because a 422 that does not is a
				//	client reading its whole query again
				if body != "unknown on parameter="+key {
					t.Errorf("without %s: answered %q, want the key named", key, body)
				}
			}
		})
	}
}

// a star is a value and passes, because that is how the viewer starts
//
//	It asks /configuration with all five scope keys as "*" and adopts the names
//	that come back. If the check read a star as absent, the first request of
//	every session would be a 422.
func Test_AStarCountsAsPresent(t *testing.T) {

	newSyntheticData(t)

	query := "format=json&level=r1" +
		"&organization=*&rproject=*&release=*&lproject=*&library=*" +
		"&launch=*&platform=*&stream=*"

	status, body := get(t, "/api/v1/maturity/requirements", GetRequirements, query)
	if status != http.StatusOK {
		t.Fatalf("all stars answer %d: %s", status, body)
	}
}
