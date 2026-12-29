//go:build unit

package sqlstore

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"

	"github.com/treporting/trace/storage"
)

// a read of a file that cannot be read any more fails with a read error that
// names the file and carries the error beneath it, and is not answered as a
// file that holds nothing
//
// @implements TC_114@1.1.1
func Test_Source_AFailedReadIsAReadErrorNamingTheFile(t *testing.T) {

	store, err := Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	projects, err := Source{Store: store, Name: "sqlite:trace.db"}.Projects()
	if err == nil {
		t.Fatalf("a closed file answers %d projects and no error, want a read error", len(projects))
	}
	var readError *storage.ReadError
	if !errors.As(err, &readError) {
		t.Fatalf("the error %v is no read error", err)
	}
	if !strings.Contains(err.Error(), "sqlite:trace.db") {
		t.Errorf("the error %q does not name the file", err)
	}
	if errors.Unwrap(readError) == nil {
		t.Errorf("the read error carries no error beneath it")
	}
}
