//go:build unit

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// a reporter started with only the options it takes: it starts and answers
//
//	The address, the logging and the data, each said once; the router serve
//	is handed answers once the data is filled.
//
// @implements TC_129@2.1.1
func Test_AReporterStartedWithItsOptionsStartsAndAnswers(t *testing.T) {

	cleanModel(t)
	record := stubServe(t, nil)
	t.Setenv("SERVER_ADDRESS", "")

	if err := run([]string{"-host", "localhost:5098", "-v", "-debug", "-synthetic", "tiny"}); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if !record.called || record.router == nil {
		t.Fatal("the reporter did not start: serve was not handed a router")
	}
	if record.address != "localhost:5098" {
		t.Errorf("it listens on %q, want %q", record.address, "localhost:5098")
	}

	WaitForData()
	response, err := record.router.Test(httptest.NewRequest(http.MethodGet, "/api/v1/version", nil), -1)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		t.Errorf("/api/v1/version answered %d, want %d", response.StatusCode, http.StatusOK)
	}
}

// negative case: a reporter started with an option it does not take: it does
// not start, and says why
//
// @implements TC_214@1.1.1
func Test_AReporterStartedWithAnOptionItDoesNotTakeRefusesToStart(t *testing.T) {

	cleanModel(t)
	record := stubServe(t, nil)

	err := run([]string{"-port", "8080"})
	if err == nil {
		t.Fatal("run() error = nil, want a refusal of -port")
	}
	if record.called {
		t.Error("serve was called although -port is not an option of the reporter")
	}
	if !strings.Contains(err.Error(), "-port") {
		t.Errorf("the refusal does not name the option: %q", err)
	}
}
