//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// a trace with several rows: a summary row whose every column is the total of
// that column over the rows
//
//	Added up here from the rows as answered, state by state, and held against
//	the summary of every column the head names.
//
// @implements TC_219@1.1.1
func Test_TheSummaryRowIsTheTotalOfEachColumn(t *testing.T) {

	newSyntheticData(t)

	status, body := get(t, "/api/v1/maturity/requirements", GetRequirements, testFilterQuery+"&level=r1&format=json")
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, body)
	}
	var answer struct {
		Rows    []map[string]any `json:"rows"`
		Summary map[string]any   `json:"summary"`
	}
	if err := json.Unmarshal([]byte(body), &answer); err != nil {
		t.Fatal(err)
	}
	if len(answer.Rows) < 2 {
		t.Fatalf("%d rows; the summary of one row is that row", len(answer.Rows))
	}

	//	a cell as its counts per state: "approved=2, draft=1"
	counts := func(cell string) map[string]int {
		out := map[string]int{}
		for _, part := range strings.Split(cell, ",") {
			name, count, found := strings.Cut(strings.TrimSpace(part), "=")
			if n, err := strconv.Atoi(strings.TrimSpace(count)); found && err == nil {
				out[strings.TrimSpace(name)] += n
			}
		}
		return out
	}

	totals := map[string]map[string]int{}
	for _, row := range answer.Rows {
		for key, value := range row {
			cell, isText := value.(string)
			if !isText {
				continue
			}
			if totals[key] == nil {
				totals[key] = map[string]int{}
			}
			for state, n := range counts(cell) {
				totals[key][state] += n
			}
		}
	}

	summed := 0
	for key, want := range totals {
		if len(want) == 0 {
			continue
		}
		cell, _ := answer.Summary[key].(string)
		got := counts(cell)
		for state, n := range want {
			if got[state] != n {
				t.Errorf("column %s: the summary says %s=%d, the rows add up to %d", key, state, got[state], n)
			}
		}
		for state := range got {
			if _, there := want[state]; !there {
				t.Errorf("column %s: the summary counts %s, no row does", key, state)
			}
		}
		summed++
	}
	if summed < 3 {
		t.Errorf("%d columns with counts; the rest would pass on nothing", summed)
	}
}
