//go:build unit && perf

// The data set of each size written into a sqlite file, and compared with
// the same data set in memory.
//
//	Behind the tags unit and perf, so `go test -tags unit` never compiles it:
//	large takes minutes, and no run of the CI sets perf. It is run by hand:
//
//	  go test -tags unit,perf -timeout 60m ./storage/cmd/writesynthetic
package main

import (
	"io"
	"path/filepath"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"

	"github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// a source over the sqlite file, closed with the test
func sqliteSource(t *testing.T, path string) storage.Source {
	t.Helper()

	store, err := sqlstore.Open(sqlite.Open(path), false)
	if err != nil {
		t.Fatalf("Open %s: %v", path, err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return sqlstore.Source{Store: store, Name: "sqlite:" + path}
}

// a data set of each size, e.g. small, medium, large, written into an empty
// sqlite file: the file hands back every object and every link of it, the
// same as the data set in memory
//
// @implements TC_79@1.1.1
func Test_WritesEachSizeIntoAnEmptySqliteFile(t *testing.T) {

	for _, format := range []string{"small", "medium", "large"} {
		t.Run(format, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), format+".db")
			if err := run([]string{"-format", format, "-sqlite", path}, io.Discard); err != nil {
				t.Fatalf("run: %v", err)
			}
			sameAnswers(t, memoryOf(t, format), sqliteSource(t, path), false)
		})
	}
}

// a data set written into a sqlite file that holds a data set already: the
// write is refused, and the file hands back the first data set unchanged
//
//	The second data set is of another size, so that a write of it into the
//	file would show in every count.
//
// @implements TC_80@1.1.1
func Test_RefusesASqliteFileThatHoldsData(t *testing.T) {

	path := filepath.Join(t.TempDir(), "tiny.db")
	if err := run([]string{"-format", "tiny", "-sqlite", path}, io.Discard); err != nil {
		t.Fatalf("first run: %v", err)
	}

	err := run([]string{"-format", "small", "-sqlite", path}, io.Discard)
	if err == nil {
		t.Fatal("a second data set is written into a file that holds one")
	}
	if !strings.Contains(err.Error(), "already") {
		t.Errorf("refused with %q, which does not say the file holds data already", err)
	}

	sameAnswers(t, memoryOf(t, "tiny"), sqliteSource(t, path), false)
}
