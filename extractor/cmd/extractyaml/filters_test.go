//go:build unit

package main

import (
	"path/filepath"
	"slices"
	"testing"

	"gorm.io/driver/sqlite"

	process "github.com/treporting/connector/process"
	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// The filter values of the baselines of a release, written at the end of a
// run: the product with its user needs and a hazard, then a subsystem
// delivered into its release.

const filtersConfig = `
organization: treporting
rproject:
  name: product
  repositories:
    - name: specs-and-deploy-product
      head:
        - {key: h1, name: HAZ/THR, paths: [safety/hazards.yaml]}
        - {key: h2, name: HAZC/THRC}
        - {key: r1, name: UN, prefix: UN, paths: [requirements/user-needs.yaml]}
lproject:
  - name: tools
    repository: tools
    head:
      - {key: r5, name: SR, prefix: SR, paths: [requirements/software-requirements.yaml]}
releases:
  P1:
    tools: [P1.0]
  P2:
    tools: [P2.0]
`

// productRun is the run of the product's repository for one release: a user
// need with the platform given, and a hazard of safety class B
func productRun(release, platform string) run {

	return run{project: "product", repository: "specs-and-deploy-product",
		system: "GITHUB/treporting/specs-and-deploy-product",
		requests: slices.Concat(
			[]process.Request{{Op: "tag", Path: release, StoredAt: at}},
			file("/tag/"+release+"/requirements/user-needs.yaml", `type: requirements
level: r1
requirements:
- object_key: UN_1
  object_version: '1.1.1'
  object_text: a need
  platform_launch: '`+platform+`'
  status: approved
`),
			file("/tag/"+release+"/safety/hazards.yaml", `type: hazards
level: h1
hazards:
- object_key: HAZ_1
  object_version: '1.1.1'
  object_text: a hazard
  safety: B
  status: approved
`))}
}

// toolsRun is the run of the subsystem for its library of the release: a
// software requirement without an uplink, so a root, with the platform given
func toolsRun(release, platform string) run {

	return run{project: "tools", repository: "tools", system: "GITHUB/treporting/tools",
		requests: slices.Concat(
			[]process.Request{{Op: "tag", Release: release, Path: release + ".0", StoredAt: at}},
			file("/tag/"+release+".0/requirements/software-requirements.yaml", `type: requirements
level: r5
requirements:
- object_key: SR_1
  object_version: '1.1.1'
  object_text: check
  platform_launch: '`+platform+`'
  status: approved
`))}
}

// writeRuns walks each run and writes it into the sqlite file, the way main
// does
func writeRuns(t *testing.T, db string, runs ...run) {

	t.Helper()
	writeRunsTo(t, "sqlite:"+db, runs...)
}

// writeRunsTo walks each run and writes it into the storage named, the way
// main does
func writeRunsTo(t *testing.T, storage string, runs ...run) {

	t.Helper()
	config := filtersConfig + "storage: " + storage + "\n"
	for _, each := range runs {
		e := &extractor{kept: map[string]*document{}, found: map[string]*storages.EdgedbRequirement{}}
		requests := append([]process.Request{{Op: "hello", Project: each.project, System: each.system,
			Repository: each.repository, Configuration: []byte(config)}}, each.requests...)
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
}

// filtersOf is the platforms and the safety classes of each baseline of the
// file, by its project and name
func filtersOf(t *testing.T, db string) map[string][2]string {

	t.Helper()
	store, err := sqlstore.Open(sqlite.Open(db), false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	baselines, err := sqlstore.Source{Store: store, Name: "sqlite"}.Baselines()
	if err != nil {
		t.Fatal(err)
	}
	values := map[string][2]string{}
	for _, b := range baselines {
		values[b.Project+" "+b.Name] = [2]string{b.Platforms, b.Safeties}
	}
	return values
}

// The release written by two runs, the product and a subsystem: after the
// second it carries the platforms and launches of the roots of both, and the
// safety classes of the hazard, EMPTY first, since a root carries none.
//
// @implements TC_59@1.1.1
func Test_Filters_TheReleaseCarriesTheValuesOfItsObjects(t *testing.T) {

	db := filepath.Join(t.TempDir(), "trace.db")
	writeRuns(t, db, productRun("P1", "treporting = 1_demo"), toolsRun("P1", "treporting = 2_selfhosted"))

	want := [2]string{"treporting=1_demo,2_selfhosted", storages.EntryEmpty + "\nB"}
	if got := filtersOf(t, db)["product P1"]; got != want {
		t.Errorf("the release carries %q, want %q", got, want)
	}
}

// A first run with no platform leaves the release without one; the second
// run, whose requirement carries one, gives it that one.
//
// @implements TC_60@1.1.1
func Test_Filters_TheSecondRunGivesThePlatform(t *testing.T) {

	db := filepath.Join(t.TempDir(), "trace.db")
	writeRuns(t, db, productRun("P1", ""))
	if got := filtersOf(t, db)["product P1"][0]; got != "" {
		t.Errorf("after the first run the release carries the platforms %q, want none", got)
	}
	writeRuns(t, db, toolsRun("P1", "treporting = 2_selfhosted"))
	if got := filtersOf(t, db)["product P1"][0]; got != "treporting=2_selfhosted" {
		t.Errorf("after the second run the release carries the platforms %q, want treporting=2_selfhosted", got)
	}
}

// Two releases in the store, a run into the second: the baselines of the
// first keep what they carried, even values no run would work out.
//
// @implements TC_61@1.1.1
func Test_Filters_ARunLeavesTheOtherRelease(t *testing.T) {

	db := filepath.Join(t.TempDir(), "trace.db")
	writeRuns(t, db, productRun("P1", "treporting = 1_demo"))

	//	a value of its own on P1, so that a recount would show
	store, err := sqlstore.Open(sqlite.Open(db), false)
	if err != nil {
		t.Fatal(err)
	}
	baselines, err := sqlstore.Source{Store: store, Name: "sqlite"}.Baselines()
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range baselines {
		if b.Project == "product" && b.Name == "P1" {
			b.Platforms, b.Safeties = "kept=1", "kept"
			if err := store.WriteBaselineFilters(b); err != nil {
				t.Fatal(err)
			}
		}
	}
	_ = store.Close()

	writeRuns(t, db, productRun("P2", "treporting = 2_selfhosted"))
	values := filtersOf(t, db)
	if got := values["product P1"]; got != [2]string{"kept=1", "kept"} {
		t.Errorf("P1 carries %q after a run into P2, want what it carried", got)
	}
	if got := values["product P2"][0]; got != "treporting=2_selfhosted" {
		t.Errorf("P2 carries the platforms %q, want treporting=2_selfhosted", got)
	}
}

// The runs of TC_59 handed to a running reporter: after them the release
// in the reporter's storage carries the same values as in a sqlite file of
// the runs' own.
//
// @implements TC_62@1.1.1
func Test_Filters_ARunningReporterWritesThem(t *testing.T) {

	behind := filepath.Join(t.TempDir(), "reporter.db")
	store, err := sqlstore.Open(sqlite.Open(behind), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	writeRunsTo(t, "reporter:"+reporterOn(t, store),
		productRun("P1", "treporting = 1_demo"), toolsRun("P1", "treporting = 2_selfhosted"))

	want := [2]string{"treporting=1_demo,2_selfhosted", storages.EntryEmpty + "\nB"}
	if got := filtersOf(t, behind)["product P1"]; got != want {
		t.Errorf("the release carries %q, want %q", got, want)
	}
}
