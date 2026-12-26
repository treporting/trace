package storage

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// output model
type EdgedbTraceTable struct {
	//	the columns of the table, in order: the name each heads its column
	//	with, and the key its cells are under
	//
	//	The columns and not their names since 2026-10-15. The writers took a
	//	name and resolved it to a key through a table shared by every project,
	//	which only worked for the names that table happened to carry.
	Header Head             `json:"header,omitempty"`
	Rows   []EdgedbTraceRow `json:"rows,omitempty"`
}
type EdgedbTraceRow struct {
	ID int `json:"id,omitempty"`

	//	the name of the row's subject - the object_key of its object, or the
	//	name of its feature where Feature is set; empty in a row below it
	Mode        string            `json:"mode,omitempty"`
	Feature     bool              `json:"feature,omitempty"`
	Method      string            `json:"method,omitempty"`
	ObjectTitle string            `json:"object_title,omitempty"`
	LProject    string            `json:"lproject,omitempty"`
	Output      string            `json:"output,omitempty"`
	Coverage    string            `json:"coverage,omitempty"`
	Names       map[string]string `json:"names,omitempty"`
	States      map[string]string `json:"states,omitempty"`
	Coverages   map[string]string `json:"coverages,omitempty"`
	Components  map[string]string `json:"components,omitempty"`
	Units       map[string]string `json:"units,omitempty"`
	Columns     []string          `json:"columns,omitempty"`
}

// output model for react-table
// swagger:model
type ReactTraceTable struct {
	Header []string        `json:"header,omitempty"`
	Rows   []ReactTraceRow `json:"rows,omitempty"`

	//	the contents of each column added up
	//
	//	A cell says "draft=8, missingTestcase=4", so the column can say
	//	"draft=24, missingTestcase=12" - the same shape, over every row the
	//	answer holds. Counting the cells that carry something instead would
	//	have answered a question nobody asked: three rows have a SWE.1, and how
	//	much is in them is what the table is for.
	//
	//	Over every row and not over the rows on screen: the viewer worked it
	//	out from what it had, so a filter that left three of eight hundred
	//	spoke about the three.
	//
	//	Its own field rather than a row in Rows: a row in that list is sorted,
	//	filtered and scrolled with the others and would have to be told apart
	//	by something - an id of zero, a mode of "total" - which is a name
	//	nothing checks. The grid takes it as topSummaryRows and
	//	bottomSummaryRows, which are not part of the rows either.
	Summary *ReactTraceRow `json:"summary,omitempty"`
}

// ReactTraceRow is one row of the trace table as the viewer reads it.
//
//	The cells are keyed on the key of the column they belong to - see
//	EdgedbHeader - and the json is flat, so a cell is read as row[key] the way
//	it always was.
//
//	Nineteen named fields stood here, SYS1 to SYS6TR, and setValue put a value
//	in one of them by the position of its level in the head: the nineteenth
//	column landed in SYS6TR because that is the nineteenth field. So the head
//	could not be shorter or longer than the struct, three other places had to
//	be nineteen entries long as well, and a level the head did not name went
//	into the first field - position started at 0 and only moved on a match.
//
//	The names also outlived their levels. SYS6TC and SYS6TR carried Vehicle TC
//	and Vehicle TR, and nothing said so.
type ReactTraceRow struct {
	ID int

	//	what the row stands for, one of the two: the object_key of its object,
	//	or the name of its feature in the features table; neither in a row
	//	below an object
	ObjectKey string
	Feature   string

	//	the summary only: the number of rows of the table
	Row int

	//	the method of the row's own object, the second column beside its
	//	name: the verification_method of a requirement, the design_technique
	//	of a test case
	Method string

	//	the title of the row's own object, as the extractor wrote it, shown
	//	beside its key; empty where the row is no object, such as a feature
	ObjectTitle string

	//	the lproject of the row's own object; empty where the object is the
	//	rproject's or the row is no object
	LProject string

	//	the build output of the row's own piece of object code, its module;
	//	empty where the row is no object code
	Output string

	//	the coverage of the row's own function, as the extractor wrote it;
	//	empty where the row is no code or none is measured on it
	Coverage string

	//	keyed on the column's key: "r1", "r7tc"
	Cells map[string]string
}

// ownField names the fields a row has besides its cells; no column of a head
// may be keyed on one of them.
var ownField = map[string]bool{
	"id": true, "object_key": true, "feature": true, "row": true,
	"method": true, "object_title": true, "lproject": true, "output": true,
	"coverage": true,
}

// MarshalJSON writes the row flat: id, object_key, feature, row, method,
// object_title, lproject, output, coverage and one entry per cell.
//
//	The cells are the row's own keys and not an object under "cells", because
//	that is the shape the grid reads - a column names the key it takes its
//	value from. Empty values are left out, the way `json:",omitempty"` left
//	them out when each cell was a field.
//
// @implements SR_51@1.1.1, SR_55@1.1.1, SR_57@1.2.1, SR_63@1.1.1, SR_65@1.1.1
func (row ReactTraceRow) MarshalJSON() ([]byte, error) {

	flat := make(map[string]interface{}, len(row.Cells)+5)
	if row.ID != 0 {
		flat["id"] = row.ID
	}
	if row.ObjectKey != "" {
		flat["object_key"] = row.ObjectKey
	}
	if row.Feature != "" {
		flat["feature"] = row.Feature
	}
	if row.Row != 0 {
		flat["row"] = row.Row
	}
	if row.Method != "" {
		flat["method"] = row.Method
	}
	if row.ObjectTitle != "" {
		flat["object_title"] = row.ObjectTitle
	}
	if row.LProject != "" {
		flat["lproject"] = row.LProject
	}
	if row.Output != "" {
		flat["output"] = row.Output
	}
	if row.Coverage != "" {
		flat["coverage"] = row.Coverage
	}
	for key, value := range row.Cells {
		if value == "" {
			continue
		}
		if ownField[key] {
			return nil, errors.New("error: a header column is keyed on " + key +
				", which is the row's own name for something else")
		}
		flat[key] = value
	}

	return json.Marshal(flat)
}

// UnmarshalJSON reads a row written flat, for the tests that read an answer
// back and for a client that sends one.
func (row *ReactTraceRow) UnmarshalJSON(data []byte) error {

	var flat map[string]interface{}
	if err := json.Unmarshal(data, &flat); err != nil {
		return err
	}

	row.Cells = map[string]string{}
	for key, value := range flat {
		switch key {
		case "id":
			if number, ok := value.(float64); ok {
				row.ID = int(number)
			}
		case "object_key":
			row.ObjectKey, _ = value.(string)
		case "feature":
			row.Feature, _ = value.(string)
		case "row":
			if number, ok := value.(float64); ok {
				row.Row = int(number)
			}
		case "method":
			row.Method, _ = value.(string)
		case "object_title":
			row.ObjectTitle, _ = value.(string)
		case "lproject":
			row.LProject, _ = value.(string)
		case "output":
			row.Output, _ = value.(string)
		case "coverage":
			row.Coverage, _ = value.(string)
		default:
			if text, ok := value.(string); ok {
				row.Cells[key] = text
			}
		}
	}

	return nil
}

// cell puts a value in the column with this key, making the map on first use.
func (row *ReactTraceRow) cell(key, value string) {

	if row.Cells == nil {
		row.Cells = map[string]string{}
	}
	row.Cells[key] = value
}

// keysOfSubject is the cell of a subject's row under ShapeKeys: the keys of
// the column in the rows below it, up to the next subject, each once and with
// its state - "SYS_4 = approved, SYS_5 = draft"
//
//	The rows below hold a list of keys and a list of states of the same
//	length, "SYS_4,SYS_5," and "approved,draft,". A name in brackets is the
//	sum of the tests a row stands for, not a key; ShapeSingleRequirements
//	leaves it out too.
//
// @implements SR_23@1.1.1
func keysOfSubject(rows []EdgedbTraceRow, subject int, key string) string {

	var parts []string
	seen := map[string]bool{}
	for r := subject + 1; r < len(rows) && rows[r].Mode == ""; r++ {
		if rows[r].Names[key] == "" || strings.HasPrefix(rows[r].Names[key], "(") {
			continue
		}
		names := strings.Split(strings.TrimSuffix(rows[r].Names[key], ","), ",")
		states := strings.Split(strings.TrimSuffix(rows[r].States[key], ","), ",")
		for i, name := range names {
			name = strings.TrimSpace(name)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			state := ""
			if i < len(states) {
				state = strings.TrimSpace(states[i])
			}
			parts = append(parts, name+" = "+state)
		}
	}
	return strings.Join(parts, ", ")
}

// listAsText is a comma-terminated list as it should be read.
//
//	Names and States hold "a,b," - every entry followed by a comma, not
//	between them. The duplicate checks in trace.go rely on that: Contains(
//	names, key+",") is what keeps "SYS 4.1" apart from "SYS 4.11", so the
//	trailing comma stays where it is stored.
//
//	Printed as stored it put a stray comma at the end of every cell, and two of
//	them around the " = " of format 0:
//
//		SYS 4.1, SYS 4.2,  = stable, stable,
//
//	Only the last separator goes. A comma with nothing in front of it stays: an
//	entry whose state came out empty is a thing to see, and dropping it would
//	move the states out of step with the names beside them.
func listAsText(list string) string {
	return strings.ReplaceAll(strings.TrimSuffix(list, ","), ",", ", ")
}

// MaturityGradeOf is the maturity grade a level is counted at.
//
//	ShapeMaturityGrade puts it in front of the states of a cell, as in
//	"RG1:draft=3".
//
//	THE CALCULATION IS NOT DEFINED. What stands here is what was found in the
//	code, written once instead of twice, so that defining it is a change in
//	one place. It reads the grade off the level name and nothing else:
//
//		SYS.1, SYS.2, SYS.3, SWE.1, SWE.2   RG1
//		SWE.3, SWE.4                        RG3
//		SWE.6, SYS.4, SYS.5                 RG1
//		everything else                     RG5
//
//	Three things about it are plainly open. SWE.6, SYS.4 and SYS.5 land at RG1
//	beside SYS.1, which reads like a branch meant to say something else. SWE.5
//	and the vehicle levels reach RG5 by being left out rather than by being
//	named. And a grade read off a level name says nothing about the state of
//	the work in it, which is what a reader will take it for.
//
//	Nothing offers it: the switch that did was commented out of the sidebar,
//	the key the viewer sent for it was never read by any handler, and both are
//	gone. It is kept and not used. Being able to
//	choose it in the gui can come back once the calculation is defined and
//	written down.
func MaturityGradeOf(level string) string {

	//	the first word, because a header entry reads "SWE.4 TR MiL"
	switch strings.Split(level, " ")[0] {
	case "SYS.1", "SYS.2", "SYS.3", "SWE.1", "SWE.2":
		return "RG1"
	case "SWE.3", "SWE.4":
		return "RG3"
	case "SWE.6", "SYS.4", "SYS.5":
		return "RG1"
	}

	return "RG5"
}

// MaturityShape is which rows a maturity table has and what stands in a cell.
//
//	The parameter used to be an int called format, and so did the one of the
//	file exports below, which counts something else entirely: there a 2 means
//	two sub-columns per level, here it means the maturity grade. One name, two
//	numberings, and nothing to say which was meant - a 2 passed to the wrong
//	one is a different table and not an error.
//
//	It is more than the cell. ShapeSingleRequirements keeps every row of the
//	trace, the other two keep only the row that sums a feature or a function
//	up and drop the rest.
type MaturityShape int

const (
	//	every row of the trace, each cell "name = state"
	ShapeSingleRequirements MaturityShape = 0

	//	the row of the feature or the function alone, each cell the states
	//	of its subtree added up
	ShapeTotals MaturityShape = 1

	//	ShapeMaturityGrade is ShapeTotals with the maturity grade in front.
	//
	//	Nothing asks for it. The switch that did was commented out of the
	//	sidebar, and the key the viewer sent for it - maturity - was never
	//	read by any handler; both are gone now. The calculation below is kept
	//	because it is the one that exists, not because it is the one that is
	//	wanted: it reads the grade off the level name, SYS.1 to SWE.2 as RG1,
	//	SWE.3 and SWE.4 as RG3, and whatever is left as RG5, which puts
	//	SWE.6, SYS.4 and SYS.5 at RG1 again on the way past.
	//
	//	Before it is offered anywhere the calculation has to be defined and
	//	written down. A grade that is computed
	//	from a level name alone is a guess at what a reader will take for a
	//	statement.
	ShapeMaturityGrade MaturityShape = 2

	//	ShapeKeys is ShapeTotals with each cell the keys of its column
	//	instead of their count, each with its state: "SYS_4 = approved,
	//	SYS_5 = draft". One row per subject still - the rows of its keys
	//	below it would be tens of thousands for a thousand requirements. The
	//	user's call of 2026-11-18, a switch like the levels above. The
	//	summary row counts as ShapeTotals does.
	ShapeKeys MaturityShape = 3
)

// ColumnsPerLevel is how many sub-columns a file export gives each level.
//
//	Each value is the whole set and not one more field: the name alone, or the
//	name and the state, and so on. The names say which field comes last,
//	because that is what tells them apart, and the comments say all of them,
//	because that is what the export writes.
//
//	This is the other meaning the int called format carried; see MaturityShape
//	above.
type ColumnsPerLevel int

const (
	//	name
	ColumnsName ColumnsPerLevel = 1

	//	name;state
	ColumnsWithState ColumnsPerLevel = 2

	//	name;state;coverage
	ColumnsWithCoverage ColumnsPerLevel = 3

	//	name;state;coverage;component
	ColumnsWithComponent ColumnsPerLevel = 4

	//	name;state;coverage;component;unit
	ColumnsWithUnit ColumnsPerLevel = 5
)

// get maturity table
//
//		table:
//			1st row  = EMPTY;traceTable.Header[i]
//			2nd row  = feature;based on format
//			i-th row = data based on format
//
//		format=0: single requirements
//		format=1: feature;sum of states
//		format=2: feature;maturity=reifegrad
//
//	 @todo: calculate percentage according level and states
//
// @implements SR_23@1.1.1, SR_24@1.1.1, SR_63@1.1.1, SR_65@1.1.1
func WriteMaturityToObjectJson(traceTable *EdgedbTraceTable, columns []EdgedbHeader, shape MaturityShape) (reactTable ReactTraceTable) {
	GetLogger().Debug(". WriteMaturityToObject .. shape = " + strconv.Itoa(int(shape)))

	//	the head walked once, for the names and for the keys
	//
	//	It walked traceTable.Header, a list of names, and setValue turned a
	//	name back into a position and the position into one of nineteen
	//	fields. The column carries its key, so there is nothing to turn back:
	//	the name indexes the maps the trace built and the key is where the cell
	//	goes. A head of seven columns is seven columns.
	//
	//	The verbose argument went with it. It printed every row of the trace -
	//	eight hundred of them - and the only caller passed false.
	for _, column := range columns {
		if shape == 0 || shape == 1 || shape == 2 || shape == 3 {
			reactTable.Header = append(reactTable.Header, column.Name)
		}
	}

	//	the contents of each column, added up
	//
	//	The order is the order the keys first appeared, so the summary reads
	//	like the cells above it rather than alphabetically.
	summed := make([]map[string]int, len(columns))
	order := make([][]string, len(columns))
	for i := range summed {
		summed[i] = map[string]int{}
	}

	var newRowCount int
	for countRow := 0; countRow < len(traceTable.Rows); countRow++ {

		if (shape == 1 || shape == 2 || shape == 3) &&
			traceTable.Rows[countRow].Mode == "" {
			continue
		}

		newRowCount++
		var newRow ReactTraceRow
		newRow.ID = newRowCount
		if traceTable.Rows[countRow].Feature {
			newRow.Feature = traceTable.Rows[countRow].Mode
		} else {
			newRow.ObjectKey = traceTable.Rows[countRow].Mode
		}
		newRow.Method = traceTable.Rows[countRow].Method
		newRow.ObjectTitle = traceTable.Rows[countRow].ObjectTitle
		newRow.LProject = traceTable.Rows[countRow].LProject
		newRow.Output = traceTable.Rows[countRow].Output
		newRow.Coverage = traceTable.Rows[countRow].Coverage

		for i, column := range columns {

			//	one value and one write, whichever shape decided it
			//
			//	The three branches each wrote the cell themselves, which is
			//	three places to remember when the count below has to see what
			//	was written. Now they say what the value is and the writing
			//	happens once.
			var value string

			switch shape {
			case 0:

				if traceTable.Rows[countRow].Mode != "" {
					value = listAsText(traceTable.Rows[countRow].States[column.Key])
				} else {
					if strings.HasPrefix(traceTable.Rows[countRow].Names[column.Key], "(") {
						value = ""
					} else if traceTable.Rows[countRow].Names[column.Key] != "" {
						value = listAsText(traceTable.Rows[countRow].Names[column.Key]) + " = " +
							listAsText(traceTable.Rows[countRow].States[column.Key])
					}
				}
			case 1:
				value = listAsText(traceTable.Rows[countRow].States[column.Key])
			case 2:
				if results := listAsText(traceTable.Rows[countRow].States[column.Key]); results != "" {
					value = MaturityGradeOf(column.Name) + ":" + results
				}
			case 3:
				//	the keys in the cell, the count in the summary
				value = listAsText(traceTable.Rows[countRow].States[column.Key])
				newRow.cell(column.Key, keysOfSubject(traceTable.Rows, countRow, column.Key))
				addTo(summed[i], &order[i], value)
				continue
			}

			newRow.cell(column.Key, value)

			//	added up as it is written, not read back out of the row
			//
			//	Reading it back would be the same lookup done twice, and the
			//	second one is the one that drifts.
			addTo(summed[i], &order[i], value)

		}

		traceTable.Rows[countRow].ID = newRowCount
		reactTable.Rows = append(reactTable.Rows, newRow)
	}

	//	the summary row, over every row that was built
	var summary ReactTraceRow
	summary.Row = len(reactTable.Rows)
	for i, column := range columns {
		summary.cell(column.Key, sumAsText(summed[i], order[i]))
	}
	reactTable.Summary = &summary

	return reactTable
}

// LiftFirstRowIntoSummary makes the table's first row its summary row.
//
//	The maturity table of a feature or a function opens with the totals of
//	that one thing and then lists what hangs under it, row by row, with no
//	name of its own. That first row was a summary row before there was a place
//	for one, and with the summary row drawn over and under the table it stood
//	there twice.
//
//	Lifted rather than summed: the row already holds the totals, and adding the
//	rows up again would be the same number arrived at twice - which is the way
//	two numbers come to disagree. The rows below carry "SYS 1.28 = draft" and
//	no counts, so the sum would happen to match today and stop matching the
//	first time one of them carried a number.
//
//	Its feature is the name of the feature, and that is what the summary row
//	says in its first column; row is the number of rows left below it.
//
//	Only where the rows below have no name of their own. The functions view
//	lists one row per feature, each with its own totals and no opening row -
//	lifting there took the first feature out of the table and called it the
//	summary, and fifteen features became fourteen. Which of the two views this
//	is stands in the rows themselves: the rows under an opening row carry no
//	name, the features of a function all carry one. Read rather than taken on
//	the caller's word, because the caller is where it went wrong.
func (t *ReactTraceTable) LiftFirstRowIntoSummary() {

	if len(t.Rows) < 2 || t.Rows[1].ObjectKey != "" || t.Rows[1].Feature != "" {
		return
	}

	first := t.Rows[0]
	first.ID = 0
	first.Row = len(t.Rows) - 1
	t.Summary = &first
	t.Rows = t.Rows[1:]
}

// addTo adds the counts a cell carries to the column's running sum.
//
//	A cell is "draft=8, missingTestcase=4" - the states of what hangs under the
//	object, each with how many. They are added key by key.
//
//	A part that is not "name=number" is left out rather than guessed at: format
//	0 writes "name = state" for the row that carries the names, and a state is
//	not a number. Counting it as one would put a 1 into a column of hundreds
//	and nothing would say where it came from.
func addTo(sum map[string]int, order *[]string, value string) {

	for _, part := range strings.Split(value, ",") {

		name, count, found := strings.Cut(strings.TrimSpace(part), "=")
		if !found {
			continue
		}

		n, err := strconv.Atoi(strings.TrimSpace(count))
		if err != nil {
			continue
		}

		name = strings.TrimSpace(name)
		if _, known := sum[name]; !known {
			*order = append(*order, name)
		}
		sum[name] += n
	}
}

// sumAsText writes a column's sum the way a cell of it is written.
func sumAsText(sum map[string]int, order []string) string {

	parts := make([]string, 0, len(order))
	for _, name := range order {
		parts = append(parts, name+"="+strconv.Itoa(sum[name]))
	}

	return strings.Join(parts, ", ")
}
