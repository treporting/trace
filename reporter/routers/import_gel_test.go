//go:build integration && roundtrip

// The same import handed to a reporter with gel and to one with sqlite.
//
//	Behind the tags integration and roundtrip, as the storage's: it needs a reachable gel
//	instance and it empties the branch it is given first. Point it at a
//	branch of its own:
//
//	  go test -tags integration,roundtrip ./reporter/routers -run Test_Import_Gel -v \
//	    -gel-options <instance.json> -gel-branch import-test
package routers

import (
	"flag"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"

	model "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/rest"
	"github.com/treporting/trace/storage/sqlstore"
)

var (
	gelOptions = flag.String("gel-options", "", "the options file for the instance")
	gelBranch  = flag.String("gel-branch", "", "the branch to empty, write and read")
)

// @implements TC_212@1.1.1
func Test_Import_GelAndSqliteKeepTheSame(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	storage := model.New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatal(err)
	}
	for _, remove := range []func() (int, error){
		func() (int, error) { return storage.DeleteRequirement("") },
		func() (int, error) { return storage.DeleteTestcase("") },
		func() (int, error) { return storage.DeleteTestprocedure("") },
		func() (int, error) { return storage.DeleteTestresult("") },
		func() (int, error) { return storage.DeleteHazard("") },
		storage.DeleteNormative, storage.DeleteComponent,
		storage.DeleteCode, storage.DeleteArtifact, storage.DeleteBaseline, storage.DeleteSystem,
		storage.DeleteProject, storage.DeleteHeader,
	} {
		if _, err := remove(); err != nil {
			t.Fatal(err)
		}
	}
	toGel := rest.NewReporter(importOn(t, storage))
	handed(t, toGel)
	inGel := kept(t, toGel)
	counted, err := model.NewBranch(storage).Counts()
	if err != nil {
		t.Fatal(err)
	}

	store, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	toSqlite := rest.NewReporter(importOn(t, store))
	handed(t, toSqlite)
	inSqlite := kept(t, toSqlite)
	countedSqlite, err := sqlstore.Source{Store: store}.Counts()
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(inGel, inSqlite) {
		t.Errorf("gel keeps\n%s\n\nsqlite\n%s", strings.Join(inGel, "\n"), strings.Join(inSqlite, "\n"))
	}
	if counted != countedSqlite {
		t.Errorf("gel counts %+v, sqlite %+v", counted, countedSqlite)
	}
	t.Logf("%d lines and the counts the same in both: %+v", len(inGel), counted)
}
