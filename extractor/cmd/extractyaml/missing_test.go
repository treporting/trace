//go:build unit

package main

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/sqlite"

	process "github.com/treporting/connector/process"
	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// A link whose end is missing is said with its source and its target: the
// two runs of process & tools, the software requirement of tools naming a
// tool requirement the first run read, one no run read, or one the first run
// read with another first number of its version.

// extractNaming walks the two runs, the software requirement of tools naming
// the uplink given, into a sqlite file, and answers what the file holds and
// what the runs said
func extractNaming(t *testing.T, uplink string) (kept []string, said string) {

	t.Helper()
	var out bytes.Buffer
	before, clock := messages, now
	messages, now = &out, func() time.Time { return at }
	defer func() { messages, now = before, clock }()

	tools := run{project: "tools", repository: "tools", system: "GITHUB/treporting/tools",
		requests: slices.Concat(
			[]process.Request{{Op: "tag", Release: "T046", Path: "T046.0", StoredAt: at}},
			file("/tag/T046.0/requirements/software-requirements.yaml", `type: requirements
level: r5
requirements:
- object_key: SR_1
  object_version: '1.1.1'
  object_text: check
  source_ids: [`+uplink+`]
  status: approved
`))}
	db := filepath.Join(t.TempDir(), "trace.db")
	for _, each := range []run{runs[0], tools} {
		e := &extractor{kept: map[string]*document{}, found: map[string]*storages.EdgedbRequirement{}}
		requests := append([]process.Request{{Op: "hello", Project: each.project, System: each.system,
			Repository: each.repository, Configuration: []byte(sqliteOf(db))}}, each.requests...)
		for _, request := range requests {
			if answer := e.handle(request); answer.Error != "" {
				t.Fatalf("%s %s: %s", request.Op, request.Path, answer.Error)
			}
		}
		storage, done, err := open(e.config, "", "", false)
		if err != nil {
			t.Fatal(err)
		}
		err = e.write(storage)
		done()
		if err != nil {
			t.Fatalf("run of %s: %v", each.repository, err)
		}
	}
	store, err := sqlstore.Open(sqlite.Open(db), false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	return keptIn(t, sqlstore.Source{Store: store, Name: "sqlite:" + db}), out.String()
}

// handed is whether the file holds TOOL_1 with SR_1 as its child
func handed(kept []string) bool {
	return slices.ContainsFunc(kept, func(line string) bool {
		return strings.HasPrefix(line, "requirement TOOL_1@") && strings.Contains(line, "child=SR_1")
	})
}

// @implements TC_31@1.1.2
func Test_Links_AnUplinkReadIsHanded(t *testing.T) {

	kept, said := extractNaming(t, "TOOL_1@1.1.1")
	if !handed(kept) {
		t.Errorf("the link TOOL_1 -> SR_1 is not held:\n%s", strings.Join(kept, "\n"))
	}
	if strings.Contains(said, " names ") {
		t.Errorf("the runs said a link whose end is missing:\n%s", said)
	}
}

// @implements TC_32@2.1.1
func Test_Links_AnUplinkNotReadIsSaid(t *testing.T) {

	kept, said := extractNaming(t, "TOOL_9@1.1.1")
	if handed(kept) {
		t.Errorf("a link TOOL_1 -> SR_1 is held:\n%s", strings.Join(kept, "\n"))
	}
	want := "2026-12-10T12:00:00.000Z warning: " + name + ": SR_1@1.1.1 approved in T046 names TOOL_9@1.1.1, not read\n"
	if said != want {
		t.Errorf("the runs said\n%q\nwant\n%q", said, want)
	}
}

// @implements TC_58@1.1.1
func Test_Links_AnUplinkReadWithAnotherXIsSaid(t *testing.T) {

	kept, said := extractNaming(t, "TOOL_1@2.1.1")
	if handed(kept) {
		t.Errorf("a link TOOL_1 -> SR_1 is held:\n%s", strings.Join(kept, "\n"))
	}
	want := "2026-12-10T12:00:00.000Z warning: " + name + ": SR_1@1.1.1 approved in T046 names TOOL_1@2.1.1, read 1.1.1 approved\n"
	if said != want {
		t.Errorf("the runs said\n%q\nwant\n%q", said, want)
	}
}
