package rest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/geldata/gel-go/geltypes"

	"github.com/treporting/trace/storage"
)

// Reporter is a running reporter-trace an extractor hands what it read to
// over the REST API, instead of a storage: the reporter keeps it in the
// storage it answers from.
//
//	The same calls as gel and sqlite, storages.Import, so an extractor
//	writes the same way into each. Each call is one request under /import,
//	as rest-api-trace.json names them, and what goes over it is a list
//	of one kind of object - the storages here are
//	split the same way. A write answers the list with
//	the id each object got, and the next call names that id: the ids are the
//	storage's, the reporter's, never this side's.
//
// @implements SR_19@1.1.1
type Reporter struct {
	base   string
	client *http.Client
}

var _ storage.Import = (*Reporter)(nil)

// NewReporter is the reporter at base, e.g. http://localhost:8086 - the
// address its viewer calls, without /api/v1.
func NewReporter(base string) *Reporter {

	return &Reporter{base: strings.TrimSuffix(base, "/") + "/api/v1/import",
		client: &http.Client{Timeout: 10 * time.Minute}}
}

// send is one request, and the answer to it where the status is 200.
func (r *Reporter) send(method, path string, query url.Values, body []byte) ([]byte, error) {

	target := r.base + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	request, err := http.NewRequest(method, target, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := r.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	answer, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s %s: %d %s", method, target, response.StatusCode, strings.TrimSpace(string(answer)))
	}
	return answer, nil
}

// write sends objects of one type and sets the id each got.
func write[T any](r *Reporter, path string, query url.Values, objects []*T, id func(*T) *geltypes.UUID) error {

	body, err := storage.MarshalStored(objects)
	if err != nil {
		return err
	}
	answer, err := r.send(http.MethodPut, path, query, body)
	if err != nil {
		return err
	}
	written, err := storage.UnmarshalStored[T](answer)
	if err != nil {
		return fmt.Errorf("PUT %s: %w", path, err)
	}
	if len(written) != len(objects) {
		return fmt.Errorf("PUT %s: %d sent, %d written", path, len(objects), len(written))
	}
	for i := range objects {
		*id(objects[i]) = *id(&written[i])
	}
	return nil
}

// find is what the reporter's storage holds of one type for a query.
func find[T any](r *Reporter, path string, query url.Values) ([]T, error) {

	answer, err := r.send(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, err
	}
	return storage.UnmarshalStored[T](answer)
}

// findOne hands the one object found to take, and says whether there is one.
//
//	take sets what gel's find sets, the id and no more - a baseline its span
//	too - so the caller's object is left as it would be by gel or sqlite.
func findOne[T any](r *Reporter, path string, query url.Values, take func(T)) (bool, error) {

	all, err := find[T](r, path, query)
	switch {
	case err != nil:
		return false, err
	case len(all) == 0:
		return false, nil
	case len(all) > 1:
		return false, fmt.Errorf("GET %s: %d of it", path, len(all))
	}
	take(all[0])
	return true, nil
}

func (r *Reporter) link(kind string, from, to geltypes.UUID) error {

	return r.Links(kind, []storage.Link{{From: storage.End{ID: from}, To: storage.End{ID: to}}})
}

// The objects and the links one request of a batch carries at most: the
// reporter takes a body of 4 MB, and a generated object is well under 4 kB.
const (
	objectsPerRequest = 500
	linksPerRequest   = 10000
)

// inBatches writes objects of one type in requests of objectsPerRequest
// each, and sets the id each got.
func inBatches[T any](r *Reporter, path string, objects []*T, id func(*T) *geltypes.UUID) error {

	for start := 0; start < len(objects); start += objectsPerRequest {
		end := min(start+objectsPerRequest, len(objects))
		if err := write(r, path, nil, objects[start:end], id); err != nil {
			return err
		}
	}
	return nil
}

// Links writes links of one kind, as rest-api-trace.json names it, in
// requests of linksPerRequest each.
func (r *Reporter) Links(kind string, links []storage.Link) error {

	for start := 0; start < len(links); start += linksPerRequest {
		body, err := json.Marshal(links[start:min(start+linksPerRequest, len(links))])
		if err != nil {
			return err
		}
		if _, err := r.send(http.MethodPut, "/links/"+kind, nil, body); err != nil {
			return err
		}
	}
	return nil
}

func (r *Reporter) remove(path, level string) (int, error) {

	query := url.Values{}
	if level != "" {
		query.Set("level", level)
	}
	answer, err := r.send(http.MethodDelete, path, query, nil)
	if err != nil {
		return 0, err
	}
	var deleted storage.ImportCount
	if err := json.Unmarshal(answer, &deleted); err != nil {
		return 0, fmt.Errorf("DELETE %s: %w", path, err)
	}
	return deleted.Count, nil
}

// digests is the digest of each object of a kind in one release and
// library, by its key. library is named even where it is empty: then it is
// the objects of no library, and not those of every one.
func digests[T any](r *Reporter, path, organization, project, release, library string,
	digest func(T) (string, string)) (map[string]string, error) {

	all, err := find[T](r, path, url.Values{"organization": {organization}, "project": {project},
		"release": {release}, "library": {library}})
	if err != nil {
		return nil, err
	}
	digests := map[string]string{}
	for _, object := range all {
		key, value := digest(object)
		digests[key] = value
	}
	return digests, nil
}

//
// finds
//

func (r *Reporter) FindProject(project *storage.EdgedbProject) (bool, error) {

	return findOne(r, "/projects", url.Values{"organization": {project.Organization}, "name": {project.Name}},
		func(found storage.EdgedbProject) { project.ID = found.ID })
}

func (r *Reporter) FindSystem(system *storage.EdgedbSystem) (bool, error) {

	return findOne(r, "/systems", url.Values{"organization": {system.Organization}, "name": {system.Name}},
		func(found storage.EdgedbSystem) { system.ID = found.ID })
}

// FindBaseline sets the id and the span of a release or library the reporter
// keeps, and of a library the releases it is delivered into, as its childOf
// carries them.
//
// @implements SR_56@1.1.1
func (r *Reporter) FindBaseline(baseline *storage.EdgedbBaseline) (bool, error) {

	return findOne(r, "/baselines", url.Values{"organization": {baseline.Organization}, "project": {baseline.Project},
		"name": {baseline.Name}},
		func(found storage.EdgedbBaseline) {
			baseline.ID, baseline.StartAt, baseline.EndAt = found.ID, found.StartAt, found.EndAt
			baseline.ChildOf = found.ChildOf
		})
}

func (r *Reporter) FindComponent(component *storage.EdgedbComponent) (bool, error) {

	return findOne(r, "/components", url.Values{"organization": {component.Organization},
		"project": {component.Project}, "release": {component.Release}, "name": {component.Name}},
		func(found storage.EdgedbComponent) { component.ID = found.ID })
}

func (r *Reporter) FindRequirements(organization string, projects []string, release, key, level string) (
	[]storage.EdgedbRequirement, error) {

	return find[storage.EdgedbRequirement](r, "/requirements", url.Values{"organization": {organization},
		"project": projects, "release": {release}, "key": {key}, "level": {level}})
}

func (r *Reporter) CodeDigests(organization, project, release, library string) (map[string]string, error) {

	return digests(r, "/code", organization, project, release, library,
		func(code storage.EdgedbCode) (string, string) { return storage.CodeIdentity(code), code.Digest })
}

func (r *Reporter) TestDigests(organization, project, release, library string) (map[string]string, error) {

	return digests(r, "/testprocedures", organization, project, release, library,
		func(test storage.EdgedbTest) (string, string) { return test.ObjectKey, test.Digest })
}

// Find reads the objects of a kind the narrowing takes into all, a pointer
// to a slice of the kind's type.
func (r *Reporter) Find(kind string, narrowing storage.Narrowing, all any) error {

	query := url.Values{}
	for key, value := range map[string]string{"organization": narrowing.Organization, "release": narrowing.Release,
		"key": narrowing.Key, "level": narrowing.Level, "name": narrowing.Name} {
		if value != "" {
			query.Set(key, value)
		}
	}
	if len(narrowing.Projects) > 0 {
		query["project"] = narrowing.Projects
	}
	if narrowing.Library != nil {
		query.Set("library", *narrowing.Library)
	}
	answer, err := r.send(http.MethodGet, "/"+kind, query, nil)
	if err != nil {
		return err
	}
	if err := storage.UnmarshalStoredInto(answer, all); err != nil {
		return fmt.Errorf("GET /%s: %w", kind, err)
	}
	return nil
}

func (r *Reporter) ReadHeader(organization, project string) ([]storage.EdgedbHeader, error) {

	return find[storage.EdgedbHeader](r, "/head", url.Values{"organization": {organization}, "project": {project}})
}

//
// writes
//

func (r *Reporter) WriteProject(project *storage.EdgedbProject) error {
	return write(r, "/projects", nil, []*storage.EdgedbProject{project},
		func(o *storage.EdgedbProject) *geltypes.UUID { return &o.ID })
}

func (r *Reporter) WriteSystem(system *storage.EdgedbSystem) error {
	return write(r, "/systems", nil, []*storage.EdgedbSystem{system},
		func(o *storage.EdgedbSystem) *geltypes.UUID { return &o.ID })
}

func (r *Reporter) WriteBaseline(baseline *storage.EdgedbBaseline) error {
	return write(r, "/baselines", nil, []*storage.EdgedbBaseline{baseline},
		func(o *storage.EdgedbBaseline) *geltypes.UUID { return &o.ID })
}

func (r *Reporter) WriteComponent(component *storage.EdgedbComponent) error {
	return write(r, "/components", nil, []*storage.EdgedbComponent{component},
		func(o *storage.EdgedbComponent) *geltypes.UUID { return &o.ID })
}

func (r *Reporter) WriteArtifact(artifact *storage.EdgedbArtifact) error {
	return write(r, "/artifacts", nil, []*storage.EdgedbArtifact{artifact},
		func(o *storage.EdgedbArtifact) *geltypes.UUID { return &o.ID })
}

func (r *Reporter) WriteRequirement(requirement *storage.EdgedbRequirement) error {
	return write(r, "/requirements", nil, []*storage.EdgedbRequirement{requirement},
		func(o *storage.EdgedbRequirement) *geltypes.UUID { return &o.ID })
}

// WriteTestcase writes a test case or a test procedure, each to its kind:
// the level says which, as it says it to gel.
func (r *Reporter) WriteTestcase(test *storage.EdgedbTest) error {

	path := "/testcases"
	if storage.KindOfKey(test.Level) == storage.LevelTestprocedure {
		path = "/testprocedures"
	}
	return write(r, path, nil, []*storage.EdgedbTest{test},
		func(o *storage.EdgedbTest) *geltypes.UUID { return &o.ID })
}

func (r *Reporter) WriteTestresult(result *storage.EdgedbTestresult) error {
	return write(r, "/testresults", nil, []*storage.EdgedbTestresult{result},
		func(o *storage.EdgedbTestresult) *geltypes.UUID { return &o.ID })
}

func (r *Reporter) WriteHazardBatch(hazards []*storage.EdgedbHazard) error {
	return inBatches(r, "/hazards", hazards,
		func(o *storage.EdgedbHazard) *geltypes.UUID { return &o.ID })
}

func (r *Reporter) WriteNormativeBatch(clauses []*storage.EdgedbNormative) error {
	return inBatches(r, "/normatives", clauses,
		func(o *storage.EdgedbNormative) *geltypes.UUID { return &o.ID })
}

func (r *Reporter) WriteCodeBatch(pieces []*storage.EdgedbCode) error {
	return inBatches(r, "/code", pieces,
		func(o *storage.EdgedbCode) *geltypes.UUID { return &o.ID })
}

//	The batches gel's Storage writes as well, beside the one object of
//	storage.Import: a data set of thousands of objects goes in hundreds of
//	requests, and not one each.

func (r *Reporter) WriteRequirementBatch(requirements []*storage.EdgedbRequirement) error {
	return inBatches(r, "/requirements", requirements,
		func(o *storage.EdgedbRequirement) *geltypes.UUID { return &o.ID })
}

// WriteTestcaseBatch writes test cases and test procedures, each to its
// kind, as WriteTestcase does.
func (r *Reporter) WriteTestcaseBatch(tests []*storage.EdgedbTest) error {

	var cases, procedures []*storage.EdgedbTest
	for _, test := range tests {
		if storage.KindOfKey(test.Level) == storage.LevelTestprocedure {
			procedures = append(procedures, test)
		} else {
			cases = append(cases, test)
		}
	}
	id := func(o *storage.EdgedbTest) *geltypes.UUID { return &o.ID }
	if err := inBatches(r, "/testcases", cases, id); err != nil {
		return err
	}
	return inBatches(r, "/testprocedures", procedures, id)
}

func (r *Reporter) WriteTestresultBatch(results []*storage.EdgedbTestresult) error {
	return inBatches(r, "/testresults", results,
		func(o *storage.EdgedbTestresult) *geltypes.UUID { return &o.ID })
}

func (r *Reporter) WriteComponentBatch(components []*storage.EdgedbComponent) error {
	return inBatches(r, "/components", components,
		func(o *storage.EdgedbComponent) *geltypes.UUID { return &o.ID })
}

func (r *Reporter) WriteArtifactBatch(artifacts []*storage.EdgedbArtifact) error {
	return inBatches(r, "/artifacts", artifacts,
		func(o *storage.EdgedbArtifact) *geltypes.UUID { return &o.ID })
}

// WriteHeader writes the columns of a head, each naming its organization
// and project.
func (r *Reporter) WriteHeader(organization, project string, columns []storage.EdgedbHeader) error {

	all := make([]*storage.EdgedbHeader, len(columns))
	for i := range columns {
		column := columns[i]
		column.Organization, column.Project = organization, project
		all[i] = &column
	}
	return write(r, "/head", nil, all, func(o *storage.EdgedbHeader) *geltypes.UUID { return &o.ID })
}

//
// links
//

func (r *Reporter) InsertLinkProjectProject(rproject, subsystem storage.EdgedbProject) error {
	return r.link("project-project", rproject.ID, subsystem.ID)
}

func (r *Reporter) InsertLinkSystemProject(system storage.EdgedbSystem, project storage.EdgedbProject) error {
	return r.link("system-project", system.ID, project.ID)
}

func (r *Reporter) InsertLinkBaselineProject(baseline storage.EdgedbBaseline, project storage.EdgedbProject) error {
	return r.link("baseline-project", baseline.ID, project.ID)
}

func (r *Reporter) InsertLinkBaselineBaseline(release, library storage.EdgedbBaseline) error {
	return r.link("baseline-baseline", release.ID, library.ID)
}

func (r *Reporter) InsertLinkComponentComponent(component, unit storage.EdgedbComponent) error {
	return r.link("component-component", component.ID, unit.ID)
}

func (r *Reporter) InsertLinkComponentRequirement(component storage.EdgedbComponent, requirement storage.EdgedbRequirement) error {
	return r.link("component-requirement", component.ID, requirement.ID)
}

func (r *Reporter) InsertLinkArtifactBaseline(artifact storage.EdgedbArtifact, baseline storage.EdgedbBaseline) error {
	return r.link("artifact-baseline", artifact.ID, baseline.ID)
}

func (r *Reporter) InsertLinkArtifactSystem(artifact storage.EdgedbArtifact, system storage.EdgedbSystem) error {
	return r.link("artifact-system", artifact.ID, system.ID)
}

func (r *Reporter) InsertLinkRequirement(parent, child storage.EdgedbRequirement) error {
	return r.link("requirement-requirement", parent.ID, child.ID)
}

func (r *Reporter) InsertLinkRequirementTestcase(requirement storage.EdgedbRequirement, test storage.EdgedbTest) error {
	return r.link("requirement-testcase", requirement.ID, test.ID)
}

func (r *Reporter) InsertLinkTestprocedureTestcase(procedure, testcase storage.EdgedbTest) error {
	return r.link("testprocedure-testcase", procedure.ID, testcase.ID)
}

func (r *Reporter) InsertLinkTestcaseTestresult(test storage.EdgedbTest, result storage.EdgedbTestresult) error {
	return r.link("testcase-testresult", test.ID, result.ID)
}

func (r *Reporter) InsertLinkRequirementCode(requirement storage.EdgedbRequirement, code storage.EdgedbCode) error {
	return r.link("requirement-code", requirement.ID, code.ID)
}

func (r *Reporter) InsertLinkObjectCodeSourceCode(object, source storage.EdgedbCode) error {
	return r.link("objectcode-sourcecode", object.ID, source.ID)
}

func (r *Reporter) InsertLinkHazardHazard(hazard, measure storage.EdgedbHazard) error {
	return r.link("hazard-hazard", hazard.ID, measure.ID)
}

func (r *Reporter) InsertLinkHazardRequirement(measure storage.EdgedbHazard, requirement storage.EdgedbRequirement) error {
	return r.link("hazard-requirement", measure.ID, requirement.ID)
}

func (r *Reporter) InsertLinkNormativeRequirement(clause storage.EdgedbNormative, requirement storage.EdgedbRequirement) error {
	return r.link("normative-requirement", clause.ID, requirement.ID)
}

//
// deletes
//

func (r *Reporter) DeleteRequirement(level string) (int, error) {
	return r.remove("/requirements", level)
}
func (r *Reporter) DeleteTestcase(level string) (int, error) { return r.remove("/testcases", level) }
func (r *Reporter) DeleteTestprocedure(level string) (int, error) {
	return r.remove("/testprocedures", level)
}
func (r *Reporter) DeleteHazard(level string) (int, error) { return r.remove("/hazards", level) }
func (r *Reporter) DeleteTestresult(level string) (int, error) {
	return r.remove("/testresults", level)
}
func (r *Reporter) DeleteNormative() (int, error) { return r.remove("/normatives", "") }
func (r *Reporter) DeleteCode() (int, error)      { return r.remove("/code", "") }
func (r *Reporter) DeleteComponent() (int, error) { return r.remove("/components", "") }
func (r *Reporter) DeleteArtifact() (int, error)  { return r.remove("/artifacts", "") }
func (r *Reporter) DeleteBaseline() (int, error)  { return r.remove("/baselines", "") }
func (r *Reporter) DeleteSystem() (int, error)    { return r.remove("/systems", "") }
func (r *Reporter) DeleteProject() (int, error)   { return r.remove("/projects", "") }
func (r *Reporter) DeleteHeader() (int, error)    { return r.remove("/head", "") }

// WriteReleaseFilters has the reporter work out the filter values of the
// baselines of a release out of its storage and write them, and answers how
// many baselines got them.
//
//	The reporter works them out and not this side: it would have to read
//	every object of the release back over the API.
//
// @implements SR_45@1.1.1
func (r *Reporter) WriteReleaseFilters(organization, rproject, release string) (int, error) {

	query := url.Values{"organization": {organization}, "project": {rproject}, "release": {release}}
	answer, err := r.send(http.MethodPut, "/baselines/filters", query, nil)
	if err != nil {
		return 0, err
	}
	var written storage.ImportCount
	if err := json.Unmarshal(answer, &written); err != nil {
		return 0, fmt.Errorf("PUT /baselines/filters: %w", err)
	}
	return written.Count, nil
}

// WriteRequirementUnits sets the unit of requirements written already, each
// named by its id, in requests of objectsPerRequest each: of each
// requirement only its id and its unit go over the API.
func (r *Reporter) WriteRequirementUnits(requirements []*storage.EdgedbRequirement) error {

	for start := 0; start < len(requirements); start += objectsPerRequest {
		some := requirements[start:min(start+objectsPerRequest, len(requirements))]
		units := make([]map[string]any, 0, len(some))
		for _, requirement := range some {
			units = append(units, map[string]any{"id": requirement.ID, "unit": requirement.Unit})
		}
		body, err := json.Marshal(units)
		if err != nil {
			return err
		}
		answer, err := r.send(http.MethodPut, "/requirements/unit", nil, body)
		if err != nil {
			return err
		}
		var written storage.ImportCount
		if err := json.Unmarshal(answer, &written); err != nil {
			return fmt.Errorf("PUT /requirements/unit: %w", err)
		}
		if written.Count != len(some) {
			return fmt.Errorf("PUT /requirements/unit: %d units set, want %d", written.Count, len(some))
		}
	}
	return nil
}

// WriteCodeCoverage sets the coverage of pieces of code written already, each
// named by its id, in requests of objectsPerRequest each: of each piece only
// its id and its coverage go over the API.
func (r *Reporter) WriteCodeCoverage(pieces []*storage.EdgedbCode) error {

	for start := 0; start < len(pieces); start += objectsPerRequest {
		some := pieces[start:min(start+objectsPerRequest, len(pieces))]
		coverages := make([]map[string]any, 0, len(some))
		for _, piece := range some {
			coverages = append(coverages, map[string]any{"id": piece.ID, "coverage": piece.Coverage,
				"coverage_called": piece.CoverageCalled, "coverage_statements": piece.CoverageStatements,
				"coverage_statements_run": piece.CoverageStatementsRun})
		}
		body, err := json.Marshal(coverages)
		if err != nil {
			return err
		}
		answer, err := r.send(http.MethodPut, "/code/coverage", nil, body)
		if err != nil {
			return err
		}
		var written storage.ImportCount
		if err := json.Unmarshal(answer, &written); err != nil {
			return fmt.Errorf("PUT /code/coverage: %w", err)
		}
		if written.Count != len(some) {
			return fmt.Errorf("PUT /code/coverage: %d coverages set, want %d", written.Count, len(some))
		}
	}
	return nil
}

// ErrNoReleaseRemoval is the answer of a running reporter to the removal of
// a release: rest-api-trace.json names no operation for it.
var ErrNoReleaseRemoval = fmt.Errorf("the REST API of the reporter removes no release: " +
	"name a storage of gel or sqlite in the configuration to remove one")

// DeleteRelease removes nothing and says so - see ErrNoReleaseRemoval.
func (r *Reporter) DeleteRelease(organization, rproject, release string) (int, error) {
	return 0, ErrNoReleaseRemoval
}

// ErrNoLibraryRemoval is the answer of a running reporter to the removal of
// a library: rest-api-trace.json names no operation for it.
var ErrNoLibraryRemoval = fmt.Errorf("the REST API of the reporter removes no library: " +
	"name a storage of gel or sqlite in the configuration to remove one")

// DeleteLibrary removes nothing and says so - see ErrNoLibraryRemoval.
func (r *Reporter) DeleteLibrary(organization, lproject, library string) (int, error) {
	return 0, ErrNoLibraryRemoval
}
