package routers

import (
	"github.com/gofiber/fiber/v2"

	localmodel "github.com/treporting/trace/reporter/model"
	model "github.com/treporting/trace/storage"
)

// swagger:operation Get /maturity/compliance maturity getCompliance
// Get the clauses of the norm, what addresses each and its state.
// ---
// parameters:
//   - name: format
//     in: query
//     description: format = json|csv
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
//   - name: process
//     in: query
//     description: the process generated data is read as - automotive, airborne, railway, medical, industrial or software
//     type: string
//     required: false
//
// responses:
//
//	'200':
//	  description: a row per clause - its standard and key, the requirements addressing it by level, and open, addressed or verified
//	  schema:
//	    type: array
//	    items:
//	      "$ref": "#/definitions/ComplianceRow"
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
// A clause is addressed where a requirement of the release names it, and
// verified where every one of them has a passed result. Since 2026-10-18.
//
// @implements SR_35@1.3.1
func GetCompliance(c *fiber.Ctx) (err error) {

	format := c.Query("format")
	if format != "json" && format != "csv" {
		return c.Status(422).SendString("unknown on parameter=format")
	}
	if key := missingQuery(c, "organization", "rproject", "release", "lproject", "library"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace := model.FilterTrace{
		Organization: c.Query("organization"),
		RProject:     c.Query("rproject"),
		Release:      c.Query("release"),
		LProject:     c.Query("lproject"),
		Library:      c.Query("library"),
		Process:      c.Query("process"),
	}
	if !localmodel.ProcessKnown(filterTrace.Process) {
		return c.Status(422).SendString("unknown value on parameter=process")
	}

	rows, err := localmodel.GetCompliance(filterTrace)
	if err != nil {
		return sourceGone(c, "GetCompliance", err)
	}

	if format == "csv" {
		return answerCsv(c, rows)
	}
	return c.JSON(rows)
}

// swagger:operation Get /maturity/compliance/states maturity getComplianceStates
// Get how many clauses are open, addressed and verified in each release.
// ---
// parameters:
//   - name: format
//     in: query
//     description: format = json|csv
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
//     description: one lproject, or * for every lproject of the rproject; a star here or on library is a star on both
//     type: string
//     required: true
//   - name: library
//     in: query
//     description: library, or * for the newest each lproject delivered in the release; a star here or on lproject is a star on both
//     type: string
//     required: true
//   - name: process
//     in: query
//     description: the process generated data is read as - automotive, airborne, railway, medical, industrial or software
//     type: string
//     required: false
//
// responses:
//
//	'200':
//	  description: a bar per release of the rproject, in their order
//	  schema:
//	    type: array
//	    items:
//	      "$ref": "#/definitions/ComplianceState"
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
// The table of each release, counted: a bar holds what that release's table
// shows.
func GetComplianceStates(c *fiber.Ctx) (err error) {

	format := c.Query("format")
	if format != "json" && format != "csv" {
		return c.Status(422).SendString("unknown on parameter=format")
	}
	if key := missingQuery(c, "organization", "rproject", "lproject", "library"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace := model.FilterTrace{
		Organization: c.Query("organization"),
		RProject:     c.Query("rproject"),
		LProject:     c.Query("lproject"),
		Library:      c.Query("library"),
		Process:      c.Query("process"),
	}
	if !localmodel.ProcessKnown(filterTrace.Process) {
		return c.Status(422).SendString("unknown value on parameter=process")
	}

	states, err := localmodel.GetComplianceStates(filterTrace)
	if err != nil {
		return sourceGone(c, "GetComplianceStates", err)
	}
	if format == "csv" {
		return answerCsv(c, states)
	}
	return c.JSON(states)
}
