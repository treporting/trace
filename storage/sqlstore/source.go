package sqlstore

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/treporting/trace/storage"
)

// Source answers a reporter out of the store, per request, the way Branch
// answers out of gel.
//
//	Each method reads what Branch reads and narrows as Branch narrows - the
//	scope is the organization and the projects of the rproject, and
//	where a release or a library is named, those - so that what a route
//	makes of the rows does not depend on the store. Where Branch sorts, this
//	does not: the rows come back in the order they were written, which is the
//	order the tree in memory has, see the package comment.
type Source struct {
	Store *Store

	//	what /version says, sqlite:<file>, mysql:<database> or
	//	pg:<database> - never a dsn, which holds a password
	Name string
}

var _ storage.Source = Source{}

func (s Source) Describe() string { return s.Name }

func (s Source) fail(err error) error {

	return &storage.ReadError{Err: fmt.Errorf("%s: %w", s.Name, err)}
}

func (s Source) organization(name string) narrow {

	return func(query *gorm.DB) *gorm.DB { return query.Where("organization = ?", name) }
}

// Hierarchy is organization -> rproject -> {releases, lprojects}, out of the
// projects and the baselines, as Branch reads it.
func (s Source) Hierarchy() ([]storage.Organization, error) {

	l, err := s.Store.load(map[*table]narrow{tableProject: nil, tableBaseline: nil})
	if err != nil {
		return nil, s.fail(err)
	}
	data := storage.SyntheticDataModel{
		Projects:  list[storage.EdgedbProject](l, tableProject),
		Baselines: list[storage.EdgedbBaseline](l, tableBaseline),
	}
	return storage.HandedHierarchy(storage.HierarchyOf(&data)), nil
}

// Projects is every project with its subsystems, its stores and its
// baselines.
func (s Source) Projects() ([]*storage.EdgedbProject, error) {

	l, err := s.Store.load(map[*table]narrow{tableProject: nil, tableSystem: nil, tableBaseline: nil})
	if err != nil {
		return nil, s.fail(err)
	}
	return storage.HandedProjects(list[storage.EdgedbProject](l, tableProject)), nil
}

// Baselines is every baseline with its deliveries and its projects. The
// artifacts are not read, see Branch.Baselines.
func (s Source) Baselines() ([]*storage.EdgedbBaseline, error) {

	l, err := s.Store.load(map[*table]narrow{tableBaseline: nil, tableProject: nil})
	if err != nil {
		return nil, s.fail(err)
	}
	return storage.HandedBaselines(list[storage.EdgedbBaseline](l, tableBaseline)), nil
}

// Components is every component with the design tree hung on it.
func (s Source) Components() ([]*storage.EdgedbComponent, error) {

	l, err := s.Store.load(map[*table]narrow{tableComponent: nil})
	if err != nil {
		return nil, s.fail(err)
	}
	return list[storage.EdgedbComponent](l, tableComponent), nil
}

// Systems is the stores of one organization, no links.
func (s Source) Systems(organization string) ([]*storage.EdgedbSystem, error) {

	l, err := s.Store.load(map[*table]narrow{tableSystem: s.organization(organization)})
	if err != nil {
		return nil, s.fail(err)
	}
	return storage.HandedSystems(list[storage.EdgedbSystem](l, tableSystem)), nil
}

// Artifacts is the artifacts of one organization, no links.
func (s Source) Artifacts(organization string) ([]*storage.EdgedbArtifact, error) {

	l, err := s.Store.load(map[*table]narrow{tableArtifact: s.organization(organization)})
	if err != nil {
		return nil, s.fail(err)
	}
	return list[storage.EdgedbArtifact](l, tableArtifact), nil
}

// readScopeOf is the organization and the projects of the rproject,
// as Branch.readScopeOf.
func (s Source) readScopeOf(scope storage.FilterTrace) (storage.ReadScope, error) {

	read := storage.ReadScope{Organization: scope.Organization}
	if scope.RProject == "" || scope.RProject == "*" {
		return read, nil
	}
	organizations, err := s.Hierarchy()
	if err != nil {
		return read, err
	}
	for name := range storage.ProjectsOfRProject(organizations, scope.RProject) {
		read.Projects = append(read.Projects, name)
	}
	return read, nil
}

// Tree is the requirement tree of one release and library, as Branch.Tree
// reads it: the scope read narrow, and its roots the requirements no other
// one of it has as a child.
func (s Source) Tree(scope storage.FilterTrace) ([]*storage.EdgedbRequirement, error) {

	read, err := s.readScopeOf(scope)
	if err != nil {
		return nil, err
	}
	read.Release = scope.Release
	read.Library = scope.Library
	read.Libraries = scope.Libraries

	data, err := s.Store.ReadScoped(read)
	if err != nil {
		return nil, s.fail(err)
	}
	child := map[*storage.EdgedbRequirement]bool{}
	for _, requirement := range data.Requirements {
		for _, under := range requirement.ParentOf {
			child[under] = true
		}
	}
	var roots []*storage.EdgedbRequirement
	for _, requirement := range data.Requirements {
		if !child[requirement] {
			roots = append(roots, requirement)
		}
	}
	return roots, nil
}

// Roots is the roots of one release with the testcases hanging on them, as
// Branch.Roots: is_root and not the link, every library.
//
//	No release named is no roots, as in memory, which walks to the release by
//	its name. Branch reads every release then, and so did this until the
//	comparison with memory found it: GetConfiguration asked without a release
//	offered the platforms of all of them, where memory offered "*".
func (s Source) Roots(scope storage.FilterTrace) ([]*storage.EdgedbRequirement, error) {

	if scope.Release == "" || scope.Release == "*" {
		return nil, nil
	}
	read, err := s.readScopeOf(scope)
	if err != nil {
		return nil, err
	}
	read.Release = scope.Release

	isRoot := func(query *gorm.DB) *gorm.DB { return query.Where("is_root") }
	l, err := s.Store.load(map[*table]narrow{
		tableRequirement: and(s.Store.scoped(read, storage.TypeRequirement), isRoot),
		tableTest:        s.Store.scoped(read, storage.TypeTestcase),
	})
	if err != nil {
		return nil, s.fail(err)
	}
	return storage.HandedRoots(list[storage.EdgedbRequirement](l, tableRequirement)), nil
}

// Hazards is the hazards of one release, h1 at the top with their measures
// below them and each measure with the requirements it controls.
func (s Source) Hazards(scope storage.FilterTrace) ([]*storage.EdgedbHazard, error) {

	read, err := s.readScopeOf(scope)
	if err != nil {
		return nil, err
	}
	read.Release = scope.Release

	hazards := s.Store.scoped(read, storage.TypeHazard)
	l, err := s.Store.load(map[*table]narrow{
		tableHazard:      hazards,
		tableRequirement: s.Store.targetsOf(linkNamed(tableHazard, "controls"), hazards),
	})
	if err != nil {
		return nil, s.fail(err)
	}
	all := list[storage.EdgedbHazard](l, tableHazard)
	isChild := map[*storage.EdgedbHazard]bool{}
	for _, hazard := range all {
		for _, measure := range hazard.ParentOf {
			isChild[measure] = true
		}
	}
	var top []*storage.EdgedbHazard
	for _, hazard := range all {
		if !isChild[hazard] {
			top = append(top, hazard)
		}
	}
	return top, nil
}

// Normatives is the clauses of one release, each with the requirements
// addressing it.
func (s Source) Normatives(scope storage.FilterTrace) ([]*storage.EdgedbNormative, error) {

	read, err := s.readScopeOf(scope)
	if err != nil {
		return nil, err
	}
	read.Release = scope.Release

	clauses := s.Store.scoped(read, storage.TypeNormative)
	l, err := s.Store.load(map[*table]narrow{
		tableNormative:   clauses,
		tableRequirement: s.Store.targetsOf(linkNamed(tableNormative, "addressed_by"), clauses),
	})
	if err != nil {
		return nil, s.fail(err)
	}
	return list[storage.EdgedbNormative](l, tableNormative), nil
}

// ScopedReduced is the objects of the organization and the rproject,
// every release and library, of the types this set names - see
// Branch.ScopedReduced. Whole objects, not reduced: the columns are read in
// one statement either way.
func (s Source) ScopedReduced(scope storage.FilterTrace, types storage.ReadTypes) (storage.SyntheticDataModel, error) {

	read, err := s.readScopeOf(scope)
	if err != nil {
		return storage.SyntheticDataModel{}, err
	}
	data, err := s.Store.ReadScopedOf(read, types)
	if err != nil {
		return storage.SyntheticDataModel{}, s.fail(err)
	}
	return data, nil
}

// Header is the head the store holds for an rproject, in its order, or that
// of HeaderASPICE where it holds none - see Branch.Header.
//
//	Read by ReadHeader, in the order of at, as Branch.Header reads it. It
//	was read in the order of the ids until 2026-12-19: an import writes a
//	head in its order, so the two agreed, and a column put into a stored
//	head afterwards - oc1 after sc1 - came back last.
//
// @implements SR_36@1.3.1
func (s Source) Header(organization, rproject string) ([]storage.EdgedbHeader, error) {

	stored, err := s.Store.ReadHeader(organization, rproject)
	if err != nil {
		return nil, s.fail(err)
	}
	if len(stored) == 0 {
		return storage.ColumnsOfHeader(storage.HeaderASPICE)
	}
	return storage.CompleteHead(stored)
}

// LevelCounts is how many objects of each level the rproject's data
// carries, as Branch.LevelCounts counts them.
func (s Source) LevelCounts(organization, rproject string) (map[string]int, error) {

	read, err := s.readScopeOf(storage.FilterTrace{Organization: organization, RProject: rproject})
	if err != nil {
		return nil, err
	}
	counted := map[string]int{}
	for _, each := range []struct {
		t  *table
		of storage.ReadTypes
	}{
		{tableRequirement, storage.TypeRequirement},
		{tableTest, storage.TypeTestcase},
		{tableTestresult, storage.TypeTestresult},
		{tableHazard, storage.TypeHazard},
		{tableNormative, storage.TypeNormative},
		{tableCode, storage.TypeCode},
	} {
		levels, err := s.Store.levels(each.t, s.Store.scoped(read, each.of))
		if err != nil {
			return nil, s.fail(err)
		}
		for level, n := range levels {
			counted[level] += n
		}
	}
	return counted, nil
}

// Counts is how many objects of each type the store holds.
func (s Source) Counts() (storage.ObjectCounts, error) {

	var counts storage.ObjectCounts
	for _, each := range []struct {
		t    *table
		into *int
	}{
		{tableRequirement, &counts.Requirements},
		{tableTestresult, &counts.Testresults},
		{tableHazard, &counts.Hazards},
		{tableNormative, &counts.Normatives},
		{tableCode, &counts.Codes},
		{tableArtifact, &counts.Artifacts},
	} {
		var n int64
		if err := s.Store.db.Table(each.t.name).Count(&n).Error; err != nil {
			return counts, s.fail(err)
		}
		*each.into = int(n)
	}

	//	a test is a procedure or a case by its level, as isProcedure says
	levels, err := s.Store.levels(tableTest, nil)
	if err != nil {
		return counts, s.fail(err)
	}
	for level, n := range levels {
		if storage.KindOfKey(level) == storage.LevelTestprocedure {
			counts.Testprocedures += n
		} else {
			counts.Testcases += n
		}
	}
	return counts, nil
}

// levels counts the rows a narrow takes, per level.
func (s *Store) levels(t *table, n narrow) (map[string]int, error) {

	query := s.db.Table(t.name).Select(s.quote("level") + ", count(*)")
	if n != nil {
		query = n(query)
	}
	rows, err := query.Group(s.quote("level")).Rows()
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	counted := map[string]int{}
	for rows.Next() {
		var level string
		var count int
		if err := rows.Scan(&level, &count); err != nil {
			return nil, err
		}
		counted[level] = count
	}
	return counted, rows.Err()
}

// linkNamed is the link of a table by its gel name, snaked.
func linkNamed(t *table, name string) *link {

	for _, k := range t.links {
		if k.name == t.name+"_"+name {
			return k
		}
	}
	panic("sqlstore: " + t.name + " has no link " + name)
}
