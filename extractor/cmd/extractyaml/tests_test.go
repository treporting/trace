//go:build unit

package main

import (
	"reflect"
	"slices"
	"testing"
	"time"

	process "github.com/treporting/connector/process"
	storages "github.com/treporting/trace/storage"
)

// The test procedures of a file of tests, as specs-and-deploy writes them:
// an annotation belongs to the first test declared after it, and one inside
// a string of test data is no annotation. Each keeps its text, up to the
// next test, annotation or declaration, for its change.
func Test_ProceduresOf_TheTestsBelowTheirAnnotations(t *testing.T) {

	content := []byte(annotated(`package check

// {at}implements TC_75@1.1.1, TC_76@1.1.1
func TestAKindOnNeitherList(t *testing.T) {
	found, unknown := find(t, map[string]string{
		"a.go":      "// @implements SR_01\n",
	})
}

// {at}verifies SR_24@3.1.1
//
// a second line of comment
func TestOnlyFirstInALineOfComment(t *testing.T) {}

func TestWithoutAnnotation(t *testing.T) {}

	// {at}implements TC_90@1.1.1
	it('draws the band', () => {})
`))

	got := proceduresOf("tools/annotation/check/check_test.go", content)
	want := []procedure{
		{name: "TestAKindOnNeitherList", implements: []string{"TC_75", "TC_76"},
			text: "func TestAKindOnNeitherList(t *testing.T) {\n\tfound, unknown := find(t, map[string]string{\n" +
				"\t\t\"a.go\":      \"// @implements SR_01\\n\",\n\t})\n}"},
		{name: "TestOnlyFirstInALineOfComment", verifies: []string{"SR_24"},
			text: "func TestOnlyFirstInALineOfComment(t *testing.T) {}"},
		{name: "draws the band", implements: []string{"TC_90"}, text: "\tit('draws the band', () => {})"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("proceduresOf =\n%+v\nwant\n%+v", got, want)
	}
}

// The verdicts of a test report, from its table Test execution and no other:
// the tables before it name procedures too, and carry no verdict.
func Test_VerdictsOf_TheTableTestExecution(t *testing.T) {

	content := []byte(`# Test report for subsystem test (SwVal)

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_27@1.2.1 | TC_75@1.1.1 | TestAKindOnNeitherList | tools/annotation/check/check_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_27@1.2.1 | TC_75@1.1.1 | TestAKindOnNeitherList | passed |
| SR_27@1.2.1 | TC_76@1.1.1 | TestAKindOnNeitherList | passed |
| SR_24@3.1.1 |  | TestOnlyFirstInALineOfComment | failed |

## Deviations

` + "`<empty>`" + `
`)

	got, isReport := verdictsOf(content)
	if !isReport {
		t.Fatal("verdictsOf: not a test report")
	}
	want := []verdict{
		{requirements: []string{"SR_27"}, testcases: []string{"TC_75"},
			procedure: "TestAKindOnNeitherList", verdict: "passed"},
		{requirements: []string{"SR_27"}, testcases: []string{"TC_76"},
			procedure: "TestAKindOnNeitherList", verdict: "passed"},
		{requirements: []string{"SR_24"},
			procedure: "TestOnlyFirstInALineOfComment", verdict: "failed"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("verdictsOf =\n%+v\nwant\n%+v", got, want)
	}

	if _, isReport := verdictsOf([]byte("# README\n\n## Test implementation\n")); isReport {
		t.Error("a markdown without the table Test execution is read as a test report")
	}

	//	the example of formats.md, in a block of code
	example := []byte("# Formats\n\n```markdown\n## Test execution\n\n" +
		"| Requirement | Test case | Test procedure | Verdict |\n|---|---|---|---|\n" +
		"| SR_03@1.1.3 | TC_08@1.1.1 | TestX | passed |\n```\n")
	if verdicts, isReport := verdictsOf(example); isReport || len(verdicts) > 0 {
		t.Errorf("the example in a block of code is read as a test report: %v", verdicts)
	}
}

// Two tests of one name, one in each package, as tools T049.0 has them: the
// column Test procedure names them alike, the row's test case or requirement
// tells them apart.
func Test_ProcedureOf_TwoOfOneNameEachInItsPackage(t *testing.T) {

	approval := &storages.EdgedbTest{ObjectKey: "review/approval/approval_integration_test.go@TestASchemaIsTakenFromTheRepoAbove"}
	check := &storages.EdgedbTest{ObjectKey: "schema/check/check_test.go@TestASchemaIsTakenFromTheRepoAbove"}
	byHand := &storages.EdgedbTest{ObjectKey: "a/a_test.go@TestB"}
	other := &storages.EdgedbTest{ObjectKey: "b/b_test.go@TestB"}
	once := &storages.EdgedbTest{ObjectKey: "c/c_test.go@TestC"}
	procedures := map[string][]carried{
		"TestASchemaIsTakenFromTheRepoAbove": {
			{test: approval, implements: []string{"TC_170"}},
			{test: check, implements: []string{"TC_164"}},
		},
		"TestB": {
			{test: byHand, verifies: []string{"SR_24"}},
			{test: other, verifies: []string{"SR_25"}},
		},
		"TestC": {{test: once, implements: []string{"TC_1"}}},
	}

	for _, wanted := range []struct {
		row  verdict
		want *storages.EdgedbTest
	}{
		{verdict{requirements: []string{"SR_110"}, testcases: []string{"TC_170"},
			procedure: "TestASchemaIsTakenFromTheRepoAbove"}, approval},
		{verdict{requirements: []string{"SR_107"}, testcases: []string{"TC_164"},
			procedure: "TestASchemaIsTakenFromTheRepoAbove"}, check},
		{verdict{requirements: []string{"SR_25"}, procedure: "TestB"}, other},
		//	one of the name: its row needs not name it
		{verdict{testcases: []string{"TC_9"}, procedure: "TestC"}, once},
		//	two of the name and a row that names neither, or both
		{verdict{testcases: []string{"TC_9"}, procedure: "TestASchemaIsTakenFromTheRepoAbove"}, nil},
		{verdict{testcases: []string{"TC_164", "TC_170"}, procedure: "TestASchemaIsTakenFromTheRepoAbove"}, nil},
		{verdict{procedure: "TestNoOnes"}, nil},
	} {
		if got := procedureOf(procedures, wanted.row); got != wanted.want {
			t.Errorf("procedureOf(%s %v %v) = %v, want %v", wanted.row.procedure,
				wanted.row.testcases, wanted.row.requirements, got, wanted.want)
		}
	}
}

// The files read for their tests or their code, by name: the list
// testreport reads, and the code of kinds.yaml.
func Test_Wanted_TheFilesThatMayHoldWhatIsRead(t *testing.T) {

	for _, file := range []struct {
		name string
		want bool
	}{
		{"/tag/T045/tools/testcases/software.yaml", true},
		{"/tag/T045/tools/testreports/software.md", true},
		{"/tag/T045/tools/annotation/check/check_test.go", true},
		{"/tag/T045/src/App.test.jsx", true},
		{"/tag/T045/tools/annotation/check/check.go", true},
		{"/branch/main/.github/build/.golangci.yml", true},
		{"/tag/T045/go.mod", false},
		{"/tag/T045/LICENSE", false},
	} {
		if got := wanted(file.name); got != file.want {
			t.Errorf("wanted(%s) = %v, want %v", file.name, got, file.want)
		}
	}
}

// A label is a release, or a library delivered into one: the same twice is
// one baseline, two libraries of one release are two - each its own keys,
// which T046.0 and T046.1 of tools share.
func Test_Open_EachLibraryALabelOfItsOwn(t *testing.T) {

	e := &extractor{}
	e.open("T046", "T046.0", time.Now())
	first := e.current
	e.open("T046", "T046.0", time.Now())
	if len(e.labels) != 1 || e.current != first {
		t.Errorf("T046.0 twice is %d baselines, want 1", len(e.labels))
	}
	e.open("T046", "T046.1", time.Now())
	if len(e.labels) != 2 || e.current == first || e.current.library != "T046.1" {
		t.Errorf("T046.1 goes on with %s", labelOf(e.current))
	}
	e.open("T046", "", time.Now())
	if len(e.labels) != 3 || e.current.library != "" {
		t.Errorf("the release itself goes on with %s", labelOf(e.current))
	}
}

// the configuration of process & tools, as the operator gathered it
const processAndTools = `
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
      - {key: sc1, name: SC}
releases:
  T046:
    tools: [T046.0, T046.1]
`

// greeted is an extractor greeted for tools, as extractor-trace greets it
func greeted(t *testing.T) *extractor {

	e := &extractor{kept: map[string]*document{}}
	answer := e.handle(process.Request{Op: "hello", Project: "tools", System: "GITHUB/treporting/tools",
		Repository: "tools", Configuration: []byte(processAndTools)})
	if answer.Error != "" {
		t.Fatal(answer.Error)
	}
	return e
}

// The greeting brings the configuration: the rproject and its subsystems
// are the configuration's, and a project it does not name is refused.
func Test_Hello_TheConfigurationNamesTheProjects(t *testing.T) {

	e := greeted(t)
	if e.organization != "treporting" || e.rproject != "process & tools" ||
		!reflect.DeepEqual(e.lprojects, []string{"tools"}) || e.project != "tools" {
		t.Errorf("greeted as %s / %s, subsystems %v, project %s", e.organization, e.rproject, e.lprojects, e.project)
	}

	other := &extractor{}
	if answer := other.handle(process.Request{Op: "hello", Project: "pdf",
		Configuration: []byte(processAndTools)}); answer.Error == "" {
		t.Errorf("a project the configuration does not name is greeted")
	}
	if answer := other.handle(process.Request{Op: "hello", Project: "tools"}); answer.Error == "" {
		t.Errorf("a greeting without a configuration is taken")
	}
	if answer := other.handle(process.Request{Op: "hello", Project: "tools", Repository: "pdf",
		Configuration: []byte(processAndTools)}); answer.Error == "" {
		t.Errorf("a repository the configuration gives no head is greeted")
	}
}

// A run reads the levels of its repository's head and no other: T044 of
// specs-and-deploy-process still holds the SRs of tools and the UN of the
// product, the UN at level r1 and the TOOLs at level tool. The column is the
// one of the key's prefix; what has none is counted as not read, the links
// of an SR go with it, and a file with nothing left is no artifact. The
// level of the file stays the one of its path.
func Test_KeepTheRepositorysLevels_AnOldTagHoldsWhatMovedElsewhere(t *testing.T) {

	e := &extractor{kept: map[string]*document{}}
	if answer := e.handle(process.Request{Op: "hello", Project: "process & tools",
		System: "GITHUB/treporting/specs-and-deploy-process", Repository: "specs-and-deploy-process",
		Configuration: []byte(processAndTools)}); answer.Error != "" {
		t.Fatal(answer.Error)
	}
	system := "GITHUB/treporting/specs-and-deploy-process"
	tools := &document{system: system, level: "tool", requirements: []*storages.EdgedbRequirement{
		{ObjectKey: "TOOL_01", Level: "tool"}}, sources: map[string][]string{"TOOL_01": {"PROC_01@1"}}}
	srs := &document{system: system, level: "r5", requirements: []*storages.EdgedbRequirement{
		{ObjectKey: "SR_01", Level: "r5"}, {ObjectKey: "SR_02", Level: "r5"}},
		sources: map[string][]string{"SR_01": {"TOOL_01@1"}}}
	needs := &document{system: system, level: "r1", requirements: []*storages.EdgedbRequirement{
		{ObjectKey: "UN_01", Level: "r1"}}}
	current := &label{name: "T044", files: []*document{tools, srs, needs}}

	skipped := e.keepTheRepositorysLevels(current)
	if !reflect.DeepEqual(skipped, map[string]int{"SR": 2, "UN": 1}) {
		t.Errorf("not read: %v, want 2 SR and 1 UN", skipped)
	}
	if len(current.files) != 1 || current.files[0] != tools {
		t.Fatalf("%d files kept, want the TOOL file alone", len(current.files))
	}
	if tools.requirements[0].Level != "r2" {
		t.Errorf("TOOL_01 of a file at level tool is in %q, want r2 by its prefix", tools.requirements[0].Level)
	}
	if len(srs.sources) != 0 || len(tools.sources) != 1 {
		t.Errorf("the links of what is not read stay: %v", srs.sources)
	}
}

// A level the configuration shows in another column is that one's: the
// rules of specs-and-deploy-process are r1.
func Test_ColumnOf_TheColumnTheConfigurationShowsItIn(t *testing.T) {

	e := greeted(t)
	for level, want := range map[string]string{"rules": "r1", "r2": "r2", "r5tc": "r5tc"} {
		if got := e.columnOf(level); got != want {
			t.Errorf("columnOf(%s) = %s, want %s", level, got, want)
		}
	}
}

// An id is first what this run read, by its key; one it did not read and
// that has no version, or whose prefix has no column, names nothing - the
// branch is not asked for it.
func Test_RequirementOf_ReadFirstThenNothingWithoutVersion(t *testing.T) {

	e := greeted(t)
	read := map[string]*storages.EdgedbRequirement{"SR_01": {ObjectKey: "SR_01"}}
	if r, ok, err := e.requirementOf(nil, read, "SR_01@9.9.9", "T046"); err != nil || !ok || r != read["SR_01"] {
		t.Errorf("SR_01 read here is %v, %v, %v", r, ok, err)
	}
	for _, id := range []string{"TOOL_03", "XYZ_01@1.0.0"} {
		if _, ok, err := e.requirementOf(nil, read, id, "T046"); err != nil || ok {
			t.Errorf("%s names %v, %v", id, ok, err)
		}
	}
}

// The code of a file: the declaration below an @implements, or the file
// where none follows - the comment of a package, the head of a yaml. An
// @verifies is a test's, and no code.
func Test_CodesOf_TheDeclarationBelowItsAnnotation(t *testing.T) {

	content := []byte(annotated(`// Command annotationcheck checks the annotations.
//
// {at}implements SR_24@3.1.1, SR_25@2.2.1
package main

// Annotation is one annotation.
type Annotation struct{}

// {at}implements SR_35@1.1.1
//
// what it does
func (c *Checker) Find(paths []string) {}

// {at}verifies SR_01@1.1.1
func Helper() {}

func NotAnnotated() {}
`))
	got := withoutText(codesOf("annotation/cmd/annotationcheck/main.go", content))
	want := []code{
		{name: "annotation/cmd/annotationcheck/main.go", implements: []string{"SR_24", "SR_25"}},
		{name: "annotation/cmd/annotationcheck/main.go@Checker.Find", implements: []string{"SR_35"}},
		//	a function that implements nothing is read too, since 2026-11-18;
		//	an @verifies is a test's and names nothing it implements
		{name: "annotation/cmd/annotationcheck/main.go@Helper"},
		{name: "annotation/cmd/annotationcheck/main.go@NotAnnotated"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("codesOf =\n%+v\nwant\n%+v", got, want)
	}

	shell := withoutText(codesOf(".github/build/steps.sh", []byte("#!/bin/sh\n# @implements SR_50@1.1.1\nset -e\n\n"+
		"# @implements SR_51@1.1.1\nlint() {\n}\n# @implements SR_52@1.1.1\nfunction test_all {\n}\n")))
	if !reflect.DeepEqual(shell, []code{{name: ".github/build/steps.sh", implements: []string{"SR_50", "SR_52"}},
		{name: ".github/build/steps.sh@lint", implements: []string{"SR_51"}}}) {
		t.Errorf("codesOf of a shell script = %+v", shell)
	}

	yml := withoutText(codesOf(".github/build/.golangci.yml", []byte("# the linters\n# @implements SR_53@2.1.1\nversion: \"2\"\n")))
	if !reflect.DeepEqual(yml, []code{{name: ".github/build/.golangci.yml", implements: []string{"SR_53"}}}) {
		t.Errorf("codesOf of a yaml = %+v", yml)
	}

	//	a function of JavaScript takes parameters, is exported, or is a
	//	constant; a class is read as a type, and its methods each on its own
	script := withoutText(codesOf("src/Table.jsx", []byte(annotated(`// {at}implements SR_60@1.1.1
import React from "react";

// {at}implements SR_61@1.1.1
export default function Table({ rows }) {
  return rows;
}

// {at}implements SR_62@1.1.1
export const cellOf = (row, column) => row[column];

const keyOf = async (row) => row.key;

// {at}implements SR_63@1.1.1
export class Loader {
  load(url) {
    return url;
  }
}

class Unnamed {}

function helper(a, b) {
  return a + b;
}
`))))
	if !reflect.DeepEqual(script, []code{
		{name: "src/Table.jsx", implements: []string{"SR_60"}},
		{name: "src/Table.jsx@Table", implements: []string{"SR_61"}},
		{name: "src/Table.jsx@cellOf", implements: []string{"SR_62"}},
		{name: "src/Table.jsx@keyOf"},
		{name: "src/Table.jsx@Loader", implements: []string{"SR_63"}},
		{name: "src/Table.jsx@Loader.load"},
		{name: "src/Table.jsx@helper"},
	}) {
		t.Errorf("codesOf of a JavaScript file = %+v", script)
	}
}

// namesOf is the names of codes, in their order.
func namesOf(codes []code) []string {
	var names []string
	for _, c := range codes {
		names = append(names, c.name)
	}
	return names
}

// A function of Go is keyed by its name, a method by the type of its
// receiver - without its pointer and its type parameters - and its name: two
// methods of one name on two types are two pieces of code.
//
// @implements TC_63@1.1.1
func Test_CodesOf_AMethodOfGoByTheTypeOfItsReceiver(t *testing.T) {

	content := []byte(annotated(`package write

// {at}implements SR_1@1.1.1
func Lines(n int) int { return n }

func (b *Binary) Lines() int { return 1 }

// {at}implements SR_2@1.1.1
func (b Bundle[K, V]) Lines() int { return 2 }
`))
	got := namesOf(codesOf("objectcode/write/section.go", content))
	want := []string{"objectcode/write/section.go@Lines", "objectcode/write/section.go@Binary.Lines",
		"objectcode/write/section.go@Bundle.Lines"}
	if !slices.Equal(got, want) {
		t.Errorf("codesOf = %q, want %q", got, want)
	}
}

// A function of JavaScript and of TypeScript is keyed by its name, a
// method by its class and its name.
//
// @implements TC_64@1.1.1
func Test_CodesOf_AMethodOfAScriptByItsClass(t *testing.T) {

	for file, content := range map[string]string{
		"src/load.js": `export function fetchAll(urls) {
  return urls.map((u) => fetch(u));
}

export class Loader {
  constructor(base) {
    this.base = { url: base };
  }

  // {at}implements SR_3@1.1.1
  async load(path) {
    if (path === "") {
      return null;
    }
    return fetchAll([this.base.url + path]);
  }

  static of(base) {
    return new Loader(base);
  }
}
`,
		"src/load.ts": `export function fetchAll(urls: string[]): Promise<Response>[] {
  return urls.map((u) => fetch(u));
}

export class Loader {
  private base: string;

  constructor(base: string) {
    this.base = base;
  }

  // {at}implements SR_3@1.1.1
  public async load<T>(path: string): Promise<T | null> {
    if (path === "") {
      return null;
    }
    return null;
  }

  static of(base: string): Loader {
    return new Loader(base);
  }
}
`,
	} {
		got := namesOf(codesOf(file, []byte(annotated(content))))
		want := []string{file + "@fetchAll", file + "@Loader.constructor", file + "@Loader.load", file + "@Loader.of"}
		if !slices.Equal(got, want) {
			t.Errorf("codesOf %s = %q, want %q", file, got, want)
		}
	}
}

// A method of a class without a name is keyed by its name alone.
//
// @implements TC_65@1.1.1
func Test_CodesOf_AMethodOfAClassWithoutAName(t *testing.T) {

	content := []byte(`export default class {
  render() {
    return "{";
  }
}

function helper() {
  return 1;
}
`)
	got := namesOf(codesOf("src/View.jsx", content))
	want := []string{"src/View.jsx@render", "src/View.jsx@helper"}
	if !slices.Equal(got, want) {
		t.Errorf("codesOf = %q, want %q", got, want)
	}
}

// withoutText is codes with their names and ids only, without their text
// and title
func withoutText(codes []code) []code {
	for i := range codes {
		codes[i].text, codes[i].title = "", ""
	}
	return codes
}

// The text of a function runs from its declaration to the next one or the
// next annotation; code that is the file has the file. Its change against
// the label before is read off that text.
func Test_CodesOf_TheTextOfAFunctionMakesItsChange(t *testing.T) {

	content := "// @implements SR_01@1.1.1\npackage main\n\n" +
		"// @implements SR_02@1.1.1\nfunc A() {\n\treturn\n}\n\n" +
		"func helper() {}\n" +
		"// @implements SR_03@1.1.1\nfunc B() {}\n"
	codes := codesOf("x/main.go", []byte(content))
	texts := map[string]string{}
	for _, c := range codes {
		texts[c.name] = c.text
	}
	if texts["x/main.go"] != content {
		t.Errorf("the file's code has %q", texts["x/main.go"])
	}
	if want := "func A() {\n\treturn\n}\n"; texts["x/main.go@A"] != want {
		t.Errorf("A has %q, want %q", texts["x/main.go@A"], want)
	}
	if want := "func B() {}"; texts["x/main.go@B"] != want {
		t.Errorf("B has %q, want %q", texts["x/main.go@B"], want)
	}

	before := map[string]string{"x/main.go@A": digestOf(texts["x/main.go@A"]),
		"x/main.go@B": digestOf("func B() { old }")}
	for name, want := range map[string]string{
		"x/main.go@A": "unchanged", "x/main.go@B": "changed", "x/main.go": "new"} {
		if got := changeOf(before, name, digestOf(texts[name])); got != want {
			t.Errorf("changeOf %s = %s, want %s", name, got, want)
		}
	}
}

// A requirement's units are every file its code stands in.
func Test_UnitsOfRequirements_EveryFileOfItsCode(t *testing.T) {

	files := []*document{
		{modulePath: "annotation/cmd/annotationcheck/main.go", codes: []code{{name: "m", implements: []string{"SR_24"}}}},
		{modulePath: "annotation/check/check.go", codes: []code{
			{name: "a", implements: []string{"SR_24", "SR_35"}}, {name: "b", implements: []string{"SR_24"}}}},
	}
	got := unitsOfRequirements(files)
	want := map[string][]string{
		"SR_24": {"annotation/check/check.go", "annotation/cmd/annotationcheck/main.go"},
		"SR_35": {"annotation/check/check.go"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unitsOfRequirements = %v, want %v", got, want)
	}
}

// A tag that names a release is a library delivered into it: the files that
// follow are that release's, with the tag as their library, each library a
// label of its own; the next tag without one is a release of its own name.
func Test_Tag_ALibraryDeliveredIntoARelease(t *testing.T) {

	e := greeted(t)
	e.handle(process.Request{Op: "tag", Path: "T046.0", Release: "T046", StoredAt: time.Now()})
	e.handle(process.Request{Op: "tag", Path: "T046.1", Release: "T046", StoredAt: time.Now()})
	if len(e.labels) != 2 || e.current.name != "T046" || e.current.library != "T046.1" {
		t.Fatalf("T046.0 and T046.1 into T046 are %d labels, current %s", len(e.labels), labelOf(e.current))
	}
	e.handle(process.Request{Op: "tag", Path: "T047", StoredAt: time.Now()})
	if e.current.library != "" || e.current.name != "T047" {
		t.Errorf("a tag without a release goes on as %s", labelOf(e.current))
	}
	if baselineOf("T046", "T046.1") != "T046.1" || baselineOf("T046", "") != "T046" {
		t.Errorf("the baseline of a file: library first, else the release")
	}
}

// An id names the requirement of its key whose version has the same first
// place: TOOL_03@3.3.4 is 3.3.5, not 4.0.0; two of that place are an error.
func Test_OfFirstPlace_TheFirstPlaceOfTheVersion(t *testing.T) {

	stored := []storages.EdgedbRequirement{{ObjectKey: "TOOL_03", Version: "4.0.0"}, {ObjectKey: "TOOL_03", Version: "3.3.5"}}
	if r, err := ofFirstPlace(stored, "TOOL_03@3.3.4", "3.3.4"); err != nil || r == nil || r.Version != "3.3.5" {
		t.Errorf("TOOL_03@3.3.4 is %v, %v", r, err)
	}
	if r, err := ofFirstPlace(stored, "TOOL_03@2.1.0", "2.1.0"); err != nil || r != nil {
		t.Errorf("TOOL_03@2.1.0 is %v, %v", r, err)
	}
	twice := append(stored, storages.EdgedbRequirement{ObjectKey: "TOOL_03", Version: "3.0.0"})
	if _, err := ofFirstPlace(twice, "TOOL_03@3.3.4", "3.3.4"); err == nil {
		t.Errorf("two of the first place are taken")
	}
}

// A test case hands on how it was designed, as its file names it.
//
//	The field was read since the test cases were and never handed on, so
//	the tests tab had nothing to show beside the case (2026-12-07).
func Test_TestcasesOf_TheDesignTechnique(t *testing.T) {

	e := &extractor{}
	document := &document{modulePath: "testcases/software.yaml"}
	file := File{Level: "r5tc", Testcases: []Testcase{
		{ObjectKey: "TC_1", ObjectText: "a case", DesignTechnique: "equivalence partitioning"},
		{ObjectKey: "TC_2", ObjectText: "another"},
	}}
	if err := e.testcasesOf(document, file, "T001"); err != nil {
		t.Fatal(err)
	}
	if len(document.testcases) != 2 {
		t.Fatalf("%d test cases, want 2", len(document.testcases))
	}
	if got := document.testcases[0].DesignTechnique; got != "equivalence partitioning" {
		t.Errorf("TC_1 has %q", got)
	}
	if got := document.testcases[1].DesignTechnique; got != "" {
		t.Errorf("TC_2 names none and has %q", got)
	}
}
