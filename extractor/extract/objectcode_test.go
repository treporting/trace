//go:build unit

package extract

import (
	"fmt"
	"maps"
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
// at oc1, built from that function, with the coverage of its row; the
// coverage of the source code is the one of the coverage report.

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
// its code there; what it carries is the piece of source code's. A bundle is
// such a build output, its column In bundle.
//
// @implements TC_66@2.2.2
func Test_ObjectCodeOf_PerBuildOutputAndLevel(t *testing.T) {

	report := reportOf(map[string][]string{
		"check":  {"| check/check.go@Check | main.Check | yes | 11111111 | yes | 7/15 |"},
		"report": {"| check/check.go@Check | main.Check | yes | 22222222 | yes | 7/15 |"},
	})
	got := objectsOf(t, report, sourcePieces("check/check.go@Check"), map[string]string{})
	want := []string{
		`oc1 check check/check.go@Check 11111111 new "called; 7/15"`,
		`oc1 report check/check.go@Check 22222222 new "called; 7/15"`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("the object code is\n%s\nwanted\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	bundles := reportOf(map[string][]string{
		"maturity.js": {"| check/check.go@Check | c | yes | 33333333 | - | - |"},
		"tabs.js":     {"| check/check.go@Check | - | no | - | - | - |"},
	})
	got = objectsOf(t, bundles, sourcePieces("check/check.go@Check"), map[string]string{})
	want = []string{`oc1 maturity.js check/check.go@Check 33333333 new ""`}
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
// @implements TC_67@1.3.2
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
// @implements TC_68@1.3.2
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
		`oc1 check check/check.go@Added 33333333 new "called; 1/1"`,
		`oc1 check check/check.go@Other 22222222 changed "called; 1/1"`,
		`oc1 check check/check.go@Same 11111111 unchanged "called; 1/1"`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("the object code is\n%s\nwanted\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A coverage report that lists a function the tests call, which runs 7 of
// its 15 statements, and one they do not call, of 3: their source code has
// called; 7/15 and not called; 0/3; the row Total is no function.
//
// @implements TC_70@3.1.1
func Test_CoverageReportOf_OnTheSourceCode(t *testing.T) {

	read, ok := coverageReportOf(coverageReportFor(
		"| check/check.go@Check | yes | 7/15 |", "| check/check.go@Helper | no | 0/3 |"))
	if !ok {
		t.Fatal("the report is not read as one")
	}
	texts := map[string]string{}
	for key, c := range read {
		texts[key] = c.text
	}
	want := map[string]string{"check/check.go@Check": "called; 7/15", "check/check.go@Helper": "not called; 0/3"}
	if !maps.Equal(texts, want) {
		t.Errorf("the coverage is %q, wanted %q", texts, want)
	}

	file := filepath.Join(t.TempDir(), "trace.db")
	extractRunsInto(t, runsWith(process.Request{Op: "content", Path: "/tag/T046.0/testreports/coverage.md",
		Content: coverageReportFor("| check/check.go@Check | yes | 7/15 |", "| check/check.go@Helper | no | 0/3 |")}),
		sqliteOf(file), "", "", false)
	got := codeIn(t, file)
	wantCode := []string{
		`sc1 - check/check.go@Check "called; 7/15" implements [SR_1] built from []`,
		`sc1 - check/check.go@Helper "not called; 0/3" implements [] built from []`,
	}
	if !slices.Equal(got, wantCode) {
		t.Errorf("the code is\n%s\nwanted\n%s", strings.Join(got, "\n"), strings.Join(wantCode, "\n"))
	}
}

// An object code report whose row of a function holds yes and 7/15 in its
// columns of the coverage, and one whose row holds - and -: the first piece
// of object code has called; 7/15, the second none.
//
// @implements TC_229@1.2.1
func Test_ObjectCodeOf_TheCoverageOfItsRow(t *testing.T) {

	report := reportOf(map[string][]string{"check": {
		"| check/check.go@Check | main.Check | yes | 11111111 | yes | 7/15 |",
		"| check/check.go@Helper | main.Helper | yes | 22222222 | - | - |",
	}})
	got := objectsOf(t, report, sourcePieces("check/check.go@Check", "check/check.go@Helper"), map[string]string{})
	want := []string{
		`oc1 check check/check.go@Check 11111111 new "called; 7/15"`,
		`oc1 check check/check.go@Helper 22222222 new ""`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("the object code is\n%s\nwanted\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A coverage report that lists a function the tests call that runs 7 of its
// 15 statements, one they do not call with 3, and a function it does not
// list: the first has called, 15 statements and 7 run beside the text of its
// coverage, the second not called, 3 and 0, the third none.
//
// @implements TC_230@1.1.1
func Test_CoverageReportOf_TheCoverageAsNumbers(t *testing.T) {

	withUnlisted := runsWith(process.Request{Op: "content", Path: "/tag/T046.0/testreports/coverage.md",
		Content: coverageReportFor("| check/check.go@Check | yes | 7/15 |", "| check/check.go@Helper | no | 0/3 |")})
	tools := withUnlisted[1]
	tools.requests = slices.Clone(tools.requests)
	for i, request := range tools.requests {
		if request.Path == "/tag/T046.0/check/check.go" && request.Op == "content" {
			tools.requests[i].Content = append(slices.Clone(request.Content), []byte("\nfunc Unlisted() {}\n")...)
		}
	}
	withUnlisted[1] = tools
	file := filepath.Join(t.TempDir(), "trace.db")
	extractRunsInto(t, withUnlisted, sqliteOf(file), "", "", false)
	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	var found []storages.EdgedbCode
	if err := store.Find("code", storages.Narrowing{Organization: "treporting", Projects: []string{"tools"}}, &found); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, code := range found {
		got[code.ObjectKey] = fmt.Sprintf("%q %v %d %d", code.Coverage, code.CoverageCalled, code.CoverageStatements, code.CoverageStatementsRun)
	}
	want := map[string]string{
		"check/check.go@Check":  `"called; 7/15" true 15 7`,
		"check/check.go@Helper": `"not called; 0/3" false 3 0`,
	}
	for key, numbers := range want {
		if got[key] != numbers {
			t.Errorf("%s has %s, want %s", key, got[key], numbers)
		}
	}
	if got["check/check.go@Unlisted"] != `"" false 0 0` {
		t.Errorf("check/check.go@Unlisted, not in the report, has %s, want none", got["check/check.go@Unlisted"])
	}
}

// A markdown file that is no object code report is not read as one: a test
// report, a coverage report, and the report's title further down; the same
// for the coverage report.
func Test_ObjectReportOf_OnlyTheReport(t *testing.T) {

	for _, content := range []string{
		"# Test report\n\n## Test execution\n",
		string(coverageReportFor("| check/check.go@Check | yes | 7/15 |")),
		"Some text\n\n# Object code report\n",
	} {
		if _, ok := objectReportOf([]byte(content)); ok {
			t.Errorf("%q is read as an object code report", content)
		}
	}
	for _, content := range []string{
		"# Test report\n\n## Test execution\n",
		string(reportOf(map[string][]string{"check": {"| check/check.go@Check | main.Check | yes | 1 | yes | 7/15 |"}})),
		"Some text\n\n# Coverage report\n",
	} {
		if _, ok := coverageReportOf([]byte(content)); ok {
			t.Errorf("%q is read as a coverage report", content)
		}
	}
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
// no requirement itself; it reaches the requirement through the source code.
// Each has its coverage: the object code that of the object code report, the
// source code that of the coverage report.
//
// @implements TC_71@2.1.2
func Test_Write_TheObjectCodeIsBuiltFromItsSourceCode(t *testing.T) {

	file := filepath.Join(t.TempDir(), "trace.db")
	report := reportOf(map[string][]string{"check": {
		"| check/check.go@Check | main.Check | yes | 11111111 | yes | 7/15 |",
		"| check/check.go@Helper | main.Helper | yes | 22222222 | no | 0/3 |",
	}})
	extractRunsInto(t, runsWith(process.Request{Op: "content", Path: "/tag/T046.0/testreports/object-code.md",
		Content: report}, process.Request{Op: "content", Path: "/tag/T046.0/testreports/coverage.md",
		Content: coverageReportFor("| check/check.go@Check | yes | 7/15 |", "| check/check.go@Helper | no | 0/3 |")}),
		withObjectCode(file), "", "", false)

	got := codeIn(t, file)
	want := []string{
		`oc1 check check/check.go@Check "called; 7/15" implements [SR_1] built from [sc1 check/check.go@Check]`,
		`oc1 check check/check.go@Helper "not called; 0/3" implements [] built from [sc1 check/check.go@Helper]`,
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
// @implements TC_69@1.3.2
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

// Object code reports in two folders of the repository, one listing a
// function of the source code the run hands in one build output and the other
// listing it in another: two pieces of object code, one per build output,
// each with the hash of its code and the commit of its report.
//
// @implements TC_233@1.1.1
func Test_Write_TheObjectCodeOfTheReportsOfEveryFolder(t *testing.T) {

	file := filepath.Join(t.TempDir(), "trace.db")
	own := reportOf(map[string][]string{"check": {"| check/check.go@Check | main.Check | yes | 11111111 | yes | 7/15 |"}})
	other := []byte(strings.Replace(string(reportOf(map[string][]string{
		"report": {"| check/check.go@Check | main.Check | yes | 22222222 | yes | 7/15 |"}})), "c0ffee1", "beefcaf", 1))
	extractRunsInto(t, runsWith(
		process.Request{Op: "content", Path: "/tag/T046.0/testreports/object-code.md", Content: own},
		process.Request{Op: "content", Path: "/tag/T046.0/reporter/testreports/object-code.md", Content: other}),
		withObjectCode(file), "", "", false)

	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	var found []storages.EdgedbCode
	if err := store.Find("code", storages.Narrowing{Organization: "treporting", Projects: []string{"tools"}}, &found); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, code := range found {
		if code.Level == "oc1" {
			got = append(got, code.ModuleID+" "+code.ObjectKey+" "+code.Digest+" "+code.Revision)
		}
	}
	slices.Sort(got)
	want := []string{
		"check check/check.go@Check 11111111 c0ffee1",
		"report check/check.go@Check 22222222 beefcaf",
	}
	if !slices.Equal(got, want) {
		t.Errorf("the object code is\n%s\nwanted\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
