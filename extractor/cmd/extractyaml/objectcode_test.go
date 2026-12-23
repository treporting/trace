package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	process "github.com/treporting/connector/process"
	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// The object code of a baseline, out of its object code report: per function
// of the source code the run hands, per build output that holds it, one piece
// at oc1, built from that function; the coverage the report gives stands on
// the source code it was measured on.

// reportOf is an object code report of the commit c0ffee1, with a section of
// each build output given and its rows, and the sections that hold no
// functions
func reportOf(outputs map[string][]string) []byte {

	var b strings.Builder
	b.WriteString("# Object code report\n\nEach function of the source code of each build output.\n\n" +
		"## Build\n\n- Label: T046.0\n- Commit: c0ffee1\n- Date: 2026-12-16\n")
	names := slices.Sorted(func(yield func(string) bool) {
		for name := range outputs {
			if !yield(name) {
				return
			}
		}
	})
	for _, name := range names {
		b.WriteString("\n## " + name + "\n\n- Binary: " + name + "\n\n" +
			"| Function | Symbol | In binary | Hash | Called by tests | Statements |\n|---|---|---|---|---|---|\n")
		for _, row := range outputs[name] {
			b.WriteString(row + "\n")
		}
	}
	b.WriteString("\n## maturity.js\n\nNo source map: maturity.js.map is not there.\n\n" +
		"## Change history\n\n| Version | Date | Change | Reason | By |\n|---|---|---|---|---|\n" +
		"| 1.1.1 | 2026-12-16 | T046.0 | #1 | objectcode |\n")
	return []byte(b.String())
}

// sourcePieces is a piece of source code of each key, as writeBaseline hands
// them on
func sourcePieces(keys ...string) []*storages.EdgedbCode {

	var pieces []*storages.EdgedbCode
	for _, key := range keys {
		pieces = append(pieces, &storages.EdgedbCode{Organization: "treporting", Project: "tools",
			Release: "T046", Library: "T046.0", System: "GITHUB/treporting/tools", ModuleID: "1a2b3c4d",
			Revision: "r-check.go", ObjectKey: key, Level: "sc1", Component: "check", MPriority: "high"})
	}
	return pieces
}

// objectsOf reads the report and is the object code of the pieces, a line
// each: level, module, key, digest, status, coverage
func objectsOf(t *testing.T, report []byte, pieces []*storages.EdgedbCode, before map[string]string) []string {

	t.Helper()
	read, ok := objectReportOf(report)
	if !ok {
		t.Fatal("the report is not read as one")
	}
	e := &extractor{}
	objects, of := e.objectCodeOf(read, pieces, map[string]bool{"sc1": true, "oc1": true}, before)
	var lines []string
	for i, object := range objects {
		if pieces[of[i]].ObjectKey != object.ObjectKey {
			t.Errorf("%s is said to be of %s", object.ObjectKey, pieces[of[i]].ObjectKey)
		}
		lines = append(lines, fmt.Sprintf("%s %s %s %s %s %q", object.Level, object.ModuleID, object.ObjectKey,
			object.Digest, object.MStatus, object.Coverage))
	}
	slices.Sort(lines)
	return lines
}

// A function in two build outputs is two pieces of object code, one per build
// output, each with its build output, the key of its function and the hash of
// its code there; what it carries is the piece of source code's, and no
// coverage of its own.
//
// @implements TC_66@2.1.1
func Test_ObjectCodeOf_PerBuildOutputAndLevel(t *testing.T) {

	report := reportOf(map[string][]string{
		"check":  {"| check/check.go@Check | main.Check | yes | 11111111 | yes | 7/15 |"},
		"report": {"| check/check.go@Check | main.Check | yes | 22222222 | yes | 7/15 |"},
	})
	got := objectsOf(t, report, sourcePieces("check/check.go@Check"), map[string]string{})
	want := []string{
		`oc1 check check/check.go@Check 11111111 new ""`,
		`oc1 report check/check.go@Check 22222222 new ""`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("the object code is\n%s\nwanted\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	read, _ := objectReportOf(report)
	e := &extractor{}
	objects, _ := e.objectCodeOf(read, sourcePieces("check/check.go@Check"), map[string]bool{"oc1": true}, nil)
	if len(objects) != 2 {
		t.Fatalf("a head of oc1 has %d pieces of object code, wanted one per build output", len(objects))
	}
	if none, _ := e.objectCodeOf(read, sourcePieces("check/check.go@Check"), map[string]bool{"sc1": true}, nil); len(none) > 0 {
		t.Errorf("a head without oc1 has %d pieces of object code, wanted none", len(none))
	}
	for _, object := range objects {
		if object.Project != "tools" || object.Library != "T046.0" || object.Release != "T046" ||
			object.Component != "check" || object.MPriority != "high" || object.Revision != "c0ffee1" ||
			object.ObjectText != "main.Check" {
			t.Errorf("the object code carries %+v", *object)
		}
	}
}

// A function not in its build output, and one whose source code the run does
// not hand, have no object code.
//
// @implements TC_67@1.2.1
func Test_ObjectCodeOf_NotInTheOutputOrNotHanded(t *testing.T) {

	report := reportOf(map[string][]string{"check": {
		"| check/check.go@Check | - | no | - | yes | 1/1 |",
		"| check/other.go@Other | main.Other | yes | 33333333 | yes | 2/2 |",
	}})
	if got := objectsOf(t, report, sourcePieces("check/check.go@Check"), map[string]string{}); len(got) > 0 {
		t.Errorf("object code of a function not in its output or not handed: %q", got)
	}
}

// Against the label before: the hash it had, another one, or none - its
// object code unchanged, changed and new.
//
// @implements TC_68@1.2.1
func Test_ObjectCodeOf_TheChangeAgainstTheLabelBefore(t *testing.T) {

	report := reportOf(map[string][]string{"check": {
		"| check/check.go@Same | main.Same | yes | 11111111 | yes | 1/1 |",
		"| check/check.go@Other | main.Other | yes | 22222222 | yes | 1/1 |",
		"| check/check.go@Added | main.Added | yes | 33333333 | yes | 1/1 |",
	}})
	before := map[string]string{}
	for _, was := range []struct{ key, hash string }{
		{"check/check.go@Same", "11111111"}, {"check/check.go@Other", "99999999"},
	} {
		before[storages.CodeIdentity(storages.EdgedbCode{Level: "oc1", ModuleID: "check",
			ObjectKey: was.key})] = was.hash
	}
	//	the source code of the same key, which must not stand for its object code
	before["check/check.go@Added"] = "33333333"

	got := objectsOf(t, report, sourcePieces("check/check.go@Same", "check/check.go@Other", "check/check.go@Added"),
		before)
	want := []string{
		`oc1 check check/check.go@Added 33333333 new ""`,
		`oc1 check check/check.go@Other 22222222 changed ""`,
		`oc1 check check/check.go@Same 11111111 unchanged ""`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("the object code is\n%s\nwanted\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A function the tests call, which runs 7 of its 15 statements, and one they
// do not call, of 3: their source code has called; 7/15 and not called; 0/3,
// their object code no coverage.
//
// @implements TC_70@2.1.1
func Test_CoverageOf_OnTheSourceCode(t *testing.T) {

	report := reportOf(map[string][]string{"check": {
		"| check/check.go@Check | main.Check | yes | 11111111 | yes | 7/15 |",
		"| check/check.go@Helper | main.Helper | yes | 22222222 | no | 0/3 |",
	}})
	read, _ := objectReportOf(report)
	for key, want := range map[string]string{
		"check/check.go@Check":  "called; 7/15",
		"check/check.go@Helper": "not called; 0/3",
		"check/check.go@Absent": "",
	} {
		if got := coverageOf(read, key); got != want {
			t.Errorf("the coverage of %s is %q, wanted %q", key, got, want)
		}
	}
	got := objectsOf(t, report, sourcePieces("check/check.go@Check", "check/check.go@Helper"), map[string]string{})
	want := []string{
		`oc1 check check/check.go@Check 11111111 new ""`,
		`oc1 check check/check.go@Helper 22222222 new ""`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("the object code is\n%s\nwanted\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A markdown file that is no object code report is not read as one: a test
// report, and the report's title further down.
func Test_ObjectReportOf_OnlyTheReport(t *testing.T) {

	for _, content := range []string{
		"# Test report\n\n## Test execution\n",
		"Some text\n\n# Object code report\n",
	} {
		if _, ok := objectReportOf([]byte(content)); ok {
			t.Errorf("%q is read as an object code report", content)
		}
	}
}

// the configuration of the runs with object code in the head of tools: oc1,
// the one level of it the storage holds
func withObjectCode(file string) string {
	return strings.Replace(sqliteOf(file), "      - {key: sc1, name: SC}\n",
		"      - {key: sc1, name: SC}\n      - {key: oc1, name: OC}\n", 1)
}

// runsWith is the two runs, the code of tools with a function that implements
// nothing, and the requests given after them in the run of tools
func runsWith(more ...process.Request) []run {

	withHelper := slices.Clone(runs)
	tools := withHelper[1]
	tools.requests = nil
	for _, request := range runs[1].requests {
		if request.Path == "/tag/T046.0/check/check.go" && request.Op == "content" {
			request.Content = []byte(annotated("package check\n\n// {at}implements SR_1@1.1.1\nfunc Check() {}\n\n" +
				"func Helper() {}\n"))
		}
		tools.requests = append(tools.requests, request)
	}
	tools.requests = append(tools.requests, more...)
	withHelper[1] = tools
	return withHelper
}

// codeIn is codeOf the sqlite file
func codeIn(t *testing.T, file string) []string {

	t.Helper()
	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return codeOf(t, sqlstore.Source{Store: store, Name: "sqlite"})
}

// codeOf is each piece of code of the baseline T046.0 the source holds, a
// line each: level, module, key and coverage, the requirements that piece
// implements as the tree reaches them, and the piece it is built from
func codeOf(t *testing.T, source storages.Source) []string {

	t.Helper()
	scope := storages.FilterTrace{Organization: "treporting", RProject: "process & tools", Release: "T046",
		LProject: "tools", Library: "T046.0"}
	data, err := source.ScopedReduced(scope, storages.TypeRequirement|storages.TypeCode)
	if err != nil {
		t.Fatal(err)
	}
	implementing := map[string][]string{}
	roots, err := source.Tree(scope)
	if err != nil {
		t.Fatal(err)
	}
	var walk func(*storages.EdgedbRequirement)
	walk = func(r *storages.EdgedbRequirement) {
		for _, code := range r.ImplementedBy {
			at := code.Level + " " + code.ObjectKey
			if !slices.Contains(implementing[at], r.ObjectKey) {
				implementing[at] = append(implementing[at], r.ObjectKey)
			}
		}
		for _, child := range r.ParentOf {
			walk(child)
		}
	}
	for _, root := range roots {
		walk(root)
	}
	var lines []string
	for _, code := range data.Codes {
		module := code.ModuleID
		if code.Level == "sc1" {
			module = "-"
		}
		var from []string
		for _, source := range code.BuiltFrom {
			from = append(from, source.Level+" "+source.ObjectKey)
		}
		lines = append(lines, fmt.Sprintf("%s %s %s %q implements %v built from %v", code.Level, module,
			code.ObjectKey, code.Coverage, implementing[code.Level+" "+code.ObjectKey], from))
	}
	slices.Sort(lines)
	return lines
}

// storedLinksIn is the links of code the file holds, a line each: the level
// and key of each end
func storedLinksIn(t *testing.T, file string) (implements, builtFrom []string) {

	t.Helper()
	db, err := gorm.Open(sqlite.Open(file), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if raw, err := db.DB(); err == nil {
			_ = raw.Close()
		}
	})
	type end struct{ Level, Key, Target string }
	var rows []end
	if err := db.Raw("select c.level as level, c.object_key as key, r.object_key as target" +
		" from code_implements i join code c on c.id = i.source join requirement r on r.id = i.target").
		Scan(&rows).Error; err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		implements = append(implements, row.Level+" "+row.Key+" -> "+row.Target)
	}
	rows = nil
	if err := db.Raw("select o.level as level, o.object_key as key, s.level || ' ' || s.object_key as target" +
		" from code_built_from b join code o on o.id = b.source join code s on s.id = b.target").
		Scan(&rows).Error; err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		builtFrom = append(builtFrom, row.Level+" "+row.Key+" -> "+row.Target)
	}
	slices.Sort(implements)
	slices.Sort(builtFrom)
	return implements, builtFrom
}

// The object code of a function is built from its source code and implements
// no requirement itself; it reaches the requirement through the source code,
// and the coverage stands on the source code.
//
// @implements TC_71@2.1.1
func Test_Write_TheObjectCodeIsBuiltFromItsSourceCode(t *testing.T) {

	file := filepath.Join(t.TempDir(), "trace.db")
	report := reportOf(map[string][]string{"check": {
		"| check/check.go@Check | main.Check | yes | 11111111 | yes | 7/15 |",
		"| check/check.go@Helper | main.Helper | yes | 22222222 | no | 0/3 |",
	}})
	extractRunsInto(t, runsWith(process.Request{Op: "content", Path: "/tag/T046.0/testreports/object-code.md",
		Content: report}), withObjectCode(file), "", "", false)

	got := codeIn(t, file)
	want := []string{
		`oc1 check check/check.go@Check "" implements [SR_1] built from [sc1 check/check.go@Check]`,
		`oc1 check check/check.go@Helper "" implements [] built from [sc1 check/check.go@Helper]`,
		`sc1 - check/check.go@Check "called; 7/15" implements [SR_1] built from []`,
		`sc1 - check/check.go@Helper "not called; 0/3" implements [] built from []`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("the code is\n%s\nwanted\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	implements, builtFrom := storedLinksIn(t, file)
	if want := []string{"sc1 check/check.go@Check -> SR_1"}; !slices.Equal(implements, want) {
		t.Errorf("the stored implements are %q, wanted %q", implements, want)
	}
	if want := []string{
		"oc1 check/check.go@Check -> sc1 check/check.go@Check",
		"oc1 check/check.go@Helper -> sc1 check/check.go@Helper",
	}; !slices.Equal(builtFrom, want) {
		t.Errorf("the stored builtFrom are %q, wanted %q", builtFrom, want)
	}
}

// A baseline whose label holds no object code report: no object code, and
// the rest as without it.
//
// @implements TC_69@1.2.1
func Test_Write_NoObjectCodeWithoutTheReport(t *testing.T) {

	noReport, noLevels := filepath.Join(t.TempDir(), "no-report.db"), filepath.Join(t.TempDir(), "no-levels.db")
	extractRunsInto(t, runsWith(), withObjectCode(noReport), "", "", false)
	extractRunsInto(t, runsWith(), sqliteOf(noLevels), "", "", false)

	got := codeIn(t, noReport)
	want := []string{
		`sc1 - check/check.go@Check "" implements [SR_1] built from []`,
		`sc1 - check/check.go@Helper "" implements [] built from []`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("the code is\n%s\nwanted\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	open := func(file string) []string {
		store, err := sqlstore.Open(sqlite.Open(file), false)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		//	all but the head, which has oc1 in one of them
		return slices.DeleteFunc(keptIn(t, sqlstore.Source{Store: store, Name: "sqlite"}),
			func(line string) bool { return strings.HasPrefix(line, "head ") })
	}
	if a, b := open(noReport), open(noLevels); !slices.Equal(a, b) {
		t.Errorf("without a report the runs keep\n%s\nand without the levels of object code\n%s",
			strings.Join(a, "\n"), strings.Join(b, "\n"))
	}
}
