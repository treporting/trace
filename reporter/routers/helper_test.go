//go:build unit

package routers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	generator "github.com/treporting/trace/generator"
	model "github.com/treporting/trace/storage"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

//
// Shared helpers for the api tests of this package.
//
// The handlers are exercised through a real fiber app via app.Test, so the
// tests cover routing, query parsing, status codes and payload just like a
// client would see them. All data is synthetic.
//

// filter values matching the data generated for format "tiny"
const (
	testOrganization = "organization-1"
	testRProject     = "rproject-1.1"
	testRelease      = "release-1.1.1"
	testLProject     = "lproject-1.1.1"
	//	the first library of the first release
	//
	//	This subsystem is the one that makes its libraries per release, two in
	//	the first and two more in each after it. All of them belong to that
	//	release - they tile its span, or fall short of its end where the
	//	subsystem was done early - so the first release's first is l-1.
	testLibrary = "library-1.1.1.1"

	//	the platform's work this filter asks about
	//
	//	The three were added on 2026-10-08, when the routes stopped answering
	//	without them. They are not a narrowing a caller may leave out: a
	//	requirement is written for a platform and a launch, a test is run on a
	//	stream, and an empty one of those was a question with a hole in it.
	testLaunch   = "1_branch-1"
	testPlatform = "platform-1"
	testStream   = "stream-1"
)

// query string selecting the generated tiny data
//
//	Every key the routes of this service cannot answer without, so a test that
//	appends it is asking a complete question. A route that reads fewer of them
//	ignores the rest, which is what an extra query key is.
const testFilterQuery = "organization=" + testOrganization +
	"&rproject=" + testRProject +
	"&release=" + testRelease +
	"&lproject=" + testLProject +
	"&library=" + testLibrary +
	"&launch=" + testLaunch +
	"&platform=" + testPlatform +
	"&stream=" + testStream

// newSyntheticData fills the global model with data of format "tiny" and
// removes it again when the test ends. The generator only ever appends, so the
// model is reset explicitly before and after.
func newSyntheticData(t *testing.T) {
	t.Helper()

	model.SyntheticData = model.SyntheticDataModel{}
	generator.CreateSyntheticData("tiny", &model.SyntheticData)

	t.Cleanup(func() {
		model.SyntheticData = model.SyntheticDataModel{}
	})
}

// newCyclicSyntheticData installs a model whose requirement tree contains a
// cycle. Such a release cannot be cloned, so GetRequirements reports an error
// and the handlers take the branch that logs it. The generator never produces
// a cycle, the case is constructed here on purpose.
func newCyclicSyntheticData(t *testing.T) {
	t.Helper()

	cyclic := make([]*model.EdgedbRequirement, 1)
	cyclic[0] = &model.EdgedbRequirement{ObjectKey: "cycle"}
	cyclic[0].ParentOf = cyclic

	model.SyntheticData = model.SyntheticDataModel{
		Organizations: []model.Organization{
			{
				Name: testOrganization,
				RProjects: []model.RProject{
					{
						Name:     testRProject,
						Releases: []model.Release{{Name: testRelease, Requirements: cyclic}},
					},
				},
			},
		},
	}

	t.Cleanup(func() {
		model.SyntheticData = model.SyntheticDataModel{}
	})
}

// newApp returns a fiber app with the handler registered on the given route.
//
// The recover middleware is registered because server.go does the same. A
// handler that panics therefore answers 500 here exactly as the running
// service would, instead of taking the test process down.
func newApp(method, route string, handler fiber.Handler) *fiber.App {

	app := fiber.New()
	app.Use(recover.New())

	switch method {
	case http.MethodPost:
		app.Post(route, handler)
	case http.MethodPut:
		app.Put(route, handler)
	default:
		app.Get(route, handler)
	}

	return app
}

// do sends the request through the app and returns status and body.
func do(t *testing.T, app *fiber.App, req *http.Request) (int, string) {
	t.Helper()

	//	no timeout of its own: with -race and the coverage of every package, as
	//	in a baseline, a request on medium takes longer than ten seconds, and
	//	go test -timeout bounds the run
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test(%s %s) error = %v", req.Method, req.URL, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("cannot read response body: %v", err)
	}

	return resp.StatusCode, string(body)
}

// get sends a GET request with the given query to the handler under test.
func get(t *testing.T, route string, handler fiber.Handler, query string) (int, string) {
	t.Helper()

	app := newApp(http.MethodGet, route, handler)

	return do(t, app, httptest.NewRequest(http.MethodGet, route+"?"+query, nil))
}
