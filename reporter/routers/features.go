package routers

import (
	localmodel "github.com/treporting/trace/reporter/model"
	model "github.com/treporting/trace/storage"

	"github.com/gofiber/fiber/v2"
)

// swagger:operation Get /requirements/features requirements getRequirementsForFeature
// Get requirements for feature.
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
//
// responses:
//
//	'200':
//	  description: one root carrying the tree of the feature
//	  schema:
//	    "$ref": "#/definitions/EdgedbRequirement"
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
func GetRequirementsForFeature(c *fiber.Ctx) (err error) {

	var filterTrace model.FilterTrace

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

	//	feature = c.Query("feature")
	//	level = c.Query("level")

	filterTrace.Organization = c.Query("organization")
	filterTrace.RProject = c.Query("rproject")
	filterTrace.Release = c.Query("release")
	filterTrace.LProject = c.Query("lproject")
	filterTrace.Library = c.Query("library")
	//	a star on either is a star on both - see ResolveLibraryStar
	if filterTrace, err = localmodel.ResolveLibraryStar(filterTrace); err != nil {
		return sourceGone(c, "GetRequirementsForFeature", err)
	}
	// @todo: set correct at gui
	//	filterTrace.Level = c.Query("level")
	filterTrace.Launch = c.Query("launch")
	filterTrace.Function = c.Query("function")
	filterTrace.Feature = c.Query("feature")
	//	the priority a requirement was given, one of three
	//
	//	Filtered in processFilterOnRequirements beside the other three, because
	//	a requirement is filtered on it as much as a test is. An object without
	//	one is kept: the priority comes down from SYS.1 in the generated data,
	//	and the real data sets it where it sets it.
	filterTrace.Priority = c.Query("priority")
	filterTrace.Safety = c.Query("safety")
	filterTrace.Platform = c.Query("platform")
	filterTrace.Stream = c.Query("stream")

	//
	// get remote ip and log to events
	AccessLogHandler("normal", c.IP()+":GetRequirementsForFeature()", "format = "+format+", level = "+filterTrace.Level+", feature = "+filterTrace.Feature)

	//
	// get data from model
	// @todo: move to model
	//	the tree, built in the model since 2026-10-18 - see localmodel.GetFeatureTree
	requirement, err := localmodel.GetFeatureTree(filterTrace)
	if err != nil {
		if answer := readFailed(c, "GetRequirements", err); answer != nil {
			return answer
		}
	}

	//	the object code below the source code it is built from - see
	//	localmodel.FeatureTreeAnswer
	answer, err := localmodel.FeatureTreeAnswer(requirement)
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}

	//
	// return output
	return c.JSON(answer)
}
