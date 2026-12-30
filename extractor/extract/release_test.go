//go:build unit

package extract

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"

	configuration "github.com/treporting/connector/configuration"
	process "github.com/treporting/connector/process"
	"github.com/treporting/trace/storage/sqlstore"
)

// The release -delete-release names, removed before a run hands any file:
// the runs of the fixture once, and then again with the release of the
// rproject named, keep what the runs once keep.

// extractRemoving removes the release first, as extractor-trace does, and
// walks the runs given again; it answers what finishing each said
func extractRemoving(t *testing.T, config, release string, again []run) []error {

	t.Helper()
	removeFirst(t, config, "", "", Removal{Release: release})
	var finished []error
	for _, each := range again {
		finished = append(finished, extractRun(t, each, config, "", "", true))
	}
	return finished
}

// keptInFile is what a reporter reads out of the sqlite file
func keptInFile(t *testing.T, file string) []string {

	t.Helper()
	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	return keptIn(t, sqlstore.Source{Store: store, Name: "sqlite:" + file})
}

// @implements TC_54@1.1.1
func Test_Release_ImportedAgainIsHeldOnce(t *testing.T) {

	once := filepath.Join(t.TempDir(), "once.db")
	extractInto(t, sqliteOf(once), "", "", false)
	want := keptInFile(t, once)

	again := filepath.Join(t.TempDir(), "again.db")
	extractInto(t, sqliteOf(again), "", "", false)
	for i, err := range extractRemoving(t, sqliteOf(again), "T046", runs) {
		if err != nil {
			t.Fatalf("run of %s: %v", runs[i].repository, err)
		}
	}
	got := keptInFile(t, again)

	if !slices.Equal(got, want) {
		t.Errorf("imported again, the file holds\n%s\nwant, as imported once,\n%s",
			strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// @implements TC_55@1.1.1
func Test_Release_NoneNamedRemovesNothing(t *testing.T) {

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
		t.Errorf("no release named, the file holds\n%s\nwant\n%s",
			strings.Join(after, "\n"), strings.Join(before, "\n"))
	}
}

// A running reporter removes no release: the run ends before any file is
// read.
func Test_Release_ARunningReporterRemovesNone(t *testing.T) {

	config, err := configuration.Parse([]byte(withTests + "storage: reporter:http://localhost:1\n"))
	if err != nil {
		t.Fatal(err)
	}
	err = Removable(config, Removal{Release: "T046"})
	if err == nil || !strings.Contains(err.Error(), "removes no release") {
		t.Errorf("the removal is refused with %v, want that the reporter removes no release", err)
	}
}

// A run that names the release to remove and holds a file it refuses: the
// release is removed all the same, and nothing of the run is written - the
// removal and the import are two steps, and the second failing does not
// take the first back.
func Test_Release_RemovedAlsoWhereAFileIsRefused(t *testing.T) {

	db := filepath.Join(t.TempDir(), "trace.db")
	extractInto(t, sqliteOf(db), "", "", false)
	if !slices.ContainsFunc(keptInFile(t, db), func(line string) bool { return strings.Contains(line, "T046") }) {
		t.Fatal("the release T046 is not kept before the run")
	}

	refusing := runs[0]
	refusing.requests = slices.Concat(refusing.requests, []process.Request{{Op: "content", Path: "/tag/T046/tools/more.yaml",
		Content: []byte(`type: requirements
level: r2
requirements:
- object_key: TOOL
  object_version: '1.1.1'
  object_text: a tool without a number
  status: approved
`)}})
	finished := extractRemoving(t, sqliteOf(db), "T046", []run{refusing})
	if finished[0] == nil || !strings.Contains(finished[0].Error(), "files refused") {
		t.Fatalf("the run finished with %v, want the refused file named", finished[0])
	}
	if kept := keptInFile(t, db); slices.ContainsFunc(kept, func(line string) bool { return strings.Contains(line, "T046") }) {
		t.Errorf("the release T046 is still kept:\n%s", strings.Join(kept, "\n"))
	}
}
