//go:build integration && roundtrip

// Does the trace table's head come back out the way it went in?
//
//	Behind the tags integration and roundtrip with the other tests that need a reachable gel
//	instance:
//
//	  go test -tags integration,roundtrip ./storage/ -run Test_HeaderRoundTrip -v \
//	    -gel-options "<the options file>" -gel-branch headercheck
//
//	It empties the Header table of that branch first. Point it at a branch of
//	its own.
package storage

import (
	"strings"
	"testing"
)

// the head survives a write and a read, in its order
//
//	The order is the whole point: a set has no order unless one is asked for,
//	so a head written in nineteen inserts comes back in whatever order the
//	server likes unless the read orders it. Checked by reading it back and
//	spelling the string again - if the order is lost, the columns of the trace
//	table swap and every cell is under the wrong one.
func Test_HeaderRoundTrip(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	storage := New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}

	if _, err := storage.DeleteHeader(); err != nil {
		t.Fatalf("emptying Header: %v", err)
	}

	columns, err := ColumnsOfHeader(HeaderASPICE)
	if err != nil {
		t.Fatalf("ColumnsOfHeader(HeaderASPICE): %v", err)
	}

	//	written last column first, every one carrying its own At
	//
	//	Written in order, the server answered in that order even without the
	//	"order by .at" - so the test passed with the ordering taken out, and
	//	proved nothing. Insertion order and At now disagree, which is the only
	//	way this can say that the read is the thing that orders.
	for at := len(columns) - 1; at >= 0; at-- {
		column := columns[at]
		column.Organization = "org-a"
		column.Project = "project-a"
		if err := storage.WriteHeaderColumn(&column); err != nil {
			t.Fatalf("WriteHeaderColumn(%s): %v", column.Name, err)
		}
	}

	read, err := storage.ReadHeader("org-a", "project-a")
	if err != nil {
		t.Fatalf("ReadHeader: %v", err)
	}
	if len(read) != len(columns) {
		t.Fatalf("%d columns read for %d written", len(read), len(columns))
	}

	header, err := HeaderOfColumns(read)
	if err != nil {
		t.Fatalf("HeaderOfColumns: %v", err)
	}
	//	the names HeaderASPICE gives, joined the way the string is - it was a
	//	string itself until 2026-10-15, and this compared against it
	wantColumns, err := ColumnsOfHeader(HeaderASPICE)
	if err != nil {
		t.Fatalf("ColumnsOfHeader: %v", err)
	}
	want, err := HeaderOfColumns(wantColumns)
	if err != nil {
		t.Fatalf("HeaderOfColumns: %v", err)
	}
	if header != want {
		t.Errorf("read back\n\t%q\nwant\n\t%q", header, want)
	}

	for at, column := range read {
		if column.At != int64(at) {
			t.Errorf("column %q came back at %d, want %d", column.Name, column.At, at)
		}
		if column.Key != columns[at].Key {
			t.Errorf("column %q came back under key=%q, want %q", column.Name, column.Key, columns[at].Key)
		}
		if column.Views != columns[at].Views {
			t.Errorf("column %q came back in views=%q, want %q", column.Name, column.Views, columns[at].Views)
		}
		if column.Organization != "org-a" || column.Project != "project-a" {
			t.Errorf("column %q came back for organization=%q, project=%q", column.Name, column.Organization, column.Project)
		}
	}
}

// A head is valid for one rproject, so another project's head is not
// read with it.
//
//	The filter names the organization and the project, and a filter that has
//	no effect is the quiet fault: the trace table would show the columns of
//	whichever project was written last.
func Test_HeaderIsReadPerProject(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	storage := New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}

	if _, err := storage.DeleteHeader(); err != nil {
		t.Fatalf("emptying Header: %v", err)
	}

	full, err := ColumnsOfHeader(HeaderASPICE)
	if err != nil {
		t.Fatalf("ColumnsOfHeader(HeaderASPICE): %v", err)
	}
	//	a project whose software branch has no test level of its own - see the
	//	comment at HeaderASPICE, which says what such a project looks like
	short, err := ColumnsNamedIn(HeaderASPICE, "SYS.1,SYS.2,SYS.3,SYS.3=SWE.1,SWE.1,SWE.2,SWE.3")
	if err != nil {
		t.Fatalf("ColumnsNamedIn(short): %v", err)
	}

	if err := storage.WriteHeader("org-a", "project-a", full); err != nil {
		t.Fatalf("WriteHeader(project-a): %v", err)
	}
	if err := storage.WriteHeader("org-a", "project-b", short); err != nil {
		t.Fatalf("WriteHeader(project-b): %v", err)
	}

	for _, want := range []struct {
		project string
		header  string
	}{
		{"project-a", namesJoined(full)},
		{"project-b", "SYS.1,SYS.2,SYS.3,SYS.3=SWE.1,SWE.1,SWE.2,SWE.3"},
	} {
		read, err := storage.ReadHeader("org-a", want.project)
		if err != nil {
			t.Fatalf("ReadHeader(%s): %v", want.project, err)
		}
		header, err := HeaderOfColumns(read)
		if err != nil {
			t.Fatalf("HeaderOfColumns(%s): %v", want.project, err)
		}
		if header != want.header {
			t.Errorf("%s reads\n\t%q\nwant\n\t%q", want.project, header, want.header)
		}
	}

	//	and an organization nobody wrote a head for reads none
	if read, err := storage.ReadHeader("org-b", "project-a"); err != nil {
		t.Fatalf("ReadHeader(org-b): %v", err)
	} else if len(read) != 0 {
		t.Errorf("%d columns for an organization with no head", len(read))
	}
}

// Branch.Header is the head of the project asked for, or the default.
//
//	The whole chain in one: the table holds one project's head, the source
//	answers that project's columns, and a project with no row gets the
//	nineteen of HeaderASPICE rather than none at all. A branch written before
//	the Header table existed holds no row, which is every branch written until
//	2026-10-14.
//
// @implements TC_33@1.2.1, TC_34@1.2.1
func Test_BranchAnswersTheHeadPerProject(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	storage := New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}
	source := NewBranch(storage)

	if _, err := storage.DeleteHeader(); err != nil {
		t.Fatalf("emptying Header: %v", err)
	}

	//	a project with no row reads the default
	columns, err := source.Header("org-a", "project-a")
	if err != nil {
		t.Fatalf("Header of a project with no row: %v", err)
	}
	header, err := HeaderOfColumns(columns)
	if err != nil {
		t.Fatalf("HeaderOfColumns: %v", err)
	}
	if header != aspiceNames(t) {
		t.Errorf("a project with no row reads\n\t%q\nwant the default\n\t%q", header, aspiceNames(t))
	}

	//	and one with a head of its own reads that
	wanted := "SYS.1,SYS.2,SYS.3,SYS.3=SWE.1,SWE.1,SWE.2,SWE.3"
	own, err := ColumnsNamedIn(HeaderASPICE, wanted)
	if err != nil {
		t.Fatalf("ColumnsOfHeader: %v", err)
	}
	if err := storage.WriteHeader("org-a", "project-a", own); err != nil {
		t.Fatalf("WriteHeader: %v", err)
	}

	columns, err = source.Header("org-a", "project-a")
	if err != nil {
		t.Fatalf("Header: %v", err)
	}
	if header, err = HeaderOfColumns(columns); err != nil {
		t.Fatalf("HeaderOfColumns: %v", err)
	}
	if header != wanted {
		t.Errorf("reads\n\t%q\nwant\n\t%q", header, wanted)
	}

	//	the key and the views come with it, because the viewer needs both
	for _, column := range columns {
		if column.Key == "" || column.Views == "" {
			t.Errorf("column %q came back with key=%q views=%q", column.Name, column.Key, column.Views)
		}
	}

	//	and another project of the same organization still reads the default
	if columns, err = source.Header("org-a", "project-b"); err != nil {
		t.Fatalf("Header(project-b): %v", err)
	}
	if header, err = HeaderOfColumns(columns); err != nil {
		t.Fatalf("HeaderOfColumns(project-b): %v", err)
	}
	if header != aspiceNames(t) {
		t.Errorf("project-b reads project-a's head: %q", header)
	}
}

// The generated tree carries its heads into a branch.
//
//	What the generator does when it writes a branch, held here because its
//	command is a main package: the tree has a head on every rproject, and a
//	reporter on the branch has to answer that head rather than the default.
//
//	Both are HeaderASPICE for a generated tree, so the test gives one project
//	a head of its own first. Written that way round on purpose: equal values
//	would have passed with nothing written at all.
func Test_TheTreesHeadsReachTheBranch(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	storage := New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}
	source := NewBranch(storage)

	if _, err := storage.DeleteHeader(); err != nil {
		t.Fatalf("emptying Header: %v", err)
	}

	//	a tree of two projects, one with a head of its own and one with none
	//	the seven requirement columns of HeaderASPICE
	own := HeaderASPICE[:7]
	organizations := []Organization{
		{
			Name: "organization-1",
			RProjects: []RProject{
				{Name: "MITKOPF", Header: own},
				{Name: "OHNEKOPF", Header: nil},
			},
		},
	}

	written, err := storage.WriteHeadersOfHierarchy(organizations)
	if err != nil {
		t.Fatalf("WriteHeadersOfHierarchy: %v", err)
	}
	if written != 7 {
		t.Errorf("%d columns written, want the 7 of the one project that has a head", written)
	}

	//	the project with a head reads it off the branch
	columns, err := source.Header("organization-1", "MITKOPF")
	if err != nil {
		t.Fatalf("Header(MITKOPF): %v", err)
	}
	header, err := HeaderOfColumns(columns)
	if err != nil {
		t.Fatalf("HeaderOfColumns: %v", err)
	}
	ownColumns, err := ColumnsOfHeader(own)
	if err != nil {
		t.Fatalf("ColumnsOfHeader(own): %v", err)
	}
	if header != namesJoined(ownColumns) {
		t.Errorf("MITKOPF reads\n\t%q\nwant\n\t%q", header, namesJoined(ownColumns))
	}

	//	and the one without reads the default
	if columns, err = source.Header("organization-1", "OHNEKOPF"); err != nil {
		t.Fatalf("Header(OHNEKOPF): %v", err)
	}
	if header, err = HeaderOfColumns(columns); err != nil {
		t.Fatalf("HeaderOfColumns: %v", err)
	}
	if header != aspiceNames(t) {
		t.Errorf("a project with no head in the tree reads\n\t%q\nwant the default", header)
	}
}

// A head naming a level the bridge has no key for is refused, and nothing of
// that tree is half written.
//
//	The column would carry a key nothing reads, so the table would show an
//	empty column for a level that has data.
func Test_WriteHeadersOfHierarchyRefusesAnUnknownLevel(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	storage := New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}

	if _, err := storage.DeleteHeader(); err != nil {
		t.Fatalf("emptying Header: %v", err)
	}

	organizations := []Organization{
		{Name: "organization-1", RProjects: []RProject{{Name: "KAPUTT", Header: []NamedColumn{
			{Key: "r1", Name: "SYS.1"}, {Key: "r9ti", Name: "SWE.9 TC"},
		}}}},
	}

	written, err := storage.WriteHeadersOfHierarchy(organizations)
	if err == nil {
		t.Error("a head with an unknown level was written, want an error")
	}
	if written != 0 {
		t.Errorf("%d columns written for a head that was refused", written)
	}

	read, err := storage.ReadHeader("organization-1", "KAPUTT")
	if err != nil {
		t.Fatalf("ReadHeader: %v", err)
	}
	if len(read) != 0 {
		t.Errorf("%d columns stand on the branch for a head that was refused", len(read))
	}
}

// namesJoined is what a head calls its columns, as the comma-separated string.
func namesJoined(columns []EdgedbHeader) string {
	names := make([]string, 0, len(columns))
	for _, column := range columns {
		names = append(names, column.Name)
	}
	return strings.Join(names, ",")
}

// aspiceNames is HeaderASPICE as the comma-separated names a head spells.
func aspiceNames(t *testing.T) string {
	t.Helper()

	columns, err := ColumnsOfHeader(HeaderASPICE)
	if err != nil {
		t.Fatalf("ColumnsOfHeader(HeaderASPICE): %v", err)
	}
	return namesJoined(columns)
}
