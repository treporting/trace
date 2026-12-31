//go:build unit || integration

// What the unit tests and the integration tests of the package share.

package extract

import (
	"fmt"
	configuration "github.com/treporting/connector/configuration"
	process "github.com/treporting/connector/process"
	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
	"gorm.io/driver/sqlite"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// extractInto walks both runs with the configuration given and writes each
// into the storage that configuration names, the way main does
func extractInto(t *testing.T, config, options, branch string, remove bool) {

	t.Helper()
	extractRunsInto(t, runs, config, options, branch, remove)
}

// extractRunsInto is extractInto of the runs given: each run handed to the
// three programs, extractyaml, extractcode and extractmd, and written by each
// in this order, as extractor-trace closes them - the storage emptied first,
// where remove asks for it, as extractor-trace does
func extractRunsInto(t *testing.T, runs []run, config, options, branch string, remove bool) {

	t.Helper()
	if remove {
		removeFirst(t, config, options, branch, Removal{All: true})
	}
	for _, each := range runs {
		if err := extractRun(t, each, config, options, branch, false); err != nil {
			t.Fatalf("run of %s: %v", each.repository, err)
		}
	}
}

// extractRun hands one run to the three programs, every file before any of
// them writes, and has each write it then, in order - as extractor-trace
// walks the library and closes the programs after it; it answers what the
// first that failed to write said. A file a program refuses fails the test
// where refusing is false, and is answered as one where it is true, the way
// extractor-trace goes on.
func extractRun(t *testing.T, each run, config, options, branch string, refusing bool) error {

	t.Helper()
	var programs []*extractor
	for _, kind := range []Kind{YAML, Code, Markdown} {
		e := &extractor{kept: map[string]*document{}, found: map[string]*storages.EdgedbRequirement{},
			kind: kind, options: options, branch: branch}
		requests := append([]process.Request{{Op: "hello", Project: each.project, System: each.system,
			Repository: each.repository, Configuration: []byte(config)}}, each.requests...)
		//	a file of another kind is not wanted, and so not handed; a
		//	revision is asked only of a file the program keeps
		keeps := map[string]bool{}
		for _, request := range requests {
			if request.Op == "content" && !kind.wants(request.Path) ||
				request.Op == "revision" && !keeps[request.Path] {
				continue
			}
			answer := e.handle(request)
			if answer.Error != "" && (!refusing || request.Op != "content") {
				t.Fatalf("%s %s: %s", request.Op, request.Path, answer.Error)
			}
			if request.Op == "content" && answer.Want {
				keeps[request.Path] = true
			}
		}
		programs = append(programs, e)
	}
	for i, e := range programs {
		if err := e.finish(); err != nil {
			return fmt.Errorf("%s: %w", []string{"extractyaml", "extractcode", "extractmd"}[i], err)
		}
	}
	return nil
}

// removeFirst removes what the removal asks from the storage the
// configuration names, as extractor-trace does before any package is
// started
func removeFirst(t *testing.T, config, options, branch string, r Removal) {

	t.Helper()
	parsed, err := configuration.Parse([]byte(config))
	if err != nil {
		t.Fatal(err)
	}
	if err := Remove(parsed, options, branch, false, r); err != nil {
		t.Fatal(err)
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
        - {key: r1, name: PROC, prefix: PROC, level: rules, paths: ['rules/*.yaml']}
        - {key: r2, name: TOOL, prefix: TOOL, paths: ['tools/*.yaml']}
lproject:
  - name: tools
    repository: tools
    head:
      - {key: r5, name: SR, prefix: SR, paths: ['requirements/*.yaml']}
      - {key: r5tc, name: SwVal, prefix: TC, paths: [testcases/software.yaml]}
      - {key: r5tp, name: SwVal TP, paths: ['*_test.go', '*.test.js', '*.test.jsx']}
      - {key: r5tr, name: SwVal TR, paths: [reports/software.md, testreports/software.md, coverage.md]}
      - {key: sc1, name: SC, paths: ['*!(_test).go']}
      - {key: d1, name: DOC, paths: ['*.md']}
releases:
  T046:
    tools: [T046.0]
`

// sqliteOf is the configuration of the runs writing a sqlite file
func sqliteOf(file string) string {
	return withTests + "storage: sqlite:" + file + "\n"
}

// reportOf is an object code report of the commit c0ffee1, with a section of
// each build output given and its rows, and the sections that hold no
// functions
func reportOf(outputs map[string][]string) []byte {

	var b strings.Builder
	b.WriteString("# Object code report\n\nEach function of the source code of each build output.\n\n" +
		"## Build\n\n- Label: T046.0\n- Commit: c0ffee1\n- Date: 2026-12-16\n")
	names := slices.Sorted(func(yield func(string) bool) {
		for name := range outputs {
			if !yield(name) {
				return
			}
		}
	})
	for _, name := range names {
		//	a bundle, by its name, heads its column In bundle, as objectcode
		//	writes it
		kind, head := "binary", "- Binary: "+name
		if strings.HasSuffix(name, ".js") {
			kind, head = "bundle", "- Bundle: "+name+" (viewer)"
		}
		b.WriteString("\n## " + name + "\n\n" + head + "\n\n" +
			"| Function | Symbol | In " + kind + " | Hash | Called by tests | Statements |\n|---|---|---|---|---|---|\n")
		for _, row := range outputs[name] {
			b.WriteString(row + "\n")
		}
	}
	b.WriteString("\n## maturity.js\n\nNo source map: maturity.js.map is not there.\n\n" +
		"## Change history\n\n| Version | Date | Change | Reason | By |\n|---|---|---|---|---|\n" +
		"| 1.1.1 | 2026-12-16 | T046.0 | #1 | objectcode |\n")
	return []byte(b.String())
}

// coverageReportFor is a coverage report of the Go functions of its rows,
// with the row Total and the table of the change history around them
func coverageReportFor(rows ...string) []byte {

	return []byte("# Coverage report\n\nEach function of the source code of the subsystem, per language.\n\n" +
		"## Build\n\n- Label: T046.0\n- Commit: c0ffee1\n- Date: 2026-12-16\n\n" +
		"## Go\n\n| Function | Called by tests | Statements |\n|---|---|---|\n" + strings.Join(rows, "\n") +
		"\n| Total | 1/2 | 7/18 |\n\n" +
		"## Change history\n\n| Version | Date | Change | Reason | By |\n|---|---|---|---|---|\n" +
		"| 1.1.1 | 2026-12-16 | T046.0 | #1 | objectcode |\n")
}

// the configuration of the runs with object code in the head of tools: oc1,
// the one level of it the storage holds
func withObjectCode(file string) string {
	sc1 := "      - {key: sc1, name: SC, paths: ['*!(_test).go']}\n"
	return strings.Replace(sqliteOf(file), sc1, sc1+"      - {key: oc1, name: OC, paths: [object-code.md]}\n", 1)
}

// runsWith is the two runs, the code of tools with a function that implements
// nothing, and the requests given after them in the run of tools
func runsWith(more ...process.Request) []run {

	withHelper := slices.Clone(runs)
	tools := withHelper[1]
	tools.requests = nil
	for _, request := range runs[1].requests {
		if request.Path == "/tag/T046.0/check/check.go" && request.Op == "content" {
			request.Content = []byte(annotated("package check\n\n// {at}implements SR_1@1.1.1\nfunc Check() {}\n\n" +
				"func Helper() {}\n"))
		}
		tools.requests = append(tools.requests, request)
	}
	//	each file given with its revision, as the connector hands one kept:
	//	the reports too are artifacts
	for _, request := range more {
		tools.requests = append(tools.requests, request)
		if request.Op == "content" {
			tools.requests = append(tools.requests,
				process.Request{Op: "revision", Path: request.Path, Revision: "r-" + filepath.Base(request.Path)})
		}
	}
	withHelper[1] = tools
	return withHelper
}

// codeIn is codeOf the sqlite file
func codeIn(t *testing.T, file string) []string {

	t.Helper()
	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return codeOf(t, sqlstore.Source{Store: store, Name: "sqlite"})
}

// codeOf is each piece of code of the baseline T046.0 the source holds, a
// line each: level, module, key and coverage, the requirements that piece
// implements as the tree reaches them, and the piece it is built from
func codeOf(t *testing.T, source storages.Source) []string {

	t.Helper()
	scope := storages.FilterTrace{Organization: "treporting", RProject: "process & tools", Release: "T046",
		LProject: "tools", Library: "T046.0"}
	data, err := source.ScopedReduced(scope, storages.TypeRequirement|storages.TypeCode)
	if err != nil {
		t.Fatal(err)
	}
	implementing := map[string][]string{}
	roots, err := source.Tree(scope)
	if err != nil {
		t.Fatal(err)
	}
	var walk func(*storages.EdgedbRequirement)
	walk = func(r *storages.EdgedbRequirement) {
		for _, code := range r.ImplementedBy {
			at := code.Level + " " + code.ObjectKey
			if !slices.Contains(implementing[at], r.ObjectKey) {
				implementing[at] = append(implementing[at], r.ObjectKey)
			}
		}
		for _, child := range r.ParentOf {
			walk(child)
		}
	}
	for _, root := range roots {
		walk(root)
	}
	var lines []string
	for _, code := range data.Codes {
		module := code.ModuleID
		if code.Level == "sc1" {
			module = "-"
		}
		var from []string
		for _, source := range code.BuiltFrom {
			from = append(from, source.Level+" "+source.ObjectKey)
		}
		lines = append(lines, fmt.Sprintf("%s %s %s %q implements %v built from %v", code.Level, module,
			code.ObjectKey, code.Coverage, implementing[code.Level+" "+code.ObjectKey], from))
	}
	slices.Sort(lines)
	return lines
}

// a run of one repository: who greets, and what is walked
type run struct {
	project, repository, system string
	requests                    []process.Request
}

// file is the content of one file walked, and its revision
// annotated writes @ where a fixture says {at}: a line of a fixture that
// begins with an annotation is read by linkcheck as an annotation of trace,
// and compared with the requirements of the extractor.
func annotated(content string) string {
	return strings.ReplaceAll(content, "{at}", "@")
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

var at = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

func file(path, content string) []process.Request {
	return []process.Request{
		{Op: "content", Path: path, Content: []byte(content)},
		{Op: "revision", Path: path, Revision: "r-" + filepath.Base(path)},
	}
}
