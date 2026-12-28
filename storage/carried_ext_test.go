//go:build unit

package storage_test

import (
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"

	"github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// the lists of the filters function, feature and priority read narrow are
// the ones the tree holds, in memory and in sqlite
//
//	gel holds the same in Test_CarriedIsWhatTheTreeHolds_Gel, which needs a
//	server, and the links the read adds in
//	Test_CarriedFollowsProceduresAndObjectCode.
func Test_CarriedIsWhatTheTreeHolds(t *testing.T) {

	freshData(t, "tiny")
	generated := storage.SyntheticData
	sameAsTheTree(t, "memory", storage.Memory{})

	store, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if _, err := store.Write(generated); err != nil {
		t.Fatal(err)
	}
	storage.SyntheticData = storage.SyntheticDataModel{}
	sameAsTheTree(t, "sqlite", sqlstore.Source{Store: store, Name: "sqlite"})
}

// the lists read narrow from sqlite follow the two links the read adds to
// the tree: a test procedure reached through the test case it carries out,
// and object code reached through the source code it is built from
//
//	The generated data reaches neither that way alone, so it is changed
//	before it is written - see reachedOnlyThroughTheRead. gel holds the same
//	in Test_CarriedIsWhatTheTreeHolds_Gel.
func Test_CarriedFollowsProceduresAndObjectCode(t *testing.T) {

	freshData(t, "tiny")
	generated := storage.SyntheticData

	reachedOnlyThroughTheRead(t, &generated)

	store, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if _, err := store.Write(generated); err != nil {
		t.Fatal(err)
	}
	storage.SyntheticData = storage.SyntheticDataModel{}
	source := sqlstore.Source{Store: store, Name: "sqlite"}

	//	the tree reaches both, or the comparison below holds nothing about them
	scope := carriedScopes(t, source)[0]
	for _, key := range []string{"r5tp", "oc1"} {
		if len(carriedByTheTree(t, source, scope, key)) == 0 {
			t.Fatalf("the tree of %s holds nothing at %s", scope.Library, key)
		}
	}
	sameAsTheTree(t, "sqlite", source)
}
