//go:build unit

package routers

// Is the source shielded while it is being filled?
//
//	The fault this closes is not an error but a plausible answer: the viewer
//	made its one call during the filling, got nothing, and showed its initial
//	state - a band offering "*", empty tables, the spinner off. It looked
//	finished.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/trace/storage"
)

// pendingApp is an app with the middleware in front of one route of each kind.
func pendingApp(t *testing.T) *fiber.App {
	t.Helper()

	app := fiber.New()
	app.Use(RefuseWhileDataIsPending)

	app.Get("/api/v1/health", GetHealth)
	app.Get("/api/v1/version", GetVersion)
	app.Get("/api/v1/configuration/projects", GetProjects)

	return app
}

// whilePending turns the flag on for the test and off again after it.
func whilePending(t *testing.T) {
	t.Helper()

	model.SetDataPending(true)
	t.Cleanup(func() { model.SetDataPending(false) })
}

// @implements TC_121@2.1.1, TC_122@1.1.1, TC_126@1.1.1
func Test_RefuseWhileDataIsPending(t *testing.T) {

	t.Run("a data route is refused with the word the viewer reads", func(t *testing.T) {

		whilePending(t)

		status, body := do(t, pendingApp(t),
			httptest.NewRequest(http.MethodGet, "/api/v1/configuration/projects?format=json&organization=organization-1", nil))

		if status != http.StatusServiceUnavailable {
			t.Fatalf("status %d, want %d", status, http.StatusServiceUnavailable)
		}
		if body != PendingBody {
			t.Errorf("body %q, want %q - the viewer tells this 503 apart by it", body, PendingBody)
		}
	})

	t.Run("health answers, because it is what is asked when nothing else does", func(t *testing.T) {

		whilePending(t)

		status, _ := do(t, pendingApp(t),
			httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
		if status != http.StatusOK {
			t.Errorf("health = status %d, want %d", status, http.StatusOK)
		}
	})

	//	and it says so rather than reading the source
	//
	//	Describe() is on the source, and the filling assigns that at its end -
	//	reading an interface value while it is assigned is a race, which is
	//	the reason this route answers a word of its own.
	t.Run("version answers pending", func(t *testing.T) {

		whilePending(t)

		status, body := do(t, pendingApp(t),
			httptest.NewRequest(http.MethodGet, "/api/v1/version", nil))
		if status != http.StatusOK {
			t.Fatalf("version = status %d, want %d", status, http.StatusOK)
		}
		if !strings.Contains(body, `"data":"pending"`) {
			t.Errorf("version says %q, want a data field of \"pending\"", body)
		}
	})

	t.Run("and the same route answers once the data is there", func(t *testing.T) {

		newSyntheticData(t)
		model.SetDataPending(false)

		status, _ := do(t, pendingApp(t),
			httptest.NewRequest(http.MethodGet, "/api/v1/configuration/projects?format=json&organization="+testOrganization, nil))
		if status != http.StatusOK {
			t.Errorf("status %d, want %d", status, http.StatusOK)
		}
	})
}
