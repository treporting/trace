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
// @implements TC_243@1.1.1, TC_244@1.1.1, TC_245@1.1.1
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

// every file whose path a level names is an artifact at that level - a test
// report with no test run in it, the object code report and the coverage
// report too; a file whose path no level names is not read, and the run
// says so with the file and the label
//
// @implements TC_242@1.1.1, TC_246@1.1.1, TC_247@1.1.1, TC_248@1.1.1
func Test_Extract_EachFileAtTheLevelOfItsPath(t *testing.T) {

	var out bytes.Buffer
	before := messages
	messages = &out
	defer func() { messages = before }()

	empty := "# Test report\n\n## Test execution\n\n| Requirement | Test case | Test procedure | Verdict |\n|---|---|---|---|\n"
	runs := runsWith(
		process.Request{Op: "content", Path: "/tag/T046.0/testreports/software.md", Content: []byte(empty)},
		process.Request{Op: "content", Path: "/tag/T046.0/testreports/object-code.md",
			Content: reportOf(map[string][]string{"check": {"check/check.go@Check"}})},
		process.Request{Op: "content", Path: "/tag/T046.0/testreports/coverage.md",
			Content: coverageReportFor("| check/check.go@Check | yes | 7/15 |")})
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
	for path, want := range map[string]string{
		"testcases/software.yaml":    "r5tc",
		"testreports/software.md":    "r5tr",
		"testreports/object-code.md": "oc1",
		"testreports/coverage.md":    "r5tr",
	} {
		if got, ok := levels[path]; !ok || got != want {
			t.Errorf("%s is an artifact at %q, %v, want %s", path, got, ok, want)
		}
	}
	if level, ok := levels["notes/requirements.yaml"]; ok {
		t.Errorf("notes/requirements.yaml is an artifact at %q", level)
	}
	for _, artifact := range artifacts {
		if artifact.Level == "" {
			t.Errorf("%s is an artifact without a level", artifact.ModulePath)
		}
	}
	if kept := strings.Join(keptIn(t, source), "\n"); strings.Contains(kept, "SR_9") {
		t.Errorf("SR_9 of a file not read is written:\n%s", kept)
	}
	if warned := out.String(); !strings.Contains(warned,
		"warning: "+name+": notes/requirements.yaml in T046.0: no level of the configuration names its path, not read") {
		t.Errorf("the file not read is not said:\n%s", warned)
	}
}
