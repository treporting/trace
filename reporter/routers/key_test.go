//go:build unit

package routers

import (
	"encoding/json"
	"net/http"
	"testing"
)

// the table of a key: its level and the keys of its rows
type keyTable struct {
	Level string `json:"level"`
	Rows  []struct {
		ObjectKey string `json:"object_key"`
	} `json:"rows"`
}

// keyAnswer asks the requirements for a key, at a level or at none.
func keyAnswer(t *testing.T, key, level string) (int, string, keyTable) {
	t.Helper()

	query := "format=json&key=" + key + "&" + testFilterQuery
	if level != "" {
		query += "&level=" + level
	}
	status, body := get(t, "/api/v1/maturity/requirements", GetRequirements, query)
	var table keyTable
	if status == http.StatusOK {
		if err := json.Unmarshal([]byte(body), &table); err != nil {
			t.Fatalf("response is not a table: %v\n%s", err, body)
		}
	}
	return status, body, table
}

// a key and no level: the row of that key, at the level that holds it
//
// @implements TC_225@1.1.1
func Test_GetRequirements_KeyWithoutLevel(t *testing.T) {

	newSyntheticData(t)

	status, body, table := keyAnswer(t, "R3P1:1", "")
	if status != http.StatusOK {
		t.Fatalf("status %d, want %d: %s", status, http.StatusOK, body)
	}
	if table.Level != "r3" {
		t.Errorf("level %q, want r3", table.Level)
	}
	if len(table.Rows) != 1 || table.Rows[0].ObjectKey != "R3P1:1" {
		t.Errorf("rows %+v, want the one row of R3P1:1", table.Rows)
	}
}

// a key and the level that holds it: only the row of that key
//
// @implements TC_226@1.1.1
func Test_GetRequirements_KeyAtItsLevel(t *testing.T) {

	newSyntheticData(t)

	status, body, table := keyAnswer(t, "R3P1:1", "r3")
	if status != http.StatusOK {
		t.Fatalf("status %d, want %d: %s", status, http.StatusOK, body)
	}
	if table.Level != "r3" || len(table.Rows) != 1 || table.Rows[0].ObjectKey != "R3P1:1" {
		t.Errorf("level %q, rows %+v, want the one row of R3P1:1 at r3", table.Level, table.Rows)
	}
}

// a key and a level that does not hold it: no row, at that level
//
// @implements TC_227@1.1.1
func Test_GetRequirements_KeyAtAnotherLevel(t *testing.T) {

	newSyntheticData(t)

	status, body, table := keyAnswer(t, "R3P1:1", "r5")
	if status != http.StatusOK {
		t.Fatalf("status %d, want %d: %s", status, http.StatusOK, body)
	}
	if table.Level != "r5" || len(table.Rows) != 0 {
		t.Errorf("level %q, rows %+v, want no row at r5", table.Level, table.Rows)
	}
}

// a key the baseline holds at no level, and no level: refused, with the reason
//
// @implements TC_228@1.1.1
func Test_GetRequirements_KeyHeldNowhere(t *testing.T) {

	newSyntheticData(t)

	status, body, _ := keyAnswer(t, "R3P1:999999", "")
	if status != http.StatusNotFound {
		t.Fatalf("status %d, want %d: %s", status, http.StatusNotFound, body)
	}
	if body != "the baseline holds no requirement R3P1:999999" {
		t.Errorf("answered %q, want the key named", body)
	}
}

// a key at a level that is no level of requirements: refused
func Test_GetRequirements_KeyAtATestLevel(t *testing.T) {

	newSyntheticData(t)

	status, body, _ := keyAnswer(t, "R3P1:1", "r7tc")
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want %d: %s", status, http.StatusUnprocessableEntity, body)
	}
}
