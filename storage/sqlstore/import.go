package sqlstore

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/geldata/gel-go/geltypes"
	"gorm.io/gorm"

	"github.com/treporting/trace/storage"
)

// The import of an extractor into the store, one object and one link at a
// time, by the calls it makes on gel - see storage.Import.
//
//	Write puts a whole model into an empty store; an extractor writes one
//	repository per run and reads back what an earlier run wrote, so it needs
//	the store a row at a time. An object gets the next id of its table and
//	carries it as uuidOf, which is what the reads give it as well; a link is
//	appended after the ones its source has, so the children come back in the
//	order they were linked.

var _ storage.Import = (*Store)(nil)

// InOneTransaction runs write on the store in one transaction: committed once
// where write returns no error, and nothing of it kept where it does.
//
//	Open sets no default transaction, so each statement of an import is
//	committed on its own; a request of the REST API carries up to 10000
//	links, and committing each of them took most of the time it was written
//	in.
func (s *Store) InOneTransaction(write func(storage.Import) error) error {

	return s.db.Transaction(func(tx *gorm.DB) error {
		return write(&Store{db: tx, held: s.held})
	})
}

// insert writes one object as the next row of its table and sets its id.
func (s *Store) insert(t *table, object reflect.Value) error {

	var last int64
	if err := s.db.Table(t.name).Select("COALESCE(MAX(id), 0)").Scan(&last).Error; err != nil {
		return fmt.Errorf("writing %s: %w", t.name, err)
	}
	row := rowOf(object.Elem(), s.present(t), last+1)
	if err := s.db.Table(t.name).Create(row).Error; err != nil {
		return fmt.Errorf("writing %s: %w", t.name, err)
	}
	if t.idField >= 0 {
		object.Elem().Field(t.idField).Set(reflect.ValueOf(uuidOf(t, last+1)))
	}
	return nil
}

// present is the columns of a table the file holds - see Store.held.
func (s *Store) present(t *table) []column {

	var present []column
	for _, c := range t.columns {
		if s.held == nil || s.held[t.name][c.name] {
			present = append(present, c)
		}
	}
	return present
}

// rowIDOf is the row an id of this store names in a table, or an error where
// it names none of it: an end that was never written or found, or one of
// another table.
func rowIDOf(t *table, id geltypes.UUID) (int64, error) {

	if id == (geltypes.UUID{}) {
		return 0, errors.New("an end carries no id, so the link would be written to nothing")
	}
	if int(id[0]) != t.index+1 {
		return 0, fmt.Errorf("the id %v is no row of %s", id, t.name)
	}
	var row int64
	for i := 0; i < 8; i++ {
		row |= int64(id[15-i]) << (8 * i)
	}
	return row, nil
}

// link writes one link after the ones its source has, and nothing where the
// source has it already: gel keeps the links of an object as a set, and every
// run of an import writes the links of the rproject to its lprojects again.
//
// @implements SR_19@1.1.1
func (s *Store) link(k *link, source, target geltypes.UUID) error {

	from, err := rowIDOf(k.source, source)
	if err != nil {
		return fmt.Errorf("%s: %w", k.name, err)
	}
	to, err := rowIDOf(k.target, target)
	if err != nil {
		return fmt.Errorf("%s: %w", k.name, err)
	}
	var there int64
	if err := s.db.Table(k.name).Where("source = ? AND target = ?", from, to).Count(&there).Error; err != nil {
		return fmt.Errorf("%s: %w", k.name, err)
	}
	if there > 0 {
		return nil
	}
	var position int64
	if err := s.db.Table(k.name).Where("source = ?", from).Count(&position).Error; err != nil {
		return fmt.Errorf("%s: %w", k.name, err)
	}
	return s.db.Table(k.name).Create(map[string]any{"source": from, "position": position, "target": to}).Error
}

// find reads the rows of a table a where takes, whole.
func find[T any](s *Store, t *table, where narrow) ([]*T, error) {

	l, err := s.load(map[*table]narrow{t: where})
	if err != nil {
		return nil, err
	}
	return list[T](l, t), nil
}

// findOne is the one row a where takes, and whether there is one: two are an
// error, as in gel.
func findOne[T any](s *Store, t *table, what string, where narrow) (*T, bool, error) {

	all, err := find[T](s, t, where)
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", what, err)
	}
	switch len(all) {
	case 0:
		return nil, false, nil
	case 1:
		return all[0], true, nil
	}
	return nil, false, fmt.Errorf("%s: %d of it", what, len(all))
}

// equal is a where on columns by their values, in pairs.
func (s *Store) equal(pairs ...any) narrow {

	return func(query *gorm.DB) *gorm.DB {
		for i := 0; i+1 < len(pairs); i += 2 {
			query = query.Where(s.quote(pairs[i].(string))+" = ?", pairs[i+1])
		}
		return query
	}
}

func (s *Store) FindProject(project *storage.EdgedbProject) (bool, error) {

	found, ok, err := findOne[storage.EdgedbProject](s, tableProject, "project "+project.Name,
		s.equal("organization", project.Organization, "name", project.Name))
	if ok {
		project.ID = found.ID
	}
	return ok, err
}

func (s *Store) FindSystem(system *storage.EdgedbSystem) (bool, error) {

	found, ok, err := findOne[storage.EdgedbSystem](s, tableSystem, "system "+system.Name,
		s.equal("organization", system.Organization, "name", system.Name))
	if ok {
		system.ID = found.ID
	}
	return ok, err
}

// FindBaseline sets the id and the span of a release or library written
// before, and of a library the releases it is delivered into, and says
// whether there is one.
//
// @implements SR_56@1.1.1
func (s *Store) FindBaseline(baseline *storage.EdgedbBaseline) (bool, error) {

	found, ok, err := findOne[storage.EdgedbBaseline](s, tableBaseline, "baseline "+baseline.Name,
		s.equal("organization", baseline.Organization, "project", baseline.Project,
			"name", baseline.Name, "category", baseline.Category))
	if err != nil || !ok {
		return ok, err
	}
	if err := s.releasesOf([]*storage.EdgedbBaseline{found}); err != nil {
		return false, err
	}
	baseline.ID, baseline.StartAt, baseline.EndAt = found.ID, found.StartAt, found.EndAt
	baseline.ChildOf = found.ChildOf
	return true, nil
}

// releasesOf hangs on each library the releases it is delivered into, by
// their names, in the order they took it in: the sources of the links
// release to library that end at it.
//
// @implements SR_56@1.1.1
func (s *Store) releasesOf(baselines []*storage.EdgedbBaseline) error {

	k := linkNamed(tableBaseline, "parent_of")
	for _, baseline := range baselines {
		row, err := rowIDOf(tableBaseline, baseline.ID)
		if err != nil {
			return err
		}
		var names []string
		if err := s.db.Table(k.name+" AS l").Select("b."+s.quote("name")).
			Joins("JOIN "+tableBaseline.name+" AS b ON b.id = l.source").
			Where("l.target = ?", row).Order("l.source").Scan(&names).Error; err != nil {
			return fmt.Errorf("%s: %w", k.name, err)
		}
		baseline.ChildOf = nil
		for _, name := range names {
			baseline.ChildOf = append(baseline.ChildOf, &storage.EdgedbBaseline{Name: name, Category: "release"})
		}
	}
	return nil
}

func (s *Store) FindComponent(component *storage.EdgedbComponent) (bool, error) {

	found, ok, err := findOne[storage.EdgedbComponent](s, tableComponent, "component "+component.Name,
		s.equal("organization", component.Organization, "project", component.Project,
			"release", component.Release, "name", component.Name))
	if ok {
		component.ID = found.ID
	}
	return ok, err
}

func (s *Store) FindRequirements(organization string, projects []string, release, key, level string) (
	[]storage.EdgedbRequirement, error) {

	all, err := find[storage.EdgedbRequirement](s, tableRequirement, func(query *gorm.DB) *gorm.DB {
		return s.equal("organization", organization, "release", release, "object_key", key,
			"level", level)(query).Where("project IN ?", projects)
	})
	if err != nil {
		return nil, fmt.Errorf("requirement %s in %s: %w", key, release, err)
	}
	found := make([]storage.EdgedbRequirement, 0, len(all))
	for _, each := range all {
		found = append(found, *each)
	}
	return found, nil
}

func (s *Store) CodeDigests(organization, project, release, library string) (map[string]string, error) {

	all, err := find[storage.EdgedbCode](s, tableCode, s.equal("organization", organization,
		"project", project, "release", release, "library", library))
	if err != nil {
		return nil, fmt.Errorf("code of %s in %s %s: %w", project, release, library, err)
	}
	digests := map[string]string{}
	for _, each := range all {
		digests[storage.CodeIdentity(*each)] = each.Digest
	}
	return digests, nil
}

// TestDigests is the digests of the test procedures alone, as gel reads them
// off Testprocedure: one table holds both kinds here, told apart by the level.
func (s *Store) TestDigests(organization, project, release, library string) (map[string]string, error) {

	all, err := find[storage.EdgedbTest](s, tableTest, s.equal("organization", organization,
		"project", project, "release", release, "library", library))
	if err != nil {
		return nil, fmt.Errorf("test procedures of %s in %s %s: %w", project, release, library, err)
	}
	digests := map[string]string{}
	for _, each := range all {
		if storage.KindOfKey(each.Level) == storage.LevelTestprocedure {
			digests[each.ObjectKey] = each.Digest
		}
	}
	return digests, nil
}

// Find reads the objects of a kind the narrowing takes into all, a pointer to
// a slice of the kind's type, each with its id, and a library with the
// releases it is delivered into.
//
// @implements SR_56@1.1.1
func (s *Store) Find(kind string, narrowing storage.Narrowing, all any) error {

	k, known := storage.ImportKindNamed(kind)
	if !known {
		return fmt.Errorf("no kind %q", kind)
	}
	t := tableOf[k.Type]
	conditions, err := narrowing.Conditions(k)
	if err != nil {
		return err
	}
	slice := reflect.ValueOf(all)
	if t == nil || slice.Kind() != reflect.Pointer || slice.Elem().Kind() != reflect.Slice ||
		slice.Elem().Type().Elem() != k.Type {
		return fmt.Errorf("%T is no pointer to a slice of %s", all, k.Type.Name())
	}
	l, err := s.load(map[*table]narrow{t: func(query *gorm.DB) *gorm.DB {
		for _, condition := range conditions {
			query = query.Where(s.quote(condition.Property)+" IN ?", condition.Values)
		}
		return query.Order("id")
	}})
	if err != nil {
		return fmt.Errorf("%s: %w", kind, err)
	}
	found := slice.Elem()
	for _, id := range l.ids[t] {
		object := l.objects[t][id].Elem()
		if test, isTest := object.Addr().Interface().(*storage.EdgedbTest); isTest &&
			(storage.KindOfKey(test.Level) == storage.LevelTestprocedure) != (kind == "testprocedures") {
			continue
		}
		if baseline, isBaseline := object.Addr().Interface().(*storage.EdgedbBaseline); isBaseline {
			if err := s.releasesOf([]*storage.EdgedbBaseline{baseline}); err != nil {
				return err
			}
		}
		found.Set(reflect.Append(found, object))
	}
	return nil
}

// ReadHeader is the head stored for a project, in its order, and nothing
// where none is - unlike Source.Header, which answers the default then.
func (s *Store) ReadHeader(organization, project string) ([]storage.EdgedbHeader, error) {

	all, err := find[storage.EdgedbHeader](s, tableHeader, func(query *gorm.DB) *gorm.DB {
		return s.equal("organization", organization, "project", project)(query).Order(s.quote("at"))
	})
	if err != nil {
		return nil, err
	}
	columns := make([]storage.EdgedbHeader, 0, len(all))
	for _, each := range all {
		columns = append(columns, *each)
	}
	return columns, nil
}

func (s *Store) WriteProject(project *storage.EdgedbProject) error {
	return s.insert(tableProject, reflect.ValueOf(project))
}

func (s *Store) WriteSystem(system *storage.EdgedbSystem) error {
	return s.insert(tableSystem, reflect.ValueOf(system))
}

func (s *Store) WriteBaseline(baseline *storage.EdgedbBaseline) error {
	return s.insert(tableBaseline, reflect.ValueOf(baseline))
}

func (s *Store) WriteComponent(component *storage.EdgedbComponent) error {
	return s.insert(tableComponent, reflect.ValueOf(component))
}

func (s *Store) WriteArtifact(artifact *storage.EdgedbArtifact) error {
	return s.insert(tableArtifact, reflect.ValueOf(artifact))
}

func (s *Store) WriteRequirement(requirement *storage.EdgedbRequirement) error {
	return s.insert(tableRequirement, reflect.ValueOf(requirement))
}

func (s *Store) WriteTestcase(test *storage.EdgedbTest) error {
	return s.insert(tableTest, reflect.ValueOf(test))
}

func (s *Store) WriteTestresult(result *storage.EdgedbTestresult) error {
	return s.insert(tableTestresult, reflect.ValueOf(result))
}

func (s *Store) WriteHazardBatch(hazards []*storage.EdgedbHazard) error {
	for _, hazard := range hazards {
		if err := s.insert(tableHazard, reflect.ValueOf(hazard)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) WriteNormativeBatch(clauses []*storage.EdgedbNormative) error {
	for _, clause := range clauses {
		if err := s.insert(tableNormative, reflect.ValueOf(clause)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) WriteCodeBatch(pieces []*storage.EdgedbCode) error {
	for _, piece := range pieces {
		if err := s.insert(tableCode, reflect.ValueOf(piece)); err != nil {
			return err
		}
	}
	return nil
}

// WriteHeader writes a head in the order it is given, numbering it, as
// Storage.WriteHeader.
func (s *Store) WriteHeader(organization, project string, columns []storage.EdgedbHeader) error {

	for at := range columns {
		columns[at].Organization = organization
		columns[at].Project = project
		columns[at].At = int64(at)
		if err := s.insert(tableHeader, reflect.ValueOf(&columns[at])); err != nil {
			return err
		}
	}
	return nil
}

//	The links gel writes, by the same names, and the other end where a read
//	of this store needs it: gel reads a case's procedures and a test's
//	requirements by a backlink, a table here has only the rows written. The
//	ends written are those the generator fills, so a file of the extractor
//	is read as one of the generator is.

func (s *Store) InsertLinkProjectProject(rproject, subsystem storage.EdgedbProject) error {
	return s.link(linkNamed(tableProject, "parent_of"), rproject.ID, subsystem.ID)
}

func (s *Store) InsertLinkSystemProject(system storage.EdgedbSystem, project storage.EdgedbProject) error {
	if err := s.link(linkNamed(tableSystem, "assigned_to"), system.ID, project.ID); err != nil {
		return err
	}
	return s.link(linkNamed(tableProject, "stored_at"), project.ID, system.ID)
}

func (s *Store) InsertLinkBaselineProject(baseline storage.EdgedbBaseline, project storage.EdgedbProject) error {
	if err := s.link(linkNamed(tableBaseline, "assigned_to"), baseline.ID, project.ID); err != nil {
		return err
	}
	return s.link(linkNamed(tableProject, "consist_of"), project.ID, baseline.ID)
}

func (s *Store) InsertLinkBaselineBaseline(release, library storage.EdgedbBaseline) error {
	return s.link(linkNamed(tableBaseline, "parent_of"), release.ID, library.ID)
}

func (s *Store) InsertLinkComponentComponent(component, unit storage.EdgedbComponent) error {
	return s.link(linkNamed(tableComponent, "parent_of"), component.ID, unit.ID)
}

func (s *Store) InsertLinkComponentRequirement(component storage.EdgedbComponent, requirement storage.EdgedbRequirement) error {
	return s.link(linkNamed(tableComponent, "assigned_from"), component.ID, requirement.ID)
}

func (s *Store) InsertLinkArtifactBaseline(artifact storage.EdgedbArtifact, baseline storage.EdgedbBaseline) error {
	return s.link(linkNamed(tableBaseline, "consist_of"), baseline.ID, artifact.ID)
}

func (s *Store) InsertLinkArtifactSystem(artifact storage.EdgedbArtifact, system storage.EdgedbSystem) error {
	return s.link(linkNamed(tableSystem, "consist_of"), system.ID, artifact.ID)
}

func (s *Store) InsertLinkRequirement(parent, child storage.EdgedbRequirement) error {
	return s.link(linkNamed(tableRequirement, "parent_of"), parent.ID, child.ID)
}

func (s *Store) InsertLinkRequirementTestcase(requirement storage.EdgedbRequirement, test storage.EdgedbTest) error {
	if err := s.link(linkNamed(tableRequirement, "tested_by"), requirement.ID, test.ID); err != nil {
		return err
	}
	return s.link(linkNamed(tableTest, "test_for"), test.ID, requirement.ID)
}

func (s *Store) InsertLinkTestprocedureTestcase(procedure, testcase storage.EdgedbTest) error {
	if err := s.link(linkNamed(tableTest, "implements"), procedure.ID, testcase.ID); err != nil {
		return err
	}
	return s.link(linkNamed(tableTest, "implemented_by"), testcase.ID, procedure.ID)
}

func (s *Store) InsertLinkTestcaseTestresult(test storage.EdgedbTest, result storage.EdgedbTestresult) error {
	return s.link(linkNamed(tableTest, "result_of"), test.ID, result.ID)
}

func (s *Store) InsertLinkRequirementCode(requirement storage.EdgedbRequirement, code storage.EdgedbCode) error {
	if err := s.link(linkNamed(tableRequirement, "implemented_by"), requirement.ID, code.ID); err != nil {
		return err
	}
	return s.link(linkNamed(tableCode, "implements"), code.ID, requirement.ID)
}

func (s *Store) InsertLinkObjectCodeSourceCode(object, source storage.EdgedbCode) error {
	if err := s.link(linkNamed(tableCode, "built_from"), object.ID, source.ID); err != nil {
		return err
	}
	return s.link(linkNamed(tableCode, "built_into"), source.ID, object.ID)
}

func (s *Store) InsertLinkHazardHazard(hazard, measure storage.EdgedbHazard) error {
	return s.link(linkNamed(tableHazard, "parent_of"), hazard.ID, measure.ID)
}

func (s *Store) InsertLinkHazardRequirement(measure storage.EdgedbHazard, requirement storage.EdgedbRequirement) error {
	return s.link(linkNamed(tableHazard, "controls"), measure.ID, requirement.ID)
}

func (s *Store) InsertLinkNormativeRequirement(clause storage.EdgedbNormative, requirement storage.EdgedbRequirement) error {
	return s.link(linkNamed(tableNormative, "addressed_by"), clause.ID, requirement.ID)
}

// remove deletes the rows of a table a where takes, and every link from or to
// one of them, and says how many rows it deleted.
func (s *Store) remove(t *table, where narrow) (int, error) {

	ids := s.idsOf(t, where)
	for _, other := range tables {
		for _, k := range other.links {
			if k.source == t {
				if err := s.db.Table(k.name).Where("source IN (?)", ids).Delete(nil).Error; err != nil {
					return 0, fmt.Errorf("deleting %s: %w", k.name, err)
				}
			}
			if k.target == t {
				if err := s.db.Table(k.name).Where("target IN (?)", s.idsOf(t, where)).Delete(nil).Error; err != nil {
					return 0, fmt.Errorf("deleting %s: %w", k.name, err)
				}
			}
		}
	}
	query := s.db.Table(t.name)
	if where != nil {
		query = where(query)
	} else {
		query = query.Where("1 = 1")
	}
	deleted := query.Delete(nil)
	return int(deleted.RowsAffected), deleted.Error
}

// ofLevel is a where on the level as gel's delete takes it: every row whose
// level holds it, every row where it is empty.
func (s *Store) ofLevel(level string) narrow {

	if level == "" {
		return nil
	}
	return func(query *gorm.DB) *gorm.DB {
		return query.Where(s.quote("level")+" LIKE ?", "%"+strings.ReplaceAll(level, "%", "")+"%")
	}
}

func (s *Store) DeleteRequirement(level string) (int, error) {
	return s.remove(tableRequirement, s.ofLevel(level))
}

// DeleteTestcase deletes the test cases of a level, or of every one, and
// DeleteTestprocedure the test procedures: one table here, told apart by the
// level, as gel tells its two types apart.
func (s *Store) DeleteTestcase(level string) (int, error) {
	return s.removeTests(level, false)
}

func (s *Store) DeleteTestprocedure(level string) (int, error) {
	return s.removeTests(level, true)
}

func (s *Store) removeTests(level string, procedures bool) (int, error) {

	l, err := s.load(map[*table]narrow{tableTest: s.ofLevel(level)})
	if err != nil {
		return 0, err
	}
	var ids []int64
	for _, id := range l.ids[tableTest] {
		test := l.objects[tableTest][id].Interface().(*storage.EdgedbTest)
		if (storage.KindOfKey(test.Level) == storage.LevelTestprocedure) == procedures {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return 0, nil
	}
	return s.remove(tableTest, func(query *gorm.DB) *gorm.DB { return query.Where("id IN ?", ids) })
}

func (s *Store) DeleteHazard(level string) (int, error) {
	return s.remove(tableHazard, s.ofLevel(level))
}

func (s *Store) DeleteTestresult(level string) (int, error) {
	return s.remove(tableTestresult, s.ofLevel(level))
}

func (s *Store) DeleteNormative() (int, error) { return s.remove(tableNormative, nil) }
func (s *Store) DeleteCode() (int, error)      { return s.remove(tableCode, nil) }
func (s *Store) DeleteComponent() (int, error) { return s.remove(tableComponent, nil) }
func (s *Store) DeleteArtifact() (int, error)  { return s.remove(tableArtifact, nil) }
func (s *Store) DeleteBaseline() (int, error)  { return s.remove(tableBaseline, nil) }
func (s *Store) DeleteSystem() (int, error)    { return s.remove(tableSystem, nil) }
func (s *Store) DeleteProject() (int, error)   { return s.remove(tableProject, nil) }
func (s *Store) DeleteHeader() (int, error)    { return s.remove(tableHeader, nil) }

// WriteRequirementUnits sets the unit of requirements written already, each
// named by its id, as Storage.WriteRequirementUnits.
func (s *Store) WriteRequirementUnits(requirements []*storage.EdgedbRequirement) error {

	for _, requirement := range requirements {
		row, err := rowIDOf(tableRequirement, requirement.ID)
		if err != nil {
			return fmt.Errorf("unit of %s: %w: %w", requirement.ObjectKey, storage.ErrNoSuchRequirement, err)
		}
		updated := s.db.Table(tableRequirement.name).Where("id = ?", row).Updates(map[string]any{"unit": requirement.Unit})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return fmt.Errorf("unit of %s %v: %w", requirement.ObjectKey, requirement.ID, storage.ErrNoSuchRequirement)
		}
	}
	return nil
}

// WriteCodeCoverage sets the coverage of pieces of code written already, each
// named by its id, as Storage.WriteCodeCoverage.
func (s *Store) WriteCodeCoverage(pieces []*storage.EdgedbCode) error {

	for _, piece := range pieces {
		row, err := rowIDOf(tableCode, piece.ID)
		if err != nil {
			return fmt.Errorf("coverage of %s: %w: %w", piece.ObjectKey, storage.ErrNoSuchCode, err)
		}
		updated := s.db.Table(tableCode.name).Where("id = ?", row).Updates(map[string]any{
			"coverage": piece.Coverage, "coverage_called": piece.CoverageCalled,
			"coverage_statements": piece.CoverageStatements, "coverage_statements_run": piece.CoverageStatementsRun})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return fmt.Errorf("coverage of %s %v: %w", piece.ObjectKey, piece.ID, storage.ErrNoSuchCode)
		}
	}
	return nil
}

// WriteBaselineFilters writes the filter values of a baseline that is there,
// as Storage.WriteBaselineFilters: what summarizeBaselines works out after
// the last run of an import.
func (s *Store) WriteBaselineFilters(b *storage.EdgedbBaseline) error {

	row, err := rowIDOf(tableBaseline, b.ID)
	if err != nil {
		return fmt.Errorf("baseline %s %s: %w", b.Project, b.Name, err)
	}
	updated := s.db.Table(tableBaseline.name).Where("id = ?", row).Updates(map[string]any{
		"platforms": b.Platforms, "safeties": b.Safeties, "streams": b.Streams})
	if updated.Error != nil {
		return updated.Error
	}
	if updated.RowsAffected != 1 {
		return fmt.Errorf("baseline %s %s: %d rows updated, want 1", b.Project, b.Name, updated.RowsAffected)
	}
	return nil
}
