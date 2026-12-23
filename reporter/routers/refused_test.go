//go:build unit

package routers

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/trace/storage"
)

// recorded is what the logger writes while do runs.
func recorded(t *testing.T, do func()) string {
	t.Helper()

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	was := os.Stdout
	os.Stdout = writer
	do()
	os.Stdout = was
	_ = writer.Close()
	out, _ := io.ReadAll(reader)
	return string(out)
}

// unreachable is a source whose every read fails, as gel's does while the
// instance is down.
type unreachable struct{ model.Source }

func (unreachable) Hierarchy() ([]model.Organization, error) {
	return nil, errors.New("the instance cannot be reached")
}

// A read of the data that fails is answered not available with the reason,
// and recorded with its time, the request and the error the source gave.
//
// @implements TC_123@2.1.1, TC_127@2.1.1
func Test_AFailedReadIsRecordedWithTheRequest(t *testing.T) {

	was := model.Data
	model.Data = unreachable{}
	t.Cleanup(func() { model.Data = was })

	query := "format=json&organization=o&rproject=p&release=r&lproject=*&library=*" +
		"&level=r1&launch=*&platform=*&stream=*"
	var status int
	var body string
	log := recorded(t, func() {
		status, body = get(t, "/api/v1/maturity/requirements", GetRequirements, query)
	})
	if status != http.StatusServiceUnavailable {
		t.Fatalf("status %d, want 503", status)
	}
	if body != "the data source cannot be read" {
		t.Errorf("the answer is %q, want the reason", body)
	}
	for _, want := range []string{"time=", "level=ERROR", "GET /api/v1/maturity/requirements?" + query,
		"the instance cannot be reached"} {
		if !strings.Contains(log, want) {
			t.Errorf("no %q in the record:\n%s", want, log)
		}
	}
}

// A refused request is recorded with the request and the reason it was
// given, also where a middleware refused it.
//
// @verifies SR_67@1.2.1
func Test_ARefusalIsRecordedWithItsReason(t *testing.T) {

	app := fiber.New()
	app.Use(LogRefusals)
	app.Use(RefuseAnUnknownKey)
	app.Get("/api/v1/maturity/requirements", GetRequirements)

	for query, reason := range map[string]string{
		"format=json&bogus=1": "unknown parameter=bogus",
		"format=json&organization=o&rproject=p&release=r&lproject=*&library=*&level=r1&launch=*" +
			"&platform=*&stream=*&keys=maybe": "unknown value on parameter=keys",
	} {
		log := recorded(t, func() {
			response, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/maturity/requirements?"+query, nil))
			if err != nil {
				t.Fatal(err)
			}
			_ = response.Body.Close()
		})
		for _, want := range []string{"level=WARN", "refused", query, reason} {
			if !strings.Contains(log, want) {
				t.Errorf("no %q in the record:\n%s", want, log)
			}
		}
	}
}
