//go:build unit

package storage_test

import (
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"

	"github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// The removal of one library of a subsystem in sqlite - see writeLibraries.

// @implements TC_86@1.1.1, TC_87@1.1.1, TC_88@1.1.1
func Test_DeleteLibrary_Sqlite(t *testing.T) {

	libraryChecks(t, func(t *testing.T) storage.Import {
		store, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		writeLibraries(t, store)
		return store
	})
}
