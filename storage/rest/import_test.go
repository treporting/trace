//go:build unit

package rest_test

import (
	"errors"
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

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
// @implements TC_106@1.1.1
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
// @implements TC_106@1.1.1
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

// A clause of a norm linked to the requirement that addresses it, and a
// component to the requirement allocated to it, in the storage of each mode:
// the file holds both links, the same in every mode.
//
//	Read off the tables of the links: no read of the store follows a link
//	from a component to a requirement, and none of a clause without the scope
//	of a release.
//
// @implements TC_106@1.1.1
func Test_ClauseAndComponent_LinkedToTheirRequirement(t *testing.T) {

	direct := filepath.Join(t.TempDir(), "direct.db")
	behind := filepath.Join(t.TempDir(), "behind.db")
	stores := map[string]string{"sqlite": direct, "reporter": behind}
	for mode, file := range stores {
		t.Run(mode, func(t *testing.T) {
			held, err := sqlstore.Open(sqlite.Open(file), false)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = held.Close() })
			var store storage.Import = held
			if mode == "reporter" {
				store = reporterOn(t, held)
			}
			requirement := &storage.EdgedbRequirement{Organization: "o", Project: "lp", Release: "R1",
				Level: "r5", ModuleID: "sr.yaml", ObjectID: 1, ObjectKey: "SR_1", Version: "1.1.1"}
			clause := &storage.EdgedbNormative{Organization: "o", Project: "lp", Release: "R1",
				Level: "n1", ModuleID: "norm.yaml", ObjectID: 1, ObjectKey: "6.4.1", Version: "1.1.1"}
			component := &storage.EdgedbComponent{Organization: "o", Project: "lp", Release: "R1", Name: "c"}
			for _, err := range []error{
				store.WriteRequirement(requirement),
				store.WriteNormativeBatch([]*storage.EdgedbNormative{clause}),
				store.WriteComponent(component),
				store.InsertLinkNormativeRequirement(*clause, *requirement),
				store.InsertLinkComponentRequirement(*component, *requirement),
			} {
				if err != nil {
					t.Fatal(err)
				}
			}

			for _, table := range []string{"normative_addressed_by", "component_assigned_from"} {
				if rows := rowsOf(t, file, table); rows != 1 {
					t.Errorf("%s holds %d links, want 1", table, rows)
				}
			}
		})
	}
}

// the number of rows of a table of the sqlite file
func rowsOf(t *testing.T, file, table string) int64 {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(file), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = raw.Close() }()
	var rows int64
	if err := db.Table(table).Count(&rows).Error; err != nil {
		t.Fatal(err)
	}
	return rows
}

// One object of each kind written, and each kind deleted, in the storage of
// each mode: each delete answers that it removed one, and nothing of the kind
// is found after it, the same in every mode.
//
// @implements TC_109@1.1.1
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
			write(store.WriteNormativeBatch([]*storage.EdgedbNormative{{Organization: "o", Project: "lp",
				Level: "n1", ModuleID: "norm.yaml", ObjectID: 1, ObjectKey: "6.4.1", Version: "1.1.1"}}))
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
				{"normatives", store.DeleteNormative, &[]storage.EdgedbNormative{}},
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
	case *[]storage.EdgedbNormative:
		return len(*all)
	case *[]storage.EdgedbHeader:
		return len(*all)
	}
	return -1
}

// A release removed through a running reporter: nothing is removed, and the
// answer says that the REST API names no such operation.
//
// @implements TC_118@1.1.1
func Test_DeleteRelease_ThroughAReporterRemovesNothing(t *testing.T) {

	removed, err := rest.NewReporter("http://127.0.0.1:0").DeleteRelease("o", "rp", "R1")
	if removed != 0 || !errors.Is(err, rest.ErrNoReleaseRemoval) {
		t.Errorf("removed %d, error %v; want 0 and ErrNoReleaseRemoval", removed, err)
	}
}

// A library removed through a running reporter: nothing is removed, and the
// answer says that the REST API names no such operation.
//
// @implements TC_119@1.1.1
func Test_DeleteLibrary_ThroughAReporterRemovesNothing(t *testing.T) {

	removed, err := rest.NewReporter("http://127.0.0.1:0").DeleteLibrary("o", "s", "L1")
	if removed != 0 || !errors.Is(err, rest.ErrNoLibraryRemoval) {
		t.Errorf("removed %d, error %v; want 0 and ErrNoLibraryRemoval", removed, err)
	}
}
