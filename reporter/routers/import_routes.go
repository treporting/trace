package routers

// The routes of an import, as rest-api-trace.json names them under
// /import: per kind of object a find, a write of a list and a delete, and
// the links per kind of link - each one call of storages.Import, see
// import.go - and the filter values of the baselines of a release.

import (
	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/trace/storage"
)

// swagger:operation Get /import/projects import findImportProjects
// Find the projects the keys named narrow to, each with its id.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: name
//     in: query
//     description: the name of an object
//     type: string
//
// responses:
//
//	'200':
//	  description: the projects found
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func FindImportProjects(c *fiber.Ctx) error {
	narrowing := model.Narrowing{Organization: c.Query("organization"), Name: c.Query("name")}
	return foundAll[model.EdgedbProject](c, "projects", narrowing)
}

// swagger:operation Get /import/systems import findImportSystems
// Find the systems the keys named narrow to, each with its id.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: name
//     in: query
//     description: the name of an object
//     type: string
//
// responses:
//
//	'200':
//	  description: the systems found
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func FindImportSystems(c *fiber.Ctx) error {
	narrowing := model.Narrowing{Organization: c.Query("organization"), Name: c.Query("name")}
	return foundAll[model.EdgedbSystem](c, "systems", narrowing)
}

// swagger:operation Get /import/baselines import findImportBaselines
// Find the baselines the keys named narrow to, each with its id.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: project
//     in: query
//     description: a project; several by repeating it
//     type: string
//   - name: level
//     in: query
//     description: the level, by its key
//     type: string
//   - name: name
//     in: query
//     description: the name of an object
//     type: string
//
// responses:
//
//	'200':
//	  description: the baselines found
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func FindImportBaselines(c *fiber.Ctx) error {
	narrowing := model.Narrowing{Organization: c.Query("organization"), Level: c.Query("level"), Name: c.Query("name")}
	narrowing.Projects = projectsOf(c, c.Query("project"))
	return foundAll[model.EdgedbBaseline](c, "baselines", narrowing)
}

// swagger:operation Get /import/components import findImportComponents
// Find the components the keys named narrow to, each with its id.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: project
//     in: query
//     description: a project; several by repeating it
//     type: string
//   - name: release
//     in: query
//     description: the release
//     type: string
//   - name: level
//     in: query
//     description: the level, by its key
//     type: string
//   - name: name
//     in: query
//     description: the name of an object
//     type: string
//
// responses:
//
//	'200':
//	  description: the components found
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func FindImportComponents(c *fiber.Ctx) error {
	narrowing := model.Narrowing{Organization: c.Query("organization"), Release: c.Query("release"), Level: c.Query("level"), Name: c.Query("name")}
	narrowing.Projects = projectsOf(c, c.Query("project"))
	return foundAll[model.EdgedbComponent](c, "components", narrowing)
}

// swagger:operation Get /import/artifacts import findImportArtifacts
// Find the artifacts the keys named narrow to, each with its id.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: project
//     in: query
//     description: a project; several by repeating it
//     type: string
//   - name: level
//     in: query
//     description: the level, by its key
//     type: string
//   - name: name
//     in: query
//     description: the name of an object
//     type: string
//
// responses:
//
//	'200':
//	  description: the artifacts found
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func FindImportArtifacts(c *fiber.Ctx) error {
	narrowing := model.Narrowing{Organization: c.Query("organization"), Level: c.Query("level"), Name: c.Query("name")}
	narrowing.Projects = projectsOf(c, c.Query("project"))
	return foundAll[model.EdgedbArtifact](c, "artifacts", narrowing)
}

// swagger:operation Get /import/requirements import findImportRequirements
// Find the requirements the keys named narrow to, each with its id.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: project
//     in: query
//     description: a project; several by repeating it
//     type: string
//   - name: release
//     in: query
//     description: the release
//     type: string
//   - name: library
//     in: query
//     description: the library; named but empty: the objects with no library
//     type: string
//   - name: key
//     in: query
//     description: the key of an object
//     type: string
//   - name: level
//     in: query
//     description: the level, by its key
//     type: string
//
// responses:
//
//	'200':
//	  description: the requirements found
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func FindImportRequirements(c *fiber.Ctx) error {
	narrowing := model.Narrowing{Organization: c.Query("organization"), Release: c.Query("release"), Key: c.Query("key"), Level: c.Query("level")}
	narrowing.Projects = projectsOf(c, c.Query("project"))
	if c.Context().QueryArgs().Has("library") {
		library := c.Query("library")
		narrowing.Library = &library
	}
	return foundAll[model.EdgedbRequirement](c, "requirements", narrowing)
}

// swagger:operation Get /import/testcases import findImportTestcases
// Find the testcases the keys named narrow to, each with its id.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: project
//     in: query
//     description: a project; several by repeating it
//     type: string
//   - name: release
//     in: query
//     description: the release
//     type: string
//   - name: library
//     in: query
//     description: the library; named but empty: the objects with no library
//     type: string
//   - name: key
//     in: query
//     description: the key of an object
//     type: string
//   - name: level
//     in: query
//     description: the level, by its key
//     type: string
//
// responses:
//
//	'200':
//	  description: the testcases found
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func FindImportTestcases(c *fiber.Ctx) error {
	narrowing := model.Narrowing{Organization: c.Query("organization"), Release: c.Query("release"), Key: c.Query("key"), Level: c.Query("level")}
	narrowing.Projects = projectsOf(c, c.Query("project"))
	if c.Context().QueryArgs().Has("library") {
		library := c.Query("library")
		narrowing.Library = &library
	}
	return foundAll[model.EdgedbTest](c, "testcases", narrowing)
}

// swagger:operation Get /import/testprocedures import findImportTestprocedures
// Find the testprocedures the keys named narrow to, each with its id.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: project
//     in: query
//     description: a project; several by repeating it
//     type: string
//   - name: release
//     in: query
//     description: the release
//     type: string
//   - name: library
//     in: query
//     description: the library; named but empty: the objects with no library
//     type: string
//   - name: key
//     in: query
//     description: the key of an object
//     type: string
//   - name: level
//     in: query
//     description: the level, by its key
//     type: string
//
// responses:
//
//	'200':
//	  description: the testprocedures found
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func FindImportTestprocedures(c *fiber.Ctx) error {
	narrowing := model.Narrowing{Organization: c.Query("organization"), Release: c.Query("release"), Key: c.Query("key"), Level: c.Query("level")}
	narrowing.Projects = projectsOf(c, c.Query("project"))
	if c.Context().QueryArgs().Has("library") {
		library := c.Query("library")
		narrowing.Library = &library
	}
	return foundAll[model.EdgedbTest](c, "testprocedures", narrowing)
}

// swagger:operation Get /import/testresults import findImportTestresults
// Find the testresults the keys named narrow to, each with its id.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: project
//     in: query
//     description: a project; several by repeating it
//     type: string
//   - name: release
//     in: query
//     description: the release
//     type: string
//   - name: library
//     in: query
//     description: the library; named but empty: the objects with no library
//     type: string
//   - name: key
//     in: query
//     description: the key of an object
//     type: string
//   - name: level
//     in: query
//     description: the level, by its key
//     type: string
//
// responses:
//
//	'200':
//	  description: the testresults found
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func FindImportTestresults(c *fiber.Ctx) error {
	narrowing := model.Narrowing{Organization: c.Query("organization"), Release: c.Query("release"), Key: c.Query("key"), Level: c.Query("level")}
	narrowing.Projects = projectsOf(c, c.Query("project"))
	if c.Context().QueryArgs().Has("library") {
		library := c.Query("library")
		narrowing.Library = &library
	}
	return foundAll[model.EdgedbTestresult](c, "testresults", narrowing)
}

// swagger:operation Get /import/hazards import findImportHazards
// Find the hazards the keys named narrow to, each with its id.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: project
//     in: query
//     description: a project; several by repeating it
//     type: string
//   - name: release
//     in: query
//     description: the release
//     type: string
//   - name: library
//     in: query
//     description: the library; named but empty: the objects with no library
//     type: string
//   - name: key
//     in: query
//     description: the key of an object
//     type: string
//   - name: level
//     in: query
//     description: the level, by its key
//     type: string
//
// responses:
//
//	'200':
//	  description: the hazards found
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func FindImportHazards(c *fiber.Ctx) error {
	narrowing := model.Narrowing{Organization: c.Query("organization"), Release: c.Query("release"), Key: c.Query("key"), Level: c.Query("level")}
	narrowing.Projects = projectsOf(c, c.Query("project"))
	if c.Context().QueryArgs().Has("library") {
		library := c.Query("library")
		narrowing.Library = &library
	}
	return foundAll[model.EdgedbHazard](c, "hazards", narrowing)
}

// swagger:operation Get /import/normatives import findImportNormatives
// Find the clauses of the norms the keys named narrow to, each with its id.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: project
//     in: query
//     description: a project; several by repeating it
//     type: string
//   - name: release
//     in: query
//     description: the release
//     type: string
//   - name: library
//     in: query
//     description: the library; named but empty: the objects with no library
//     type: string
//   - name: key
//     in: query
//     description: the key of an object
//     type: string
//   - name: level
//     in: query
//     description: the level, by its key
//     type: string
//
// responses:
//
//	'200':
//	  description: the clauses found
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func FindImportNormatives(c *fiber.Ctx) error {
	narrowing := model.Narrowing{Organization: c.Query("organization"), Release: c.Query("release"), Key: c.Query("key"), Level: c.Query("level")}
	narrowing.Projects = projectsOf(c, c.Query("project"))
	if c.Context().QueryArgs().Has("library") {
		library := c.Query("library")
		narrowing.Library = &library
	}
	return foundAll[model.EdgedbNormative](c, "normatives", narrowing)
}

// swagger:operation Get /import/code import findImportCode
// Find the code the keys named narrow to, each with its id.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: project
//     in: query
//     description: a project; several by repeating it
//     type: string
//   - name: release
//     in: query
//     description: the release
//     type: string
//   - name: library
//     in: query
//     description: the library; named but empty: the objects with no library
//     type: string
//   - name: key
//     in: query
//     description: the key of an object
//     type: string
//   - name: level
//     in: query
//     description: the level, by its key
//     type: string
//
// responses:
//
//	'200':
//	  description: the code found
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func FindImportCode(c *fiber.Ctx) error {
	narrowing := model.Narrowing{Organization: c.Query("organization"), Release: c.Query("release"), Key: c.Query("key"), Level: c.Query("level")}
	narrowing.Projects = projectsOf(c, c.Query("project"))
	if c.Context().QueryArgs().Has("library") {
		library := c.Query("library")
		narrowing.Library = &library
	}
	return foundAll[model.EdgedbCode](c, "code", narrowing)
}

// swagger:operation Get /import/head import findImportHead
// Find the head the keys named narrow to, each with its id.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     type: string
//   - name: project
//     in: query
//     description: a project; several by repeating it
//     type: string
//   - name: name
//     in: query
//     description: the name of an object
//     type: string
//
// responses:
//
//	'200':
//	  description: the head found
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func FindImportHead(c *fiber.Ctx) error {
	narrowing := model.Narrowing{Organization: c.Query("organization"), Name: c.Query("name")}
	narrowing.Projects = projectsOf(c, c.Query("project"))
	return foundAll[model.EdgedbHeader](c, "head", narrowing)
}

// swagger:operation Put /import/projects import writeImportProjects
// Write projects, as an extractor writes them to the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the projects, each with the attributes the storage keeps
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: the projects written, each with the id the storage gave it
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportProjects(c *fiber.Ctx) error {
	return written(c, "/import/projects", eachOf(model.Import.WriteProject))
}

// swagger:operation Put /import/systems import writeImportSystems
// Write systems, as an extractor writes them to the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the systems, each with the attributes the storage keeps
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: the systems written, each with the id the storage gave it
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportSystems(c *fiber.Ctx) error {
	return written(c, "/import/systems", eachOf(model.Import.WriteSystem))
}

// swagger:operation Put /import/baselines import writeImportBaselines
// Write releases and libraries, as an extractor writes them to the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the releases and libraries, each with the attributes the storage keeps
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: the releases and libraries written, each with the id the storage gave it
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportBaselines(c *fiber.Ctx) error {
	return written(c, "/import/baselines", eachOf(model.Import.WriteBaseline))
}

// swagger:operation Put /import/components import writeImportComponents
// Write components and units, as an extractor writes them to the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the components and units, each with the attributes the storage keeps
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: the components and units written, each with the id the storage gave it
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportComponents(c *fiber.Ctx) error {
	return written(c, "/import/components", eachOf(model.Import.WriteComponent))
}

// swagger:operation Put /import/artifacts import writeImportArtifacts
// Write artifacts, as an extractor writes them to the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the artifacts, each with the attributes the storage keeps
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: the artifacts written, each with the id the storage gave it
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportArtifacts(c *fiber.Ctx) error {
	return written(c, "/import/artifacts", eachOf(model.Import.WriteArtifact))
}

// swagger:operation Put /import/requirements import writeImportRequirements
// Write requirements, as an extractor writes them to the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the requirements, each with the attributes the storage keeps
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: the requirements written, each with the id the storage gave it
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportRequirements(c *fiber.Ctx) error {
	return written(c, "/import/requirements", eachOf(model.Import.WriteRequirement))
}

// swagger:operation Put /import/testcases import writeImportTestcases
// Write test cases, as an extractor writes them to the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the test cases, each with the attributes the storage keeps
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: the test cases written, each with the id the storage gave it
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportTestcases(c *fiber.Ctx) error {
	return written(c, "/import/testcases", testsOf(model.LevelTestcase))
}

// swagger:operation Put /import/testprocedures import writeImportTestprocedures
// Write test procedures, as an extractor writes them to the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the test procedures, each with the attributes the storage keeps
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: the test procedures written, each with the id the storage gave it
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportTestprocedures(c *fiber.Ctx) error {
	return written(c, "/import/testprocedures", testsOf(model.LevelTestprocedure))
}

// swagger:operation Put /import/testresults import writeImportTestresults
// Write test results, as an extractor writes them to the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the test results, each with the attributes the storage keeps
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: the test results written, each with the id the storage gave it
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportTestresults(c *fiber.Ctx) error {
	return written(c, "/import/testresults", eachOf(model.Import.WriteTestresult))
}

// swagger:operation Put /import/hazards import writeImportHazards
// Write hazards and measures, as an extractor writes them to the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the hazards and measures, each with the attributes the storage keeps
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: the hazards and measures written, each with the id the storage gave it
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportHazards(c *fiber.Ctx) error {
	return written(c, "/import/hazards", model.Import.WriteHazardBatch)
}

// swagger:operation Put /import/normatives import writeImportNormatives
// Write clauses of the norms, as an extractor writes them to the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the clauses, each with the attributes the storage keeps
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: the clauses written, each with the id the storage gave it
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportNormatives(c *fiber.Ctx) error {
	return written(c, "/import/normatives", model.Import.WriteNormativeBatch)
}

// swagger:operation Put /import/code import writeImportCode
// Write pieces of code, as an extractor writes them to the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pieces of code, each with the attributes the storage keeps
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: the pieces of code written, each with the id the storage gave it
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportCode(c *fiber.Ctx) error {
	return written(c, "/import/code", model.Import.WriteCodeBatch)
}

// swagger:operation Put /import/head import writeImportHead
// Write the head of a project: its columns, each naming the organization and the project.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the columns of the head, in order
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: the columns written
//	  schema:
//	    type: array
//	    items:
//	      type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportHead(c *fiber.Ctx) error {
	return written(c, "/import/head", writeHead)
}

// swagger:operation Put /import/links/project-project import writeImportLinksProjectProject
// Link each project to a project, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a project as from and a project as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksProjectProject(c *fiber.Ctx) error {
	return linked(c, "project-project")
}

// swagger:operation Put /import/links/system-project import writeImportLinksSystemProject
// Link each system to a project, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a system as from and a project as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksSystemProject(c *fiber.Ctx) error {
	return linked(c, "system-project")
}

// swagger:operation Put /import/links/baseline-project import writeImportLinksBaselineProject
// Link each baseline to a project, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a baseline as from and a project as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksBaselineProject(c *fiber.Ctx) error {
	return linked(c, "baseline-project")
}

// swagger:operation Put /import/links/baseline-baseline import writeImportLinksBaselineBaseline
// Link each baseline to a baseline, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a baseline as from and a baseline as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksBaselineBaseline(c *fiber.Ctx) error {
	return linked(c, "baseline-baseline")
}

// swagger:operation Put /import/links/component-component import writeImportLinksComponentComponent
// Link each component to a component, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a component as from and a component as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksComponentComponent(c *fiber.Ctx) error {
	return linked(c, "component-component")
}

// swagger:operation Put /import/links/component-requirement import writeImportLinksComponentRequirement
// Link each component to a requirement allocated to it, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a component as from and a requirement as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksComponentRequirement(c *fiber.Ctx) error {
	return linked(c, "component-requirement")
}

// swagger:operation Put /import/links/artifact-baseline import writeImportLinksArtifactBaseline
// Link each artifact to a baseline, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a artifact as from and a baseline as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksArtifactBaseline(c *fiber.Ctx) error {
	return linked(c, "artifact-baseline")
}

// swagger:operation Put /import/links/artifact-system import writeImportLinksArtifactSystem
// Link each artifact to a system, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a artifact as from and a system as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksArtifactSystem(c *fiber.Ctx) error {
	return linked(c, "artifact-system")
}

// swagger:operation Put /import/links/requirement-requirement import writeImportLinksRequirementRequirement
// Link each requirement to a requirement, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a requirement as from and a requirement as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksRequirementRequirement(c *fiber.Ctx) error {
	return linked(c, "requirement-requirement")
}

// swagger:operation Put /import/links/requirement-testcase import writeImportLinksRequirementTestcase
// Link each requirement to a testcase, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a requirement as from and a testcase as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksRequirementTestcase(c *fiber.Ctx) error {
	return linked(c, "requirement-testcase")
}

// swagger:operation Put /import/links/testprocedure-testcase import writeImportLinksTestprocedureTestcase
// Link each testprocedure to a testcase, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a testprocedure as from and a testcase as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksTestprocedureTestcase(c *fiber.Ctx) error {
	return linked(c, "testprocedure-testcase")
}

// swagger:operation Put /import/links/testcase-testresult import writeImportLinksTestcaseTestresult
// Link each testcase to a testresult, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a testcase as from and a testresult as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksTestcaseTestresult(c *fiber.Ctx) error {
	return linked(c, "testcase-testresult")
}

// swagger:operation Put /import/links/requirement-code import writeImportLinksRequirementCode
// Link each requirement to a code, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a requirement as from and a code as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksRequirementCode(c *fiber.Ctx) error {
	return linked(c, "requirement-code")
}

// swagger:operation Put /import/links/objectcode-sourcecode import writeImportLinksObjectCodeSourceCode
// Link each piece of object code to the source code it is built from, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a piece of object code as from and the source code it is built from as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksObjectCodeSourceCode(c *fiber.Ctx) error {
	return linked(c, "objectcode-sourcecode")
}

// swagger:operation Put /import/links/hazard-hazard import writeImportLinksHazardHazard
// Link each hazard to a hazard, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a hazard as from and a hazard as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksHazardHazard(c *fiber.Ctx) error {
	return linked(c, "hazard-hazard")
}

// swagger:operation Put /import/links/hazard-requirement import writeImportLinksHazardRequirement
// Link each hazard to a requirement, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a hazard as from and a requirement as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksHazardRequirement(c *fiber.Ctx) error {
	return linked(c, "hazard-requirement")
}

// swagger:operation Put /import/links/normative-requirement import writeImportLinksNormativeRequirement
// Link each clause to a requirement that addresses it, as an extractor links them in the storage.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pairs, each a clause as from and a requirement as to, by their ids
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many links were written
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func WriteImportLinksNormativeRequirement(c *fiber.Ctx) error {
	return linked(c, "normative-requirement")
}

// swagger:operation Put /import/baselines/filters import writeImportBaselineFilters
// Work out the filter values of the baselines of a release and write them, as an extractor writes them to the storage at the end of a run.
// ---
// parameters:
//   - name: organization
//     in: query
//     description: the organization
//     required: true
//     type: string
//   - name: project
//     in: query
//     description: the rproject
//     required: true
//     type: string
//   - name: release
//     in: query
//     description: the release
//     required: true
//     type: string
//
// responses:
//
//	'200':
//	  description: how many baselines got their filter values
//	  schema:
//	    type: object
//	'422':
//	  description: a key it cannot take, or a release the storage does not hold, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
//	Out of the storage the routes write into, which holds what the
//	extractor handed before: the platforms, launches, safety classes and
//	streams of the objects of the release.
//
// @implements SR_118@1.1.1
func WriteImportBaselineFilters(c *fiber.Ctx) error {
	if key := missingQuery(c, "organization", "project", "release"); key != "" {
		return c.Status(422).SendString("unknown on parameter=" + key)
	}
	organization, project, release := c.Query("organization"), c.Query("project"), c.Query("release")
	return withStore(c, "/import/baselines/filters", func(s model.Import) (any, error) {
		source, writer, ok := filtersOf(s)
		if !ok {
			return nil, &refusal{"the storage writes no filter values of a baseline"}
		}
		n, found, err := model.WriteReleaseFilters(source, writer, organization, project, release)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, &refusal{"the storage holds no release " + release + " of " + organization + " " + project}
		}
		return model.ImportCount{Count: n}, nil
	})
}

// swagger:operation Put /import/requirements/unit import writeImportRequirementUnits
// Set the unit of requirements written already, as an extractor sets it in the storage once their code is linked.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the requirements, each with its id and its unit
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many requirements got their unit
//	  schema:
//	    type: object
//	'422':
//	  description: an id the storage holds no requirement of, or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
//	The unit of a requirement is the files of the code that implements it,
//	known only once that code is linked: only the unit is set.
//
// @implements SR_112@1.1.1
func WriteImportRequirementUnits(c *fiber.Ctx) error {
	return unitsSet(c)
}

// swagger:operation Put /import/code/coverage import writeImportCodeCoverage
// Set the coverage of code written already, as an extractor sets it in the storage once the coverage report is read.
// ---
// parameters:
//   - name: objects
//     in: body
//     description: the pieces of code, each with its id and its coverage
//     required: true
//     schema:
//     type: array
//     items:
//     type: object
//
// responses:
//
//	'200':
//	  description: how many pieces of code got their coverage
//	  schema:
//	    type: object
//	'422':
//	  description: an id the storage holds no piece of code of, or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
//	The coverage of a piece of code comes from the coverage reports, read
//	after the code is written: only coverage, coverage_called,
//	coverage_statements and coverage_statements_run are set.
//
// @implements SR_112@1.1.1
func WriteImportCodeCoverage(c *fiber.Ctx) error {
	return coverageSet(c)
}

// swagger:operation Delete /import/projects import deleteImportProjects
// Delete the projects.
// ---
//
// responses:
//
//	'200':
//	  description: how many were deleted
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func DeleteImportProjects(c *fiber.Ctx) error {
	return withStore(c, "/import/projects", func(s model.Import) (any, error) {
		return counted(s.DeleteProject())
	})
}

// swagger:operation Delete /import/systems import deleteImportSystems
// Delete the systems.
// ---
//
// responses:
//
//	'200':
//	  description: how many were deleted
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func DeleteImportSystems(c *fiber.Ctx) error {
	return withStore(c, "/import/systems", func(s model.Import) (any, error) {
		return counted(s.DeleteSystem())
	})
}

// swagger:operation Delete /import/baselines import deleteImportBaselines
// Delete the baselines.
// ---
//
// responses:
//
//	'200':
//	  description: how many were deleted
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func DeleteImportBaselines(c *fiber.Ctx) error {
	return withStore(c, "/import/baselines", func(s model.Import) (any, error) {
		return counted(s.DeleteBaseline())
	})
}

// swagger:operation Delete /import/components import deleteImportComponents
// Delete the components.
// ---
//
// responses:
//
//	'200':
//	  description: how many were deleted
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func DeleteImportComponents(c *fiber.Ctx) error {
	return withStore(c, "/import/components", func(s model.Import) (any, error) {
		return counted(s.DeleteComponent())
	})
}

// swagger:operation Delete /import/artifacts import deleteImportArtifacts
// Delete the artifacts.
// ---
//
// responses:
//
//	'200':
//	  description: how many were deleted
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func DeleteImportArtifacts(c *fiber.Ctx) error {
	return withStore(c, "/import/artifacts", func(s model.Import) (any, error) {
		return counted(s.DeleteArtifact())
	})
}

// swagger:operation Delete /import/requirements import deleteImportRequirements
// Delete the requirements, of one level or of every one.
// ---
// parameters:
//   - name: level
//     in: query
//     description: the level, by its key; every one where left out
//     type: string
//
// responses:
//
//	'200':
//	  description: how many were deleted
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func DeleteImportRequirements(c *fiber.Ctx) error {
	return withStore(c, "/import/requirements", func(s model.Import) (any, error) {
		return counted(s.DeleteRequirement(c.Query("level")))
	})
}

// swagger:operation Delete /import/testcases import deleteImportTestcases
// Delete the testcases, of one level or of every one.
// ---
// parameters:
//   - name: level
//     in: query
//     description: the level, by its key; every one where left out
//     type: string
//
// responses:
//
//	'200':
//	  description: how many were deleted
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func DeleteImportTestcases(c *fiber.Ctx) error {
	return withStore(c, "/import/testcases", func(s model.Import) (any, error) {
		return counted(s.DeleteTestcase(c.Query("level")))
	})
}

// swagger:operation Delete /import/testprocedures import deleteImportTestprocedures
// Delete the testprocedures, of one level or of every one.
// ---
// parameters:
//   - name: level
//     in: query
//     description: the level, by its key; every one where left out
//     type: string
//
// responses:
//
//	'200':
//	  description: how many were deleted
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func DeleteImportTestprocedures(c *fiber.Ctx) error {
	return withStore(c, "/import/testprocedures", func(s model.Import) (any, error) {
		return counted(s.DeleteTestprocedure(c.Query("level")))
	})
}

// swagger:operation Delete /import/testresults import deleteImportTestresults
// Delete the testresults, of one level or of every one.
// ---
// parameters:
//   - name: level
//     in: query
//     description: the level, by its key; every one where left out
//     type: string
//
// responses:
//
//	'200':
//	  description: how many were deleted
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func DeleteImportTestresults(c *fiber.Ctx) error {
	return withStore(c, "/import/testresults", func(s model.Import) (any, error) {
		return counted(s.DeleteTestresult(c.Query("level")))
	})
}

// swagger:operation Delete /import/hazards import deleteImportHazards
// Delete the hazards, of one level or of every one.
// ---
// parameters:
//   - name: level
//     in: query
//     description: the level, by its key; every one where left out
//     type: string
//
// responses:
//
//	'200':
//	  description: how many were deleted
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func DeleteImportHazards(c *fiber.Ctx) error {
	return withStore(c, "/import/hazards", func(s model.Import) (any, error) {
		return counted(s.DeleteHazard(c.Query("level")))
	})
}

// swagger:operation Delete /import/code import deleteImportCode
// Delete the code.
// ---
//
// responses:
//
//	'200':
//	  description: how many were deleted
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func DeleteImportCode(c *fiber.Ctx) error {
	return withStore(c, "/import/code", func(s model.Import) (any, error) {
		return counted(s.DeleteCode())
	})
}

// swagger:operation Delete /import/normatives import deleteImportNormatives
// Delete the clauses of the norms.
// ---
//
// responses:
//
//	'200':
//	  description: how many were deleted
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func DeleteImportNormatives(c *fiber.Ctx) error {
	return withStore(c, "/import/normatives", func(s model.Import) (any, error) {
		return counted(s.DeleteNormative())
	})
}

// swagger:operation Delete /import/head import deleteImportHead
// Delete the head.
// ---
//
// responses:
//
//	'200':
//	  description: how many were deleted
//	  schema:
//	    type: object
//	'422':
//	  description: a kind, a key or information it cannot take, with the reason
//	  schema:
//	    type: string
//	'503':
//	  description: the storage cannot be written, or the reporter keeps its data in memory or in a file
//	  schema:
//	    type: string
//
// @implements SR_112@1.1.1
func DeleteImportHead(c *fiber.Ctx) error {
	return withStore(c, "/import/head", func(s model.Import) (any, error) {
		return counted(s.DeleteHeader())
	})
}
