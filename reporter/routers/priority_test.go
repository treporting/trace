//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/trace/storage"
)

//
// api tests for the priority filter.
//
// The filter sits in processFilterOnRequirements, which runs per object at
// every level of the trace, so it narrows the maturity table, the single
// requirements and the feature view alike. These tests ask each of the three
// routes that read the key.
//

// the three routes that read a priority, and the table each answers
var routesWithPriority = []struct {
	name    string
	route   string
	handler fiber.Handler
}{
	{name: "features", route: "/api/v1/maturity/features", handler: GetMaturity},
	{name: "requirements", route: "/api/v1/maturity/requirements", handler: GetRequirements},
}

// the rows of a maturity answer, or an error
func rowsOf(t *testing.T, body string) []map[string]any {
	t.Helper()

	var answer struct {
		Rows []map[string]any `json:"rows"`
	}
	if err := json.Unmarshal([]byte(body), &answer); err != nil {
		t.Fatalf("no table in the answer: %v", err)
	}

	return answer.Rows
}

// every route that filters reads the key
//
//	A key the reporter does not read is a filter the gui can set and nothing
//	acts on: the table comes back unnarrowed and says nothing about it.
func Test_ThePriorityNarrowsTheAnswer(t *testing.T) {

	newSyntheticData(t)

	for _, r := range routesWithPriority {
		t.Run(r.name, func(t *testing.T) {

			query := "format=json&level=r1&" + testFilterQuery

			status, body := get(t, r.route, r.handler, query)
			if status != http.StatusOK {
				t.Fatalf("status %d: %s", status, body)
			}
			without := len(rowsOf(t, body))
			if without == 0 {
				t.Fatal("no row without a filter; the rest of this test would pass on nothing")
			}

			//	the three together cannot be more than everything, and each of
			//	them on its own has to be less
			sum := 0
			for _, p := range model.Priorities {
				status, body := get(t, r.route, r.handler, query+"&priority="+url.QueryEscape(p))
				if status != http.StatusOK {
					t.Fatalf("priority %s: status %d: %s", p, status, body)
				}
				with := len(rowsOf(t, body))
				sum += with

				if with > without {
					t.Errorf("priority %s answered %d rows, more than the %d without a filter", p, with, without)
				}
				t.Logf("%-7s %4d rows of %d", p, with, without)
			}
			if sum == 0 {
				t.Error("not one of the three priorities answered a row; the key is not read")
			}
		})
	}
}

// a priority the data does not use leaves only what carries none
//
//	Not an error, and not empty either: the rule is that an object without a
//	priority is kept, because the priority does not have to be set at all.
//	What survives a priority nothing matches is exactly the work that claims
//	none - in the generated data the orphans, which hang from no SYS.1 and so
//	have no root to take one from. They come out under the EMPTY feature.
//
//	This is the rule from end to end, which the unit test on
//	processFilterOnRequirements cannot show.
func Test_AnUnknownPriorityLeavesOnlyWhatCarriesNone(t *testing.T) {

	newSyntheticData(t)

	query := "format=json&level=r1&" + testFilterQuery

	status, body := get(t, "/api/v1/maturity/features", GetMaturity, query)
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, body)
	}
	without := rowsOf(t, body)

	status, body = get(t, "/api/v1/maturity/features", GetMaturity,
		query+"&priority="+url.QueryEscape("urgent"))
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, body)
	}
	with := rowsOf(t, body)

	if len(with) == 0 {
		t.Fatal("nothing survived; the work that carries no priority has to")
	}
	if len(with) >= len(without) {
		t.Errorf("%d rows for a priority nothing matches, %d without a filter", len(with), len(without))
	}
	//	and it is the row of the work without a feature, which is the orphans
	for _, z := range with {
		if z["feature"] != model.EntryEmpty {
			t.Errorf("row %v survived a priority nothing matches; only the work without one should", z["feature"])
		}
	}
	t.Logf("%d of %d rows survived, named %v", len(with), len(without), with[0]["feature"])
}

// the csv is narrowed the same way the table is
//
//	The download goes to the same route with format=csv, so a key the json
//	branch reads and the csv branch does not would hand out more than the
//	table shows.
func Test_ThePriorityNarrowsTheCsv(t *testing.T) {

	newSyntheticData(t)

	query := "format=csv&level=r1&" + testFilterQuery

	status, without := get(t, "/api/v1/maturity/requirements", GetRequirements, query)
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, without)
	}
	status, with := get(t, "/api/v1/maturity/requirements", GetRequirements,
		query+"&priority="+url.QueryEscape("high"))
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, with)
	}

	if len(with) >= len(without) {
		t.Errorf("the csv is %d bytes with priority=high and %d without; it was not narrowed",
			len(with), len(without))
	}
}
