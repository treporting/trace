//go:build roundtrip

// The same runs into gel and into sqlite: the same information kept in both.
//
//	Behind the roundtrip tag, as the storage's: it needs a reachable gel
//	instance and it empties the branch it is given first. Point it at a
//	branch of its own:
//
//	  go test -tags roundtrip . -run Test_Storage_GelAndSqlite -v \
//	    -gel-options <instance.json> -gel-branch extract-test
package main

import (
	"flag"
	"path/filepath"
	"slices"
	"testing"

	"gorm.io/driver/sqlite"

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
