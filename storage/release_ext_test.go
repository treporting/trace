//go:build unit

package storage_test

import (
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"

	"github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// The removal of one release, the same in every mode that removes one: two
// releases of an rproject p, R1 and R2, and a subsystem s delivering L1 into
// R1, L3 into R2, and L2 into both; beside them an rproject q with a release
// R1 of its own. Each release and library holds a requirement and an
// artifact, R1 of p a component too.

// @implements TC_67@1.1.1, TC_68@1.1.1, TC_69@1.1.1
func Test_DeleteRelease_Sqlite(t *testing.T) {

	releaseChecks(t, func(t *testing.T) storage.Import {
		store, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		writeReleases(t, store)
		return store
	})
}
