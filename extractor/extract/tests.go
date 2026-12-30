package extract

import (
	"bufio"
	"bytes"
	"fmt"
	"path"
	"regexp"
	"strings"

	storages "github.com/treporting/trace/storage"
)

// Testcase is a test case of a test specification, as far as it is read here
type Testcase struct {
	ObjectKey       string   `yaml:"object_key"`
	ObjectVersion   string   `yaml:"object_version"`
	ObjectText      string   `yaml:"object_text"`
	ObjectTitle     string   `yaml:"object_title"`
	TargetIDs       []string `yaml:"target_ids"`
	Status          string   `yaml:"status"`
	DesignTechnique string   `yaml:"design_technique"`
}

// procedure is one test of a file of tests: its name, and the ids the
// annotations above it name
type procedure struct {
	name       string
	implements []string // the test cases it carries out
	verifies   []string // the requirements it verifies, where it carries out none
	text       string   // the test as written, for its change against the label before
}

// verdict is one row of the table Test execution of a test report
type verdict struct {
	requirements []string // the keys of the column Requirement, without their versions
	testcases    []string // the keys of the column Test case, without their versions
	procedure    string
	verdict      string
}

// testcasesOf reads the test cases of a test specification
//
//	A test case is the procedure's document where its level has a procedure
//	column of its own - SWE.6, r5tc - so the category is the specification's,
//	see storages Level.Category.
func (e *extractor) testcasesOf(document *document, file File, baseline string) error {

	document.category = "Testspecification"
	document.targets = map[string][]string{}
	numbers := numbers{}
	for _, tc := range file.Testcases {
		id, err := e.numberOf(numbers, document.system, tc.ObjectKey)
		if numberTaken(err, document.modulePath) {
			continue
		}
		if err != nil {
			return err
		}
		keys := keysOf(tc.TargetIDs)
		document.testcases = append(document.testcases, &storages.EdgedbTest{
			Organization: e.organization,
			Project:      e.project,
			System:       e.system,
			ModuleID:     e.moduleIDOf(document),
			Release:      baseline,
			ObjectID:     id,
			ObjectKey:    tc.ObjectKey,
			Version:      tc.ObjectVersion,
			Level:        file.Level,
			ObjectText:   tc.ObjectText,
			ObjectTitle:  titleOf(tc.ObjectTitle, tc.ObjectText),
			Status:       labelled("Status", tc.Status),
			MStatus:      tc.Status,
			TargetIDs:    strings.Join(keys, ","),
			//	read since the test cases were, handed on since 2026-12-07
			DesignTechnique: tc.DesignTechnique,
		})
		document.targets[tc.ObjectKey] = keys
	}
	fmt.Printf("%s: %s %s, level %s, %d test cases\n",
		name, baseline, document.modulePath, file.Level, len(file.Testcases))
	return nil
}

// the files of tests, of Go and of Vitest - the list testreport reads
// (specs-and-deploy, tools/testreport/write/read.go)
var testFiles = []string{"*_test.go", "*.test.js", "*.test.jsx", "*.test.ts", "*.test.tsx"}

func isTestFile(name string) bool {
	for _, pattern := range testFiles {
		if ok, _ := path.Match(pattern, path.Base(name)); ok {
			return true
		}
	}
	return false
}

// the two lines a test procedure is read from, as specs-and-deploy writes
// and reads them (tools/annotation/check, tools/testreport): a line of
// comment beginning with @implements or @verifies and its ids, and the line
// that declares a test, a test function of Go or an it or test of Vitest
const ids = "[A-Z][A-Za-z0-9]*_[A-Za-z0-9_-]*[0-9](?:@[^\\s,]*)?(?:\\s*,\\s*[A-Z][A-Za-z0-9]*_[A-Za-z0-9_-]*[0-9](?:@[^\\s,]*)?)*"

var (
	annotation  = regexp.MustCompile("^\\s*[^\\w\\s\"'`]{1,3}\\s*@(implements|verifies)\\s+(" + ids + ")")
	declaration = regexp.MustCompile("^\\s*(?:func (Test\\w+)\\(|(?:it|test)\\(\\s*['\"`](.+?)['\"`])")
)

// proceduresOf is the test procedures of a file of tests: every test whose
// comment above it holds an @implements or an @verifies
//
//	Each annotation belongs to the first test declared after it, as
//	testreport reads it - so the names are the ones the report's tables
//	carry, and a verdict finds its procedure by name.
//
//	Its text runs from its declaration to the next annotation, test or
//	declaration of Go: a test procedure is code, and its state is its change
//	- the user's call of 2026-11-16.
func proceduresOf(file string, content []byte) []procedure {

	var procedures []procedure
	var open procedure
	// the procedure whose text is being read, -1 for none
	reading := -1
	var text []string
	done := func() {
		if reading >= 0 {
			procedures[reading].text = strings.TrimRight(strings.Join(text, "\n"), " \t\n")
		}
		reading, text = -1, nil
	}
	lines := bufio.NewScanner(bytes.NewReader(content))
	lines.Buffer(make([]byte, 1<<20), 1<<24)
	for lines.Scan() {
		line := lines.Text()
		if m := annotation.FindStringSubmatch(line); m != nil {
			done()
			named := keysOf(strings.Split(m[2], ","))
			if m[1] == "implements" {
				open.implements = append(open.implements, named...)
			} else {
				open.verifies = append(open.verifies, named...)
			}
			continue
		}
		m := declaration.FindStringSubmatch(line)
		if m == nil {
			if codeDeclaration.MatchString(line) {
				done()
			}
			if reading >= 0 {
				text = append(text, line)
			}
			continue
		}
		done()
		if len(open.implements)+len(open.verifies) > 0 {
			open.name = m[1] + m[2]
			procedures = append(procedures, open)
			reading, text = len(procedures)-1, []string{line}
		}
		open = procedure{}
	}
	done()
	return procedures
}

// verdictsOf is the rows of the table Test execution of a test report, and
// whether the markdown is a test report at all
//
//	A test report by its table and not by its name: specs-and-deploy,
//	formats.md, section Test report - "| Requirement | Test case | Test
//	procedure | Verdict |", under "## Test execution". A table cell `<empty>`
//	stands for none.
//
//	Not inside a block of code: formats.md shows the table as an example in
//	one, and was read as a report of one result until that was seen on the
//	first run, 2026-11-12.
func verdictsOf(content []byte) ([]verdict, bool) {

	var verdicts []verdict
	isReport, inTable, inCode := false, false, false
	lines := bufio.NewScanner(bytes.NewReader(content))
	lines.Buffer(make([]byte, 1<<20), 1<<24)
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if strings.HasPrefix(line, "```") {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		if strings.HasPrefix(line, "## ") {
			inTable = line == "## Test execution"
			isReport = isReport || inTable
			continue
		}
		if !inTable || !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		if len(cells) != 4 || cells[0] == "Requirement" || strings.HasPrefix(cells[0], "---") {
			continue
		}
		verdicts = append(verdicts, verdict{
			requirements: idsOf(cells[0]), testcases: idsOf(cells[1]),
			procedure: cells[2], verdict: cells[3]})
	}
	return verdicts, isReport
}

// idsOf is the keys of a cell of the table Test execution: none for an
// empty cell or `<empty>`
func idsOf(cell string) []string {

	if cell == "" || cell == "<empty>" || cell == "`<empty>`" {
		return nil
	}
	return keysOf(strings.Split(cell, ","))
}

// carried is a test procedure as written, with the ids its annotations name
type carried struct {
	test       *storages.EdgedbTest
	implements []string
	verifies   []string
}

// procedureOf is the test procedure a verdict names
//
//	By its name, and where two procedures of the repository have that name -
//	in Go each package may have a TestX of its own - by the test case or the
//	requirement of the row, which only one of them names: the column Test
//	procedure carries the name alone. None where the name is no one's or the
//	row tells the two apart by nothing.
func procedureOf(procedures map[string][]carried, v verdict) *storages.EdgedbTest {

	candidates := procedures[v.procedure]
	if len(candidates) == 1 {
		return candidates[0].test
	}
	var found *storages.EdgedbTest
	for _, c := range candidates {
		if !sharesAKey(c.implements, v.testcases) && !sharesAKey(c.verifies, v.requirements) {
			continue
		}
		if found != nil {
			return nil
		}
		found = c.test
	}
	return found
}

func sharesAKey(some, others []string) bool {
	for _, one := range some {
		for _, other := range others {
			if one == other {
				return true
			}
		}
	}
	return false
}
