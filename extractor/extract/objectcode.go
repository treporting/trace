package extract

import (
	"bufio"
	"bytes"
	"fmt"
	"slices"
	"strings"

	storages "github.com/treporting/trace/storage"
)

// objectReport is the object code reports of a label, testreports/object-code.md
// in any folder of its repository: each function of each build output
type objectReport struct {
	functions []objectFunction
}

// objectFunction is one row of the table of a build output in the object
// code report
type objectFunction struct {
	commit     string // the build output was built from, the one its report names
	output     string // the build output, the heading of its section
	key        string // the function of the source code, folder/file@function
	symbol     string // its name in the build output
	inOutput   bool
	hash       string // of its code in the build output
	called     string // by the tests: yes, no, or - where nothing measured it
	statements string // the statements the tests run of all, 7/15, or -
}

// the level of object code: one for the object code, whatever kinds of
// coverage are measured (attributes.md 25.1.1, level)
const levelObjectCode = "oc1"

// functionRow is one row of a table of functions in a report: the heading of
// its section, and its cells by the columns of the head of its table
type functionRow struct {
	section string
	cells   map[string]string
}

// functionRowsOf reads a report of functions, and says whether the content
// is one: a markdown file whose title is the one given
//
//	Each section whose table has a column Function lists functions, a row
//	each; a section with no such table - Build, a bundle without a source
//	map, Change history - holds none. The commit is the one the section
//	Build names.
func functionRowsOf(content []byte, title string) (rows []functionRow, commit string, ok bool) {

	lines := bufio.NewScanner(bytes.NewReader(content))
	lines.Buffer(make([]byte, 1<<20), 1<<24)
	titled, section := false, ""
	var columns []string
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if !titled {
			if line == "" {
				continue
			}
			if line != title {
				return nil, "", false
			}
			titled = true
			continue
		}
		if heading, ok := strings.CutPrefix(line, "## "); ok {
			section, columns = strings.TrimSpace(heading), nil
			continue
		}
		if named, ok := strings.CutPrefix(line, "- Commit:"); ok && section == "Build" {
			commit = strings.TrimSpace(named)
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
			columns = []string{}
			if slices.Contains(cells, "Function") {
				columns = cells
			}
			continue
		case strings.HasPrefix(cells[0], "---"), len(columns) == 0:
			continue
		}
		row := functionRow{section: section, cells: map[string]string{}}
		for i, cell := range cells {
			if i < len(columns) {
				row.cells[columns[i]] = cell
			}
		}
		if row.cells["Function"] != "" {
			rows = append(rows, row)
		}
	}
	return rows, commit, titled
}

// objectReportOf reads the object code report, and says whether the content
// is one: a markdown file whose title is "Object code report"; each section
// is a build output whose table lists its functions. The column that says
// whether a function is in the output is named by the kind of the output:
// In binary for a Go program, In bundle for a JavaScript bundle.
func objectReportOf(content []byte) (objectReport, bool) {

	rows, commit, ok := functionRowsOf(content, "# Object code report")
	if !ok {
		return objectReport{}, false
	}
	var report objectReport
	for _, row := range rows {
		report.functions = append(report.functions, objectFunction{
			commit: commit, output: row.section, key: row.cells["Function"], symbol: row.cells["Symbol"],
			inOutput: row.cells["In binary"] == "yes" || row.cells["In bundle"] == "yes", hash: row.cells["Hash"],
			called: row.cells["Called by tests"], statements: row.cells["Statements"]})
	}
	return report, true
}

// coverageReportOf reads a coverage report, and says whether the content is
// one: a markdown file whose title is "Coverage report". It is the coverage
// of each function of the source code it lists, by its key; the row Total of
// a language is no function.
//
// @implements SR_48@3.1.1
func coverageReportOf(content []byte) (map[string]coverage, bool) {

	rows, _, ok := functionRowsOf(content, "# Coverage report")
	if !ok {
		return nil, false
	}
	byKey := map[string]coverage{}
	for _, row := range rows {
		if key := row.cells["Function"]; key != "Total" {
			byKey[key] = coverageOf(row.cells["Called by tests"], row.cells["Statements"])
		}
	}
	return byKey, true
}

// coverage is the coverage of a function in a report: in one text, and the
// same as numbers - whether the tests call it, its statements and those they
// run; none where nothing measured it.
type coverage struct {
	text       string
	called     bool
	statements int64
	run        int64
}

// coverageOf is the coverage of a row of a report: its text, and beside it the
// numbers of the same cells, the statements "7/15" as 7 run of 15; zero where
// nothing measured it or the cell holds no such numbers.
//
// @implements SR_53@1.1.1
func coverageOf(called, statements string) coverage {

	c := coverage{text: coverageText(called, statements)}
	if c.text == "" {
		return c
	}
	c.called = called == "yes"
	var run, all int64
	if _, err := fmt.Sscanf(statements, "%d/%d", &run, &all); err == nil {
		c.run, c.statements = run, all
	}
	return c
}

// on gives a piece of code the coverage, as text and as numbers.
//
// @implements SR_53@1.1.1
func (c coverage) on(code *storages.EdgedbCode) {
	code.Coverage, code.CoverageCalled, code.CoverageStatements, code.CoverageStatementsRun = c.text, c.called, c.statements, c.run
}

// writeCoverage sets the coverage the coverage reports give on the source code
// written already, each piece by its key; a piece they do not name keeps
// none.
//
//	Once the code is written and not with it: the storage sets the coverage
//	of a piece it holds, so the reports may be read after the code.
//
// @implements SR_48@3.1.1, SR_53@1.1.1
func writeCoverage(storage storages.Import, pieces []*storages.EdgedbCode, measured map[string]coverage) error {

	var covered []*storages.EdgedbCode
	for _, piece := range pieces {
		if c, ok := measured[piece.ObjectKey]; ok {
			c.on(piece)
			covered = append(covered, piece)
		}
	}
	if len(covered) == 0 {
		return nil
	}
	if err := storage.WriteCodeCoverage(covered); err != nil {
		return fmt.Errorf("coverage of the source code: %w", err)
	}
	return nil
}

// coverageText is the coverage of a row in one text: whether the tests call
// the function, and the statements they run of all - "called; 7/15"; "" where
// both columns hold -, as nothing measured it (attributes.md 25.1.1, coverage)
func coverageText(called, statements string) string {

	if called == "-" && statements == "-" {
		return ""
	}
	text := "not called"
	if called == "yes" {
		text = "called"
	}
	if statements == "" || statements == "-" {
		return text
	}
	return text + "; " + statements
}

// objectCodeOf is the object code of the pieces of source code of a file: per
// piece, per build output any of the reports has it in, one piece at the level of
// object code where the head reads it - its module the build output, its key
// that of the piece, the hash of its code there its digest, its status its
// change against the label before, its coverage that of its row in the
// report, none where nothing measured it. Project, system, library,
// component and what it carries it takes from the piece of source code it is
// built from; it implements nothing itself.
//
// @implements SR_47@5.1.1
func (e *extractor) objectCodeOf(report objectReport, pieces []*storages.EdgedbCode, reads map[string]bool,
	before map[string]string) (objects []*storages.EdgedbCode, of []int) {

	if !reads[levelObjectCode] {
		return nil, nil
	}
	byKey := map[string][]objectFunction{}
	for _, function := range report.functions {
		if function.inOutput {
			byKey[function.key] = append(byKey[function.key], function)
		}
	}
	for i, piece := range pieces {
		for _, function := range byKey[piece.ObjectKey] {
			object := *piece
			object.ModuleID, object.Revision, object.Level = function.output, function.commit, levelObjectCode
			object.ObjectText, object.Digest = function.symbol, function.hash
			coverageOf(function.called, function.statements).on(&object)
			object.Implements, object.BuiltFrom, object.BuiltInto = nil, nil, nil
			object.MStatus = changeOf(before, storages.CodeIdentity(object), object.Digest)
			objects = append(objects, &object)
			of = append(of, i)
		}
	}
	return objects, of
}

// linkObjectCode links each piece of object code to the piece of source code
// it is built from, of[i] the one of objects[i], and not to the requirements
// that source code implements
//
// @implements SR_49@2.1.2
func linkObjectCode(storage storages.Import, objects []*storages.EdgedbCode, of []int,
	pieces []*storages.EdgedbCode) error {

	for i, object := range objects {
		if err := storage.InsertLinkObjectCodeSourceCode(*object, *pieces[of[i]]); err != nil {
			return err
		}
	}
	return nil
}
