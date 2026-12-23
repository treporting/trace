//go:build unit

package routers

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"

	model "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// every route answers the same out of sqlite as out of the tree in memory
//
//	The third store since 2026-11-26, the user's call, beside mem and gel. Held
//	to the byte like the file - the same routes, see answers - and the version
//	apart: it names the store, and its counts are compared on their own.
//
// @implements TC_96@1.3.1, TC_110@1.2.1
func Test_EveryRouteAnswersTheSameFromSqlite(t *testing.T) {

	newSyntheticData(t)
	generated := model.SyntheticData

	path := filepath.Join(t.TempDir(), "trace.db")
	store, err := sqlstore.Open(sqlite.Open(path), false)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if _, err := store.Write(generated); err != nil {
		t.Fatalf("Write: %v", err)
	}

	was := model.Data
	t.Cleanup(func() {
		model.Data = was
		countsMutex.Lock()
		countsTaken = nil
		countsMutex.Unlock()
	})
	fromMemory := answers(t, func() { model.Data = model.Memory{} })
	source := sqlstore.Source{Store: store, Name: "sqlite:" + path}
	fromSqlite := answers(t, func() {
		model.SyntheticData = model.SyntheticDataModel{}
		model.Data = source
	})
	//	the processes a request can name are offered where the data is
	//	generated and in memory only - see Switchable - so the configuration
	//	is compared without them
	for _, set := range [][]answer{fromMemory, fromSqlite} {
		for i := range set {
			if set[i].name == "PUT /api/v1/configuration" {
				set[i].body = withoutKey(t, set[i].body, "processes")
			}
		}
	}
	compareAnswers(t, "sqlite", fromMemory, fromSqlite, true)

	model.SyntheticData = generated
	memoryCounts, _ := model.Memory{}.Counts()
	sqliteCounts, err := source.Counts()
	if err != nil {
		t.Fatalf("Counts: %v", err)
	}
	if memoryCounts != sqliteCounts {
		t.Errorf("counts %+v, from memory %+v", sqliteCounts, memoryCounts)
	}
}

// withoutKey is a json object without one of its keys, the rest in the order
// json.Marshal writes a map: sorted, which both sides of a comparison share.
func withoutKey(t *testing.T, body, key string) string {
	t.Helper()

	var object map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &object); err != nil {
		t.Fatalf("not a json object: %v", err)
	}
	delete(object, key)
	out, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}
