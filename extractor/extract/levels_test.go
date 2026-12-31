//go:build unit

package extract

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	configuration "github.com/treporting/connector/configuration"
	process "github.com/treporting/connector/process"
	"github.com/treporting/trace/storage/sqlstore"
	"gorm.io/driver/sqlite"
)

// a pattern with / matches the path from the folder of the lproject alone, a
// pattern without / the name of a file in any folder, and !(...) anything
// but what it holds
//
// @implements TC_243@2.1.1, TC_244@2.1.1, TC_245@2.1.1
func Test_LevelOfPath_ThePatternsOfTheConfiguration(t *testing.T) {

	head := []configuration.Column{
		{Key: "r5tc", Paths: []string{"testcases/software.yaml"}},
		{Key: "r5tp", Paths: []string{"*_test.go"}},
	}
	code := []configuration.Column{{Key: "sc1", Paths: []string{"*!(_test).go"}}}
	for _, each := range []struct {
		head  []configuration.Column
		file  string
		level string
	}{
		{head, "testcases/software.yaml", "r5tc"},
		{head, "x/testcases/software.yaml", ""},
		{head, "model/carried_test.go", "r5tp"},
		{code, "model/carried.go", "sc1"},
		{code, "model/carried_test.go", ""},
	} {
		level, placed := levelOfPath(each.head, each.file)
		if level != each.level || placed != (each.level != "") {
			t.Errorf("%s is at %q, %v, want %q", each.file, level, placed, each.level)
		}
	}
}

// every file whose path a level names is an artifact at d1, the level of the
// documents - a test report with no test run in it, the object code report,
// the coverage report and a README holding nothing read too - and what it
// holds is at the level its path names; a file whose path no level names is
// not read, and the run says so with the file and the label
//
// @implements TC_242@2.1.1, TC_246@2.1.1, TC_247@2.1.1, TC_248@1.2.1, TC_249@1.1.1
func Test_Extract_EachFileAtTheLevelOfItsPath(t *testing.T) {

	var out bytes.Buffer
	before := messages
	messages = &out
	defer func() { messages = before }()

	empty := "# Test report\n\n## Test execution\n\n| Requirement | Test case | Test procedure | Verdict |\n|---|---|---|---|\n"
	runs := runsWith(
		process.Request{Op: "content", Path: "/tag/T046.0/testreports/software.md", Content: []byte(empty)},
		process.Request{Op: "content", Path: "/tag/T046.0/testreports/object-code.md",
			Content: reportOf(map[string][]string{"check": {"| check/check.go@Check | main.Check | yes | 1 | yes | 7/15 |"}})},
		process.Request{Op: "content", Path: "/tag/T046.0/testreports/coverage.md",
			Content: coverageReportFor("| check/check.go@Check | yes | 7/15 |")},
		process.Request{Op: "content", Path: "/tag/T046.0/README.md", Content: []byte("# tools\n\nA readme.\n")})
	//	a file of requirements in a folder no path names, handed without its
	//	revision, as the connector hands a file not kept
	runs[1].requests = append(runs[1].requests, process.Request{Op: "content",
		Path: "/tag/T046.0/notes/requirements.yaml", Content: []byte(`type: requirements
level: r5
requirements:
- object_key: SR_9
  object_version: '1.1.1'
  object_text: a note
  status: approved
`)})

	file := filepath.Join(t.TempDir(), "trace.db")
	extractRunsInto(t, runs, withObjectCode(file), "", "", false)

	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	source := sqlstore.Source{Store: store, Name: "sqlite:" + file}
	artifacts, err := source.Artifacts("treporting")
	if err != nil {
		t.Fatal(err)
	}
	levels := map[string]string{}
	for _, artifact := range artifacts {
		levels[artifact.ModulePath] = artifact.Level
	}
	for _, path := range []string{"testcases/software.yaml", "testreports/software.md",
		"testreports/object-code.md", "testreports/coverage.md", "README.md"} {
		if got, ok := levels[path]; !ok || got != "d1" {
			t.Errorf("%s is an artifact at %q, %v, want d1", path, got, ok)
		}
	}
	if level, ok := levels["notes/requirements.yaml"]; ok {
		t.Errorf("notes/requirements.yaml is an artifact at %q", level)
	}
	for _, artifact := range artifacts {
		if artifact.Level != "d1" {
			t.Errorf("%s is an artifact at %q, want d1", artifact.ModulePath, artifact.Level)
		}
	}

	kept := strings.Join(keptIn(t, source), "\n")
	if !strings.Contains(kept, "test=TC_1/r5tc/") {
		t.Errorf("the test case of testcases/software.yaml is not at r5tc:\n%s", kept)
	}
	//	the two results of reports/software.md, and none of the empty report
	if !strings.Contains(kept, "Testresults:2 ") {
		t.Errorf("the empty test report holds results:\n%s", kept)
	}
	if strings.Contains(kept, "SR_9") {
		t.Errorf("SR_9 of a file not read is written:\n%s", kept)
	}
	if strings.Contains(kept, "README") {
		t.Errorf("an object of README.md is written:\n%s", kept)
	}
	code := strings.Join(codeIn(t, file), "\n")
	if !strings.Contains(code, "oc1 ") {
		t.Errorf("no object code at oc1:\n%s", code)
	}
	if warned := out.String(); !strings.Contains(warned,
		"warning: "+name+": notes/requirements.yaml in T046.0: no level of the configuration names its path, not read") {
		t.Errorf("the file not read is not said:\n%s", warned)
	}
}
