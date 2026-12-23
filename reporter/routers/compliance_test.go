//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// the compliance of a release: a row per clause, each addressed, and its
// state read off what addresses it
//
// Three specs of five clauses, each named by one or two requirements of any
// level, since 2026-10-18. A row's state follows from its counts - open
// where none of its requirements is in the release, verified where every
// one there passed, addressed between - and the levels are said under the
// names of the process the request reads the data as.
//
// @implements TC_57@1.1.1, TC_59@1.1.1, TC_60@1.1.1, TC_61@1.1.1
func Test_GetComplianceAnswersEachClause(t *testing.T) {

	newSyntheticData(t)

	//	the standard from the data and the same whatever the process - a
	//	process is not a standard - the levels under the process's names
	for _, tt := range []struct{ process, name, standard string }{
		{"automotive", "SYS.1", "standard 1"},
		{"medical", "User Needs", "standard 1"},
	} {
		status, body := get(t, "/api/v1/maturity/compliance", GetCompliance,
			"format=json&"+testFilterQuery+"&process="+tt.process)
		if status != http.StatusOK {
			t.Fatalf("%s: status %d - %s", tt.process, status, body)
		}
		var rows []struct {
			Standard, Spec, Clause, Levels, Status string
			Addressed, Verified                    int
		}
		if err := json.Unmarshal([]byte(body), &rows); err != nil {
			t.Fatalf("%s: %v", tt.process, err)
		}
		if len(rows) != 15 {
			t.Fatalf("%s: %d rows, want fifteen clauses", tt.process, len(rows))
		}

		specs, named := map[string]int{}, false
		for _, row := range rows {
			specs[row.Spec]++
			want := "addressed"
			switch {
			case row.Addressed == 0:
				want = "open"
			case row.Verified == row.Addressed:
				want = "verified"
			}
			if row.Status != want {
				t.Errorf("%s %s: %d addressed, %d verified, status %q - want %q",
					tt.process, row.Clause, row.Addressed, row.Verified, row.Status, want)
			}
			if strings.Contains(row.Levels, tt.name+":") {
				named = true
			}
		}
		if rows[0].Standard != tt.standard {
			t.Errorf("%s: the first clause is of %q, want %q", tt.process, rows[0].Standard, tt.standard)
		}
		if len(specs) != 3 {
			t.Errorf("%s: clauses of %d standards, want three: %v", tt.process, len(specs), specs)
		}
		if !named {
			t.Errorf("%s: no clause names a level %q - the levels are said under the head's names", tt.process, tt.name)
		}
		t.Logf("%s: %+v", tt.process, rows[0])
	}

	//	the csv, with its header
	status, body := get(t, "/api/v1/maturity/compliance", GetCompliance, "format=csv&"+testFilterQuery)
	if status != http.StatusOK || !strings.HasPrefix(body, "standard;spec;clause;text;levels") {
		t.Errorf("csv: status %d, begins %.40q", status, body)
	}

	//	a key it cannot answer without
	if status, _ := get(t, "/api/v1/maturity/compliance", GetCompliance,
		"format=json&organization="+testOrganization); status != http.StatusUnprocessableEntity {
		t.Errorf("without rproject: status %d, want 422", status)
	}
}

// a bar per release, holding what that release's table shows
//
// @implements TC_63@1.1.1, TC_64@1.1.1
func Test_GetComplianceStatesCountsEachRelease(t *testing.T) {

	newSyntheticData(t)

	status, body := get(t, "/api/v1/maturity/compliance/states", GetComplianceStates,
		"format=json&organization="+testOrganization+"&rproject="+testRProject+"&lproject=*&library=*")
	if status != http.StatusOK {
		t.Fatalf("status %d - %s", status, body)
	}
	var bars []struct {
		Name                             string
		Open, Addressed, Verified, Total int
	}
	if err := json.Unmarshal([]byte(body), &bars); err != nil {
		t.Fatal(err)
	}
	if len(bars) == 0 {
		t.Fatal("no bar")
	}
	for _, bar := range bars {
		if bar.Total != 15 || bar.Open+bar.Addressed+bar.Verified != bar.Total {
			t.Errorf("release %s: %d open, %d addressed, %d verified of %d", bar.Name, bar.Open, bar.Addressed, bar.Verified, bar.Total)
		}
	}
	t.Logf("%+v", bars)
}
