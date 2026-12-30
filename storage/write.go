package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/geldata/gel-go/geltypes"
)

func (s *Storage) DeleteComponent() (int, error) {

	command := "delete Component"
	var edgedbResult []EdgedbResult
	err := s.client.Query(s.ctx, command, &edgedbResult)
	return len(edgedbResult), err
}

// DeleteHazard deletes the hazards and the measures of a level, or of every
// one where level is empty.
func (s *Storage) DeleteHazard(level string) (int, error) {

	return s.deleteOfLevel("Hazard", level)
}

// deleteOfLevel deletes the objects of a type of a level, or every one where
// level is empty - level matched as a part of it, as it always was.
func (s *Storage) deleteOfLevel(typ, level string) (int, error) {

	command := "delete " + typ + ";"
	if level != "" {
		command = "delete " + typ + " filter " + typ + ".level like '%" + level + "%';"
	}
	var edgedbResult []EdgedbResult
	err := s.client.Query(s.ctx, command, &edgedbResult)
	return len(edgedbResult), err
}
func (s *Storage) DeleteCode() (int, error) {

	command := "delete Code"
	var edgedbResult []EdgedbResult
	err := s.client.Query(s.ctx, command, &edgedbResult)
	return len(edgedbResult), err
}
func (s *Storage) DeleteNormative() (int, error) {

	command := "delete Normative"
	var edgedbResult []EdgedbResult
	err := s.client.Query(s.ctx, command, &edgedbResult)
	return len(edgedbResult), err
}
func (s *Storage) DeleteProject() (int, error) {

	command := "delete Project"
	var edgedbResult []EdgedbResult
	err := s.client.Query(s.ctx, command, &edgedbResult)
	return len(edgedbResult), err
}
func (s *Storage) DeleteHeader() (int, error) {

	command := "delete Header"
	var edgedbResult []EdgedbResult
	err := s.client.Query(s.ctx, command, &edgedbResult)
	return len(edgedbResult), err
}
func (s *Storage) DeleteSystem() (int, error) {

	//	System, not Storage
	//
	//	The type was renamed in default.gel and in model.go and these four
	//	queries kept the old name. They are strings, so nothing said so until
	//	the first run against a server answered "object type or alias
	//	'default::Storage' does not exist" - on 2026-10-12.
	command := "delete System"
	var edgedbResult []EdgedbResult
	err := s.client.Query(s.ctx, command, &edgedbResult)
	return len(edgedbResult), err
}
func (s *Storage) DeleteBaseline() (int, error) {

	command := "delete Baseline;"
	var edgedbResult []EdgedbResult
	err := s.client.Query(s.ctx, command, &edgedbResult)
	return len(edgedbResult), err
}
func (s *Storage) DeleteArtifact() (int, error) {

	command := "delete Artifact"
	var edgedbResult []EdgedbResult
	err := s.client.Query(s.ctx, command, &edgedbResult)
	return len(edgedbResult), err
}
func (s *Storage) DeleteRequirement(level string) (int, error) {

	var command string
	if level == "" {
		command = "delete Requirement;"
	} else {
		command = "delete Requirement filter Requirement.level like '%" + level + "%';"
	}
	var edgedbResult []EdgedbResult
	err := s.client.Query(s.ctx, command, &edgedbResult)
	return len(edgedbResult), err
}

// DeleteTestcase deletes the test cases of a level, or of every one where
// level is empty - the test procedures not, since 2026-12-11: those are
// DeleteTestprocedure's, as the REST API has a kind of each.
func (s *Storage) DeleteTestcase(level string) (int, error) {

	return s.deleteOfLevel("Testcase", level)
}

// DeleteTestprocedure deletes the test procedures of a level, or of every
// one where level is empty.
func (s *Storage) DeleteTestprocedure(level string) (int, error) {

	return s.deleteOfLevel("Testprocedure", level)
}
func (s *Storage) DeleteTestresult(level string) (int, error) {

	var command string
	if level == "" {
		command = "delete Testresult;"
	} else {
		command = "delete Testresult filter Testresult.level like '%" + level + "%';"
	}
	var edgedbResult []EdgedbResult
	err := s.client.Query(s.ctx, command, &edgedbResult)
	return len(edgedbResult), err
}
func (s *Storage) WriteRequirement(req *EdgedbRequirement) (err error) {

	var edgedbResult EdgedbResult

	//	every property in the schema is required, so all of them are set here -
	//	one missing is not an empty value, it is a failed insert.
	//	schema_test.go holds this against default.gel.
	//
	//	category was set to the empty string rather than to req.Category, from
	//	before the property existed on the struct.
	if err = s.client.QuerySingle(s.ctx, insertRequirement, &edgedbResult,
		insertRequirementArgs(*req)...); err != nil {
		GetLogger().Error("insert of a requirement refused", "statement", insertRequirement, "error", err)
		return err
	}

	req.ID = edgedbResult.ID
	return nil
}

// ErrNoSuchRequirement is the answer of WriteRequirementUnits to an id the
// storage holds no requirement of.
var ErrNoSuchRequirement = errors.New("the storage holds no requirement of the id")

// WriteRequirementUnits sets the unit of requirements written already, each
// named by its id.
func (s *Storage) WriteRequirementUnits(requirements []*EdgedbRequirement) error {

	for _, requirement := range requirements {
		var updated []EdgedbResult
		if err := s.client.Query(s.ctx, updateRequirementUnit, &updated, requirement.ID, requirement.Unit); err != nil {
			return fmt.Errorf("unit of %s: %w", requirement.ObjectKey, err)
		}
		if len(updated) != 1 {
			return fmt.Errorf("unit of %s %v: %w", requirement.ObjectKey, requirement.ID, ErrNoSuchRequirement)
		}
	}
	return nil
}

const updateRequirementUnit = "update Requirement filter .id = <uuid>$0 set { unit := <str>$1 }"

// ErrNoSuchCode is the answer of WriteCodeCoverage to an id the storage holds
// no piece of code of.
var ErrNoSuchCode = errors.New("the storage holds no piece of code of the id")

// WriteCodeCoverage sets the coverage of pieces of code written already, each
// named by its id.
func (s *Storage) WriteCodeCoverage(pieces []*EdgedbCode) error {

	for _, piece := range pieces {
		var updated []EdgedbResult
		if err := s.client.Query(s.ctx, updateCodeCoverage, &updated, piece.ID, piece.Coverage,
			piece.CoverageCalled, piece.CoverageStatements, piece.CoverageStatementsRun); err != nil {
			return fmt.Errorf("coverage of %s: %w", piece.ObjectKey, err)
		}
		if len(updated) != 1 {
			return fmt.Errorf("coverage of %s %v: %w", piece.ObjectKey, piece.ID, ErrNoSuchCode)
		}
	}
	return nil
}

const updateCodeCoverage = "update Code filter .id = <uuid>$0 set { coverage := <str>$1, " +
	"coverage_called := <bool>$2, coverage_statements := <int64>$3, coverage_statements_run := <int64>$4 }"

// isProcedure says whether a test is written as a Testprocedure.
//
//	By the kind of its level: r<n>tp is a test procedure, anything else a
//	test case. One Go struct, EdgedbTest, carries both - see structOf in
//	tools/gelinserts. A level that is a name
//	and not a key, as a branch converted from DOORS carries, is no key's
//	kind and stays a Testcase, as it was.
func isProcedure(tc *EdgedbTest) bool {
	return KindOfKey(tc.Level) == LevelTestprocedure
}

func (s *Storage) WriteTestcase(tc *EdgedbTest) (err error) {

	var edgedbResult EdgedbResult

	statement, args := insertTestcase, insertTestcaseArgs(*tc)
	if isProcedure(tc) {
		statement, args = insertTestprocedure, insertTestprocedureArgs(*tc)
	}
	if err = s.client.QuerySingle(s.ctx, statement, &edgedbResult, args...); err != nil {
		return err
	}

	tc.ID = edgedbResult.ID
	return nil
}
func (s *Storage) WriteTestresult(tr *EdgedbTestresult) (err error) {

	var edgedbResult EdgedbResult

	if err = s.client.QuerySingle(s.ctx, insertTestresult, &edgedbResult,
		insertTestresultArgs(*tr)...); err != nil {
		return err
	}

	tr.ID = edgedbResult.ID
	return nil
}

//
// A link is an update on the primary key at each end.
//
//	Until 2026-10-13 both ends were found by their identity instead:
//	InsertLinkRequirement filtered nine properties on the source and nine on
//	the target, and did it twice because parentOf and childOf were two
//	statements. Four passes over the Requirement table per link, with no index
//	on any of those properties. The link phase of a small branch cost 48 m 20 s
//	against the objects' 10 m 07 s - the smaller row costing five times the
//	larger one.
//
//	The id was there the whole time. Every insert answers with it, and every
//	Write* read it into a local EdgedbResult and returned err alone. They set
//	it on the object now, the object travels to the link phase - the generator
//	walks the same pointers - and a link names its ends by id.
//

// linkStatement is "update A filter .id = $0 set { name += (select detached B
// filter .id = $1) }".
//
//	detached, because A and B are the same type for parentOf and childOf: without
//	it the inner select would be the row being updated.
func linkStatement(sourceType, name, targetType string) string {

	return "update " + sourceType + " filter .id = <uuid>$0" +
		" set { " + name + " += (select detached " + targetType +
		" filter .id = <uuid>$1) }"
}

// the link statements, named for what each one writes
var (
	linkRequirementParentOf = linkStatement("Requirement", "parentOf", "Requirement")
	linkRequirementChildOf  = linkStatement("Requirement", "childOf", "Requirement")
	//	the links of a test name the abstract type: a test case and a test
	//	procedure alike, since 2026-11-10
	linkRequirementTestedBy = linkStatement("Requirement", "testedBy", "Test")
	linkTestcaseTestFor     = linkStatement("Test", "testFor", "Requirement")
	linkTestcaseResultOf    = linkStatement("Test", "resultOf", "Testresult")
	linkTestresultResultFor = linkStatement("Testresult", "resultFor", "Test")

	//	a test procedure to the test cases it carries out, since 2026-11-12
	linkTestprocedureImplements = linkStatement("Testprocedure", "implements", "Testcase")
	linkTestcaseImplementedBy   = linkStatement("Testcase", "implementedBy", "Testprocedure")

	linkRequirementImplementedBy = linkStatement("Requirement", "implementedBy", "Code")
	linkCodeImplements           = linkStatement("Code", "implements", "Requirement")

	//	object code to the source code it is built from, since 2026-12-22
	linkCodeBuiltFrom = linkStatement("Code", "builtFrom", "Code")
	linkCodeBuiltInto = linkStatement("Code", "builtInto", "Code")

	linkHazardParentOf = linkStatement("Hazard", "parentOf", "Hazard")
	linkHazardControls = linkStatement("Hazard", "controls", "Requirement")

	linkNormativeRequirement = linkStatement("Normative", "addressedBy", "Requirement")

	linkComponentAssignedFrom = linkStatement("Component", "assignedFrom", "Requirement")
	linkComponentParentOf     = linkStatement("Component", "parentOf", "Component")
	linkComponentChildOf      = linkStatement("Component", "childOf", "Component")

	linkBaselineConsistOf = linkStatement("Baseline", "consistOf", "Artifact")
	linkSystemConsistOf   = linkStatement("System", "consistOf", "Artifact")

	linkSystemAssignedTo   = linkStatement("System", "assignedTo", "Project")
	linkProjectStoredAt    = linkStatement("Project", "storedAt", "System")
	linkProjectParentOf    = linkStatement("Project", "parentOf", "Project")
	linkProjectChildOf     = linkStatement("Project", "childOf", "Project")
	linkBaselineParentOf   = linkStatement("Baseline", "parentOf", "Baseline")
	linkBaselineChildOf    = linkStatement("Baseline", "childOf", "Baseline")
	linkBaselineAssignedTo = linkStatement("Baseline", "assignedTo", "Project")
	linkProjectConsistOf   = linkStatement("Project", "consistOf", "Baseline")
)

// link writes one link statement, both ends named by their id.
//
//	A zero id is refused and not written. "filter .id = <zero uuid>" matches
//	nothing, so the update would succeed and link nothing - which is the shape
//	of failure that hid four faults on the write side until a read was written
//	to compare against: an answer short of rows looks exactly like an answer.
//	An end with no id means the object was not written, or was written through
//	a copy.
func (s *Storage) link(what, statement string, source, target geltypes.UUID) error {

	var nothing geltypes.UUID
	if source == nothing || target == nothing {
		return fmt.Errorf("%s: an end carries no id, so the link would be written to nothing", what)
	}

	var edgedbResult EdgedbResult
	if err := s.client.QuerySingle(s.ctx, statement, &edgedbResult, source, target); err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}

func (s *Storage) InsertLinkRequirement(source_req EdgedbRequirement, target_req EdgedbRequirement) (err error) {

	if err = s.link("Requirement.parentOf", linkRequirementParentOf, source_req.ID, target_req.ID); err != nil {
		return err
	}

	return s.back("Requirement.childOf", linkRequirementChildOf, target_req.ID, source_req.ID)
}
func (s *Storage) InsertLinkRequirementTestcase(req EdgedbRequirement, tc EdgedbTest) (err error) {

	if err = s.link("Requirement.testedBy", linkRequirementTestedBy, req.ID, tc.ID); err != nil {
		return err
	}

	return s.back("Test.testFor", linkTestcaseTestFor, tc.ID, req.ID)
}
func (s *Storage) InsertLinkTestcaseTestresult(tc EdgedbTest, tr EdgedbTestresult) (err error) {

	if err = s.link("Test.resultOf", linkTestcaseResultOf, tc.ID, tr.ID); err != nil {
		return err
	}

	return s.back("Testresult.resultFor", linkTestresultResultFor, tr.ID, tc.ID)
}

// InsertLinkTestprocedureTestcase writes a test procedure to a test case it
// carries out, and the case back to it where back references are written.
//
//	The link of the first way of testing, automated with a test case: the
//	result is the procedure's, and reaches the case through this link - see
//	ThroughProcedures.
func (s *Storage) InsertLinkTestprocedureTestcase(tp EdgedbTest, tc EdgedbTest) error {

	if err := s.link("Testprocedure.implements", linkTestprocedureImplements, tp.ID, tc.ID); err != nil {
		return err
	}
	return s.back("Testcase.implementedBy", linkTestcaseImplementedBy, tc.ID, tp.ID)
}

// InsertLinkRequirementCode writes a requirement to the code that implements
// it, and the code back to it where back references are written.
func (s *Storage) InsertLinkRequirementCode(req EdgedbRequirement, code EdgedbCode) error {

	if err := s.link("Requirement.implementedBy", linkRequirementImplementedBy, req.ID, code.ID); err != nil {
		return err
	}
	return s.back("Code.implements", linkCodeImplements, code.ID, req.ID)
}

// InsertLinkObjectCodeSourceCode writes object code to the source code it is
// built from, and the source code back to it where back references are
// written.
func (s *Storage) InsertLinkObjectCodeSourceCode(object, source EdgedbCode) error {

	if err := s.link("Code.builtFrom", linkCodeBuiltFrom, object.ID, source.ID); err != nil {
		return err
	}
	return s.back("Code.builtInto", linkCodeBuiltInto, source.ID, object.ID)
}

// InsertLinkHazardHazard writes a hazard to one of its measures.
func (s *Storage) InsertLinkHazardHazard(hazard, measure EdgedbHazard) error {

	return s.link("Hazard.parentOf", linkHazardParentOf, hazard.ID, measure.ID)
}

// InsertLinkHazardRequirement writes a measure to a requirement it asks for.
//
//	One direction only: Requirement carries no link back, so a requirement a
//	measure names stays a root - see default.gel.
func (s *Storage) InsertLinkHazardRequirement(measure EdgedbHazard, requirement EdgedbRequirement) error {

	return s.link("Hazard.controls", linkHazardControls, measure.ID, requirement.ID)
}

// InsertLinkNormative writes a clause to every requirement that addresses it.
func (s *Storage) InsertLinkNormative(clause EdgedbNormative) error {

	for _, requirement := range clause.Requirements {
		if err := s.InsertLinkNormativeRequirement(clause, *requirement); err != nil {
			return err
		}
	}
	return nil
}

// InsertLinkNormativeRequirement writes a clause to one requirement that
// addresses it.
func (s *Storage) InsertLinkNormativeRequirement(clause EdgedbNormative, requirement EdgedbRequirement) error {

	return s.link("Normative.addressedBy", linkNormativeRequirement, clause.ID, requirement.ID)
}
func (s *Storage) WriteComponent(component *EdgedbComponent) (err error) {

	var edgedbResult EdgedbResult

	if err = s.client.QuerySingle(s.ctx, insertComponent, &edgedbResult,
		insertComponentArgs(*component)...); err != nil {
		return err
	}

	component.ID = edgedbResult.ID
	return nil
}
func (s *Storage) WriteArtifact(artifact *EdgedbArtifact) (err error) {

	var edgedbResult EdgedbResult

	if err = s.client.QuerySingle(s.ctx, insertArtifact, &edgedbResult,
		insertArtifactArgs(*artifact)...); err != nil {
		return err
	}

	artifact.ID = edgedbResult.ID
	return nil
}
func (s *Storage) WriteBaseline(baseline *EdgedbBaseline) (err error) {

	var edgedbResult EdgedbResult

	if err = s.client.QuerySingle(s.ctx, insertBaseline, &edgedbResult,
		insertBaselineArgs(*baseline)...); err != nil {
		return err
	}

	baseline.ID = edgedbResult.ID
	return nil
}
func (s *Storage) WriteSystem(system *EdgedbSystem) (err error) {

	var edgedbResult EdgedbResult

	if err = s.client.QuerySingle(s.ctx, insertSystem, &edgedbResult,
		insertSystemArgs(*system)...); err != nil {
		return err
	}

	system.ID = edgedbResult.ID
	return nil
}
func (s *Storage) WriteProject(project *EdgedbProject) (err error) {

	var edgedbResult EdgedbResult

	if err = s.client.QuerySingle(s.ctx, insertProject, &edgedbResult,
		insertProjectArgs(*project)...); err != nil {
		return err
	}

	project.ID = edgedbResult.ID
	return nil
}

// WriteHeaderColumn writes one column of one trace table's head.
//
//	One row, the way every other writer here takes one object. WriteHeader
//	below writes a whole head and is what callers want.
func (s *Storage) WriteHeaderColumn(column *EdgedbHeader) (err error) {

	var edgedbResult EdgedbResult

	if err = s.client.QuerySingle(s.ctx, insertHeader, &edgedbResult,
		insertHeaderArgs(*column)...); err != nil {
		return err
	}

	column.ID = edgedbResult.ID
	return nil
}

// WriteHeader writes a head in the order it is given, numbering it.
//
//	At is set here and not by the caller, because the order of the list is the
//	order of the list: a caller that numbers its own columns can skip a number
//	or repeat one, and the exclusive constraint only catches the repeat.
func (s *Storage) WriteHeader(organization, project string, columns []EdgedbHeader) (err error) {

	for at := range columns {
		columns[at].Organization = organization
		columns[at].Project = project
		columns[at].At = int64(at)

		if err = s.WriteHeaderColumn(&columns[at]); err != nil {
			return err
		}
	}

	return nil
}

func (s *Storage) InsertLinkComponentRequirement(component EdgedbComponent, req EdgedbRequirement) (err error) {

	return s.link("Component.assignedFrom", linkComponentAssignedFrom, component.ID, req.ID)
}

// InsertLinkComponentComponent hangs a unit under the component it was cut
// from.
//
//	parentOf only, which is what the schema says of this pair: "Only parentOf
//	is written - a link written from both ends is the same link said twice".
//	No function wrote either end until 2026-10-12, so the design tree was in
//	memory and in no database - 2 links on tiny, 500 on small, 1215 on medium.
//
//	Found by reading a branch back: the components tab answered parent=null on
//	every unit where the generated tree names the component, and that is the
//	column a unit is read under.
func (s *Storage) InsertLinkComponentComponent(component EdgedbComponent, unit EdgedbComponent) (err error) {
	if err = s.link("Component.parentOf", linkComponentParentOf, component.ID, unit.ID); err != nil {
		return err
	}

	return s.back("Component.childOf", linkComponentChildOf, unit.ID, component.ID)
}

func (s *Storage) InsertLinkArtifactBaseline(artifact EdgedbArtifact, baseline EdgedbBaseline) (err error) {

	return s.link("Baseline.consistOf", linkBaselineConsistOf, baseline.ID, artifact.ID)
}
func (s *Storage) InsertLinkArtifactSystem(artifact EdgedbArtifact, system EdgedbSystem) (err error) {

	return s.link("System.consistOf", linkSystemConsistOf, system.ID, artifact.ID)
}
func (s *Storage) InsertLinkSystemProject(system EdgedbSystem, project EdgedbProject) (err error) {

	if err = s.link("System.assignedTo", linkSystemAssignedTo, system.ID, project.ID); err != nil {
		return err
	}

	return s.link("Project.storedAt", linkProjectStoredAt, project.ID, system.ID)
}

// InsertLinkProjectProject hangs a subsystem under the rproject it was
// cut from.
//
//	parentOf only, the way Component carries the design tree: the
//	rproject names its subsystems, and the reverse is the same link said twice.
//
//	This is the relation that was in the name until 2026-10-11 and in no field
//	at all until 2026-10-12 - see default.gel, type Project.
func (s *Storage) InsertLinkProjectProject(rproject EdgedbProject, subsystem EdgedbProject) (err error) {
	if err = s.link("Project.parentOf", linkProjectParentOf, rproject.ID, subsystem.ID); err != nil {
		return err
	}

	return s.back("Project.childOf", linkProjectChildOf, subsystem.ID, rproject.ID)
}

// InsertLinkBaselineBaseline hangs a library baseline under the release it was
// delivered into.
//
//	parentOf only, as on Component and Project: the release names its
//	libraries. A release is a span of the product and a library a span of a
//	subsystem, neither contains the other, and this relation is the whole
//	connection between the two - it was a release name on every library
//	baseline until 2026-10-12.
func (s *Storage) InsertLinkBaselineBaseline(release EdgedbBaseline, library EdgedbBaseline) (err error) {
	if err = s.link("Baseline.parentOf", linkBaselineParentOf, release.ID, library.ID); err != nil {
		return err
	}

	return s.back("Baseline.childOf", linkBaselineChildOf, library.ID, release.ID)
}

func (s *Storage) InsertLinkBaselineProject(baseline EdgedbBaseline, project EdgedbProject) (err error) {

	if err = s.link("Baseline.assignedTo", linkBaselineAssignedTo, baseline.ID, project.ID); err != nil {
		return err
	}

	return s.link("Project.consistOf", linkProjectConsistOf, project.ID, baseline.ID)
}

// CountObjects is how many objects of every type a branch holds.
//
//	For applySchema, which refuses a branch that holds something: a schema
//	change on data is a different question from a schema change on nothing.
func (s *Storage) CountObjects() (int64, error) {

	var counted int64
	err := s.client.QuerySingle(s.ctx,
		"select count((select Object filter .__type__.name like 'default::%'))", &counted)
	return counted, err
}

// ApplySchema brings the connected branch to the given sdl.
//
//	What gel itself does: the server is handed the whole target schema, works
//	out the statements, fills them in and applies them in one transaction.
//	There is no local history in it, so it says the same thing whatever a
//	dbschema folder holds.
//
//	populate migration fails where a change needs a conversion expression, and
//	that is the honest place to fail: it means the branch holds data a property
//	cannot simply be given a new shape for.
func (s *Storage) ApplySchema(sdl string, reset bool) error {

	//	in a Tx block, because the client withholds the transaction capability
	//	outside one: "cannot execute transaction control commands: disabled by
	//	the client", and a migration block is one. Inside, txCapabilities grants
	//	it - see internal/client/constants.go of gel-go.
	return s.client.Tx(s.ctx, func(ctx context.Context, tx geltypes.Tx) error {

		//	reset first, where the shape changed and not only the names
		//
		//	populate migration refuses a change it cannot cast: on 2026-10-13
		//	main carried "Project.storedAt: Storage" against the file's
		//	"System", and a link cannot be cast from one object type to
		//	another. On an empty branch dropping the old schema costs nothing
		//	and the migration becomes a plain creation; on a branch with data
		//	the cast is a real question and this tool refuses it.
		if reset {
			if err := tx.Execute(ctx, "reset schema to initial"); err != nil {
				return fmt.Errorf("reset schema to initial: %w", err)
			}
		}

		for _, statement := range []string{
			"start migration to {\n" + sdl + "\n}",
			"populate migration",
			"commit migration",
		} {
			if err := tx.Execute(ctx, statement); err != nil {
				head := strings.SplitN(statement, "\n", 2)[0]
				return fmt.Errorf("%s: %w", head, err)
			}
		}
		return nil
	})
}

//
// Writing many objects in one round trip.
//
//	At 310 objects a second the round trip was the whole cost - 6% cpu over an
//	hour - so a batch of a hundred is a hundredth of the waiting. The
//	statements are generated beside the single inserts, so a batch cannot ask
//	for a property the schema does not have: tools/gelinserts writes
//	insertXBatch and insertXBatchRow out of default.gel.
//
//	The id of each new row goes back onto the object it came from. A
//	"for row in ... union (insert ...)" is a set and a set has no order, so the
//	row's index is carried through the insert and read back beside the id -
//	matching by identity is what the id was introduced to avoid, see link().
//

// BatchSize is how many objects go into one statement.
//
//	A hundred, measured against nothing: the round trip is what is being saved
//	and a hundredth of it is already most of the saving, while the json of a
//	hundred requirements is tens of kilobytes rather than megabytes. It is a
//	variable so that a run can try another number without a rebuild of the
//	reasoning around it.
var BatchSize = 100

// what a batch answers: the new id and the index of the row it wrote
type writtenRow struct {
	ID geltypes.UUID          `gel:"id"`
	N  geltypes.OptionalInt64 `gel:"n"`
}

// writeBatch sends one statement for many rows and puts each id back.
//
//	rowOf builds the json element for the object at an index, setID puts the id
//	on it. Both come from the caller, because the generated row builder and the
//	ID field are per type and this is not.
func (s *Storage) writeBatch(what, statement string, count int,
	rowOf func(at int) map[string]interface{}, setID func(at int, id geltypes.UUID)) error {

	for from := 0; from < count; from += BatchSize {
		to := from + BatchSize
		if to > count {
			to = count
		}

		rows := make([]map[string]interface{}, 0, to-from)
		for at := from; at < to; at++ {
			rows = append(rows, rowOf(at))
		}
		payload, err := json.Marshal(rows)
		if err != nil {
			return fmt.Errorf("%s: %w", what, err)
		}

		var written []writtenRow
		if err := s.client.Query(s.ctx, statement, &written, payload); err != nil {
			return fmt.Errorf("%s rows %d..%d: %w", what, from, to-1, err)
		}
		if len(written) != to-from {
			return fmt.Errorf("%s rows %d..%d: %d written, want %d",
				what, from, to-1, len(written), to-from)
		}

		//	each id to the row that asked for it, by the index carried through
		//
		//	An n that is not set would mean the statement lost it, and an id
		//	put on the wrong object is worse than no id: the links of both
		//	would be written to the other one's row.
		for _, row := range written {
			at, there := row.N.Get()
			if !there {
				return fmt.Errorf("%s rows %d..%d: a written row carries no index",
					what, from, to-1)
			}
			if at < int64(from) || at >= int64(to) {
				return fmt.Errorf("%s rows %d..%d: index %d is outside the batch",
					what, from, to-1, at)
			}
			setID(int(at), row.ID)
		}
	}
	return nil
}

// back writes the upward direction of a link, if this storage was asked to.
//
//	Off by default: nothing reads a reverse link back, and writing it is half
//	of every link statement. SetBackReference says why it is a switch rather
//	than a deletion.
func (s *Storage) back(what, statement string, source, target geltypes.UUID) error {

	if !s.backReference {
		return nil
	}
	return s.link(what, statement, source, target)
}

// WriteRequirementBatch writes many requirements in one statement each hundred.
func (s *Storage) WriteRequirementBatch(reqs []*EdgedbRequirement) error {

	return s.writeBatch("WriteRequirementBatch", insertRequirementBatch, len(reqs),
		func(at int) map[string]interface{} { return insertRequirementBatchRow(at, *reqs[at]) },
		func(at int, id geltypes.UUID) { reqs[at].ID = id })
}

// WriteTestcaseBatch writes many tests in one statement each hundred: the
// test cases as Testcase, the test procedures as Testprocedure.
func (s *Storage) WriteTestcaseBatch(tcs []*EdgedbTest) error {

	var cases, procedures []*EdgedbTest
	for _, tc := range tcs {
		if isProcedure(tc) {
			procedures = append(procedures, tc)
		} else {
			cases = append(cases, tc)
		}
	}
	if err := s.writeBatch("WriteTestcaseBatch", insertTestcaseBatch, len(cases),
		func(at int) map[string]interface{} { return insertTestcaseBatchRow(at, *cases[at]) },
		func(at int, id geltypes.UUID) { cases[at].ID = id }); err != nil {
		return err
	}
	return s.writeBatch("WriteTestprocedureBatch", insertTestprocedureBatch, len(procedures),
		func(at int) map[string]interface{} { return insertTestprocedureBatchRow(at, *procedures[at]) },
		func(at int, id geltypes.UUID) { procedures[at].ID = id })
}

// WriteTestresultBatch writes many testresults in one statement each hundred.
func (s *Storage) WriteTestresultBatch(trs []*EdgedbTestresult) error {

	return s.writeBatch("WriteTestresultBatch", insertTestresultBatch, len(trs),
		func(at int) map[string]interface{} { return insertTestresultBatchRow(at, *trs[at]) },
		func(at int, id geltypes.UUID) { trs[at].ID = id })
}

// WriteHazardBatch writes many hazards and measures in one statement each hundred.
func (s *Storage) WriteHazardBatch(hs []*EdgedbHazard) error {

	return s.writeBatch("WriteHazardBatch", insertHazardBatch, len(hs),
		func(at int) map[string]interface{} { return insertHazardBatchRow(at, *hs[at]) },
		func(at int, id geltypes.UUID) { hs[at].ID = id })
}

// WriteCodeBatch writes many functions of code in one statement each hundred.
func (s *Storage) WriteCodeBatch(cs []*EdgedbCode) error {

	return s.writeBatch("WriteCodeBatch", insertCodeBatch, len(cs),
		func(at int) map[string]interface{} { return insertCodeBatchRow(at, *cs[at]) },
		func(at int, id geltypes.UUID) { cs[at].ID = id })
}

// WriteNormativeBatch writes many clauses in one statement each hundred.
func (s *Storage) WriteNormativeBatch(ns []*EdgedbNormative) error {

	return s.writeBatch("WriteNormativeBatch", insertNormativeBatch, len(ns),
		func(at int) map[string]interface{} { return insertNormativeBatchRow(at, *ns[at]) },
		func(at int, id geltypes.UUID) { ns[at].ID = id })
}

// WriteComponentBatch writes many components in one statement each hundred.
func (s *Storage) WriteComponentBatch(cs []*EdgedbComponent) error {

	return s.writeBatch("WriteComponentBatch", insertComponentBatch, len(cs),
		func(at int) map[string]interface{} { return insertComponentBatchRow(at, *cs[at]) },
		func(at int, id geltypes.UUID) { cs[at].ID = id })
}

// WriteArtifactBatch writes many artifacts in one statement each hundred.
func (s *Storage) WriteArtifactBatch(as []*EdgedbArtifact) error {

	return s.writeBatch("WriteArtifactBatch", insertArtifactBatch, len(as),
		func(at int) map[string]interface{} { return insertArtifactBatchRow(at, *as[at]) },
		func(at int, id geltypes.UUID) { as[at].ID = id })
}
