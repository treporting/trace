package main

import (
	"fmt"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/sqlite"

	process "github.com/treporting/connector/process"
	"github.com/treporting/trace/reporter/routers"
	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// The storage the configuration names, written the same way in every mode:
// two runs, the repository of the rproject and then that of a subsystem
// delivered into its release, as an import of process & tools makes them.

// a run of one repository: who greets, and what is walked
type run struct {
	project, repository, system string
	requests                    []process.Request
}

var at = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

// file is the content of one file walked, and its revision
// annotated writes @ where a fixture says {at}: a line of a fixture that
// begins with an annotation is read by linkcheck as an annotation of trace,
// and compared with the requirements of the extractor.
func annotated(content string) string {
	return strings.ReplaceAll(content, "{at}", "@")
}

func file(path, content string) []process.Request {
	return []process.Request{
		{Op: "content", Path: path, Content: []byte(content)},
		{Op: "revision", Path: path, Revision: "r-" + filepath.Base(path)},
	}
}

// the two runs: the process repository with a rule and a tool requirement,
// then tools with a software requirement, a test case, its test, its code and
// the report of the test
var runs = []run{
	{
		project: "process & tools", repository: "specs-and-deploy-process",
		system: "GITHUB/treporting/specs-and-deploy-process",
		requests: slices.Concat(
			[]process.Request{{Op: "tag", Path: "T046", StoredAt: at}},
			file("/tag/T046/rules/process.yaml", `type: rules
level: rules
rules:
- object_key: PROC_1
  object_version: '1.1.1'
  object_text: a rule
  status: approved
`),
			file("/tag/T046/tools/tools.yaml", `type: requirements
level: r2
requirements:
- object_key: TOOL_1
  object_version: '1.1.1'
  object_text: a tool
  source_ids: [PROC_1@1.1.1]
  priority: high
  status: approved
`)),
	},
	{
		project: "tools", repository: "tools", system: "GITHUB/treporting/tools",
		requests: slices.Concat(
			[]process.Request{{Op: "tag", Release: "T046", Path: "T046.0", StoredAt: at}},
			file("/tag/T046.0/requirements/software-requirements.yaml", `type: requirements
level: r5
requirements:
- object_key: SR_1
  object_version: '1.1.1'
  object_text: check
  source_ids: [TOOL_1@1.1.1]
  status: approved
- object_key: SR_2
  object_version: '1.1.1'
  object_text: report
  source_ids: [TOOL_1@1.1.1]
  status: approved
`),
			file("/tag/T046.0/testcases/software.yaml", `type: testcases
level: r5tc
testcases:
- object_key: TC_1
  object_version: '1.1.1'
  object_text: a check
  target_ids: [SR_1@1.1.1]
  status: approved
`),
			file("/tag/T046.0/check/check.go", annotated(`package check

// {at}implements SR_1@1.1.1
func Check() {}
`)),
			file("/tag/T046.0/check/check_test.go", annotated(`package check

// {at}implements TC_1@1.1.1
func TestCheck(t *testing.T) {}

// {at}verifies SR_2@1.1.1
func TestReport(t *testing.T) {}
`)),
			file("/tag/T046.0/reports/software.md", `# Test report

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_1@1.1.1 | TC_1@1.1.1 | TestCheck | passed |
| SR_2@1.1.1 |  | TestReport | failed |
`)),
	},
}

// extractInto walks both runs with the configuration given and writes each
// into the storage that configuration names, the way main does
func extractInto(t *testing.T, config, options, branch string, remove bool) {

	t.Helper()
	extractRunsInto(t, runs, config, options, branch, remove)
}

// extractRunsInto is extractInto of the runs given
func extractRunsInto(t *testing.T, runs []run, config, options, branch string, remove bool) {

	t.Helper()
	for i, each := range runs {
		e := &extractor{kept: map[string]*document{}, found: map[string]*storages.EdgedbRequirement{},
			options: options, branch: branch, clearing: remove && i == 0}
		requests := append([]process.Request{{Op: "hello", Project: each.project, System: each.system,
			Repository: each.repository, Configuration: []byte(config)}}, each.requests...)
		for _, request := range requests {
			if answer := e.handle(request); answer.Error != "" {
				t.Fatalf("%s %s: %s", request.Op, request.Path, answer.Error)
			}
		}
		if err := e.ready(); err != nil {
			t.Fatal(err)
		}
		storage, err := e.storage()
		if err != nil {
			t.Fatal(err)
		}
		done := e.done
		if remove && i == 0 {
			if err := clear(storage); err != nil {
				t.Fatal(err)
			}
		}
		err = e.write(storage)
		done()
		if err != nil {
			t.Fatalf("run of %s: %v", each.repository, err)
		}
	}
}

// keptIn is what a reporter reads out of a source, a line each, sorted: the
// hierarchy, the head, the counts, and the trace of the release with every
// link, test, result and piece of code hung on it
func keptIn(t *testing.T, source storages.Source) []string {

	t.Helper()
	var lines []string
	organizations, err := source.Hierarchy()
	if err != nil {
		t.Fatal(err)
	}
	for _, organization := range organizations {
		for _, rproject := range organization.RProjects {
			for _, release := range rproject.Releases {
				lines = append(lines, "release "+organization.Name+"/"+rproject.Name+"/"+release.Name)
			}
			for _, lproject := range rproject.LProjects {
				for _, library := range lproject.Libraries {
					lines = append(lines, "library "+rproject.Name+"/"+lproject.Name+"/"+library.Name)
				}
			}
		}
	}
	head, err := source.Header("treporting", "process & tools")
	if err != nil {
		t.Fatal(err)
	}
	for _, column := range head {
		lines = append(lines, fmt.Sprintf("head %d %s %s", column.At, column.Key, column.Name))
	}
	counts, err := source.Counts()
	if err != nil {
		t.Fatal(err)
	}
	lines = append(lines, fmt.Sprintf("counts %+v", counts))

	roots, err := source.Tree(storages.FilterTrace{Organization: "treporting", RProject: "process & tools",
		Release: "T046"})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[*storages.EdgedbRequirement]bool{}
	var walk func(*storages.EdgedbRequirement)
	walk = func(r *storages.EdgedbRequirement) {
		if seen[r] {
			return
		}
		seen[r] = true
		//	the ends of each link sorted: the extractor writes them from maps
		var ends []string
		for _, child := range r.ParentOf {
			ends = append(ends, "child="+child.ObjectKey)
		}
		for _, test := range r.TestedBy {
			end := "test=" + test.ObjectKey + "/" + test.Level
			for _, result := range test.ResultOf {
				end += "/" + result.ObjectKey + ":" + result.Status
			}
			ends = append(ends, end)
		}
		for _, code := range r.ImplementedBy {
			ends = append(ends, "code="+code.ObjectKey)
		}
		slices.Sort(ends)
		lines = append(lines, fmt.Sprintf("requirement %s@%s %s %s %s %s priority=%q mpriority=%s %s",
			r.ObjectKey, r.Version, r.Level, r.Project, r.Release, r.Library, r.Priority, r.MPriority,
			strings.Join(ends, " ")))
		for _, child := range r.ParentOf {
			walk(child)
		}
	}
	for _, root := range roots {
		walk(root)
	}
	slices.Sort(lines)
	return lines
}

// the configuration of the runs: process & tools, tools with its tests
const withTests = `
organization: treporting
rproject:
  name: process & tools
  repositories:
    - name: specs-and-deploy-process
      head:
        - {key: r1, name: PROC, prefix: PROC, level: rules}
        - {key: r2, name: TOOL, prefix: TOOL}
lproject:
  - name: tools
    repository: tools
    head:
      - {key: r5, name: SR, prefix: SR}
      - {key: r5tc, name: SwVal, prefix: TC}
      - {key: r5tp, name: SwVal TP}
      - {key: r5tr, name: SwVal TR}
      - {key: sc1, name: SC}
releases:
  T046:
    tools: [T046.0]
`

// sqliteOf is the configuration of the runs writing a sqlite file
func sqliteOf(file string) string {
	return withTests + "storage: sqlite:" + file + "\n"
}

// A configuration naming sqlite:<file> has the runs write that file, which a
// reporter then reads: no -fo, no gel.
//
// @implements TC_50@1.1.1, TC_52@1.1.1
func Test_Storage_TheSqliteFileTheConfigurationNames(t *testing.T) {

	file := filepath.Join(t.TempDir(), "trace.db")
	extractInto(t, sqliteOf(file), "", "", false)

	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	got := strings.Join(keptIn(t, sqlstore.Source{Store: store, Name: "sqlite:" + file}), "\n")
	t.Log("\n" + got)
	for _, want := range []string{
		"release treporting/process & tools/T046",
		"library process & tools/tools/T046.0",
		"head 0 r1 PROC",
		"head 3 r5tc SwVal",
		`requirement PROC_1@1.1.1 r1 process & tools T046  priority="" mpriority= child=TOOL_1`,
		`requirement TOOL_1@1.1.1 r2 process & tools T046  priority="Priority = high" mpriority=high child=SR_1 child=SR_2`,
		"requirement SR_1@1.1.1 r5 tools T046 T046.0",
		"code=check/check.go@Check test=TC_1/r5tc/TestCheck:Status = passed " +
			"test=check/check_test.go@TestCheck/r5tp/TestCheck:Status = passed",
		"requirement SR_2@1.1.1 r5 tools T046 T046.0",
		"test=check/check_test.go@TestReport/r5tp/TestReport:Status = failed",
		"counts {Requirements:4 Testcases:1 Testprocedures:2 Testresults:2 Hazards:0 Normatives:0 Codes:1 Artifacts:7}",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in what the file holds", want)
		}
	}
}

// A configuration naming reporter:<url> has the runs hand everything to the
// reporter there, which keeps it in its storage: what it keeps is what the
// runs keep in a sqlite file of their own.
//
// @implements TC_53@1.1.1
func Test_Storage_ARunningReporterTheConfigurationNames(t *testing.T) {

	behind := filepath.Join(t.TempDir(), "reporter.db")
	store, err := sqlstore.Open(sqlite.Open(behind), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	extractInto(t, withTests+"storage: reporter:"+reporterOn(t, store)+"\n", "", "", false)
	handed := keptIn(t, sqlstore.Source{Store: store, Name: "sqlite:" + behind})

	file := filepath.Join(t.TempDir(), "trace.db")
	extractInto(t, sqliteOf(file), "", "", false)
	direct, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = direct.Close() })
	written := keptIn(t, sqlstore.Source{Store: direct, Name: "sqlite:" + file})

	if len(written) < 10 {
		t.Fatalf("the file holds next to nothing:\n%v", written)
	}
	if !slices.Equal(handed, written) {
		t.Errorf("the reporter keeps\n%s\n\nthe file\n%s", strings.Join(handed, "\n"), strings.Join(written, "\n"))
	}
}

// reporterOn is the address of a reporter's routes of an import, writing
// into store, for the length of the test.
func reporterOn(t *testing.T, store storages.Import) string {
	t.Helper()

	routers.SetImportStore(store)
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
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
	return "http://" + listener.Addr().String()
}

// A configuration naming neither gel nor sqlite is refused, and so is gel
// without the file of its instance; sqlite with no file says that it is missing.
//
// @implements TC_25@1.1.1, TC_51@1.1.1
func Test_Storage_AModeNotKnownIsRefused(t *testing.T) {

	for storage, says := range map[string]string{
		"pg:trace":                       "gel, sqlite:<file> or reporter:<url>",
		"file:trace.json":                "gel, sqlite:<file> or reporter:<url>",
		"sqlite:":                        "names no file",
		"reporter:reporter.example:8080": "names no address",
	} {
		e := &extractor{kept: map[string]*document{}}
		//	quoted: a bare sqlite: would be a mapping, refused before the mode is read
		answer := e.handle(process.Request{Op: "hello", Project: "tools", Repository: "tools",
			Configuration: []byte(processAndTools + "storage: \"" + storage + "\"\n")})
		if !strings.Contains(answer.Error, says) {
			t.Errorf("storage %s: error %q, want %q", storage, answer.Error, says)
		}
	}
	e := greeted(t)
	if _, _, err := open(e.config, "", "", false); err == nil {
		t.Error("gel is opened without -fo")
	}
}
