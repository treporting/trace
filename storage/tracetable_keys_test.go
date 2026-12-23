//go:build unit

package storage

import (
	"regexp"
	"strings"
	"testing"
)

// A cell under ShapeKeys is the keys of its column in the rows below the
// subject, up to the next one, each once with its state; a name in brackets
// is a sum of tests and no key.
//
// @implements TC_9@1.1.1
func Test_KeysOfSubject(t *testing.T) {

	rows := []EdgedbTraceRow{
		{Mode: "UN_1", Names: map[string]string{}, States: map[string]string{}},
		{Names: map[string]string{"r2": "SYS_4,SYS_5,"}, States: map[string]string{"r2": "approved,draft,"}},
		{Names: map[string]string{"r2": "SYS_5,SYS_6,", "r2tc": "(TC),"}, States: map[string]string{"r2": "draft,approved,", "r2tc": "stable=2,"}},
		{Mode: "UN_2", Names: map[string]string{}, States: map[string]string{}},
		{Names: map[string]string{"r2": "SYS_9,"}, States: map[string]string{"r2": "review,"}},
	}
	for _, c := range []struct {
		subject   int
		key, want string
	}{
		{0, "r2", "SYS_4 = approved, SYS_5 = draft, SYS_6 = approved"},
		{0, "r2tc", ""},
		{3, "r2", "SYS_9 = review"},
		{3, "r1", ""},
	} {
		if got := keysOfSubject(rows, c.subject, c.key); got != c.want {
			t.Errorf("row %d, %s: %q, want %q", c.subject, c.key, got, c.want)
		}
	}
}

// the cells of a trace table, as a request with and one without the keys
// gets them
func cellsOf(t *testing.T, shape MaturityShape) []string {
	t.Helper()

	filterTrace := filterForTests(t)
	var out EdgedbTraceTable
	out.Header = filterTrace.Header
	ProcessRequirements(false, &out, []*EdgedbRequirement{requirementWithTests()}, filterTrace, "requirements")

	var cells []string
	for _, row := range WriteMaturityToObjectJson(&out, out.Header, shape).Rows {
		for _, cell := range row.Cells {
			if cell != "" {
				cells = append(cells, cell)
			}
		}
	}
	if len(cells) == 0 {
		t.Fatal("no cell holds anything; the rest of this test would pass on nothing")
	}
	return cells
}

// a request that does not ask for the keys: no cell names a key
//
// @implements TC_10@1.1.1
func Test_WithoutTheKeysNoCellNamesAKey(t *testing.T) {

	for _, cell := range cellsOf(t, ShapeTotals) {
		for _, key := range []string{"SWE 3.1", "TC.1", "TC.2", "TC.3", "TC.9", "TR.1", "TR.2"} {
			if strings.Contains(cell, key) {
				t.Errorf("cell %q names %s", cell, key)
			}
		}
	}
}

// a request that asks for the keys: no cell gives a count per state
//
// @implements TC_12@1.1.1
func Test_WithTheKeysNoCellCountsPerState(t *testing.T) {

	count := regexp.MustCompile(`^[^ =]+=[0-9]+$`)
	for _, cell := range cellsOf(t, ShapeKeys) {
		for _, part := range strings.Split(cell, ", ") {
			if count.MatchString(part) {
				t.Errorf("cell %q gives the count %q", cell, part)
			}
		}
	}
}
