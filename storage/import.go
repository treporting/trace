package storage

// Import is what an extractor writes the information it read into, the same
// way whichever mode keeps it: gel through Storage, sql through
// sqlstore.Store.
//
//	The methods the extractor called on Storage, as they were, so that a run
//	writes gel or a sqlite file by the same calls. One run is one repository
//	and reads what an earlier run wrote - the release a library is delivered
//	into, the requirements its ids name - so the finds belong here as much as
//	the writes.
//
//	Complete since 2026-12-11: what rest-api-trace.json's /import names
//	is here, every kind found and deleted, also where the extractor asks for
//	less - the reporter takes it over the REST API and hands it on.
//
//	A Write sets the id of the object it writes, and a Find that of the
//	object it found; an InsertLink takes the ids of both ends. What an id is,
//	is the store's: gel's uuid, or the table and the row of a database.
//
// @implements SR_19@1.1.1
type Import interface {
	FindProject(project *EdgedbProject) (bool, error)
	FindSystem(system *EdgedbSystem) (bool, error)
	FindBaseline(baseline *EdgedbBaseline) (bool, error)
	FindComponent(component *EdgedbComponent) (bool, error)
	FindRequirements(organization string, projects []string, release, key, level string) ([]EdgedbRequirement, error)
	CodeDigests(organization, project, release, library string) (map[string]string, error)
	TestDigests(organization, project, release, library string) (map[string]string, error)
	ReadHeader(organization, project string) ([]EdgedbHeader, error)

	//	every kind found by every key of rest-api-trace.json that it has
	Find(kind string, narrowing Narrowing, all any) error

	WriteProject(project *EdgedbProject) error
	WriteSystem(system *EdgedbSystem) error
	WriteBaseline(baseline *EdgedbBaseline) error
	WriteComponent(component *EdgedbComponent) error
	WriteArtifact(artifact *EdgedbArtifact) error
	WriteRequirement(requirement *EdgedbRequirement) error
	WriteTestcase(test *EdgedbTest) error
	WriteTestresult(result *EdgedbTestresult) error
	WriteHazardBatch(hazards []*EdgedbHazard) error
	WriteNormativeBatch(clauses []*EdgedbNormative) error
	WriteCodeBatch(pieces []*EdgedbCode) error
	WriteHeader(organization, project string, columns []EdgedbHeader) error

	//	WriteRequirementUnits sets the unit of requirements written already,
	//	each named by its id: the files of the code that implements it, known
	//	only once that code is linked. An id the storage holds no requirement
	//	of is ErrNoSuchRequirement.
	WriteRequirementUnits(requirements []*EdgedbRequirement) error
	//	WriteCodeCoverage sets the coverage of pieces of code written
	//	already, each named by its id: coverage, coverage_called,
	//	coverage_statements and coverage_statements_run, known only once the
	//	coverage report is read. An id the storage holds no piece of code of
	//	is ErrNoSuchCode.
	WriteCodeCoverage(pieces []*EdgedbCode) error

	InsertLinkProjectProject(rproject, subsystem EdgedbProject) error
	InsertLinkSystemProject(system EdgedbSystem, project EdgedbProject) error
	InsertLinkBaselineProject(baseline EdgedbBaseline, project EdgedbProject) error
	InsertLinkBaselineBaseline(release, library EdgedbBaseline) error
	InsertLinkComponentComponent(component, unit EdgedbComponent) error
	InsertLinkComponentRequirement(component EdgedbComponent, requirement EdgedbRequirement) error
	InsertLinkArtifactBaseline(artifact EdgedbArtifact, baseline EdgedbBaseline) error
	InsertLinkArtifactSystem(artifact EdgedbArtifact, system EdgedbSystem) error
	InsertLinkRequirement(parent, child EdgedbRequirement) error
	InsertLinkRequirementTestcase(requirement EdgedbRequirement, test EdgedbTest) error
	InsertLinkTestprocedureTestcase(procedure, testcase EdgedbTest) error
	InsertLinkTestcaseTestresult(test EdgedbTest, result EdgedbTestresult) error
	InsertLinkRequirementCode(requirement EdgedbRequirement, code EdgedbCode) error
	InsertLinkObjectCodeSourceCode(object, source EdgedbCode) error
	InsertLinkHazardHazard(hazard, measure EdgedbHazard) error
	InsertLinkHazardRequirement(measure EdgedbHazard, requirement EdgedbRequirement) error
	InsertLinkNormativeRequirement(clause EdgedbNormative, requirement EdgedbRequirement) error

	DeleteRequirement(level string) (int, error)
	DeleteTestcase(level string) (int, error)
	DeleteTestprocedure(level string) (int, error)
	DeleteTestresult(level string) (int, error)
	DeleteHazard(level string) (int, error)
	DeleteNormative() (int, error)
	DeleteCode() (int, error)
	DeleteComponent() (int, error)
	DeleteArtifact() (int, error)
	DeleteBaseline() (int, error)
	DeleteSystem() (int, error)
	DeleteProject() (int, error)
	DeleteHeader() (int, error)

	//	DeleteRelease removes one release of an rproject: the release, the
	//	libraries it delivers and what they hold - every object of the
	//	release in the rproject and its subsystems, and their artifacts. A
	//	library another release delivers too stays, with what it holds, and
	//	so does every other release and project, the systems and the heads.
	//	A release the store does not hold removes nothing.
	DeleteRelease(organization, rproject, release string) (int, error)

	//	DeleteLibrary removes one library of a subsystem, named by the
	//	subsystem and the library: the library and what it holds - every
	//	object of the library and its artifacts - with their links. The
	//	releases it is delivered into stay, and so do every other library,
	//	every other project, the systems, the heads and the components,
	//	which stand on a release. A library the store does not hold removes
	//	nothing.
	DeleteLibrary(organization, lproject, library string) (int, error)
}

var _ Import = (*Storage)(nil)
