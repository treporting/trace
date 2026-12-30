//go:build integration && roundtrip

// The same runs into gel and into sqlite: the same information kept in both.
//
//	Behind the tags integration and roundtrip, as the storage's: it needs a reachable gel
//	instance and it empties the branch it is given first. Point it at a
//	branch of its own:
//
//	  go test -tags integration,roundtrip . -run Test_Storage_GelAndSqlite -v \
//	    -gel-options <instance.json> -gel-branch extract-test
package extract

import (
	"flag"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"

	process "github.com/treporting/connector/process"

	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

var (
	gelOptions = flag.String("gel-options", "", "the options file for the instance")
	gelBranch  = flag.String("gel-branch", "", "the branch to empty, write and read")
)

// @implements TC_11@1.1.1
func Test_Storage_GelAndSqliteKeepTheSame(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	extractInto(t, withTests, *gelOptions, *gelBranch, true)
	storage := storages.New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatal(err)
	}
	inGel := keptIn(t, storages.NewBranch(storage))

	file := filepath.Join(t.TempDir(), "trace.db")
	extractInto(t, sqliteOf(file), "", "", false)
	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	inSqlite := keptIn(t, sqlstore.Source{Store: store, Name: "sqlite:" + file})

	if len(inGel) < 10 {
		t.Fatalf("gel holds next to nothing:\n%v", inGel)
	}
	for _, line := range inGel {
		if !slices.Contains(inSqlite, line) {
			t.Errorf("only in gel:    %s", line)
		}
	}
	for _, line := range inSqlite {
		if !slices.Contains(inGel, line) {
			t.Errorf("only in sqlite: %s", line)
		}
	}
	t.Logf("%d lines, the same in both", len(inGel))
}

// The object code in gel as in sqlite: built from its source code, under the
// requirement of its source code as the read derives it, its coverage out of
// the object code report, that of the source code out of the coverage
// report. The schema of the branch is the one of default.gel, with
// builtFrom and builtInto.
//
//	go test -tags integration,roundtrip . -run Test_Storage_ObjectCodeInGelAsInSqlite -v \
//	  -gel-options <instance.json> -gel-branch extract-test
//
// @implements TC_71@2.1.2
func Test_Storage_ObjectCodeInGelAsInSqlite(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	report := process.Request{Op: "content", Path: "/tag/T046.0/testreports/object-code.md",
		Content: reportOf(map[string][]string{"check": {
			"| check/check.go@Check | main.Check | yes | 11111111 | yes | 7/15 |",
			"| check/check.go@Helper | main.Helper | yes | 22222222 | no | 0/3 |",
		}})}
	coverage := process.Request{Op: "content", Path: "/tag/T046.0/testreports/coverage.md",
		Content: coverageReportFor("| check/check.go@Check | yes | 7/15 |", "| check/check.go@Helper | no | 0/3 |")}
	//	the head of withObjectCode, with the storage of withTests
	sc1 := "      - {key: sc1, name: SC, paths: ['*!(_test).go']}\n"
	withHead := strings.Replace(withTests, sc1, sc1+"      - {key: oc1, name: OC, paths: [object-code.md]}\n", 1)
	if withHead == withTests {
		t.Fatal("the head of withTests has no column sc1 to put oc1 after")
	}

	extractRunsInto(t, runsWith(report, coverage), withHead, *gelOptions, *gelBranch, true)
	storage := storages.New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatal(err)
	}
	inGel := codeOf(t, storages.NewBranch(storage))

	file := filepath.Join(t.TempDir(), "trace.db")
	extractRunsInto(t, runsWith(report, coverage), withObjectCode(file), "", "", false)
	inSqlite := codeIn(t, file)

	want := []string{
		`oc1 check check/check.go@Check "called; 7/15" implements [SR_1] built from [sc1 check/check.go@Check]`,
		`oc1 check check/check.go@Helper "not called; 0/3" implements [] built from [sc1 check/check.go@Helper]`,
		`sc1 - check/check.go@Check "called; 7/15" implements [SR_1] built from []`,
		`sc1 - check/check.go@Helper "not called; 0/3" implements [] built from []`,
	}
	if !slices.Equal(inGel, want) {
		t.Errorf("gel holds\n%s\nwanted\n%s", strings.Join(inGel, "\n"), strings.Join(want, "\n"))
	}
	if !slices.Equal(inGel, inSqlite) {
		t.Errorf("gel holds\n%s\nsqlite\n%s", strings.Join(inGel, "\n"), strings.Join(inSqlite, "\n"))
	}
}
