//go:build unit

package storage

// Does the flat head say the same thing as the four places it replaces?
//
//	The head stood in four of them until 2026-10-14 and none could see the
//	others: the HeaderASPICE constant, the json tags of ReactTraceRow, the
//	positions in setValue, and referenceColumns in the viewer. The first three
//	are held against each other here; TableMaturity.test.js holds the fourth.

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// namesOf is what a header calls its columns, in order.
func namesOf(header []NamedColumn) []string {

	names := make([]string, 0, len(header))
	for _, column := range header {
		names = append(names, column.Name)
	}
	return names
}

func Test_ColumnsOfHeaderCoversHeaderASPICE(t *testing.T) {

	columns, err := ColumnsOfHeader(HeaderASPICE)
	if err != nil {
		t.Fatalf("ColumnsOfHeader(HeaderASPICE): %v", err)
	}

	wanted := namesOf(HeaderASPICE)
	if len(columns) != len(wanted) {
		t.Fatalf("%d columns for %d header entries", len(columns), len(wanted))
	}

	for at, column := range columns {
		if column.At != int64(at) {
			t.Errorf("column %q is at %d, want %d", column.Name, column.At, at)
		}
		if column.Name != wanted[at] {
			t.Errorf("column %d is %q, want %q", at, column.Name, wanted[at])
		}
		if column.Key == "" {
			t.Errorf("column %q has no key", column.Name)
		}
		//	sys, swe or both, or risk - the hazard and its measure since
		//	2026-10-18
		if !slices.Contains([]string{"sys", "swe", "sys,swe", "risk", "norm"}, column.Views) {
			t.Errorf("column %q stands in views=%q, want sys, swe, sys,swe, risk or norm", column.Name, column.Views)
		}
	}
}

// The list spells the string it was read from, so putting the head into the
// database and reading it back is not a change of what the table shows.
func Test_HeaderOfColumnsSpellsItBack(t *testing.T) {

	columns, err := ColumnsOfHeader(HeaderASPICE)
	if err != nil {
		t.Fatalf("ColumnsOfHeader(HeaderASPICE): %v", err)
	}

	header, err := HeaderOfColumns(columns)
	if err != nil {
		t.Fatalf("HeaderOfColumns: %v", err)
	}
	if wanted := strings.Join(namesOf(HeaderASPICE), ","); header != wanted {
		t.Errorf("read back\n\t%q\nwant\n\t%q", header, wanted)
	}
}

// A row carries one cell per column of the head, under that column's key.
//
//	ReactTraceRow had nineteen named fields and setValue chose one by the
//	position of the level in the head, so the head could not be shorter or
//	longer than the struct. Held here over a head of seven, which the old
//	shape could not answer at all: the nineteen fields were written from
//	position 0 up and the row came back with twelve empty ones.
func Test_ARowCarriesOneCellPerColumn(t *testing.T) {

	columns := headerOf(t, "SYS.1,SYS.2,SYS.3,SYS.3=SWE.1,SWE.1,SWE.2,SWE.3")

	//	one row with a state in every column of that head
	//
	//	Keyed on the key, which is how the trace fills these maps since
	//	2026-10-15: the data's level is resolved to a column once, and the
	//	table reads the cell by that column's key.
	states := map[string]string{}
	for _, column := range columns {
		states[column.Key] = "draft,"
	}
	table := EdgedbTraceTable{
		Header: headerOf(t, "SYS.1,SYS.2,SYS.3,SYS.3=SWE.1,SWE.1,SWE.2,SWE.3"),
		Rows:   []EdgedbTraceRow{{Mode: "feature-1", States: states}},
	}

	out := WriteMaturityToObjectJson(&table, columns, 1)
	if len(out.Rows) != 1 {
		t.Fatalf("%d rows, want 1", len(out.Rows))
	}

	row := out.Rows[0]
	if len(row.Cells) != len(columns) {
		t.Errorf("the row carries %d cells, want one per column of the head (%d)",
			len(row.Cells), len(columns))
	}
	for _, column := range columns {
		if row.Cells[column.Key] != "draft" {
			t.Errorf("column %q reads %q under key=%q, want %q",
				column.Name, row.Cells[column.Key], column.Key, "draft")
		}
	}

	//	and the head the answer names is that head
	if len(out.Header) != len(columns) {
		t.Errorf("the answer names %d columns, want %d", len(out.Header), len(columns))
	}
}

// The json is flat: a cell is read as row[key].
//
//	The grid takes the key of a column and reads the row under it, so the
//	cells cannot sit in an object of their own. They were nineteen fields with
//	json tags before, which is the shape this has to keep.
func Test_ARowIsWrittenFlat(t *testing.T) {

	row := ReactTraceRow{ID: 3, Mode: "feature-1",
		Cells: map[string]string{"r1": "draft=2", "r7a": "", "r4": "approved=1"}}

	written, err := json.Marshal(row)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var flat map[string]interface{}
	if err := json.Unmarshal(written, &flat); err != nil {
		t.Fatalf("the row is not an object: %v", err)
	}

	for key, want := range map[string]interface{}{
		"id": float64(3), "mode": "feature-1", "r1": "draft=2", "r4": "approved=1",
	} {
		if flat[key] != want {
			t.Errorf("row[%q] = %v, want %v", key, flat[key], want)
		}
	}
	//	an empty cell is left out, the way omitempty left it out
	if _, there := flat["r7a"]; there {
		t.Errorf("an empty cell was written: %s", written)
	}

	//	and it reads back
	var again ReactTraceRow
	if err := json.Unmarshal(written, &again); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if again.ID != 3 || again.Mode != "feature-1" || again.Cells["r1"] != "draft=2" {
		t.Errorf("read back %+v, want the row that went in", again)
	}
}

// A column keyed "id" or "mode" is refused rather than written over the row's
// own name for something else.
//
//	The keys come out of a database now, so one of them can be anything. A
//	cell keyed "mode" would have replaced the row's first column - the name it
//	is listed by - and the table would show a state where the feature stands.
func Test_ARowRefusesAColumnKeyedLikeItsOwnFields(t *testing.T) {

	for _, key := range []string{"id", "mode"} {
		row := ReactTraceRow{ID: 1, Mode: "feature-1", Cells: map[string]string{key: "draft=2"}}
		if _, err := json.Marshal(row); err == nil {
			t.Errorf("a column keyed %q was written, want an error", key)
		}
	}
}

// A column the bridge does not know is refused rather than written somewhere.
//
//	setValue started at position 0 and only moved on a match, so a level the
//	head did not name landed in the first column - SYS.1 - and the table
//	showed it there without a word. There is no position to fall back to any
//	more, and the list refuses the name before a cell is written at all.
func Test_ColumnsOfHeaderRefusesAnUnknownColumn(t *testing.T) {

	if _, err := ColumnsNamedIn(HeaderASPICE, "SYS.1,SWE.9 TC"); err == nil {
		t.Error("a name the header does not have was accepted, want an error")
	}
	//	a name of another header is no better: "LLT TC" is HeaderAirborne's,
	//	and HeaderASPICE has no column of that name
	if _, err := ColumnsNamedIn(HeaderASPICE, "LLT TC"); err == nil {
		t.Error("a name of another header was accepted, want an error")
	}
	if _, err := ColumnsOfHeader([]NamedColumn{{Key: "r9", Name: "SWE.9"}}); err == nil {
		t.Error("a key no column has was accepted, want an error")
	}
}

// A column whose name holds a comma cannot be spelled into the header string.
//
//	The constant could not hold one. A list in a database can, and the string
//	is still what the viewer splits - so it is refused where it is joined
//	rather than split wrongly at the far end.
func Test_HeaderOfColumnsRefusesACommaInAName(t *testing.T) {

	columns := []EdgedbHeader{
		{At: 0, Name: "SYS.1", Key: "r1", Views: "sys"},
		{At: 1, Name: "SWE.4 TC, MiL", Key: "r7tc", Views: "swe"},
	}

	if _, err := HeaderOfColumns(columns); err == nil {
		t.Error("a column name with a comma was joined, want an error")
	}
}

// allColumns and keyColumns are the same columns.
//
//	keyColumns is the vocabulary; allColumns is the tests' list of it with a
//	name for each. A key allColumns has that keyColumns does not is a column
//	ColumnsOfHeader refuses, and a key of keyColumns it leaves out is one no
//	test can name. And it names each key once.
func Test_AllColumnsAreTheVocabulary(t *testing.T) {

	named := map[string]int{}
	for _, column := range allColumns {
		named[column.Key]++
		if _, known := keyColumns[column.Key]; !known {
			t.Errorf("allColumns names %q (%s), which keyColumns does not have", column.Key, column.Name)
		}
	}
	for key, n := range named {
		if n > 1 {
			t.Errorf("allColumns names column %q %d times", key, n)
		}
	}
	for key := range keyColumns {
		if named[key] == 0 {
			t.Errorf("column %q is in keyColumns and not in allColumns", key)
		}
	}
}

// A header calls each of its columns by one name, and no name means two.
//
//	Head.KeyOf takes the first column of a name. Two columns of one name in a
//	head would make the second unreachable - its data would resolve to the
//	first, silently.
func Test_AHeaderUsesEachNameOnce(t *testing.T) {

	for _, each := range []struct {
		name   string
		header []NamedColumn
	}{
		{"allColumns", allColumns},
		{"HeaderASPICE", HeaderASPICE},
		{"SyntheticHeader", SyntheticHeader},
	} {
		seen := map[string]string{}
		for _, column := range each.header {
			if before, twice := seen[column.Name]; twice {
				t.Errorf("%s calls %q and %q both %q", each.name, before, column.Key, column.Name)
			}
			seen[column.Name] = column.Key
		}
	}
}

// A head resolves a name to its column, and only its own names.
func Test_AHeadResolvesItsOwnNames(t *testing.T) {

	head := Head(headerOf(t, "SYS.1,SWE.3,SWE.4 TC"))

	for name, want := range map[string]string{
		"SYS.1": "r1", "SWE.3": "r7", "SWE.4 TC": "r7tc",
		//	not in this head, though other heads have them
		"SWE.5 TC": "", "SYS.2": "", "": "",
	} {
		if got := head.KeyOf(name); got != want {
			t.Errorf("KeyOf(%q) = %q, want %q", name, got, want)
		}
	}

	if !head.Has("r7") || head.Has("r2") || head.Has("") {
		t.Error("Has answers for the wrong columns")
	}
}

// What the data carries and the head does not name is counted, and nothing
// else.
func Test_UnmappedLevelsAreTheOnesTheHeadDoesNotName(t *testing.T) {

	head := Head(headerOf(t, "SYS.1,SWE.3"))
	unmapped := head.UnmappedLevels(map[string]int{
		"SYS.1": 5, "SWE.3": 800, "SYS.4 TR": 12, "UnitTest": 3,
	})

	if len(unmapped) != 2 || unmapped["SYS.4 TR"] != 12 || unmapped["UnitTest"] != 3 {
		t.Errorf("unmapped = %v, want SYS.4 TR=12 and UnitTest=3", unmapped)
	}
	if got := head.UnmappedLevels(map[string]int{"SYS.1": 1}); len(got) != 0 {
		t.Errorf("unmapped = %v for data the head names, want none", got)
	}
}

// A header names each of its columns once.
//
//	Two columns under one key write into one cell and the second wins -
//	silently, so the table shows one and the other draws empty.
func Test_AHeaderNamesEachColumnOnce(t *testing.T) {

	for _, each := range []struct {
		name   string
		header []NamedColumn
	}{
		{"allColumns", allColumns},
		{"DefaultHeader", DefaultHeader},
		{"HeaderASPICE", HeaderASPICE},
	} {
		t.Run(each.name, func(t *testing.T) {

			columns, err := ColumnsOfHeader(each.header)
			if err != nil {
				t.Fatalf("%s cannot be read: %v", each.name, err)
			}

			seen := map[string]string{}
			for _, column := range columns {
				if before, twice := seen[column.Key]; twice {
					t.Errorf("column %q is named twice: %q and %q",
						column.Key, before, column.Name)
				}
				seen[column.Key] = column.Name
			}
		})
	}
}

// A key is a name a row can carry.
//
//	The row writes its cells flat - id, mode and one per cell - so a key that
//	is "id" or "mode" would stand over the row's own fields. MarshalJSON
//	refuses it, and this says so before any head is written rather than when
//	one is served.
func Test_NoKeyCollidesWithTheRowsOwnFields(t *testing.T) {

	for key := range keyColumns {
		if key == "id" || key == "mode" {
			t.Errorf("a column is keyed %q, which is the row's own name for something else", key)
		}
	}
}

// Every level a process header names is in the vocabulary.
//
//	A process whose header names a key keyColumns has no entry for cannot
//	be used at all: ColumnsOfHeader refuses it, so the project reads no head.
//	Held per header, so adding a process means adding it here - which is the
//	point. The bare SWE.6 of a project's configuration is the case this is for.
func Test_EveryProcessHeaderIsInTheVocabulary(t *testing.T) {

	headers := []struct {
		name   string
		header []NamedColumn
	}{
		{"allColumns", allColumns},
		{"DefaultHeader", DefaultHeader},
		{"HeaderASPICE", HeaderASPICE},
	}

	for _, each := range headers {
		t.Run(each.name, func(t *testing.T) {

			if _, err := ColumnsOfHeader(each.header); err != nil {
				t.Errorf("%s cannot be read: %v", each.name, err)
			}
		})
	}
}

// Every key says what its column is.
//
//	KindOfKey reads it, and the key is the only thing it reads. That is a
//	convention and conventions drift, so it is held here: a key carrying two
//	marks at once, or a declared column coming back unknown, is a finding.
func Test_EveryKeySaysWhatItIs(t *testing.T) {

	for key := range keyColumns {

		marks := 0
		for _, mark := range []string{"tr", "tp", "tc"} {
			if strings.Contains(key, mark) {
				marks++
			}
		}
		if marks > 1 {
			t.Errorf("%q carries %d of tr, ts and ti", key, marks)
		}

		if kind := KindOfColumn(key); kind == LevelUnknown {
			t.Errorf("%q comes back %s", key, kind)
		}
	}

	//	a key nobody has, and no key at all
	if kind := KindOfKey(""); kind != LevelUnknown {
		t.Errorf("an empty key came back %s", kind)
	}
	for _, key := range []string{"r9", "SWE.4 TC", "SYS.1"} {
		if kind := KindOfColumn(key); kind != LevelUnknown {
			t.Errorf("%q, which no column has, came back %s", key, kind)
		}
	}
}

// What each key is, written out.
//
//	By key and not by level, because the key is what decides it - a test that
//	went in by the name would be asking the question the wrong way round.
func Test_WhatTheKeysAre(t *testing.T) {

	for _, each := range []struct {
		key  string
		kind LevelKind
	}{
		{"r1", LevelRequirement},
		{"r7", LevelRequirement},
		{"sc1", LevelImplementation},
		{"oc1", LevelImplementation},
		{"mech1", LevelImplementation},
		{"hw1", LevelImplementation},
		{"r3tp", LevelTestprocedure},
		{"r7tc", LevelTestcase},
		{"r1tc", LevelTestcase},
		{"r7tr", LevelTestresult},
		{"r1tr", LevelTestresult},
		{"h1", LevelHazard},
		{"h2", LevelHazard},
		{"n1", LevelNormative},
		{"n", LevelUnknown},
		{"h", LevelUnknown},
		{"hx1", LevelUnknown},
		{"h1tr", LevelUnknown},

		//	what the search for marks made of keys nobody had thought of,
		//	until 2026-10-18: a requirement, something built, a result
		{"risk1", LevelUnknown},
		{"hl1", LevelUnknown},
		{"epic1", LevelUnknown},
		{"matrix1", LevelUnknown},
		{"i1", LevelUnknown},

		//	a mark, a prefix or a number short of a key, or one too many
		{"r", LevelUnknown},
		{"rts", LevelUnknown},
		{"r7tx", LevelUnknown},
		{"r7titr", LevelUnknown},
		{"rx7", LevelUnknown},
		{"sc", LevelUnknown},
		{"hwx", LevelUnknown},
		{"R1", LevelUnknown},
		{" r1", LevelUnknown},
		{"SYS.4 TR", LevelUnknown},
	} {
		if kind := KindOfKey(each.key); kind != each.kind {
			t.Errorf("%q is %s, want %s", each.key, kind, each.kind)
		}

		//	what a key verifies is read off the same parts: a test, and only
		//	a test, verifies something
		verifies := VerifiesOfKey(each.key)
		if each.kind.IsTestcase() || each.kind == LevelTestresult {
			if verifies == "" || KindOfKey(verifies) != LevelRequirement {
				t.Errorf("%q verifies %q", each.key, verifies)
			}
		} else if verifies != "" {
			t.Errorf("%q, a %s, verifies %q", each.key, each.kind, verifies)
		}
	}
}

// The five kinds answer three tables, and which is which.
//
//	A specification and an implementation are both Testcase objects, and what
//	was built is carried in the Code table since 2026-11-11. Two of those are not
//	obvious, so they are written out.
func Test_EachKindReadsItsTable(t *testing.T) {

	for _, each := range []struct {
		key   string
		kind  LevelKind
		types ReadTypes
	}{
		{"r3", LevelRequirement, TypeRequirement},
		{"sc1", LevelImplementation, TypeCode},
		{"r3tp", LevelTestprocedure, TypeTestcase},
		{"r7tc", LevelTestcase, TypeTestcase},
		{"r7tr", LevelTestresult, TypeTestresult},
		{"r3tr", LevelTestresult, TypeTestresult},
		{"h1", LevelHazard, TypeHazard},
		{"h2", LevelHazard, TypeHazard},
		{"n1", LevelNormative, TypeNormative},
	} {
		if kind := KindOfColumn(each.key); kind != each.kind {
			t.Errorf("%s is %s, want %s", each.key, kind, each.kind)
		}
		if types := TypesOfKey(each.key); types != each.types {
			t.Errorf("%s reads %d tables, want %d", each.key, types, each.types)
		}
	}

	//	a key no column has and the empty one read no table - reading all
	//	three to find nothing made a misspelling look like empty data
	for _, key := range []string{"", "r9", "SYS.1", "SWE.9 TC"} {
		if TypesOfKey(key) != TypeNone {
			t.Errorf("%q, which no column has, was given a table to read", key)
		}
	}
}

// headerOf is the columns a comma-separated list of names means.
//
//	FilterTrace.Header carries the columns since 2026-10-15, not a string of
//	names. The tests say what they mean in names and resolve it here.
//
//	The names are the tests' own vocabulary: the generator's head and the
//	names of allColumns, so a test may write "SWE.4 TP" for r7tp, which the
//	generator's head has no column for. Production resolves a name only
//	through the head of its project; the tests build their heads here, out of
//	both lists.
func headerOf(t *testing.T, names string) Head {
	t.Helper()

	vocabulary := testVocabulary()
	columns, err := ColumnsNamedIn(vocabulary, names)
	if err != nil {
		t.Fatalf("ColumnsNamedIn(%q): %v", names, err)
	}
	return columns
}

// namesOfColumns is what a head of columns calls them, in order.
func namesOfColumns(columns []EdgedbHeader) []string {

	names := make([]string, 0, len(columns))
	for _, column := range columns {
		names = append(names, column.Name)
	}
	return names
}

// Every test column verifies a requirement column, and every requirement
// column is verified.
//
//	The V read across, and the reason a single select can offer the
//	requirement levels: the chart finds a level's tests by Verifies rather
//	than by taking its key apart.
//
//	Both ways. A test column whose Verifies names no requirement column is
//	unreachable from any select; a requirement column nothing verifies is a
//	level with no tests, which is worth seeing rather than assuming.
func Test_EveryTestColumnVerifiesARequirement(t *testing.T) {

	columns, err := ColumnsOfHeader(allColumns)
	if err != nil {
		t.Fatalf("ColumnsOfHeader(allColumns): %v", err)
	}

	requirements := map[string]string{}
	for _, column := range columns {
		if column.Kind == LevelRequirement.String() {
			requirements[column.Key] = column.Name
		}
	}

	verified := map[string]int{}
	for _, column := range columns {

		switch column.Kind {
		case LevelTestprocedure.String(),
			LevelTestcase.String(),
			LevelTestresult.String():

			if column.Verifies == "" {
				t.Errorf("%s (%s) is a %s and verifies nothing",
					column.Name, column.Key, column.Kind)
				continue
			}
			if _, known := requirements[column.Verifies]; !known {
				t.Errorf("%s (%s) verifies %q, which is no requirement column",
					column.Name, column.Key, column.Verifies)
				continue
			}
			verified[column.Verifies]++

		default:
			if column.Verifies != "" {
				t.Errorf("%s (%s) is a %s and still verifies %q",
					column.Name, column.Key, column.Kind, column.Verifies)
			}
		}
	}

	//	which requirement levels have no tests at all
	//
	//	Not an error: SYS.3=SWE.1 is the requirement that becomes the software
	//	one and is tested on the software side, and SWE.2 has its own. Logged
	//	so the shape of the V is on the record.
	for key, name := range requirements {
		if verified[key] == 0 {
			t.Logf("%-14s (%s) has no test column", name, key)
		}
	}
}

// Kind and Verifies are filled when the columns are built, not stored.
//
//	They are what the key says. A stored copy would be a second place to keep
//	in step, which is what the whole of this file is against.
func Test_KindAndVerifiesAreNotStored(t *testing.T) {

	rowType := reflect.TypeOf(EdgedbHeader{})
	for _, name := range []string{"Kind", "Verifies"} {

		field, found := rowType.FieldByName(name)
		if !found {
			t.Fatalf("EdgedbHeader has no field %s", name)
		}
		if tag := field.Tag.Get("gel"); tag != "" {
			t.Errorf("%s is read from the database as %q - it is derived from the key", name, tag)
		}
		if field.Tag.Get("json") == "" {
			t.Errorf("%s is not answered to the client, which is who needs it", name)
		}
	}
}

// A head read off a branch answers the same columns as the head it was
// written from.
//
//	A branch stores the key, the name and the place of each column, and
//	nothing the key says. Handing those rows out as they were read left every
//	column without its kind and its pairing, and the viewer, which reads both,
//	offered no level at all on the live stack.
func Test_AHeadReadOffABranchIsComplete(t *testing.T) {

	written, err := ColumnsOfHeader(HeaderASPICE)
	if err != nil {
		t.Fatalf("ColumnsOfHeader: %v", err)
	}

	//	what a branch gives back: the stored fields alone
	stored := make([]EdgedbHeader, 0, len(written))
	for _, column := range written {
		stored = append(stored, EdgedbHeader{At: column.At, Key: column.Key, Name: column.Name, Views: column.Views,
			VerificationMethod: column.VerificationMethod})
	}

	read, err := completeHead(stored)
	if err != nil {
		t.Fatalf("completeHead: %v", err)
	}
	if len(read) != len(written) {
		t.Fatalf("%d columns read for %d written", len(read), len(written))
	}
	for i := range written {
		if read[i] != written[i] {
			t.Errorf("column %d reads %+v, want %+v", i, read[i], written[i])
		}
	}

	//	a prefix the project stored stands, an empty one keeps the key's
	own, err := completeHead([]EdgedbHeader{{Key: "r1", Name: "UN", Prefix: "UN"}, {Key: "r2", Name: "SYS"}})
	if err != nil {
		t.Fatalf("completeHead: %v", err)
	}
	if own[0].Prefix != "UN" || own[1].Prefix != "LH" {
		t.Errorf("prefixes read %q and %q, want UN and LH", own[0].Prefix, own[1].Prefix)
	}

	//	a column stored as not verified stays so - PROC, approved by its merge;
	//	rebuilt from the key it would be verified again
	rules, err := completeHead([]EdgedbHeader{{Key: "r1", Name: "PROC", VerificationMethod: false},
		{Key: "r2", Name: "TOOL", VerificationMethod: true}})
	if err != nil {
		t.Fatalf("completeHead: %v", err)
	}
	if rules[0].VerificationMethod || !rules[1].VerificationMethod {
		t.Errorf("verified read %v and %v, want false and true",
			rules[0].VerificationMethod, rules[1].VerificationMethod)
	}

	//	and a stored key no column has is refused rather than answered bare
	if _, err := completeHead([]EdgedbHeader{{Key: "r9", Name: "SWE.9"}}); err == nil {
		t.Error("a stored key no column has was answered, want an error")
	}
}
