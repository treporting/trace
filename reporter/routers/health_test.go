//go:build unit

package routers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

//
// api test for the health endpoint.
//
// The previous version of this test drove the handler through a gin engine and
// called a function HealthGET that does not exist in this package. It did not
// compile, which took the whole routers package out of the test run. The
// service runs on fiber and exposes GetHealth, so the test now uses both.
//

// check if the service is running
//
// @implements TC_125@1.1.1
func Test_GetHealth(t *testing.T) {

	tests := []struct {
		name       string
		route      string
		request    string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "registered route answers ok",
			route:      "/api/v1/health",
			request:    "/api/v1/health",
			wantStatus: http.StatusOK,
			wantBody:   "ok",
		},
		{
			name:       "unregistered route answers not found",
			route:      "/api/v1/health",
			request:    "/api/v1/health-not-registered",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			app := newApp(http.MethodGet, tt.route, GetHealth)
			status, body := do(t, app, httptest.NewRequest(http.MethodGet, tt.request, nil))

			if status != tt.wantStatus {
				t.Fatalf("GET %s = status %d, want %d", tt.request, status, tt.wantStatus)
			}
			if tt.wantBody != "" && body != tt.wantBody {
				t.Errorf("GET %s = body %q, want %q", tt.request, body, tt.wantBody)
			}
		})
	}
}
