package routers

import (
	"fmt"
	"strconv"

	localmodel "github.com/treporting/trace/reporter/model"
	model "github.com/treporting/trace/storage"

	"github.com/gofiber/fiber/v2"
)

// swagger:operation Get /maturity/requirements maturity getRequirements
// Get requirements.
// ---
// parameters:
//   - name: format
//     in: query
//     description: format = json
//     type: string
//     required: true
//   - name: organization
//     in: query
//     description: organization
//     type: string
//     required: true
//   - name: rproject
//     in: query
//     description: rproject
//     type: string
//     required: true
//   - name: release
//     in: query
//     description: one release, * is refused
//     type: string
//     required: true
//   - name: lproject
//     in: query
//     description: one lproject, or * for every lproject of the rproject; a star here or on library is a star on both
//     type: string
//     required: true
//   - name: library
//     in: query
//     description: library, or * for the newest each lproject delivered in the release; a star here or on lproject is a star on both
//     type: string
//     required: true
//   - name: level
//     in: query
//     description: the key of a column as /configuration names it - r1 a requirement, r5tp a test procedure, r5tc a test case, r5tr a test result, h1 a hazard, h2 a measure that controls one; left out where key is named, the level that holds the key in the baseline
//     type: string
//   - name: key
//     in: query
//     description: the key of one requirement, e.g. ARC_346 - only its row is answered; without level at the level that holds it in the baseline
//     type: string
//   - name: launch
//     in: query
//     description: launch
//     type: string
//     required: true
//   - name: platform
//     in: query
//     description: platform
//     type: string
//     required: true
//   - name: stream
//     in: query
//     description: stream
//     type: string
//     required: true
//   - name: function
//     in: query
//     description: function
//     type: string
//   - name: feature
//     in: query
//     description: feature
//     type: string
//   - name: priority
//     in: query
//     description: priority = high|medium|low, or * for every one
//     type: string
//   - name: safety
//     in: query
//     description: the safety class, or * for every one
//     type: string
//   - name: component
//     in: query
//     description: level sc1 only - the component of the code, or * for every one
//     type: string
//   - name: unit
//     in: query
//     description: level sc1 only - the unit of the design the code implements, or * for every one
//     type: string
//   - name: process
//     in: query
//     description: the process generated data is read as - automotive, airborne, railway, medical, industrial or software
//     type: string
//   - name: below
//     in: query
//     description: true narrows the objects linked below the rows by the filter as well; false or none narrows the rows alone
//     type: string
//   - name: above
//     in: query
//     description: true writes the requirements above each row's own, up to the roots, with their tests; false or none does not
//     type: string
//   - name: keys
//     in: query
//     description: true writes in each cell its keys with their states, SYS_4 = approved, SYS_5 = draft; false or none their count
//     type: string
//
// responses:
//
//	'200':
//	  description: the trace table, rows and summary
//	  schema:
//	    "$ref": "#/definitions/ReactTraceTable"
//	'404':
//	  description: key named and level left out - the baseline holds no requirement of that key
//	  schema:
//	    type: string
//	'422':
//	  description: unknown parameter, or a value it cannot answer
//	  schema:
//	    type: string
//	'500':
//	  description: internal server error
//	  schema:
//	    type: string
//	'503':
//	  description: the data source cannot be read
//	  schema:
//	    type: string
//
// @implements SR_1@4.1.1, SR_11@1.3.1, SR_117@1.1.1, SR_119@1.1.1
func GetRequirements(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace
	var outputTable model.EdgedbTraceTable

	//
	// parameter from url
	format := c.Query("format")
	if format != "json" {
		return c.Status(422).SendString("unknown on parameter=format")
	}

	//	the keys this route cannot answer without; see missingQuery
	if key := missingQuery(c, "organization", "rproject", "release", "lproject", "library", "launch", "platform", "stream"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	//	the level, or a key to find it by - the one row of a requirement
	//	whose level the asker does not know
	key := c.Query("key")
	if c.Query("level") == "" && key == "" {
		return c.Status(422).SendString("unknown on parameter=level or key")
	}

	filterTrace.Organization = c.Query("organization")
	filterTrace.RProject = c.Query("rproject")
	filterTrace.Release = c.Query("release")
	filterTrace.LProject = c.Query("lproject")
	filterTrace.Library = c.Query("library")

	//	the values it cannot answer refused before anything is read;
	//	the level is asked of the head, below
	//
	//	the chain above each row, asked for: walking the whole tree upside
	//	down costs, and a table read for its own level does not need it -
	//	the user's call of 2026-11-18
	above := c.Query("above")
	if above != "" && above != "true" && above != "false" {
		return c.Status(422).SendString("unknown value on parameter=above")
	}

	//	the keys in the cells instead of their count, asked for: one row per
	//	subject still - the user's call of 2026-11-18, see ShapeKeys
	shape := model.ShapeTotals
	switch c.Query("keys") {
	case "true":
		shape = model.ShapeKeys
	case "", "false":
	default:
		return c.Status(422).SendString("unknown value on parameter=keys")
	}

	//	the process the request reads the project as - see localmodel.HeadOf
	filterTrace.Process = c.Query("process")
	if !localmodel.ProcessKnown(filterTrace.Process) {
		return c.Status(422).SendString("unknown value on parameter=process")
	}

	//	a star on either is a star on both - see ResolveLibraryStar
	if filterTrace, err = localmodel.ResolveLibraryStar(filterTrace); err != nil {
		return sourceGone(c, "GetRequirements", err)
	}
	filterTrace.Level = c.Query("level")
	filterTrace.Launch = c.Query("launch")
	//	read again since 2026-10-08
	//
	//	It was commented out on 2025-05-06 with "filter on level not on
	//	function from gui", and the reason held: the gui had no function select
	//	on this tab, so what arrived was a value out of the viewer's state that
	//	nobody had chosen, and the table was narrowed without saying so. The
	//	band carries the select now, with a first entry that means every one of
	//	them, so the key says what somebody asked for.
	filterTrace.Function = c.Query("function")
	filterTrace.Feature = c.Query("feature")
	filterTrace.Priority = c.Query("priority")
	filterTrace.Safety = c.Query("safety")
	filterTrace.Component = c.Query("component")
	filterTrace.Unit = c.Query("unit")
	filterTrace.Platform = c.Query("platform")
	filterTrace.Stream = c.Query("stream")
	//	the filter below the rows as well, asked for: the rows of the table
	//	alone by default, the user's call of 2026-12-29 - see BelowTheRows
	switch c.Query("below") {
	case "true":
		filterTrace.Below = true
	case "", "false":
	default:
		return c.Status(422).SendString("unknown value on parameter=below")
	}

	//
	// get remote ip and log to events
	AccessLogHandler("normal", c.IP()+":GetRequirements()", "filterTrace = "+fmt.Sprintf("%+v\n", filterTrace))

	//	the head of the rproject that was asked for
	//
	//	It was model.HeaderASPICE, the constant, with a @todo beside it saying
	//	the head should come from the client. It comes from the source
	//	instead - from the one place a head is kept, per rproject, see
	//	Source.Header. The client cannot be the place: the viewer reads the
	//	head out of /configuration, so a head sent by the client would be a
	//	head the server had just given it.
	//	the process the request reads the project as, checked above - see
	//	localmodel.HeadOf
	headerColumns, err := localmodel.HeadOf(filterTrace)
	if err != nil {
		return sourceGone(c, "GetRequirements", err)
	}
	filterTrace.Header = headerColumns

	//	the level that holds the key, where none was asked for
	if filterTrace.Level == "" {
		level, err := localmodel.LevelOfKey(filterTrace, key)
		if err != nil {
			if answer := readFailed(c, "GetRequirements", err); answer != nil {
				return answer
			}
		}
		if level == "" {
			return c.Status(404).SendString("the baseline holds no requirement " + key)
		}
		filterTrace.Level = level
	}

	//
	// get data from model
	// @todo: move to model

	//	a column this route can answer, by one of its two ways
	//
	//	A requirement column selects the objects at it, a testcase column the
	//	objects that carry such a test - see GetRequirements and testedAt.
	//	Anything else has neither: a testresult column or a typo walks the
	//	whole tree, matches nothing, and came back 200 with the columns and no
	//	rows. The viewer's own list of the six said this route "refuses
	//	anything else with 422 rather than with an empty table", which was not
	//	true until 2026-10-10.
	//
	//	A key since 2026-10-15, read off the column. It was a level name, held
	//	against the generator's level table and a list of six testcase names,
	//	and SYS, SWE and SYS+SWE were translated into SYS.1 and SWE.1 here -
	//	the viewer sends the key of its own choosing now.
	if !answersLevel(filterTrace.Header, filterTrace.Level) {
		return c.Status(422).SendString("unknown value on parameter=level")
	}

	//	a key narrows the requirements a row starts at; a hazard, a test or
	//	the code has rows of its own, not of the key
	if key != "" && model.KindOfColumn(filterTrace.Level) != model.LevelRequirement {
		return c.Status(422).SendString("unknown value on parameter=key: a level of requirements only")
	}
	level := filterTrace.Level

	//	the columns, which the table is headed with by their names and filled
	//	by their keys
	outputTable.Header = headerColumns

	//	the names of the status attributes to read, in priority order
	//
	//	Thirty lines stood here that built one per function and feature,
	//	Status_Anforderer_EA_<platform> among them, and were thrown away
	//	by the line below before anything read them. They went with
	//	MPlatformLaunch, which they were the only remaining user of. The
	//	todo is unchanged: this list is what should come from the client.
	filterTrace.Status = "Status"
	//fmt.Println(".. filterTrace:")
	//fmt.Printf("%+v\n", filterTrace)

	//	this table was once built inside "if source == \"file\""
	//
	//	It built the table for that one source and fell through for any
	//	other, so source=edgedb answered an empty table with status 200.
	//	The key went on 2026-10-12, and the fall-through with it: a reporter
	//	has one source, chosen at startup, so there is nothing to branch on.

	//	a hazard column: the hazards, their measures and the SYS.1 they
	//	control, with everything below - see ProcessHazards
	if model.KindOfColumn(filterTrace.Level) == model.LevelHazard {
		hazards, below, err := localmodel.GetHazardTrace(filterTrace)
		if err != nil {
			if answer := readFailed(c, "GetRequirements", err); answer != nil {
				return answer
			}
		}
		entry := filterTrace.Level
		filterTrace.Level = ""
		model.ProcessHazards(false, &outputTable, hazards, entry, below, above == "true", filterTrace)

		return answerLevel(c, level, model.WriteMaturityToObjectJson(&outputTable, headerColumns, shape))
	}

	// prepare new root
	//	the code tab: a row per function, with the chain above it
	//
	//	The whole tree of the release and not the requirements of a level: a
	//	function hangs from SWE.3, and the rows carry everything on the way
	//	down to it - see model.ProcessCode.
	if model.KindOfColumn(filterTrace.Level) == model.LevelImplementation {
		codes, err := localmodel.GetCodeTrace(filterTrace)
		if err != nil {
			if answer := readFailed(c, "GetRequirements", err); answer != nil {
				return answer
			}
		}
		if filterTrace.Above, err = localmodel.HazardsAbove(filterTrace); err != nil {
			return sourceGone(c, "GetRequirements", err)
		}
		filterTrace.Level = ""
		model.ProcessCode(false, &outputTable, codes, filterTrace)

		return answerLevel(c, level, model.WriteMaturityToObjectJson(&outputTable, headerColumns, shape))
	}

	var requirementsOnSelectedLevel model.EdgedbRequirement
	requirementsOnSelectedLevel.ObjectKey = "requirements-tests"
	requirementsOnSelectedLevel.Feature = "requirements-tests"
	requirementsOnSelectedLevel.Level = "requirements-tests"

	// filter out requirements on level

	requirements, err := localmodel.GetRequirements(filterTrace)
	if err != nil {
		if answer := readFailed(c, "GetRequirements", err); answer != nil {
			return answer
		}
	}
	// assign to root
	// @todo: move to model
	requirementsOnSelectedLevel.ParentOf = model.DistinctRequirements(requirements)
	if key != "" {
		requirementsOnSelectedLevel.ParentOf = ofKey(requirementsOnSelectedLevel.ParentOf, key)
	}

	model.GetLogger().Debug(".. #requirements = " + strconv.Itoa(len(requirements)))
	model.GetLogger().Debug(".. #requirementsOnSelectedLevel.ParentOf = " + strconv.Itoa(len(requirementsOnSelectedLevel.ParentOf)))
	//	a testcase level makes one row per testcase, not per requirement
	//
	//	The entry is the requirement the test was written for - a SWE.4 TC
	//	hangs from SWE.3 - so the trace is the same trace and the whole
	//	chain from SYS.1 down stands beside it. Only what the first column
	//	names changes, and a requirement carries more than one testcase of
	//	a level: 800 requirements carry 1200 SWE.4 TC here.
	//
	//	TestcaseLevel and not Level, which is cleared below for the reason
	//	written at the first-level filter in ProcessRequirements.
	mode := "requirements"
	if model.KindOfColumn(filterTrace.Level).IsTest() {
		mode = "testcases"
		filterTrace.TestcaseLevel = filterTrace.Level
	}

	//	and what stands above each SYS.1 - its measure and its hazard - where
	//	above asks for it, on both tabs
	//
	//	Levels above like any other since 2026-12-09, the user's call: SYS.1
	//	named them always until then and every level below only with above,
	//	and a testcase level never.
	if above == "true" {
		if filterTrace.Above, err = localmodel.HazardsAbove(filterTrace); err != nil {
			return sourceGone(c, "GetRequirements", err)
		}
	}

	//	and the chain above each, on both tabs and where asked for - as the
	//	code tab shows it
	//
	//	A tree that cannot be read is said and the table served without it, as
	//	GetRequirements does - see readFailed.
	if above == "true" {
		if filterTrace.Chain, err = localmodel.RequirementsAbove(filterTrace); err != nil {
			if answer := readFailed(c, "GetRequirements", err); answer != nil {
				return answer
			}
		}
	}

	// trace
	filterTrace.Level = ""
	model.ProcessRequirements(false, &outputTable, requirementsOnSelectedLevel.ParentOf, filterTrace, mode)

	//
	// return output
	return answerLevel(c, level, model.WriteMaturityToObjectJson(&outputTable, headerColumns, shape))
}

// answerLevel answers the table with the level it stands at.
//
// @implements SR_69@3.2.1, SR_119@1.1.1
func answerLevel(c *fiber.Ctx, level string, table model.ReactTraceTable) error {
	return c.JSON(levelTable{Level: level, ReactTraceTable: table})
}

// levelTable is the table of a level with the level it stands at: the one the
// request named, or the one that holds the key it named.
//
// @implements SR_119@1.1.1
type levelTable struct {
	Level string `json:"level"`
	model.ReactTraceTable
}

// ofKey is the requirements of this key, out of those a table starts at.
//
// @implements SR_119@1.1.1
func ofKey(requirements []*model.EdgedbRequirement, key string) []*model.EdgedbRequirement {

	kept := []*model.EdgedbRequirement{}
	for _, requirement := range requirements {
		if requirement.ObjectKey == key {
			kept = append(kept, requirement)
		}
	}
	return kept
}

// answersLevel says whether GetRequirements has rows to make for a column.
//
//	A requirement column, a testcase column or a hazard column of this
//	project's head, by key - see the guard in GetRequirements for why nothing
//	else is. A hazard column since 2026-10-18: the trace starts at r1 or at h1. A column the
//	head does not have is no better: nothing of the project resolves to it.
//
// @implements SR_63@2.1.1
func answersLevel(head model.Head, key string) bool {

	if !head.Has(key) {
		return false
	}
	kind := model.KindOfColumn(key)

	if kind == model.LevelImplementation {
		//	the code that is built, sc1 and oc1 - not hw1, which nothing makes yet
		return model.IsBuilt(key)
	}

	return kind == model.LevelRequirement || kind.IsTest() || kind == model.LevelHazard
}
