//go:build unit

package storage

import (
	"strings"
	"testing"
)

// columnsFor is the head's columns, by the names a test names.
//
//	The tests used to build a header of names and read a cell off a named
//	field of the row. Both come off the column now: its name indexes the
//	states the trace built, its key is where the cell went.
func columnsFor(t *testing.T, names ...string) Head {
	t.Helper()

	return headerOf(t, strings.Join(names, ","))
}

// cellAt is what a row carries for the column with this name.
func cellAt(t *testing.T, row *ReactTraceRow, name string) string {
	t.Helper()

	key := columnKey(name)
	if key == "" {
		t.Fatalf("no column called %q", name)
	}
	if row == nil {
		t.Fatal("no row to read a cell off")
	}
	return row.Cells[key]
}

// the summary adds up what the cells carry, column by column
//
//	A cell is "draft=8, missingTestcase=4" - the states of what hangs under the
//	object, each with how many - and the column says the same over every row.
//	Counting the cells that carry something would have answered a question
//	nobody asked: three rows have a SWE.1, and how much is in them is what the
//	table is for.
func Test_TheSummaryAddsUpTheContents(t *testing.T) {

	//	the head in the order the table has it
	//
	//	A prefix of HeaderASPICE and not five names of its own invention,
	//	which is what setValue needed: it put a value into the field at the
	//	position of the level in the head, so a short head would have landed
	//	SWE.1 in the SYS.3 field and this would have measured the wrong
	//	column. A cell goes under its column's key now and any five would do -
	//	kept as it is because the test says what it says, not because it has
	//	to.
	header := []string{"SYS.1", "SYS.2", "SYS.3", "SYS.3=SWE.1", "SWE.1"}

	table := EdgedbTraceTable{
		Header: columnsFor(t, header...),
		Rows: []EdgedbTraceRow{
			{Mode: "r-1", States: byKey(map[string]string{
				"SYS.1": "draft=1",
				"SYS.2": "draft=2,approved=1",
				"SWE.1": "draft=8,missingTestcase=4",
			})},
			{Mode: "r-2", States: byKey(map[string]string{
				"SYS.1": "draft=3",
				"SYS.2": "approved=5",
				"SWE.1": "draft=2",
			})},
		},
	}

	out := WriteMaturityToObjectJson(&table, columnsFor(t, header...), 1)

	if out.Summary == nil {
		t.Fatal("no summary in the answer")
	}

	//	the keys keep the order they first appeared in, so the summary reads
	//	like the cells above it
	for _, k := range []struct{ column, got, want string }{
		{"SYS.1", cellAt(t, out.Summary, "SYS.1"), "draft=4"},
		{"SYS.2", cellAt(t, out.Summary, "SYS.2"), "draft=2, approved=6"},
		{"SWE.1", cellAt(t, out.Summary, "SWE.1"), "draft=10, missingTestcase=4"},
	} {
		if k.got != k.want {
			t.Errorf("%s sums to %q, want %q", k.column, k.got, k.want)
		}
	}

	//	the first column names the row, and the count of rows is the one thing
	//	there is to say about it
	if out.Summary.Row != len(out.Rows) || out.Summary.ObjectKey != "" || out.Summary.Feature != "" {
		t.Errorf("summary row = %d, object_key %q, feature %q, want %d and no name", out.Summary.Row,
			out.Summary.ObjectKey, out.Summary.Feature, len(out.Rows))
	}
}

// a part that is not "name=number" is left out rather than guessed at
//
//	format 0 writes "name = state" for the row that carries the names, and a
//	state is not a number. Counting it as one would put a 1 into a column of
//	hundreds and nothing would say where it came from.
func Test_TheSummaryLeavesOutWhatIsNotANumber(t *testing.T) {

	table := EdgedbTraceTable{
		Header: headerOf(t, "SYS.1,SYS.2"),
		Rows: []EdgedbTraceRow{
			{Mode: "r-1", States: byKey(map[string]string{
				"SYS.1": "SYS 1.1 = approved",
				"SYS.2": "draft=2",
			})},
			{Mode: "r-2", States: byKey(map[string]string{
				"SYS.1": "approved",
				"SYS.2": "draft=1",
			})},
		},
	}

	out := WriteMaturityToObjectJson(&table, columnsFor(t, "SYS.1", "SYS.2"), 1)

	if out.Summary == nil {
		t.Fatal("no summary in the answer")
	}
	if cellAt(t, out.Summary, "SYS.1") != "" {
		t.Errorf("SYS.1 carries no counts and sums to %q, want nothing", cellAt(t, out.Summary, "SYS.1"))
	}
	if cellAt(t, out.Summary, "SYS.2") != "draft=3" {
		t.Errorf("SYS.2 sums to %q, want %q", cellAt(t, out.Summary, "SYS.2"), "draft=3")
	}
}

// a column nobody reached says nothing, and says it for every header there is
//
//	An empty column is the thing worth seeing. It is empty here rather than
//	zero, because zero of what - the states are not known until a row carries
//	one.
func Test_TheSummaryCoversEveryColumn(t *testing.T) {

	table := EdgedbTraceTable{
		Header: headerOf(t, "SYS.1,SYS.2,SYS.3"),
		Rows: []EdgedbTraceRow{
			{Mode: "r-1", States: byKey(map[string]string{"SYS.1": "draft=1"})},
		},
	}

	out := WriteMaturityToObjectJson(&table, columnsFor(t, "SYS.1", "SYS.2", "SYS.3"), 1)

	if out.Summary == nil {
		t.Fatal("no summary in the answer")
	}
	if cellAt(t, out.Summary, "SYS.1") != "draft=1" {
		t.Errorf("SYS.1 sums to %q, want %q", cellAt(t, out.Summary, "SYS.1"), "draft=1")
	}
	if cellAt(t, out.Summary, "SYS.2") != "" || cellAt(t, out.Summary, "SYS.3") != "" {
		t.Errorf("a column nobody reached says %q and %q, want nothing",
			cellAt(t, out.Summary, "SYS.2"), cellAt(t, out.Summary, "SYS.3"))
	}
}

// the first row of a feature table becomes its summary row
//
//	It opened the table with the totals of that one feature and then listed
//	what hangs under it. With a summary row drawn over and under the table it
//	stood there twice.
func Test_TheFirstRowBecomesTheSummary(t *testing.T) {

	table := EdgedbTraceTable{
		Header: headerOf(t, "SYS.1,SYS.2"),
		Rows: []EdgedbTraceRow{
			{Mode: "feature-1.10", Feature: true, States: byKey(map[string]string{
				"SYS.1": "draft=3", "SYS.2": "draft=9",
			})},
			{Mode: "", Names: byKey(map[string]string{"SYS.1": "SYS 1.28"}),
				States: byKey(map[string]string{"SYS.1": "draft"})},
			{Mode: "", Names: byKey(map[string]string{"SYS.1": "SYS 1.29"}),
				States: byKey(map[string]string{"SYS.1": "draft"})},
		},
	}

	out := WriteMaturityToObjectJson(&table, columnsFor(t, "SYS.1", "SYS.2"), 0)
	before := len(out.Rows)
	out.LiftFirstRowIntoSummary()

	if len(out.Rows) != before-1 {
		t.Errorf("the table kept %d of %d rows, want %d", len(out.Rows), before, before-1)
	}
	if out.Summary == nil {
		t.Fatal("no summary after lifting")
	}
	if out.Summary.Feature != "feature-1.10" || out.Summary.Row != len(out.Rows) {
		t.Errorf("the summary is named %q with row %d, want the feature and %d", out.Summary.Feature, out.Summary.Row, len(out.Rows))
	}
	if cellAt(t, out.Summary, "SYS.1") != "draft=3" || cellAt(t, out.Summary, "SYS.2") != "draft=9" {
		t.Errorf("the summary carries %q and %q, want the totals of the first row",
			cellAt(t, out.Summary, "SYS.1"), cellAt(t, out.Summary, "SYS.2"))
	}
	for _, row := range out.Rows {
		if row.Feature == "feature-1.10" {
			t.Error("the feature row is still in the table")
		}
	}
}

// lifting an empty table leaves it empty rather than reaching past the end
func Test_LiftingAnEmptyTableIsQuiet(t *testing.T) {

	var out ReactTraceTable
	out.LiftFirstRowIntoSummary()

	if out.Summary != nil {
		t.Errorf("an empty table produced a summary: %+v", out.Summary)
	}
}

// a table of peers keeps all of them
//
//	The functions view lists one row per feature, each with its own totals and
//	no opening row. Lifting there took the first feature out of the table and
//	called it the summary.
func Test_LiftingLeavesATableOfPeersAlone(t *testing.T) {

	table := EdgedbTraceTable{
		Header: headerOf(t, "SYS.1"),
		Rows: []EdgedbTraceRow{
			{Mode: "feature-1.1", States: byKey(map[string]string{"SYS.1": "draft=3"})},
			{Mode: "feature-1.2", States: byKey(map[string]string{"SYS.1": "draft=3"})},
			{Mode: "feature-1.3", States: byKey(map[string]string{"SYS.1": "draft=3"})},
		},
	}

	out := WriteMaturityToObjectJson(&table, columnsFor(t, "SYS.1"), 1)
	summed := out.Summary
	out.LiftFirstRowIntoSummary()

	if len(out.Rows) != 3 {
		t.Errorf("the table kept %d of 3 features", len(out.Rows))
	}
	if out.Summary != summed {
		t.Error("the summary was replaced by the first feature's row")
	}
	if out.Summary == nil || cellAt(t, out.Summary, "SYS.1") != "draft=9" {
		t.Errorf("the summary says %v, want the sum over the three",
			out.Summary)
	}
}

// a cell does not end in the separator it is stored with
//
//	The feature table showed "SYS 4.1, SYS 4.2,  = stable, stable, " - one
//	comma too many in front of the "=" and one at the end. Names and States
//	hold a comma after every entry rather than between them, because the
//	duplicate checks in trace.go read it: Contains(names, key+",") is what
//	keeps "SYS 4.1" apart from "SYS 4.11". So the list keeps its terminator
//	and the display drops it.
//
//	The header is the real one, because setValue writes to the field at the
//	header's position: a header of its own invention would put SYS.4 TC into
//	the SYS.2 field and the test would be reading the wrong column.
func Test_ACellDoesNotEndInItsSeparator(t *testing.T) {

	header := namesOf(HeaderASPICE)

	table := EdgedbTraceTable{
		Header: columnsFor(t, header...),
		Rows: []EdgedbTraceRow{
			{Mode: "", Names: byKey(map[string]string{
				"SYS.3":    "SYS 3.1,",
				"SYS.4 TC": "SYS 4.1,SYS 4.2,",
			}), States: byKey(map[string]string{
				"SYS.3":    "approved,",
				"SYS.4 TC": "stable,stable,",
			})},
		},
	}

	//	format 0 is the one that writes "names = states", which is what the
	//	table shows once a single feature is picked
	out := WriteMaturityToObjectJson(&table, columnsFor(t, header...), 0)

	if len(out.Rows) != 1 {
		t.Fatalf("the answer carries %d rows, want 1", len(out.Rows))
	}

	for _, f := range []struct{ column, got, want string }{
		{"SYS.3", cellAt(t, &out.Rows[0], "SYS.3"), "SYS 3.1 = approved"},
		{"SYS.4 TC", cellAt(t, &out.Rows[0], "SYS.4 TC"), "SYS 4.1, SYS 4.2 = stable, stable"},
	} {
		if f.got != f.want {
			t.Errorf("%s reads %q, want %q", f.column, f.got, f.want)
		}
	}
}

// an entry whose state is empty keeps its place
//
//	The states stand in the order of the names beside them, so a comma with
//	nothing in front of it is a testcase that has no state - worth seeing, and
//	dropping it would move every state after it one name to the left.
func Test_AnEmptyStateKeepsItsPlace(t *testing.T) {

	table := EdgedbTraceTable{
		Header: columnsFor(t, namesOf(HeaderASPICE)...),
		Rows: []EdgedbTraceRow{
			{Mode: "", Names: byKey(map[string]string{"SYS.4 TC": "SYS 4.1,SYS 4.2,SYS 4.3,"}),
				States: byKey(map[string]string{"SYS.4 TC": "stable,,stable,"})},
		},
	}

	out := WriteMaturityToObjectJson(&table, columnsFor(t, namesOf(HeaderASPICE)...), 0)

	want := "SYS 4.1, SYS 4.2, SYS 4.3 = stable, , stable"
	if cellAt(t, &out.Rows[0], "SYS.4 TC") != want {
		t.Errorf("the cell reads %q, want %q", cellAt(t, &out.Rows[0], "SYS.4 TC"), want)
	}
}

// byKey is a cell map written by level name, keyed on the column instead.
//
//	The trace fills these maps on the column's key since 2026-10-15 - the
//	data's level is resolved once, where the trace is built. A fixture written
//	by key would be unreadable, so it is written by name and resolved here.
func byKey(byName map[string]string) map[string]string {

	cells := make(map[string]string, len(byName))
	for name, value := range byName {
		cells[columnKey(name)] = value
	}
	return cells
}
