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
// @implements TC_243@2.4.1, TC_244@2.4.1, TC_245@2.4.1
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

// every file is an artifact at the level its path names, and what it holds
// too - a test report with no test run in it, the object code report and the
// coverage report as well; a README holding nothing read is at d1, the level
// of the documents, and so is a file whose path no other level names, a
// document whose content is not read
//
// @implements TC_242@3.3.1, TC_246@3.3.1, TC_247@3.3.1, TC_248@2.3.1, TC_249@1.4.1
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
		process.Request{Op: "content", Path: "/tag/T046.0/README.md", Content: []byte("# tools\n\nA readme.\n")},
		//	a file of requirements in a folder no path names
		process.Request{Op: "content", Path: "/tag/T046.0/notes/requirements.yaml", Content: []byte(`type: requirements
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
	levels, categories := map[string]string{}, map[string]string{}
	for _, artifact := range artifacts {
		levels[artifact.ModulePath] = artifact.Level
		categories[artifact.ModulePath] = artifact.Category
	}
	for path, want := range map[string]string{"testcases/software.yaml": "r5tc", "testreports/software.md": "r5tr",
		"testreports/object-code.md": "oc1", "testreports/coverage.md": "r5tr", "README.md": "d1",
		"notes/requirements.yaml": "d1"} {
		if got, ok := levels[path]; !ok || got != want {
			t.Errorf("%s is an artifact at %q, %v, want %s", path, got, ok, want)
		}
	}
	if got := categories["testreports/software.md"]; got != "Testreport" {
		t.Errorf("the empty test report is of the kind %q, want Testreport", got)
	}
	if got := categories["notes/requirements.yaml"]; got != "Document" {
		t.Errorf("notes/requirements.yaml is of the kind %q, want Document", got)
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
		"warning: "+name+": notes/requirements.yaml in T046.0: no level of the configuration but d1 names its path, what it holds is not read") {
		t.Errorf("the file not read is not said:\n%s", warned)
	}
}

// a file of tests at a path of r5tp whose tests name no requirement is an
// artifact at r5tp, a test procedure, though it holds no test procedure read
//
// @implements TC_250@1.3.1
func Test_Extract_AFileOfTestsNamingNoRequirementIsATestProcedure(t *testing.T) {

	runs := runsWith(process.Request{Op: "content", Path: "/tag/T046.0/model/carried_test.go",
		Content: []byte("package model\n\nimport \"testing\"\n\nfunc Test_Carried(t *testing.T) {}\n")})

	file := filepath.Join(t.TempDir(), "trace.db")
	extractRunsInto(t, runs, sqliteOf(file), "", "", false)

	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	artifacts, err := sqlstore.Source{Store: store, Name: "sqlite:" + file}.Artifacts("treporting")
	if err != nil {
		t.Fatal(err)
	}
	for _, artifact := range artifacts {
		if artifact.ModulePath != "model/carried_test.go" {
			continue
		}
		if artifact.Level != "r5tp" || artifact.Category != "Testprocedure" {
			t.Errorf("model/carried_test.go is an artifact at %q of the kind %q, want r5tp, Testprocedure",
				artifact.Level, artifact.Category)
		}
		return
	}
	t.Errorf("model/carried_test.go is no artifact")
}

// a file on d1 is of the category its own type names, review, criteria,
// verification or normative; a type of no such kind gives none; a path d1
// names under a category gives that one, after the type, and a file of
// neither is a Document
//
// @implements TC_251@1.2.1, TC_252@1.2.1, TC_253@1.2.1, TC_254@1.2.1, TC_256@1.2.1, TC_257@1.2.1
func Test_Extract_AFileOnD1IsOfTheCategoryOfItsTypeElseOfItsPath(t *testing.T) {

	files := map[string]string{
		"reviews/results/one.yaml":   "type: review\nlevel: r5\n",
		"reviews/criteria-r5.yaml":   "type: criteria\nlevel: r5\n",
		"verifications/one.yaml":     "type: verification\nlevel: r5\n",
		"regulatory/one.yaml":        "type: normative\nlevel: n1\n",
		"documents.yaml":             "type: documents\n",
		"verifications/one.md":       "# The demonstration of SR_1\n",
		"verifications/elsewhere.md": "# Not named by a category\n",
	}
	want := map[string]string{
		"reviews/results/one.yaml":   "Reviewresult",
		"reviews/criteria-r5.yaml":   "Reviewcriteria",
		"verifications/one.yaml":     "Verificationresult",
		"regulatory/one.yaml":        "Normative",
		"documents.yaml":             "Document",
		"verifications/one.md":       "Verificationresult",
		"verifications/elsewhere.md": "Document",
	}
	var requests []process.Request
	for path, content := range files {
		requests = append(requests, process.Request{Op: "content", Path: "/tag/T046.0/" + path, Content: []byte(content)})
	}

	file := filepath.Join(t.TempDir(), "trace.db")
	//	d1 names reviews/results too, under another category: the type of
	//	the file comes first
	config := strings.Replace(sqliteOf(file), "{key: d1, name: DOC, paths: ['*.md']}",
		"{key: d1, name: DOC, paths: ['*.md'], categories: [{category: Verificationresult, "+
			"paths: ['reviews/results/*.yaml', verifications/one.md]}]}", 1)
	extractRunsInto(t, runsWith(requests...), config, "", "", false)

	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	artifacts, err := sqlstore.Source{Store: store, Name: "sqlite:" + file}.Artifacts("treporting")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, artifact := range artifacts {
		if _, ours := want[artifact.ModulePath]; !ours {
			continue
		}
		if artifact.Level != "d1" {
			t.Errorf("%s is at %q, want d1", artifact.ModulePath, artifact.Level)
		}
		got[artifact.ModulePath] = artifact.Category
	}
	for path, category := range want {
		if got[path] != category {
			t.Errorf("%s is of the category %q, want %q", path, got[path], category)
		}
	}
}

// a level names categories for the paths of its files: a workflow on sc1
// named under Configuration is of that category, and its piece of code is
// read at sc1 all the same; a file on sc1 named under none is Sourcecode;
// the first category that names a path counts
//
// @implements TC_258@1.1.1, TC_259@1.1.1, TC_260@1.1.1, TC_261@1.1.1
func Test_Extract_AFileIsOfTheCategoryItsLevelNamesForItsPath(t *testing.T) {

	runs := runsWith(
		process.Request{Op: "content", Path: "/tag/T046.0/.github/workflows/build.yml",
			Content: []byte(annotated("# the build\n# {at}implements SR_1@1.1.1\nname: build\n"))},
		process.Request{Op: "content", Path: "/tag/T046.0/model/model.go",
			Content: []byte("package model\n\nfunc Model() {}\n")})

	file := filepath.Join(t.TempDir(), "trace.db")
	config := strings.Replace(sqliteOf(file), "{key: sc1, name: SC, paths: ['*!(_test).go']}",
		"{key: sc1, name: SC, paths: ['*!(_test).go', '*.yml'], categories: [{category: Configuration, paths: ['*.yml']}, "+
			"{category: Testreport, paths: [.github/workflows/build.yml]}]}", 1)
	extractRunsInto(t, runs, config, "", "", false)

	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	artifacts, err := sqlstore.Source{Store: store, Name: "sqlite:" + file}.Artifacts("treporting")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{".github/workflows/build.yml": "Configuration", "model/model.go": "Sourcecode"}
	got := map[string]string{}
	for _, artifact := range artifacts {
		if _, ours := want[artifact.ModulePath]; !ours {
			continue
		}
		if artifact.Level != "sc1" {
			t.Errorf("%s is at %q, want sc1", artifact.ModulePath, artifact.Level)
		}
		got[artifact.ModulePath] = artifact.Category
	}
	for path, category := range want {
		if got[path] != category {
			t.Errorf("%s is of the category %q, want %q", path, got[path], category)
		}
	}

	read := false
	for _, line := range codeIn(t, file) {
		if strings.Contains(line, ".github/workflows/build.yml") && strings.HasPrefix(line, "sc1 ") &&
			strings.Contains(line, "SR_1") {
			read = true
		}
	}
	if !read {
		t.Errorf("the piece of code of .github/workflows/build.yml is not read at sc1 with SR_1: %q", codeIn(t, file))
	}
}

// a work product of a Markdown file is named by its first heading, one of no
// heading and any other by its file name with its extension; its path is
// handed as read beside the name
//
// @implements TC_262@1.1.1, TC_263@1.1.1, TC_264@1.1.1, TC_265@1.1.1
func Test_Extract_AWorkProductIsNamedByItsFirstHeadingElseByItsFileName(t *testing.T) {

	files := map[string]string{
		"requirements/software-requirements.md": "# Software requirements of extractor-trace (r5)\n\nWhat it does.\n",
		"README.md":                             "# trace\n\nThe product.\n\n# More\n",
		"notes.md":                              "No heading here.\n",
		"model/model.go":                        "package model\n\nfunc Model() {}\n",
	}
	want := map[string]string{
		"requirements/software-requirements.md": "Software requirements of extractor-trace (r5)",
		"README.md":                             "trace",
		"notes.md":                              "notes.md",
		"model/model.go":                        "model.go",
	}
	var requests []process.Request
	for path, content := range files {
		requests = append(requests, process.Request{Op: "content", Path: "/tag/T046.0/" + path, Content: []byte(content)})
	}

	file := filepath.Join(t.TempDir(), "trace.db")
	extractRunsInto(t, runsWith(requests...), sqliteOf(file), "", "", false)

	store, err := sqlstore.Open(sqlite.Open(file), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	artifacts, err := sqlstore.Source{Store: store, Name: "sqlite:" + file}.Artifacts("treporting")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, artifact := range artifacts {
		if _, ours := want[artifact.ModulePath]; ours {
			got[artifact.ModulePath] = artifact.Name
		}
	}
	for path, name := range want {
		if got[path] != name {
			t.Errorf("the work product of %s is named %q, want %q", path, got[path], name)
		}
	}
}
