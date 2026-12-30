package routers

import (
	"fmt"

	"github.com/gofiber/fiber/v2"

	localmodel "github.com/treporting/trace/reporter/model"
	model "github.com/treporting/trace/storage"
)

// swagger:operation Get /maturity/states maturity getStates
// Get the states of a level over the libraries.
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
//   - name: lproject
//     in: query
//     description: one lproject, or * for every lproject of the rproject - a bar per library of each
//     type: string
//     required: true
//   - name: level
//     in: query
//     description: the key of a column as /configuration names it - r1 a requirement, r5tp a test procedure, r5tc a test case, r5tr a test result, h1 a hazard, h2 a measure that controls one
//     type: string
//     required: true
//   - name: launch
//     in: query
//     description: launch, held against a requirement's platform_launch as the table does
//     type: string
//   - name: platform
//     in: query
//     description: platform, which a requirement and a system test are held against
//     type: string
//   - name: stream
//     in: query
//     description: stream, which a software test is held against
//     type: string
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
//
// responses:
//
//	'200':
//	  description: one entry per library, each counting what the table of that release and library shows
//	  schema:
//	    type: array
//	    items:
//	      "$ref": "#/definitions/StatesPerLibrary"
//	'422':
//	   description: unknown parameter, or a value it cannot answer
//	'500':
//	  description: internal server error
//	  schema:
//	    type: string
//	'503':
//	  description: the data source cannot be read
//	  schema:
//	    type: string
//
// The states of one level in each library it was delivered in, in the order
// the libraries were made - what a chart puts on an axis.
//
// @implements SR_24@1.3.1
func GetStates(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace

	format := c.Query("format")
	if format != "json" {
		return c.Status(422).SendString("unknown on parameter=format")
	}

	//	the keys this route cannot answer without; see missingQuery
	if key := missingQuery(c, "organization", "rproject", "lproject", "level"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace.Organization = c.Query("organization")
	filterTrace.RProject = c.Query("rproject")
	filterTrace.LProject = c.Query("lproject")
	filterTrace.Level = c.Query("level")

	//	the three the tab's own selects narrow by
	//
	//	The chart sits beside a table that is narrowed by them, and a picture
	//	of data the table is not showing is a picture of nothing anyone asked
	//	for. All three are optional: unset means every one of them.
	filterTrace.Function = c.Query("function")
	filterTrace.Feature = c.Query("feature")
	filterTrace.Priority = c.Query("priority")
	filterTrace.Safety = c.Query("safety")
	filterTrace.Component = c.Query("component")
	filterTrace.Unit = c.Query("unit")
	//	and the three the table beside it narrows by as well
	//
	//	A bar is the table of its release, so it is held against the same
	//	platform and launch as the table's requirements and the same platform
	//	or stream as its tests. The chart read none of the three until
	//	2026-10-15 and counted both platforms where the table showed one.
	filterTrace.Launch = c.Query("launch")
	filterTrace.Platform = c.Query("platform")
	filterTrace.Stream = c.Query("stream")
	filterTrace.Status = "Status"

	AccessLogHandler("normal", c.IP()+":GetStates()",
		"organization = "+filterTrace.Organization+
			", rproject = "+filterTrace.RProject+", level = "+filterTrace.Level+
			", function = "+filterTrace.Function+
			", feature = "+filterTrace.Feature+", priority = "+filterTrace.Priority)

	//	the head of the rproject, which says what its data calls each
	//	column - the levels of the rows are resolved through it
	//	the process the request reads the project as - see localmodel.HeadOf
	filterTrace.Process = c.Query("process")
	if !localmodel.ProcessKnown(filterTrace.Process) {
		return c.Status(422).SendString("unknown value on parameter=process")
	}
	headerColumns, err := localmodel.HeadOf(filterTrace)
	if err != nil {
		return sourceGone(c, "GetStates", err)
	}
	filterTrace.Header = headerColumns

	//	a column of this project's head
	//
	//	A key no column has read all three tables of the rproject and
	//	threw every row away, which answered 200 with an empty chart - a name
	//	sent where a key belongs looked like a project without data. Refused
	//	before anything is read since 2026-10-15, and so is a key the head
	//	does not have: nothing of this project resolves to it.
	if !filterTrace.Header.Has(filterTrace.Level) {
		return c.Status(422).SendString("unknown on parameter=level")
	}

	states, err := localmodel.GetStates(filterTrace)
	if err != nil {
		return sourceGone(c, "GetStates", err)
	}

	return c.JSON(states)
}

// swagger:operation Get /maturity/components maturity getComponentStates
// Get the SWE.3 components and the state of their requirements or their tests.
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
//     description: release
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
//   - name: kind
//     in: query
//     description: what is counted - R the requirements of the last requirement level, SC its code, TP, TC or TR its tests
//     type: string
//     required: true
//   - name: process
//     in: query
//     description: the process generated data is read as - automotive, airborne, railway, medical, industrial or software
//     type: string
//
// responses:
//
//	'200':
//	  description: one entry per component
//	  schema:
//	    type: array
//	    items:
//	      "$ref": "#/definitions/ComponentState"
//	'422':
//	   description: unknown parameter, or a value it cannot answer
//	'500':
//	  description: internal server error
//	  schema:
//	    type: string
//	'503':
//	  description: the data source cannot be read
//	  schema:
//	    type: string
//
// One entry per component of the detailed design and per unit, with how many
// of its requirements - or of the tests of them - are in each state.
//
// @implements SR_113@1.1.1
func GetComponentStates(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace

	format := c.Query("format")
	if format != "json" {
		return c.Status(422).SendString("unknown on parameter=format")
	}

	//	the keys this route cannot answer without; see missingQuery
	if key := missingQuery(c, "organization", "rproject", "release", "lproject", "library", "kind"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace.Organization = c.Query("organization")
	filterTrace.RProject = c.Query("rproject")
	filterTrace.Release = c.Query("release")
	filterTrace.LProject = c.Query("lproject")
	filterTrace.Library = c.Query("library")
	kind := c.Query("kind")
	//	the values it cannot answer refused before anything is read;
	//	whether the head has a column for the kind is asked of the head, below
	filterTrace.Process = c.Query("process")
	if !localmodel.ProcessKnown(filterTrace.Process) {
		return c.Status(422).SendString("unknown value on parameter=process")
	}
	if _, known := componentSuffixes[kind]; !known {
		return c.Status(422).SendString("unknown value on parameter=kind")
	}
	//	a star on either is a star on both - see ResolveLibraryStar
	if filterTrace, err = localmodel.ResolveLibraryStar(filterTrace); err != nil {
		return sourceGone(c, "GetComponentStates", err)
	}

	AccessLogHandler("normal", c.IP()+":GetComponentStates()",
		"organization = "+filterTrace.Organization+
			", rproject = "+filterTrace.RProject+", release = "+filterTrace.Release+
			", lproject = "+filterTrace.LProject+", library = "+filterTrace.Library+
			", kind = "+kind)

	//	the head of the rproject, which the levels of the rows are
	//	resolved through
	//	the process the request reads the project as, checked above - see
	//	localmodel.HeadOf
	headerColumns, err := localmodel.HeadOf(filterTrace)
	if err != nil {
		return sourceGone(c, "GetComponentStates", err)
	}
	filterTrace.Header = headerColumns

	//	the column the kind is counted in, chosen off the head - see
	//	componentColumn; refused before the objects are read where the head
	//	has none
	column, there := componentColumn(filterTrace.Header, kind)
	if !there {
		return c.Status(422).SendString("the head of " + filterTrace.RProject +
			" has no column for kind=" + kind)
	}
	filterTrace.Level = column.Key

	components, err := localmodel.GetComponentStates(filterTrace)
	if err != nil {
		return sourceGone(c, "GetComponentStates", err)
	}
	for _, e := range components {
		e.Counted = column.Name
	}

	return c.JSON(components)
}

// componentSuffixes is what each kind the components route counts adds to
// the key of the last requirement level: R the level itself, TP, TC and TR
// the tests verifying it. SC is the code, sc1, whatever the level.
var componentSuffixes = map[string]string{"R": "", "SC": "", "TP": "tp", "TC": "tc", "TR": "tr"}

// componentColumn is the column of the head a kind of the components route
// counts, and whether the head has it.
//
//	The server's to choose and not the caller's: the head is the server's,
//	and the last requirement level is where the components are - r7 in the
//	generated data, r5 in the head of process & tools. Until 2026-11-25 the
//	caller sent the column as level, and viewer-trace chose it off the head
//	while mcp-trace sent r7 for every head, refusing tools.
func componentColumn(head model.Head, kind string) (model.EdgedbHeader, bool) {

	key := "sc1"
	if kind != "SC" {
		last := head.LastRequirementLevel()
		if last == "" {
			return model.EdgedbHeader{}, false
		}
		key = last + componentSuffixes[kind]
	}
	for _, column := range head {
		if column.Key == key {
			return column, true
		}
	}
	return model.EdgedbHeader{}, false
}

// swagger:operation Get /maturity/features maturity getMaturity
// Get maturity.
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
//     description: the key of the requirement column the trace starts at, r1 or r5, as /configuration names it
//     type: string
//     required: true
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
//     description: priority = high|medium|low
//     type: string
//   - name: safety
//     in: query
//     description: the safety class, or * for every one
//     type: string
//   - name: below
//     in: query
//     description: true narrows the objects linked below the rows by the filter as well; false or none narrows the rows alone
//     type: string
//   - name: process
//     in: query
//     description: the process generated data is read as - automotive, airborne, railway, medical, industrial or software
//     type: string
//
// responses:
//
//	'200':
//	  description: the trace table, rows and summary
//	  schema:
//	    "$ref": "#/definitions/ReactTraceTable"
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
func GetMaturity(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace
	var outputTable model.EdgedbTraceTable
	//	which shape WriteMaturityToObject writes, which it calls format
	//
	//	One row per feature or function with the totals of its subtree, or the
	//	single requirements under it. It was named maturity and carried a
	//	"@todo: set from client"; the client did send a maturity key and no
	//	handler has ever read it, so the todo was for something that never
	//	arrived. The key is gone from the viewer now and this is the rule that
	//	was in fact deciding: a feature filter means the requirements of that
	//	feature are the subject, so they are the rows.
	shape := model.ShapeTotals

	//
	// parameter from url
	format := c.Query("format")
	if format != "json" {
		return c.Status(422).SendString("unknown on parameter=format")
	}

	//	the keys this route cannot answer without; see missingQuery
	if key := missingQuery(c, "organization", "rproject", "release", "lproject", "library", "level", "launch", "platform", "stream"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace.Organization = c.Query("organization")
	filterTrace.RProject = c.Query("rproject")
	filterTrace.Release = c.Query("release")
	filterTrace.LProject = c.Query("lproject")
	filterTrace.Library = c.Query("library")
	//	a value it cannot answer refused before anything is read
	filterTrace.Process = c.Query("process")
	if !localmodel.ProcessKnown(filterTrace.Process) {
		return c.Status(422).SendString("unknown value on parameter=process")
	}
	//	a star on either is a star on both - see ResolveLibraryStar
	if filterTrace, err = localmodel.ResolveLibraryStar(filterTrace); err != nil {
		return sourceGone(c, "GetMaturity", err)
	}
	filterTrace.Level = c.Query("level")
	filterTrace.Launch = c.Query("launch")
	filterTrace.Function = c.Query("function")
	filterTrace.Feature = c.Query("feature")
	filterTrace.Priority = c.Query("priority")
	filterTrace.Safety = c.Query("safety")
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
	AccessLogHandler("normal", c.IP()+":GetMaturity()", "filterTrace = "+fmt.Sprintf("%+v\n", filterTrace))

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
		return sourceGone(c, "GetMaturity", err)
	}
	filterTrace.Header = headerColumns

	//
	// get data from model
	// @todo: move to model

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
	//filterTrace.Function = "function-1"

	//	this table was once built inside "if source == \"file\""
	//
	//	It built the table for that one source and fell through for any
	//	other, so source=edgedb answered an empty table with status 200.
	//	The key went on 2026-10-12, and the fall-through with it: a reporter
	//	has one source, chosen at startup, so there is nothing to branch on.

	// @todo: from url
	//	the trace starts at the level and walks down, so a requirement that
	//	hangs from nothing comes along - see GetRequirementsForTrace
	requirements, err := localmodel.GetRequirementsForTrace(filterTrace)
	if err != nil {
		if answer := readFailed(c, "GetRequirementsForTrace", err); answer != nil {
			return answer
		}
	}
	//	and what stands above each SYS.1 - its measure and its hazard
	if filterTrace.Above, err = localmodel.HazardsAbove(filterTrace); err != nil {
		return sourceGone(c, "GetMaturity", err)
	}
	model.ProcessRequirements(false, &outputTable, requirements, filterTrace, "feature")

	//	chosen, not merely non-empty: "*" is every feature and not a
	//	choice, so it leaves the rows summed up the way no feature does
	if model.FilterChosen(filterTrace.Feature) {
		shape = model.ShapeSingleRequirements
	}

	//	the first row is the feature's own totals
	//
	//	It opens the table and the rows under it are what hangs from it, with
	//	no name of their own. That is a summary row, written before there was a
	//	place for one; it moves into the place there is now rather than
	//	standing in the table a second time. See LiftFirstRowIntoSummary.
	table := model.WriteMaturityToObjectJson(&outputTable, headerColumns, shape)
	table.LiftFirstRowIntoSummary()

	return c.JSON(table)
}
