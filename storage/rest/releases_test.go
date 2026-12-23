//go:build unit

package rest_test

import (
	"net"
	"path/filepath"
	"slices"
	"testing"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/sqlite"

	"github.com/treporting/trace/reporter/routers"
	storage "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/rest"
	"github.com/treporting/trace/storage/sqlstore"
)

// a running reporter in front of store: the import routes, on a port of
// their own
func reporterOn(t *testing.T, store storage.Import) storage.Import {
	t.Helper()

	routers.SetImportStore(store)
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(routers.RefuseAnUnknownKey)
	routers.RouteImport(app)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(listener) }()
	t.Cleanup(func() {
		_ = app.Shutdown()
		routers.SetImportStore(nil)
	})
	return rest.NewReporter("http://" + listener.Addr().String())
}

// two releases of an rproject, and two libraries of an lproject: L1
// delivered into both releases, L2 into the first only
func deliveries(t *testing.T, into storage.Import) {
	t.Helper()

	baseline := func(project, name, category string) *storage.EdgedbBaseline {
		b := &storage.EdgedbBaseline{Organization: "o", Project: project, Name: name, Category: category}
		if err := into.WriteBaseline(b); err != nil {
			t.Fatal(err)
		}
		return b
	}
	r1, r2 := baseline("rp", "R1", "release"), baseline("rp", "R2", "release")
	l1, l2 := baseline("lp", "L1", "library"), baseline("lp", "L2", "library")
	for _, link := range [][2]*storage.EdgedbBaseline{{r1, l1}, {r2, l1}, {r1, l2}} {
		if err := into.InsertLinkBaselineBaseline(*link[0], *link[1]); err != nil {
			t.Fatal(err)
		}
	}
}

// the names of the releases a baseline found is handed with
func releasesFound(t *testing.T, in storage.Import, project, name, category string) []string {
	t.Helper()

	baseline := &storage.EdgedbBaseline{Organization: "o", Project: project, Name: name, Category: category}
	found, err := in.FindBaseline(baseline)
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatalf("%s of %s is not found", name, project)
	}
	names := []string{}
	for _, release := range baseline.ChildOf {
		names = append(names, release.Name)
	}
	return names
}

// the modes this test reaches: sql with sqlite, and a running reporter in
// front of it; gel is the roundtrip test of the storage
func modes(t *testing.T) map[string]storage.Import {

	direct, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "direct.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	behind, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "behind.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = direct.Close(); _ = behind.Close() })
	return map[string]storage.Import{"sqlite": direct, "reporter": reporterOn(t, behind)}
}

// A library delivered into two releases, and one delivered into one, found in
// the storage of each mode: each is handed with the names of the releases it
// is delivered into, the same in every mode.
//
// @implements TC_74@1.1.1
func Test_FindBaseline_ALibraryWithItsReleases(t *testing.T) {

	for mode, store := range modes(t) {
		t.Run(mode, func(t *testing.T) {
			deliveries(t, store)
			if got := releasesFound(t, store, "lp", "L1", "library"); !slices.Equal(got, []string{"R1", "R2"}) {
				t.Errorf("L1 is handed with %v, want [R1 R2]", got)
			}
			if got := releasesFound(t, store, "lp", "L2", "library"); !slices.Equal(got, []string{"R1"}) {
				t.Errorf("L2 is handed with %v, want [R1]", got)
			}

			//	and the same where all baselines of the lproject are found
			var all []storage.EdgedbBaseline
			if err := store.Find("baselines", storage.Narrowing{Organization: "o", Projects: []string{"lp"}}, &all); err != nil {
				t.Fatal(err)
			}
			got := map[string][]string{}
			for _, library := range all {
				for _, release := range library.ChildOf {
					got[library.Name] = append(got[library.Name], release.Name)
				}
			}
			if !slices.Equal(got["L1"], []string{"R1", "R2"}) || !slices.Equal(got["L2"], []string{"R1"}) {
				t.Errorf("the libraries found are handed with %v, want L1 [R1 R2], L2 [R1]", got)
			}
		})
	}
}

// A release found in the storage is handed with no release it is delivered
// into.
//
// @implements TC_75@1.1.1
func Test_FindBaseline_AReleaseWithNone(t *testing.T) {

	for mode, store := range modes(t) {
		t.Run(mode, func(t *testing.T) {
			deliveries(t, store)
			if got := releasesFound(t, store, "rp", "R1", "release"); len(got) != 0 {
				t.Errorf("R1 is handed with the releases %v, want none", got)
			}
		})
	}
}
