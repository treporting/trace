//go:build unit

package rest_test

import (
	"errors"
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"

	storage "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/rest"
	"github.com/treporting/trace/storage/sqlstore"
)

// each mode with the store that holds what it is handed: sqlite itself, and
// the sqlite file behind a running reporter, which hands no link back over
// the API
func holders(t *testing.T) map[string][2]storage.Import {

	direct, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "direct.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	behind, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "behind.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = direct.Close(); _ = behind.Close() })
	return map[string][2]storage.Import{"sqlite": {direct, direct}, "reporter": {reporterOn(t, behind), behind}}
}

// A component and a unit of the design written, and the unit linked below the
// component, in the storage of each mode: neither is found before it is
// written, both after, and the component holds the unit, the same in every
// mode.
//
// @verifies SR_19@1.1.2
func Test_Component_WrittenFoundAndItsUnitLinked(t *testing.T) {

	for mode, both := range holders(t) {
		t.Run(mode, func(t *testing.T) {
			store, holder := both[0], both[1]
			component := &storage.EdgedbComponent{Organization: "o", Project: "lp", Name: "component-1"}
			unit := &storage.EdgedbComponent{Organization: "o", Project: "lp", Name: "unit-1.c"}

			if found, err := store.FindComponent(&storage.EdgedbComponent{Organization: "o", Project: "lp",
				Name: "component-1"}); err != nil || found {
				t.Fatalf("a component not written is found %v, error %v; want not found, no error", found, err)
			}
			for _, c := range []*storage.EdgedbComponent{component, unit} {
				if err := store.WriteComponent(c); err != nil {
					t.Fatal(err)
				}
			}
			if found, err := store.FindComponent(&storage.EdgedbComponent{Organization: "o", Project: "lp",
				Name: "component-1"}); err != nil || !found {
				t.Fatalf("the component written is found %v, error %v; want found, no error", found, err)
			}
			if err := store.InsertLinkComponentComponent(*component, *unit); err != nil {
				t.Fatal(err)
			}

			var held []storage.EdgedbComponent
			if err := holder.Find("components", storage.Narrowing{Organization: "o", Projects: []string{"lp"}},
				&held); err != nil {
				t.Fatal(err)
			}
			below := map[string]int{}
			for _, c := range held {
				below[c.Name] = len(c.ParentOf)
			}
			if below["component-1"] != 1 || below["unit-1.c"] != 0 {
				t.Errorf("held below each component: %v, want component-1 1, unit-1.c 0", below)
			}
		})
	}
}

// A piece of object code linked to the piece of source code it is built from,
// in the storage of each mode: the object code holds the source code, the
// same in every mode.
//
// @verifies SR_19@1.1.2
func Test_ObjectCode_LinkedToItsSourceCode(t *testing.T) {

	for mode, both := range holders(t) {
		t.Run(mode, func(t *testing.T) {
			store, holder := both[0], both[1]
			piece := func(level, key string) *storage.EdgedbCode {
				return &storage.EdgedbCode{Organization: "o", Project: "lp", Release: "R1", Library: "L1",
					Level: level, ModuleID: "a.go", ObjectID: 1, ObjectKey: key, Version: "1.1.1"}
			}
			source, object := piece("sc1", "a.go@F"), piece("oc1", "out@a.go@F")
			if err := store.WriteCodeBatch([]*storage.EdgedbCode{source, object}); err != nil {
				t.Fatal(err)
			}
			if err := store.InsertLinkObjectCodeSourceCode(*object, *source); err != nil {
				t.Fatal(err)
			}

			var held []storage.EdgedbCode
			if err := holder.Find("code", storage.Narrowing{Organization: "o", Projects: []string{"lp"}},
				&held); err != nil {
				t.Fatal(err)
			}
			builtFrom := map[string]int{}
			for _, c := range held {
				builtFrom[c.ObjectKey] = len(c.BuiltFrom)
			}
			if builtFrom["out@a.go@F"] != 1 || builtFrom["a.go@F"] != 0 {
				t.Errorf("held as built from: %v, want out@a.go@F 1, a.go@F 0", builtFrom)
			}
		})
	}
}

// One object of each kind written, and each kind deleted, in the storage of
// each mode: each delete answers that it removed one, and nothing of the kind
// is found after it, the same in every mode.
//
// @verifies SR_19@1.1.2
func Test_Delete_EachKindLeavesNothingOfIt(t *testing.T) {

	for mode, both := range holders(t) {
		t.Run(mode, func(t *testing.T) {
			store := both[0]
			write := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			write(store.WriteProject(&storage.EdgedbProject{Organization: "o", Name: "lp", Category: "lproject"}))
			write(store.WriteSystem(&storage.EdgedbSystem{Organization: "o", Name: "s", Category: "GITHUB"}))
			write(store.WriteBaseline(&storage.EdgedbBaseline{Organization: "o", Project: "lp", Name: "L1",
				Category: "library"}))
			write(store.WriteComponent(&storage.EdgedbComponent{Organization: "o", Project: "lp", Name: "c"}))
			write(store.WriteArtifact(&storage.EdgedbArtifact{Organization: "o", Project: "lp", Name: "a.md"}))
			write(store.WriteTestcase(&storage.EdgedbTest{Organization: "o", Project: "lp", Level: "r5tc",
				ModuleID: "t.yaml", ObjectID: 1, ObjectKey: "TC_1", Version: "1.1.1"}))
			write(store.WriteTestresult(&storage.EdgedbTestresult{Organization: "o", Project: "lp", Level: "r5tr",
				ModuleID: "t.xml", ObjectID: 1, ObjectKey: "t.xml@1", Version: "1.1.1"}))
			head, err := storage.ColumnsOfHeader([]storage.NamedColumn{{Key: "r5", Name: "SR"}})
			write(err)
			write(store.WriteHeader("o", "lp", head))

			for _, each := range []struct {
				kind   string
				delete func() (int, error)
				found  any
			}{
				{"projects", store.DeleteProject, &[]storage.EdgedbProject{}},
				{"systems", store.DeleteSystem, &[]storage.EdgedbSystem{}},
				{"baselines", store.DeleteBaseline, &[]storage.EdgedbBaseline{}},
				{"components", store.DeleteComponent, &[]storage.EdgedbComponent{}},
				{"artifacts", store.DeleteArtifact, &[]storage.EdgedbArtifact{}},
				{"testcases", func() (int, error) { return store.DeleteTestcase("") }, &[]storage.EdgedbTest{}},
				{"testresults", func() (int, error) { return store.DeleteTestresult("") },
					&[]storage.EdgedbTestresult{}},
				{"head", store.DeleteHeader, &[]storage.EdgedbHeader{}},
			} {
				removed, err := each.delete()
				if err != nil {
					t.Fatalf("%s: %v", each.kind, err)
				}
				if removed != 1 {
					t.Errorf("%s: %d removed, want 1", each.kind, removed)
				}
				if err := store.Find(each.kind, storage.Narrowing{Organization: "o"}, each.found); err != nil {
					t.Fatalf("%s: %v", each.kind, err)
				}
				if left := lengthOf(each.found); left != 0 {
					t.Errorf("%s: %d left after the delete, want none", each.kind, left)
				}
			}
		})
	}
}

// the number of objects a Find put into the slice found points at
func lengthOf(found any) int {

	switch all := found.(type) {
	case *[]storage.EdgedbProject:
		return len(*all)
	case *[]storage.EdgedbSystem:
		return len(*all)
	case *[]storage.EdgedbBaseline:
		return len(*all)
	case *[]storage.EdgedbComponent:
		return len(*all)
	case *[]storage.EdgedbArtifact:
		return len(*all)
	case *[]storage.EdgedbTest:
		return len(*all)
	case *[]storage.EdgedbTestresult:
		return len(*all)
	case *[]storage.EdgedbHeader:
		return len(*all)
	}
	return -1
}

// A release removed through a running reporter: nothing is removed, and the
// answer says that the REST API names no such operation.
//
// @verifies SR_19@1.1.2
func Test_DeleteRelease_ThroughAReporterRemovesNothing(t *testing.T) {

	removed, err := rest.NewReporter("http://127.0.0.1:0").DeleteRelease("o", "rp", "R1")
	if removed != 0 || !errors.Is(err, rest.ErrNoReleaseRemoval) {
		t.Errorf("removed %d, error %v; want 0 and ErrNoReleaseRemoval", removed, err)
	}
}
