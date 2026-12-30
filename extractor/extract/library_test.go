//go:build unit

package extract

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"

	configuration "github.com/treporting/connector/configuration"
	"github.com/treporting/trace/storage/sqlstore"
)

// The library -delete-library names, removed before a run hands any file:
// the library T046.0 of tools in the fixture, read again with a requirement
// more, is held once, as an import of the changed library alone holds it.

// changedTools is the run of tools of the fixture with a requirement more,
// so that a run that reads the library again is told from one that keeps it
func changedTools() run {

	changed := runs[1]
	changed.requests = slices.Concat(changed.requests,
		file("/tag/T046.0/requirements/more-requirements.yaml", `type: requirements
level: r5
requirements:
- object_key: SR_3
  object_version: '1.1.1'
  object_text: report again
  source_ids: [TOOL_1@1.1.1]
  status: approved
`))
	return changed
}

// @implements TC_231@1.1.1
func Test_Library_ImportedAgainIsHeldOnce(t *testing.T) {

	once := filepath.Join(t.TempDir(), "once.db")
	extractRunsInto(t, []run{runs[0], changedTools()}, sqliteOf(once), "", "", false)
	want := keptInFile(t, once)

	again := filepath.Join(t.TempDir(), "again.db")
	extractInto(t, sqliteOf(again), "", "", false)
	removeFirst(t, sqliteOf(again), "", "", Removal{Library: "tools@T046.0"})
	extractRunsInto(t, []run{changedTools()}, sqliteOf(again), "", "", false)
	got := keptInFile(t, again)

	if !slices.Equal(got, want) {
		t.Errorf("imported again, the file holds\n%s\nwant, as imported once,\n%s",
			strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// @implements TC_232@1.1.1
func Test_Library_NoneNamedRemovesNothing(t *testing.T) {

	file := filepath.Join(t.TempDir(), "trace.db")
	extractInto(t, sqliteOf(file), "", "", false)
	before := keptInFile(t, file)

	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	err = remove(store, "treporting", "process & tools", Removal{})
	_ = store.Close()
	if err != nil {
		t.Fatal(err)
	}

	if after := keptInFile(t, file); !slices.Equal(after, before) {
		t.Errorf("no library named, the file holds\n%s\nwant\n%s",
			strings.Join(after, "\n"), strings.Join(before, "\n"))
	}
}

// A running reporter removes no library: the run ends before any file is
// read.
func Test_Library_ARunningReporterRemovesNone(t *testing.T) {

	config, err := configuration.Parse([]byte(withTests + "storage: reporter:http://localhost:1\n"))
	if err != nil {
		t.Fatal(err)
	}
	err = Removable(config, Removal{Library: "tools@T046.0"})
	if err == nil || !strings.Contains(err.Error(), "removes no library") {
		t.Errorf("the removal is refused with %v, want that the reporter removes no library", err)
	}
}

// The value of -delete-library: split at its last @, and refused without an
// lproject or a library.
func Test_Library_NamedByItsLprojectAndItsName(t *testing.T) {

	for value, want := range map[string]namedLibrary{
		"connector/svn@P0521.0": {lproject: "connector/svn", name: "P0521.0"},
		"tools@T046.0":          {lproject: "tools", name: "T046.0"},
	} {
		got, err := libraryNamed(value)
		if err != nil || got != want {
			t.Errorf("%s: %+v, %v; want %+v", value, got, err, want)
		}
	}
	for _, value := range []string{"P0521.0", "@P0521.0", "connector/svn@"} {
		if _, err := libraryNamed(value); err == nil {
			t.Errorf("%s: no error, want one", value)
		}
	}
}
