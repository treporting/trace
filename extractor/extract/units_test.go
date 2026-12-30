//go:build unit

package extract

import (
	"path/filepath"
	"testing"

	process "github.com/treporting/connector/process"
	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
	"gorm.io/driver/sqlite"
)

// A requirement's unit is every file its code stands in, each once and
// sorted, set on the requirement once its code is linked; a requirement no
// code implements has none.
func Test_Extract_TheUnitOfARequirementIsTheFilesOfItsCode(t *testing.T) {

	runs := runsWith(process.Request{Op: "content", Path: "/tag/T046.0/report/report.go",
		Content: []byte(annotated("package report\n\n// {at}implements SR_1@1.1.1, SR_2@1.1.1\nfunc Report() {}\n\n" +
			"// {at}implements SR_2@1.1.1\nfunc Again() {}\n"))})
	file := filepath.Join(t.TempDir(), "trace.db")
	extractRunsInto(t, runs, sqliteOf(file), "", "", false)

	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	scope := storages.FilterTrace{Organization: "treporting", RProject: "process & tools", Release: "T046",
		LProject: "tools", Library: "T046.0"}
	data, err := sqlstore.Source{Store: store, Name: "sqlite"}.ScopedReduced(scope, storages.TypeRequirement)
	if err != nil {
		t.Fatal(err)
	}
	units := map[string]string{}
	for _, r := range data.Requirements {
		units[r.ObjectKey] = r.Unit
	}
	for key, want := range map[string]string{
		"SR_1": "check/check.go\nreport/report.go",
		"SR_2": "report/report.go",
	} {
		if got, ok := units[key]; !ok || got != want {
			t.Errorf("unit of %s = %q, %v, want %q", key, got, ok, want)
		}
	}
	if len(units) < 2 {
		t.Errorf("requirements read: %v", units)
	}
}
