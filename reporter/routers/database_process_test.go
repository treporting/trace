//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"

	model "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// a reporter reading a database: its configuration offers no processes, and a
// request that names a process is answered with the head of the project, as
// one that names none
//
// @implements TC_204@1.2.1
func Test_ADatabaseOffersNoProcessAndAnswersWithItsHead(t *testing.T) {

	newSyntheticData(t)
	store, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if _, err := store.Write(model.SyntheticData); err != nil {
		t.Fatalf("Write: %v", err)
	}
	was := model.Data
	t.Cleanup(func() { model.Data = was })

	configuration := func() map[string]json.RawMessage {
		t.Helper()
		app := newApp(http.MethodPut, "/api/v1/configuration", GetConfiguration)
		req := httptest.NewRequest(http.MethodPut, "/api/v1/configuration?format=json",
			strings.NewReader(`{"organization":"`+testOrganization+`","rproject":"`+testRProject+`"}`))
		req.Header.Set("Content-Type", "application/json")
		status, body := do(t, app, req)
		if status != http.StatusOK {
			t.Fatalf("configuration: status %d: %s", status, body)
		}
		var answer map[string]json.RawMessage
		if err := json.Unmarshal([]byte(body), &answer); err != nil {
			t.Fatal(err)
		}
		return answer
	}
	table := func(process string) string {
		t.Helper()
		status, body := get(t, "/api/v1/maturity/requirements", GetRequirements,
			testFilterQuery+"&level=r1&format=json"+process)
		if status != http.StatusOK {
			t.Fatalf("table%s: status %d: %s", process, status, body)
		}
		return body
	}

	//	generated and in memory, the processes are offered
	model.Data = model.Memory{}
	if offered := string(configuration()["processes"]); offered == "" || offered == "null" || offered == "[]" {
		t.Fatalf("in memory the configuration offers %q - the rest would pass on nothing", offered)
	}

	model.Data = sqlstore.Source{Store: store, Name: "sqlite"}
	if offered := string(configuration()["processes"]); offered != "" && offered != "null" && offered != "[]" {
		t.Errorf("out of a database the configuration offers the processes %s", offered)
	}
	if asNone, asMedical := table(""), table("&process=medical"); asMedical != asNone {
		t.Errorf("out of a database a request naming medical answers otherwise than one naming none:\n%.200s\n%.200s",
			asMedical, asNone)
	}
}
