package routers

import (
	"sort"

	localmodel "github.com/treporting/trace/reporter/model"
	model "github.com/treporting/trace/storage"

	"github.com/gofiber/fiber/v2"
)

// swagger:operation Put /configuration configuration getConfiguration
// Get configuration.
// ---
// parameters:
//   - name: format
//     in: query
//     description: format = json
//     type: string
//     required: true
//   - name: filter
//     in: body
//     description: The filter to be used.
//     schema:
//     $ref: "#/definitions/FilterTrace"
//
// responses:
//
//	'200':
//	  description: the lists the band offers, for this scope
//	  schema:
//	    "$ref": "#/definitions/ConfigurationModel"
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
// @implements SR_28@2.1.1
func GetConfiguration(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace

	//
	// parameter from url
	format := c.Query("format")
	if format != "json" {
		return c.Status(422).SendString("unknown on parameter=format")
	}

	//
	// get filter from body
	err = c.BodyParser(&filterTrace)
	if err != nil {
		model.GetLogger().Info(err.Error())
		return c.Status(500).SendString(err.Error())
	}
	if !localmodel.ProcessKnown(filterTrace.Process) {
		return c.Status(422).SendString("unknown value on parameter=process")
	}

	//
	// get data from model
	configuration, err := localmodel.GetConfiguration(filterTrace)
	if err != nil {
		return sourceGone(c, "GetConfiguration", err)
	}

	//
	// return output
	return c.JSON(configuration)
}

// swagger:operation Get /configuration/baselines configuration getBaselines
// Get baselines.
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
//     description: one lproject, or * or empty for every lproject of the rproject; the releases of the rproject are listed either way
//     type: string
//     required: false
//
// responses:
//
//	'200':
//	  description: one entry per baseline
//	  schema:
//	    type: array
//	    items:
//	      "$ref": "#/definitions/BaselineState"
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
// Every baseline of an rproject, its own and those of its lprojects - or of
// the one lproject asked for, beside the releases of the rproject.
//
// csv answers the columns of the table, in their order. It was documented here
// as json|csv and the handler took json alone, which the swagger gate does not
// catch: it asks whether every query key is documented, not whether what the
// description promises is answered.
//
// @implements SR_45@2.1.1, SR_116@1.1.1
func GetBaselines(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace

	format := c.Query("format")
	if format != "json" && format != "csv" {
		return c.Status(422).SendString("unknown on parameter=format")
	}

	//	the keys this route cannot answer without; see missingQuery
	if key := missingQuery(c, "organization", "rproject"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace.Organization = c.Query("organization")
	filterTrace.RProject = c.Query("rproject")
	filterTrace.LProject = c.Query("lproject")

	AccessLogHandler("normal", c.IP()+":GetBaselines()",
		"format = "+format+
			", organization = "+filterTrace.Organization+", rproject = "+filterTrace.RProject+
			", lproject = "+filterTrace.LProject)

	baselines, err := localmodel.GetBaselines(filterTrace)
	if err != nil {
		return sourceGone(c, "GetBaselines", err)
	}

	if format == "csv" {
		return answerCsv(c, baselines)
	}

	return c.JSON(baselines)
}

// swagger:operation Get /configuration/artefacts configuration getArtifacts
// Get artifacts.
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
//     description: one lproject, or * for every lproject of the rproject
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
//	  description: one entry per artifact
//	  schema:
//	    type: array
//	    items:
//	      "$ref": "#/definitions/EdgedbArtifact"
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
// csv answers the columns of the table, in their order - see GetBaselines for
// the same correction on the same day: this route had been documented as
// json|csv since it was written and took json alone.
//
// @implements SR_42@2.1.1
func GetArtefacts(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace

	//
	// parameter from url
	format := c.Query("format")
	if format != "json" && format != "csv" {
		return c.Status(422).SendString("unknown on parameter=format")
	}

	//	the keys this route cannot answer without; see missingQuery. No
	//	release and no library: the tab lists every artifact of the two
	//	projects, those without a baseline among them - see GetArtifacts
	if key := missingQuery(c, "organization", "rproject", "lproject"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace.Organization = c.Query("organization")
	filterTrace.RProject = c.Query("rproject")
	filterTrace.LProject = c.Query("lproject")

	//	the process the artifacts' levels are named for - see localmodel.HeadOf
	filterTrace.Process = c.Query("process")
	if !localmodel.ProcessKnown(filterTrace.Process) {
		return c.Status(422).SendString("unknown value on parameter=process")
	}

	//
	// get data from model
	artifacts, err := localmodel.GetArtifacts(filterTrace)
	if err != nil {
		return sourceGone(c, "GetArtefacts", err)
	}

	//
	// return output
	if format == "csv" {
		return answerCsv(c, artifacts)
	}

	return c.JSON(artifacts)
}

// swagger:operation Get /configuration/functions configuration getFunctions
// Get functions.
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
//   - name: level
//     in: query
//     description: the key of the level whose objects the names come from; none for the roots
//     type: string
//     required: false
//   - name: process
//     in: query
//     description: the process generated data is read as, with a level only
//     type: string
//     required: false
//
// responses:
//
//	'200':
//	  description: the function names, sorted
//	  schema:
//	    type: array
//	    items:
//	      type: string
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
func GetFunctions(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace

	//
	// parameter from url
	format := c.Query("format")
	if format != "json" && format != "csv" {
		return c.Status(422).SendString("unknown on parameter=format")
	}

	//	the keys this route cannot answer without; see missingQuery
	if key := missingQuery(c, "organization", "rproject", "release", "lproject", "library"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace.Organization = c.Query("organization")
	filterTrace.RProject = c.Query("rproject")
	filterTrace.Release = c.Query("release")
	filterTrace.LProject = c.Query("lproject")
	filterTrace.Library = c.Query("library")
	//	a value it cannot answer refused before anything is read -
	//	the process counts only with a level, as below
	if c.Query("level") != "" && !localmodel.ProcessKnown(c.Query("process")) {
		return c.Status(422).SendString("unknown value on parameter=process")
	}
	//	a star on either is a star on both - see ResolveLibraryStar
	if filterTrace, err = localmodel.ResolveLibraryStar(filterTrace); err != nil {
		return sourceGone(c, "GetFunctions", err)
	}

	//	the level the tab shows, optional - see entriesOfScope
	//
	//	The requirements, tests and code tabs send theirs, the feature tab
	//	none. A level is a key, and the head of the project says which
	//	objects carry it.
	if filterTrace.Level = c.Query("level"); filterTrace.Level != "" {
		filterTrace.Process = c.Query("process")
		if filterTrace.Header, err = localmodel.HeadOf(filterTrace); err != nil {
			return sourceGone(c, "GetFunctions", err)
		}
	}

	//
	// get data from model
	functions, err := localmodel.GetFunctions(filterTrace)
	if err != nil {
		return sourceGone(c, "GetFunctions", err)
	}
	sort.Strings(functions)

	//
	// return output
	if format == "csv" {
		return answerCsv(c, functions)
	}

	return c.JSON(functions)
}

// swagger:operation Get /configuration/components configuration getComponents
// Get the components and their units.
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
//     description: release, or * for every one
//     type: string
//     required: true
//   - name: lproject
//     in: query
//     description: one lproject, or * for every lproject of the rproject
//     type: string
//     required: true
//
// responses:
//
//	'200':
//	  description: the components of the detailed design, sorted by name, each with its units
//	  schema:
//	    type: array
//	    items:
//	      type: object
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
// What the component and the unit select of the code tab offer, beside "*"
// for every one - since 2026-11-11.
func GetComponentList(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace

	format := c.Query("format")
	if format != "json" && format != "csv" {
		return c.Status(422).SendString("unknown on parameter=format")
	}
	if key := missingQuery(c, "organization", "rproject", "release", "lproject"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace.Organization = c.Query("organization")
	filterTrace.RProject = c.Query("rproject")
	filterTrace.Release = c.Query("release")
	filterTrace.LProject = c.Query("lproject")

	list, err := localmodel.GetComponentList(filterTrace)
	if err != nil {
		return sourceGone(c, "GetComponentList", err)
	}

	if format == "csv" {
		return answerCsv(c, list)
	}
	return c.JSON(list)
}

// swagger:operation Get /configuration/safety configuration getSafety
// Get the safety classes.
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
//
// responses:
//
//	'200':
//	  description: the safety classes the hazards carry, in the order they first appear, EMPTY first where a root carries none
//	  schema:
//	    type: array
//	    items:
//	      type: string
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
// The classes the safety select offers, beside "*" for every one. Empty where
// the data carries none.
func GetSafety(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace

	//
	// parameter from url
	format := c.Query("format")
	if format != "json" && format != "csv" {
		return c.Status(422).SendString("unknown on parameter=format")
	}

	//	the keys this route cannot answer without; see missingQuery
	if key := missingQuery(c, "organization", "rproject", "release", "lproject", "library"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace.Organization = c.Query("organization")
	filterTrace.RProject = c.Query("rproject")
	filterTrace.Release = c.Query("release")
	filterTrace.LProject = c.Query("lproject")
	filterTrace.Library = c.Query("library")
	//	a star on either is a star on both - see ResolveLibraryStar
	if filterTrace, err = localmodel.ResolveLibraryStar(filterTrace); err != nil {
		return sourceGone(c, "GetSafety", err)
	}

	//
	// get data from model
	classes, err := localmodel.GetSafetyClasses(filterTrace)
	if err != nil {
		return sourceGone(c, "GetSafety", err)
	}

	//
	// return output
	if format == "csv" {
		return answerCsv(c, classes)
	}

	return c.JSON(classes)
}

// swagger:operation Get /configuration/features configuration getFeatures
// Get features.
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
//   - name: level
//     in: query
//     description: the key of the level whose objects the names come from; none for the roots
//     type: string
//     required: false
//   - name: process
//     in: query
//     description: the process generated data is read as, with a level only
//     type: string
//     required: false
//
// responses:
//
//	'200':
//	  description: the feature names, sorted
//	  schema:
//	    type: array
//	    items:
//	      type: string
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
func GetFeatures(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace

	//
	// parameter from url
	format := c.Query("format")
	if format != "json" && format != "csv" {
		return c.Status(422).SendString("unknown on parameter=format")
	}

	//	the keys this route cannot answer without; see missingQuery
	if key := missingQuery(c, "organization", "rproject", "release", "lproject", "library"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace.Organization = c.Query("organization")
	filterTrace.RProject = c.Query("rproject")
	filterTrace.Release = c.Query("release")
	filterTrace.LProject = c.Query("lproject")
	filterTrace.Library = c.Query("library")
	//	a value it cannot answer refused before anything is read -
	//	the process counts only with a level, as below
	if c.Query("level") != "" && !localmodel.ProcessKnown(c.Query("process")) {
		return c.Status(422).SendString("unknown value on parameter=process")
	}
	//	a star on either is a star on both - see ResolveLibraryStar
	if filterTrace, err = localmodel.ResolveLibraryStar(filterTrace); err != nil {
		return sourceGone(c, "GetFeatures", err)
	}

	//	the level the tab shows, optional - see entriesOfScope
	//
	//	The requirements, tests and code tabs send theirs, the feature tab
	//	none. A level is a key, and the head of the project says which
	//	objects carry it.
	if filterTrace.Level = c.Query("level"); filterTrace.Level != "" {
		filterTrace.Process = c.Query("process")
		if filterTrace.Header, err = localmodel.HeadOf(filterTrace); err != nil {
			return sourceGone(c, "GetFeatures", err)
		}
	}

	//
	// get data from model
	features, err := localmodel.GetFeatures(filterTrace)
	if err != nil {
		return sourceGone(c, "GetFeatures", err)
	}
	sort.Strings(features)

	//
	// return output
	if format == "csv" {
		return answerCsv(c, features)
	}

	return c.JSON(features)
}

// swagger:operation Get /configuration/priorities configuration getPriorities
// Get the priorities the objects of a scope carry.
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
//   - name: level
//     in: query
//     description: the key of the level whose objects the priorities come from; none for the roots
//     type: string
//     required: false
//   - name: process
//     in: query
//     description: the process generated data is read as, with a level only
//     type: string
//     required: false
//
// responses:
//
//	'200':
//	  description: the priorities, in the order of the project, lowest first
//	  schema:
//	    type: array
//	    items:
//	      type: string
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
func GetPriorities(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace

	//
	// parameter from url
	format := c.Query("format")
	if format != "json" && format != "csv" {
		return c.Status(422).SendString("unknown on parameter=format")
	}

	//	the keys this route cannot answer without; see missingQuery
	if key := missingQuery(c, "organization", "rproject", "release", "lproject", "library"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace.Organization = c.Query("organization")
	filterTrace.RProject = c.Query("rproject")
	filterTrace.Release = c.Query("release")
	filterTrace.LProject = c.Query("lproject")
	filterTrace.Library = c.Query("library")
	//	a value it cannot answer refused before anything is read -
	//	the process counts only with a level, as below
	if c.Query("level") != "" && !localmodel.ProcessKnown(c.Query("process")) {
		return c.Status(422).SendString("unknown value on parameter=process")
	}
	//	a star on either is a star on both - see ResolveLibraryStar
	if filterTrace, err = localmodel.ResolveLibraryStar(filterTrace); err != nil {
		return sourceGone(c, "GetPriorities", err)
	}

	//	the level the tab shows, optional - see entriesOfScope
	//
	//	The requirements, tests and code tabs send theirs, the feature tab
	//	none. A level is a key, and the head of the project says which
	//	objects carry it.
	if filterTrace.Level = c.Query("level"); filterTrace.Level != "" {
		filterTrace.Process = c.Query("process")
		if filterTrace.Header, err = localmodel.HeadOf(filterTrace); err != nil {
			return sourceGone(c, "GetPriorities", err)
		}
	}

	//
	// get data from model
	//	in the order of the project, which the model gives them - not sorted,
	//	since 2026-12-10: sorted, low stood between high and medium
	priorities, err := localmodel.GetPriorities(filterTrace)
	if err != nil {
		return sourceGone(c, "GetPriorities", err)
	}

	//
	// return output
	if format == "csv" {
		return answerCsv(c, priorities)
	}

	return c.JSON(priorities)
}

// swagger:operation Get /configuration/projects configuration getProjects
// Get the projects of an organization and how they are split.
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
//
// responses:
//
//	'200':
//	  description: one entry per project
//	  schema:
//	    type: array
//	    items:
//	      "$ref": "#/definitions/ProjectState"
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
// The rprojects of the organization and the subsystems each is split
// into, with both directions of that tree, the stores each keeps its work in,
// and how many baselines and artifacts it has.
//
// @implements SR_115@1.1.1
func GetProjects(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace

	format := c.Query("format")
	if format != "json" && format != "csv" {
		return c.Status(422).SendString("unknown on parameter=format")
	}

	//	the keys this route cannot answer without; see missingQuery
	if key := missingQuery(c, "organization"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace.Organization = c.Query("organization")

	AccessLogHandler("normal", c.IP()+":GetProjects()",
		"organization = "+filterTrace.Organization)

	projects, err := localmodel.GetProjects(filterTrace)
	if err != nil {
		return sourceGone(c, "GetProjects", err)
	}

	if format == "csv" {
		return answerCsv(c, projects)
	}

	return c.JSON(projects)
}

// swagger:operation Get /configuration/systems configuration getSystems
// Get the stores and what each of them holds.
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
//   - name: process
//     in: query
//     description: the process generated data is read as - automotive, airborne, railway, medical, industrial or software
//     type: string
//
// responses:
//
//	'200':
//	  description: one entry per store
//	  schema:
//	    type: array
//	    items:
//	      "$ref": "#/definitions/SystemState"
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
// The stores the objects are kept apart in, with the levels each holds.
//
// @implements SR_114@1.1.1
func GetSystems(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace

	format := c.Query("format")
	if format != "json" && format != "csv" {
		return c.Status(422).SendString("unknown on parameter=format")
	}

	//	the keys this route cannot answer without; see missingQuery
	if key := missingQuery(c, "organization"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}

	filterTrace.Organization = c.Query("organization")

	//	the process the levels are named for - see localmodel.HeadOf
	filterTrace.Process = c.Query("process")
	if !localmodel.ProcessKnown(filterTrace.Process) {
		return c.Status(422).SendString("unknown value on parameter=process")
	}

	AccessLogHandler("normal", c.IP()+":GetSystems()",
		"organization = "+filterTrace.Organization)

	systems, err := localmodel.GetSystems(filterTrace)
	if err != nil {
		return sourceGone(c, "GetSystems", err)
	}

	if format == "csv" {
		return answerCsv(c, systems)
	}

	return c.JSON(systems)
}
