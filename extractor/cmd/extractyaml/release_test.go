//go:build unit

package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"

	process "github.com/treporting/connector/process"
	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// The release -delete-release names, removed before a run writes anything:
// the runs of the fixture once, and then again with the release of the
// rproject named, keep what the runs once keep.

// extractRemoving walks the runs given again, the first naming the release
// to remove, and finishes each the way main does; it answers what finishing
// each said
func extractRemoving(t *testing.T, config, release string, again []run) []error {

	t.Helper()
	var finished []error
	for i, each := range again {
		e := &extractor{kept: map[string]*document{}, found: map[string]*storages.EdgedbRequirement{}}
		if i == 0 {
			e.removing = release
		}
		requests := append([]process.Request{{Op: "hello", Project: each.project, System: each.system,
			Repository: each.repository, Configuration: []byte(config)}}, each.requests...)
		//	a refused file is answered as one and the walk goes on, the way
		//	extractor-trace goes on; finish says it
		for _, request := range requests {
			if answer := e.handle(request); answer.Error != "" && request.Op != "content" {
				t.Fatalf("%s %s: %s", request.Op, request.Path, answer.Error)
			}
		}
		finished = append(finished, e.finish(false))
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
	e := &extractor{organization: "treporting", rproject: "process & tools"}
	err = e.removeRelease(store)
	_ = store.Close()
	if err != nil {
		t.Fatal(err)
	}

	if after := keptInFile(t, file); !slices.Equal(after, before) {
		t.Errorf("no release named, the file holds\n%s\nwant\n%s",
			strings.Join(after, "\n"), strings.Join(before, "\n"))
	}
}

// A running reporter removes no release: the run ends at its greeting.
func Test_Release_ARunningReporterRemovesNone(t *testing.T) {

	e := &extractor{kept: map[string]*document{}, removing: "T046"}
	answer := e.handle(process.Request{Op: "hello", Project: runs[0].project, System: runs[0].system,
		Repository: runs[0].repository, Configuration: []byte(withTests + "storage: reporter:http://localhost:1\n")})
	if !strings.Contains(answer.Error, "removes no release") {
		t.Errorf("hello answered %q, want that the reporter removes no release", answer.Error)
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
