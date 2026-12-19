package main

import (
	"bufio"
	"bytes"
	"strings"

	storages "github.com/treporting/trace/storage"
)

// objectReport is the object code report of a label, testreports/object-code.md
// in the folder of its lproject: the commit it was built from, and each
// function of each build output
type objectReport struct {
	commit    string
	functions []objectFunction
}

// objectFunction is one row of the table of a build output in the object
// code report
type objectFunction struct {
	output     string // the build output, the heading of its section
	key        string // the function of the source code, folder/file@function
	symbol     string // its name in the build output
	inOutput   bool
	hash       string // of its code in the build output
	called     bool   // by the tests
	statements string // the statements the tests run of all, 7/15
}

// the levels of object code, by the coverage each measures: oc1 whether the
// tests call a function, oc2 how many of its statements they run (levels.yaml
// of specs-and-deploy-process)
const (
	levelObjectFunction  = "oc1"
	levelObjectStatement = "oc2"
)

// objectReportOf reads the object code report, and says whether the content
// is one: a markdown file whose title is "Object code report"
//
//	Each section is a build output whose table lists its functions, by the
//	columns of its head; a section with no such table - Build, the bundle
//	without a source map, Change history - holds none. The commit is the one
//	the section Build names.
func objectReportOf(content []byte) (objectReport, bool) {

	var report objectReport
	lines := bufio.NewScanner(bytes.NewReader(content))
	lines.Buffer(make([]byte, 1<<20), 1<<24)
	titled, output := false, ""
	var columns map[string]int
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if !titled {
			if line == "" {
				continue
			}
			if line != "# Object code report" {
				return objectReport{}, false
			}
			titled = true
			continue
		}
		if heading, ok := strings.CutPrefix(line, "## "); ok {
			output, columns = strings.TrimSpace(heading), nil
			continue
		}
		if commit, ok := strings.CutPrefix(line, "- Commit:"); ok && output == "Build" {
			report.commit = strings.TrimSpace(commit)
			continue
		}
		if !strings.HasPrefix(line, "|") {
			columns = nil
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		switch {
		case columns == nil:
			columns = map[string]int{}
			for i, cell := range cells {
				columns[cell] = i
			}
			if _, ok := columns["Function"]; !ok {
				columns = map[string]int{}
			}
			continue
		case strings.HasPrefix(cells[0], "---"):
			continue
		}
		at, ok := columns["Function"]
		if !ok || at >= len(cells) {
			continue
		}
		cell := func(name string) string {
			if i, ok := columns[name]; ok && i < len(cells) {
				return cells[i]
			}
			return ""
		}
		report.functions = append(report.functions, objectFunction{
			output: output, key: cells[at], symbol: cell("Symbol"),
			inOutput: cell("In binary") == "yes", hash: cell("Hash"),
			called: cell("Called by tests") == "yes", statements: cell("Statements")})
	}
	return report, titled
}

// coverageAt is the coverage of a function of a build output at a level of
// object code: called or not called at oc1, the statements run of all at oc2
//
// @implements SR_48@1.1.1
func coverageAt(level string, function objectFunction) string {

	if level == levelObjectStatement {
		return function.statements
	}
	if function.called {
		return "called"
	}
	return "not called"
}

// objectCodeOf is the object code of the pieces of source code of a file: per
// piece, per build output the report has it in, a piece at each level of
// object code the head reads - its module the build output, its key that of
// the piece, the hash of its code there its digest, its status its change
// against the label before. Project, system, library, component and what it
// carries it takes from the piece of source code, whose requirements it
// implements.
//
// @implements SR_47@2.1.1, SR_48@1.1.1
func (e *extractor) objectCodeOf(report objectReport, pieces []*storages.EdgedbCode, reads map[string]bool,
	before map[string]string) (objects []*storages.EdgedbCode, of []int) {

	byKey := map[string][]objectFunction{}
	for _, function := range report.functions {
		if function.inOutput {
			byKey[function.key] = append(byKey[function.key], function)
		}
	}
	for i, piece := range pieces {
		for _, function := range byKey[piece.ObjectKey] {
			for _, level := range []string{levelObjectFunction, levelObjectStatement} {
				if !reads[level] {
					continue
				}
				object := *piece
				object.ModuleID, object.Revision, object.Level = function.output, report.commit, level
				object.ObjectText, object.Digest = function.symbol, function.hash
				object.Coverage = coverageAt(level, function)
				object.Implements = nil
				object.MStatus = changeOf(before, storages.CodeIdentity(object), object.Digest)
				objects = append(objects, &object)
				of = append(of, i)
			}
		}
	}
	return objects, of
}

// linkObjectCode links each piece of object code to the requirements its
// piece of source code implements, of[i] the one of objects[i]
//
// @implements SR_49@1.1.1
func linkObjectCode(storage storages.Import, objects []*storages.EdgedbCode, of []int,
	implemented [][]*storages.EdgedbRequirement) error {

	for i, object := range objects {
		for _, requirement := range implemented[of[i]] {
			if err := storage.InsertLinkRequirementCode(*requirement, *object); err != nil {
				return err
			}
		}
	}
	return nil
}
