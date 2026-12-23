//go:build unit

package routers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// A route that answers one release refuses release=*, and the routes that
// answer a star keep answering it. The user's call of 2026-11-21.
//
// @implements TC_120@3.1.1, TC_198@2.1.1
func Test_RefuseAStarRelease(t *testing.T) {

	app := fiber.New()
	app.Use(RefuseAStarRelease)
	ok := func(c *fiber.Ctx) error { return c.SendString("ok") }
	for route := range oneReleaseRoutes {
		app.Get(route, ok)
	}
	app.Get("/api/v1/configuration/components", ok)

	for route := range oneReleaseRoutes {
		for _, tt := range []struct {
			release string
			want    int
		}{
			{"*", 422},
			{"%20*%20", 422},
			{testRelease, 200},
			{"", 200},
		} {
			target := route + "?release=" + tt.release
			status, body := do(t, app, httptest.NewRequest(http.MethodGet, target, nil))
			if status != tt.want {
				t.Errorf("GET %s = %d (%q), want %d", target, status, body, tt.want)
			}
		}
	}
	if status, body := do(t, app, httptest.NewRequest(http.MethodGet, "/api/v1/configuration/components?release=*", nil)); status != 200 {
		t.Errorf("GET /configuration/components?release=* = %d (%q), want 200", status, body)
	}
}
