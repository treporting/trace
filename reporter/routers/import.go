package routers

import (
	"encoding/json"
	"errors"
	"sync"

	"github.com/geldata/gel-go/geltypes"
	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// What an extractor hands a running reporter, kept in the storage the
// reporter answers from.
//
//	The routes are the calls of storages.Import, one each, and each goes on
//	to the same call on the storage: gel's Storage or sqlstore's Store,
//	whichever the reporter was started with. So an import through a reporter
//	is kept the way an import into the storage is, by the same
//	code. What goes over a route is a list of one type of object, by
//	model.MarshalStored, and a write answers it with the id each got.
//
//	Data generated in memory or read from a file has no storage behind it:
//	every route answers 503 there.

// RouteImport registers the routes of an import on router: the service's,
// or a test's.
func RouteImport(router fiber.Router) {

	router.Get("/api/v1/import/projects", FindImportProjects)
	router.Get("/api/v1/import/systems", FindImportSystems)
	router.Get("/api/v1/import/baselines", FindImportBaselines)
	router.Get("/api/v1/import/components", FindImportComponents)
	router.Get("/api/v1/import/artifacts", FindImportArtifacts)
	router.Get("/api/v1/import/requirements", FindImportRequirements)
	router.Get("/api/v1/import/testcases", FindImportTestcases)
	router.Get("/api/v1/import/testprocedures", FindImportTestprocedures)
	router.Get("/api/v1/import/testresults", FindImportTestresults)
	router.Get("/api/v1/import/hazards", FindImportHazards)
	router.Get("/api/v1/import/normatives", FindImportNormatives)
	router.Get("/api/v1/import/code", FindImportCode)
	router.Get("/api/v1/import/head", FindImportHead)
	router.Put("/api/v1/import/projects", WriteImportProjects)
	router.Put("/api/v1/import/systems", WriteImportSystems)
	router.Put("/api/v1/import/baselines", WriteImportBaselines)
	router.Put("/api/v1/import/components", WriteImportComponents)
	router.Put("/api/v1/import/artifacts", WriteImportArtifacts)
	router.Put("/api/v1/import/requirements", WriteImportRequirements)
	router.Put("/api/v1/import/testcases", WriteImportTestcases)
	router.Put("/api/v1/import/testprocedures", WriteImportTestprocedures)
	router.Put("/api/v1/import/testresults", WriteImportTestresults)
	router.Put("/api/v1/import/hazards", WriteImportHazards)
	router.Put("/api/v1/import/normatives", WriteImportNormatives)
	router.Put("/api/v1/import/code", WriteImportCode)
	router.Put("/api/v1/import/head", WriteImportHead)
	router.Put("/api/v1/import/baselines/filters", WriteImportBaselineFilters)
	router.Put("/api/v1/import/requirements/unit", WriteImportRequirementUnits)
	router.Put("/api/v1/import/code/coverage", WriteImportCodeCoverage)
	router.Put("/api/v1/import/links/project-project", WriteImportLinksProjectProject)
	router.Put("/api/v1/import/links/system-project", WriteImportLinksSystemProject)
	router.Put("/api/v1/import/links/baseline-project", WriteImportLinksBaselineProject)
	router.Put("/api/v1/import/links/baseline-baseline", WriteImportLinksBaselineBaseline)
	router.Put("/api/v1/import/links/component-component", WriteImportLinksComponentComponent)
	router.Put("/api/v1/import/links/component-requirement", WriteImportLinksComponentRequirement)
	router.Put("/api/v1/import/links/artifact-baseline", WriteImportLinksArtifactBaseline)
	router.Put("/api/v1/import/links/artifact-system", WriteImportLinksArtifactSystem)
	router.Put("/api/v1/import/links/requirement-requirement", WriteImportLinksRequirementRequirement)
	router.Put("/api/v1/import/links/requirement-testcase", WriteImportLinksRequirementTestcase)
	router.Put("/api/v1/import/links/testprocedure-testcase", WriteImportLinksTestprocedureTestcase)
	router.Put("/api/v1/import/links/testcase-testresult", WriteImportLinksTestcaseTestresult)
	router.Put("/api/v1/import/links/requirement-code", WriteImportLinksRequirementCode)
	router.Put("/api/v1/import/links/objectcode-sourcecode", WriteImportLinksObjectCodeSourceCode)
	router.Put("/api/v1/import/links/hazard-hazard", WriteImportLinksHazardHazard)
	router.Put("/api/v1/import/links/hazard-requirement", WriteImportLinksHazardRequirement)
	router.Put("/api/v1/import/links/normative-requirement", WriteImportLinksNormativeRequirement)
	router.Delete("/api/v1/import/projects", DeleteImportProjects)
	router.Delete("/api/v1/import/systems", DeleteImportSystems)
	router.Delete("/api/v1/import/baselines", DeleteImportBaselines)
	router.Delete("/api/v1/import/components", DeleteImportComponents)
	router.Delete("/api/v1/import/artifacts", DeleteImportArtifacts)
	router.Delete("/api/v1/import/requirements", DeleteImportRequirements)
	router.Delete("/api/v1/import/testcases", DeleteImportTestcases)
	router.Delete("/api/v1/import/testprocedures", DeleteImportTestprocedures)
	router.Delete("/api/v1/import/testresults", DeleteImportTestresults)
	router.Delete("/api/v1/import/hazards", DeleteImportHazards)
	router.Delete("/api/v1/import/normatives", DeleteImportNormatives)
	router.Delete("/api/v1/import/code", DeleteImportCode)
	router.Delete("/api/v1/import/head", DeleteImportHead)
}

// importStore is the storage the reporter answers from, where it can be
// written; nil where it answers from memory or a file.
//
//	Set while the data is prepared and read only after, as model.Data is -
//	see RefuseWhileDataIsPending.
var importStore model.Import

// importing lets one call of an import at a time write: a sqlite row gets
// the id after the highest, and two writes at once would take the same.
var importing sync.Mutex

// SetImportStore names the storage the routes of an import write into.
func SetImportStore(store model.Import) {

	importStore = store
}

// unwritable is what a client is told when the storage cannot be written.
//
//	Fixed, as sourceGone's is: what gel said goes to the log, since it can
//	carry the host, the branch and the user.
const unwritable = "the storage cannot be written"

// refusal is information an import cannot take: answered 422, with the
// reason, and not written.
type refusal struct{ reason string }

func (r *refusal) Error() string { return r.reason }

// withStore answers what do makes of the storage: json, or the bytes do
// made already.
func withStore(c *fiber.Ctx, route string, do func(model.Import) (any, error)) error {

	if importStore == nil {
		return c.Status(503).SendString(unwritable + ": the reporter keeps its data in memory or in a file")
	}
	importing.Lock()
	answer, err := inOneTransaction(importStore, do)
	importing.Unlock()
	var refused *refusal
	if errors.As(err, &refused) {
		return c.Status(422).SendString(refused.reason)
	}
	if err != nil {
		model.GetLogger().Error("/api/v1"+route+": cannot write the storage",
			"request", c.Method()+" "+c.OriginalURL(), "error", err.Error())
		return c.Status(503).SendString(unwritable)
	}
	if raw, ok := answer.([]byte); ok {
		c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		return c.Send(raw)
	}
	return c.JSON(answer)
}

// transactional is a storage that writes what one call does in one
// transaction: sqlstore's Store.
type transactional interface {
	InOneTransaction(write func(model.Import) error) error
}

// inOneTransaction is what do makes of the storage, written in one
// transaction where the storage has them and kept not at all where do fails;
// gel's Storage writes each call as it comes.
func inOneTransaction(store model.Import, do func(model.Import) (any, error)) (any, error) {

	inOne, ok := store.(transactional)
	if !ok {
		return do(store)
	}
	var answer any
	err := inOne.InOneTransaction(func(s model.Import) error {
		var err error
		answer, err = do(s)
		return err
	})
	return answer, err
}

// written writes the list of the body and answers it with the ids.
func written[T any](c *fiber.Ctx, route string, write func(model.Import, []*T) error) error {

	objects, err := model.UnmarshalStored[*T](c.Body())
	if err != nil {
		return c.Status(422).SendString("the body is no list of objects: " + err.Error())
	}
	return withStore(c, route, func(s model.Import) (any, error) {
		if err := write(s, objects); err != nil {
			return nil, err
		}
		return model.MarshalStored(objects)
	})
}

// eachOf writes a list by a call that writes one object.
func eachOf[T any](write func(model.Import, *T) error) func(model.Import, []*T) error {

	return func(s model.Import, objects []*T) error {
		for _, object := range objects {
			if err := write(s, object); err != nil {
				return err
			}
		}
		return nil
	}
}

// testsOf writes test cases or test procedures, each refused on the route
// of the other: the storage tells them apart by the level, as gel's
// WriteTestcase does.
func testsOf(kind model.LevelKind) func(model.Import, []*model.EdgedbTest) error {

	return func(s model.Import, tests []*model.EdgedbTest) error {
		for _, test := range tests {
			procedure := model.KindOfKey(test.Level) == model.LevelTestprocedure
			if procedure != (kind == model.LevelTestprocedure) {
				return &refusal{test.ObjectKey + " of level " + test.Level + " is not of this kind"}
			}
		}
		return eachOf(model.Import.WriteTestcase)(s, tests)
	}
}

// writeHead writes the columns of a head, which name their organization
// and project themselves - all the same ones.
func writeHead(s model.Import, columns []*model.EdgedbHeader) error {

	if len(columns) == 0 {
		return nil
	}
	organization, project := columns[0].Organization, columns[0].Project
	all := make([]model.EdgedbHeader, len(columns))
	for i, column := range columns {
		if column.Organization != organization || column.Project != project || project == "" {
			return &refusal{"the columns of a head name one organization and one project"}
		}
		all[i] = *column
	}
	return s.WriteHeader(organization, project, all)
}

// foundAll answers the objects of a kind the narrowing takes.
func foundAll[T any](c *fiber.Ctx, kind string, narrowing model.Narrowing) error {

	return withStore(c, "/import/"+kind, func(s model.Import) (any, error) {
		all := []T{}
		if err := s.Find(kind, narrowing, &all); err != nil {
			return nil, err
		}
		return model.MarshalStored(all)
	})
}

// projectsOf is every project the request names: first, as c.Query reads
// it, and the ones repeated after it.
func projectsOf(c *fiber.Ctx, first string) []string {

	if first == "" {
		return nil
	}
	projects := []string{first}
	for _, more := range c.Context().QueryArgs().PeekMulti("project")[1:] {
		projects = append(projects, string(more))
	}
	return projects
}

// linked writes the links of the body, of one kind, and answers how many.
//
//	An end without an id is refused before anything is written: it is a
//	link to nothing, and gel would write it as one.
func linked(c *fiber.Ctx, kind string) error {

	var links []model.Link
	if err := json.Unmarshal(c.Body(), &links); err != nil {
		return c.Status(422).SendString("the body is no list of links: " + err.Error())
	}
	for _, link := range links {
		if link.From.ID == (geltypes.UUID{}) || link.To.ID == (geltypes.UUID{}) {
			return c.Status(422).SendString("a link with an end of no id")
		}
	}
	insert := model.LinkKinds[kind]
	return withStore(c, "/import/links/"+kind, func(s model.Import) (any, error) {
		for _, link := range links {
			if err := insert(s, link); err != nil {
				return nil, err
			}
		}
		return model.ImportCount{Count: len(links)}, nil
	})
}

// unitsSet sets the unit of the requirements the body names by their ids,
// and answers how many got it: an id the storage holds no requirement of is
// refused, and the request keeps none of the units it set.
func unitsSet(c *fiber.Ctx) error {

	requirements, err := model.UnmarshalStored[*model.EdgedbRequirement](c.Body())
	if err != nil {
		return c.Status(422).SendString("the body is no list of objects: " + err.Error())
	}
	for _, requirement := range requirements {
		if requirement.ID == (geltypes.UUID{}) {
			return c.Status(422).SendString("a requirement of no id")
		}
	}
	return withStore(c, "/import/requirements/unit", func(s model.Import) (any, error) {
		if err := s.WriteRequirementUnits(requirements); err != nil {
			if errors.Is(err, model.ErrNoSuchRequirement) {
				return nil, &refusal{err.Error()}
			}
			return nil, err
		}
		return model.ImportCount{Count: len(requirements)}, nil
	})
}

// coverageSet sets the coverage of the pieces of code the body names by their
// ids, and answers how many got it: an id the storage holds no piece of code
// of is refused, and the request keeps none of the coverage it set.
func coverageSet(c *fiber.Ctx) error {

	pieces, err := model.UnmarshalStored[*model.EdgedbCode](c.Body())
	if err != nil {
		return c.Status(422).SendString("the body is no list of objects: " + err.Error())
	}
	for _, piece := range pieces {
		if piece.ID == (geltypes.UUID{}) {
			return c.Status(422).SendString("a piece of code of no id")
		}
	}
	return withStore(c, "/import/code/coverage", func(s model.Import) (any, error) {
		if err := s.WriteCodeCoverage(pieces); err != nil {
			if errors.Is(err, model.ErrNoSuchCode) {
				return nil, &refusal{err.Error()}
			}
			return nil, err
		}
		return model.ImportCount{Count: len(pieces)}, nil
	})
}

// filtersOf is the storage read as a source and written as the filter values
// of a baseline: gel's Storage or sqlstore's Store, as the extractor reads
// and writes them at the end of a run.
func filtersOf(s model.Import) (model.Source, model.FilterWriter, bool) {

	switch store := s.(type) {
	case *sqlstore.Store:
		return sqlstore.Source{Store: store, Name: "sqlite"}, store, true
	case *model.Storage:
		return model.NewBranch(store), store, true
	}
	return nil, nil, false
}

// counted is the answer of a delete.
func counted(n int, err error) (any, error) {

	return model.ImportCount{Count: n}, err
}
