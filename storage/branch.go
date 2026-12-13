package storage

//
// The branch source: a query per request, not a tree read at startup.
//
//	The other implementation of Source, beside Memory. What it answers is the
//	same rows in the same order with the same links hung on them, which is the
//	whole point of there being an interface - see source.go for the three
//	promises both of them keep.
//
//	A query per method and not one read per request, because the measurement
//	said the duplication is free: the five object types are 62 ms together and
//	the six link tables 29 ms, so reading Project a second time within one
//	request costs 3 ms.
//
//	Every error is a ReadError. It is wrapped here, at the bottom, because
//	twenty places in the Get* pass one upwards and a caller that forgot to
//	wrap would turn a 503 back into a logged line.
//

import (
	"fmt"
	"sort"

	"github.com/geldata/gel-go/geltypes"
)

// Branch answers out of a branch of a gel instance, per request.
//
// @implements SR_42@1.1.1
type Branch struct {
	storage *Storage
}

// NewBranch is the source for a reporter started with -fo.
//
//	The storage has to be connected already - InitDatabases names the instance
//	and the branch, and a reporter that cannot reach them does not start.
func NewBranch(storage *Storage) Branch {

	return Branch{storage: storage}
}

// query runs one read and wraps what goes wrong in a ReadError.
func (b Branch) query(what, query string, into interface{}) error {

	if b.storage == nil || b.storage.client == nil {
		return &ReadError{Err: fmt.Errorf("no connection; call InitDatabases first")}
	}

	if err := b.storage.client.Query(b.storage.ctx, query, into); err != nil {
		return &ReadError{Err: fmt.Errorf("reading the %s: %w", what, err)}
	}
	return nil
}

// links reads one link table as source id -> target ids.
//
//	Separately and not as a nested shape, for the reason read_synthetic.go
//	gives: the client reads into values and the model's link fields are slices
//	of pointers, and a nested shape would need its depth written out.
func (b Branch) links(what, query string) (map[geltypes.UUID][]geltypes.UUID, error) {

	var rows []linksOf
	if err := b.query(what, query, &rows); err != nil {
		return nil, err
	}

	out := make(map[geltypes.UUID][]geltypes.UUID, len(rows))
	for _, row := range rows {
		for _, target := range row.Targets {
			out[row.ID] = append(out[row.ID], target.ID)
		}
	}
	return out, nil
}

// Projects reads every project with the three links a route reads off one.
//
//	parentOf for the subsystems, storedAt for the projects tab's store column
//	and consistOf for its baselines count. Every project and not one
//	organization's, because GetProjects builds a map out of parentOf - see the
//	Source interface.
func (b Branch) Projects() ([]*EdgedbProject, error) {

	var rows []EdgedbProject
	if err := b.query("projects", readProjects, &rows); err != nil {
		return nil, err
	}

	//	the systems and the baselines the links point at
	//
	//	Read because the link fields are typed: StoredAt is a list of systems
	//	and ConsistOf a list of baselines, and a route reads the systems' names
	//	off the first. 4 ms for the two together.
	var systemRows []EdgedbSystem
	if err := b.query("systems of the stores", readSystems, &systemRows); err != nil {
		return nil, err
	}
	var baselineRows []EdgedbBaseline
	if err := b.query("baselines of the projects", readBaselines, &baselineRows); err != nil {
		return nil, err
	}

	projects := make([]*EdgedbProject, len(rows))
	byID := make(map[geltypes.UUID]*EdgedbProject, len(rows))
	for i := range rows {
		projects[i] = &rows[i]
		byID[rows[i].ID] = projects[i]
	}
	systemByID := make(map[geltypes.UUID]*EdgedbSystem, len(systemRows))
	for i := range systemRows {
		systemByID[systemRows[i].ID] = &systemRows[i]
	}
	baselineByID := make(map[geltypes.UUID]*EdgedbBaseline, len(baselineRows))
	for i := range baselineRows {
		baselineByID[baselineRows[i].ID] = &baselineRows[i]
	}

	subsystems, err := b.links("project tree", readSubsystems)
	if err != nil {
		return nil, err
	}
	storedAt, err := b.links("project to store", readStoredAt)
	if err != nil {
		return nil, err
	}
	consistOf, err := b.links("project to baseline", readConsistOf)
	if err != nil {
		return nil, err
	}

	for _, project := range projects {
		for _, id := range subsystems[project.ID] {
			if found, there := byID[id]; there {
				project.ParentOf = append(project.ParentOf, found)
			}
		}
		for _, id := range storedAt[project.ID] {
			if found, there := systemByID[id]; there {
				project.StoredAt = append(project.StoredAt, found)
			}
		}
		for _, id := range consistOf[project.ID] {
			if found, there := baselineByID[id]; there {
				project.ConsistOf = append(project.ConsistOf, found)
			}
		}
		sortProjects(project.ParentOf)
		sortSystems(project.StoredAt)
		sortBaselines(project.ConsistOf)
	}

	sortProjects(projects)
	return HandedProjects(projects), nil
}

// Baselines reads every baseline with parentOf and assignedTo.
//
//	parentOf is the delivery - which libraries went into a release - and
//	assignedTo the projects that have work under it. consistOf is not read:
//	GetBaselines counts the artifacts from the artifact rows instead, because
//	answering with the artifacts themselves turns a handful of rows into
//	megabytes.
func (b Branch) Baselines() ([]*EdgedbBaseline, error) {

	var rows []EdgedbBaseline
	if err := b.query("baselines", readBaselines, &rows); err != nil {
		return nil, err
	}
	var projectRows []EdgedbProject
	if err := b.query("projects of the baselines", readProjects, &projectRows); err != nil {
		return nil, err
	}

	baselines := make([]*EdgedbBaseline, len(rows))
	byID := make(map[geltypes.UUID]*EdgedbBaseline, len(rows))
	for i := range rows {
		baselines[i] = &rows[i]
		byID[rows[i].ID] = baselines[i]
	}
	projectByID := make(map[geltypes.UUID]*EdgedbProject, len(projectRows))
	for i := range projectRows {
		projectByID[projectRows[i].ID] = &projectRows[i]
	}

	delivered, err := b.links("delivery", readDelivered)
	if err != nil {
		return nil, err
	}
	assignedTo, err := b.links("baseline to project", readAssignedTo)
	if err != nil {
		return nil, err
	}

	for _, baseline := range baselines {
		for _, id := range delivered[baseline.ID] {
			if found, there := byID[id]; there {
				baseline.ParentOf = append(baseline.ParentOf, found)
			}
		}
		for _, id := range assignedTo[baseline.ID] {
			if found, there := projectByID[id]; there {
				baseline.AssignedTo = append(baseline.AssignedTo, found)
			}
		}
		sortBaselines(baseline.ParentOf)
		sortProjects(baseline.AssignedTo)
	}

	sortBaselines(baselines)
	return HandedBaselines(baselines), nil
}

// Components reads every component with the design tree hung on it.
func (b Branch) Components() ([]*EdgedbComponent, error) {

	var rows []EdgedbComponent
	if err := b.query("components", readComponents, &rows); err != nil {
		return nil, err
	}

	components := make([]*EdgedbComponent, len(rows))
	byID := make(map[geltypes.UUID]*EdgedbComponent, len(rows))
	for i := range rows {
		components[i] = &rows[i]
		byID[rows[i].ID] = components[i]
	}

	units, err := b.links("design tree", readUnits)
	if err != nil {
		return nil, err
	}
	for _, component := range components {
		for _, id := range units[component.ID] {
			if found, there := byID[id]; there {
				component.ParentOf = append(component.ParentOf, found)
			}
		}
		sortComponents(component.ParentOf)
	}

	sortComponents(components)
	return components, nil
}

// Systems reads the stores of one organization, no links.
//
//	A route reads a store's name, its category and the artifacts counted from
//	the artifact rows. consistOf and assignedTo are not read off a system.
func (b Branch) Systems(organization string) ([]*EdgedbSystem, error) {

	var rows []EdgedbSystem
	if err := b.query("systems", readSystems, &rows); err != nil {
		return nil, err
	}

	var systems []*EdgedbSystem
	for i := range rows {
		if rows[i].Organization == organization {
			systems = append(systems, &rows[i])
		}
	}
	sortSystems(systems)
	return HandedSystems(systems), nil
}

// Artifacts reads the artifacts of one organization, no links.
func (b Branch) Artifacts(organization string) ([]*EdgedbArtifact, error) {

	var rows []EdgedbArtifact
	if err := b.query("artifacts", readArtifacts, &rows); err != nil {
		return nil, err
	}

	var artifacts []*EdgedbArtifact
	for i := range rows {
		if rows[i].Organization == organization {
			artifacts = append(artifacts, &rows[i])
		}
	}
	//	in the order the trace table reads them, per project - see
	//	SortArtifacts
	if err := SortArtifacts(artifacts, b.Header); err != nil {
		return nil, err
	}
	return artifacts, nil
}

//
// the order, which is part of the contract
//
//	Source promises the storage's own order, and a branch has none: a select
//	without an order by answers in whatever order the storage finds the rows,
//	and two reads of one branch need not agree. So the order is given here, by
//	the fields that identify a row.
//
//	It is NOT the order Memory answers in, and the first version of this
//	comment claimed it was. Measured on 2026-10-12: the generator writes
//	rproject-1.1, lproject-1.1.1, rproject-1.2, lproject-1.2.1 - a vehicle
//	project followed by its subsystems - and this sort answers lproject-1.1.1,
//	lproject-1.2.1, rproject-1.1, rproject-1.2. Components come out interleaved
//	with their units from the generator and separated by this sort. That order
//	carries meaning and no column holds it, so a branch cannot reproduce it:
//	it is creation order, which the database does not record.
//
//	Which routes that matters for was counted. GetProjects sorts by the
//	project a row sits under, GetComponentStates by sortKeyOfComponent, so
//	both define their own order and this one does not reach the answer.
//	GetBaselines does not sort, so its rows would change places.
//
//	Named rather than written out at each call, so that the key of a type is
//	in one place. The requirement lists of read_synthetic.go are sorted for
//	the same reason, see sortLinks there.
//

// @implements SR_39@1.1.1
func sortProjects(projects []*EdgedbProject) {
	sort.SliceStable(projects, func(i, j int) bool {
		if projects[i].Organization != projects[j].Organization {
			return projects[i].Organization < projects[j].Organization
		}
		return projects[i].Name < projects[j].Name
	})
}

// sortBaselines puts the baselines in the order they were delivered in.
//
//	By the span and not by the name or the project, because the span is what a
//	baseline is: a release covers a stretch of time and the libraries of its
//	subsystems tile that stretch. So release-1.1.1 comes first, then the
//	libraries inside it, then release-1.1.2 and the libraries inside that - which is the delivery
//	read downwards.
//
//	The tiebreak is measured and not guessed. A release and its first library
//	share a startAt - release-1.1.1 and library-1.1.1.1 both open on 2024-01-08 - so the
//	category decides: a release opens the stretch its libraries fill. Project
//	and name after it, for the one case where several projects are in scope at
//	once, which is a client asking with rproject="*" while it bootstraps.
//
// @implements SR_39@1.1.1
func sortBaselines(baselines []*EdgedbBaseline) {
	sort.SliceStable(baselines, func(i, j int) bool {
		left, right := baselines[i], baselines[j]
		if left.StartAt != right.StartAt {
			return left.StartAt < right.StartAt
		}
		if left.Category != right.Category {
			return left.Category == "release"
		}
		if left.Project != right.Project {
			return left.Project < right.Project
		}
		return left.Name < right.Name
	})
}

func sortComponents(components []*EdgedbComponent) {
	sort.SliceStable(components, func(i, j int) bool {
		left, right := components[i], components[j]
		if left.Organization != right.Organization {
			return left.Organization < right.Organization
		}
		if left.Project != right.Project {
			return left.Project < right.Project
		}
		return left.Name < right.Name
	})
}

func sortSystems(systems []*EdgedbSystem) {
	sort.SliceStable(systems, func(i, j int) bool {
		if systems[i].Organization != systems[j].Organization {
			return systems[i].Organization < systems[j].Organization
		}
		return systems[i].Name < systems[j].Name
	})
}

// sortArtifacts puts the artifacts in the order the trace table reads.
//
//	By the level's place in HeaderASPICE, which is the order the trace table
//	puts its columns in: the level values an artifact carries are exactly the
//	entries of that header. Project first, so a vehicle
//	project's own artifacts stand together, then the level, then what tells two
//	artifacts of one level apart.
//
//	The generator writes them in a different order - SYS.1, VAL.1 TC, SYS.2,
//	SYS.5 TC, which is the V pairing of a level with the level that verifies it
//	- and no column holds that pairing.

// ScopedReduced is the scope's objects, reduced, of the types this set names.
//
//	The scope is what those two routes narrow by, which is not the same for
//	both: GetComponentStates filters by release and library, GetStates charts
//	over every library of the vehicle project and cannot. So the organization
//	and the vehicle project's projects, and no more - the narrower half is the
//	caller's own filter.
func (b Branch) ScopedReduced(scope FilterTrace, types ReadTypes) (SyntheticDataModel, error) {

	read, err := b.readScopeOf(scope)
	if err != nil {
		return SyntheticDataModel{}, err
	}

	if b.storage == nil || b.storage.client == nil {
		return SyntheticDataModel{}, &ReadError{
			Err: fmt.Errorf("no connection; call InitDatabases first")}
	}
	data, err := b.storage.ReadScopedReduced(read, types)
	if err != nil {
		return SyntheticDataModel{}, &ReadError{Err: err}
	}
	return data, nil
}

// Hierarchy is organization -> rproject -> {releases, lprojects}, names only.
//
//	Four queries and no requirement: 101 ms on a small branch, against the
//	4.638 s of reading the whole one, and the same five lists a client picks
//	from - Test_ReadHierarchy_NamesWhatTheWholeOneNames holds that.
//
//	The releases come back empty, which is the difference. GetFunctions,
//	GetFeatures and the stream list read the roots of a release, and they ask
//	Roots for them.
func (b Branch) Hierarchy() ([]Organization, error) {

	if b.storage == nil || b.storage.client == nil {
		return nil, &ReadError{
			Err: fmt.Errorf("no connection; call InitDatabases first")}
	}

	data, err := b.storage.ReadHierarchy()
	if err != nil {
		return nil, &ReadError{Err: err}
	}
	return HandedHierarchy(data.Organizations), nil
}

// Header is the trace table's head this branch holds for a vehicle project.
//
//	One query on (organization, project), which the Header table is indexed
//	for, and not a walk of the hierarchy: the head is one project's and the
//	hierarchy is a read of every scope of every organization.
//
//	A project with no row gets the columns of HeaderASPICE. Not an error and
//	not an empty head: an empty head is a table with no columns, and a branch
//	written before the Header table existed holds no row - which is every
//	branch written until 2026-10-14. Filling it is what makes a head a
//	project's own.
//
// @implements SR_36@1.1.1
func (b Branch) Header(organization, rproject string) ([]EdgedbHeader, error) {

	if b.storage == nil || b.storage.client == nil {
		return nil, &ReadError{
			Err: fmt.Errorf("no connection; call InitDatabases first")}
	}

	columns, err := b.storage.ReadHeader(organization, rproject)
	if err != nil {
		return nil, &ReadError{Err: err}
	}
	if len(columns) == 0 {
		return ColumnsOfHeader(HeaderASPICE)
	}

	return completeHead(columns)
}

// completeHead is the rows of a head as a branch stores them, made into the
// columns a head answers.
//
//	A row holds the key, the name, the place and the prefix; what the key
//	says - the kind, the column it verifies and the views - is not stored,
//	because it would be a second place to keep in step. ColumnsOfHeader puts
//	it on, which is what the generated tree's head goes through as well.
//
//	Branch.Header handed the rows out as they were read until 2026-10-16.
//	While a branch held no rows that went unseen - the fallback above goes
//	through ColumnsOfHeader - and from the first branch written with its
//	heads every column came without its kind, so the viewer's level selects,
//	which read the kind, were empty on the live stack.
func completeHead(stored []EdgedbHeader) ([]EdgedbHeader, error) {

	named := make([]NamedColumn, 0, len(stored))
	for _, row := range stored {
		named = append(named, NamedColumn{Key: row.Key, Name: row.Name})
	}
	columns, err := ColumnsOfHeader(named)
	if err != nil {
		return nil, err
	}

	//	the prefix the project wrote, where it wrote one
	//
	//	The prefix is what a project calls the keys of a level, as the name
	//	is what it calls the level: UN for r1 in treporting, KuFu in the
	//	generated data. Read off the key it was the generated data's for
	//	every project, since 2026-11-13 a stored one stands. An empty one
	//	keeps the key's.
	for i, row := range stored {
		if i < len(columns) && row.Prefix != "" {
			columns[i].Prefix = row.Prefix
		}
	}

	//	whether the column is verified, as the project wrote it
	//
	//	Stored and not read off the key: the configuration says it. Without
	//	this the rebuilt column would keep columnOfKey's true, and PROC would
	//	miss a test again.
	for i, row := range stored {
		if i < len(columns) {
			columns[i].VerificationMethod = row.VerificationMethod
		}
	}
	return columns, nil
}

// Roots is the roots of one release, with the testcases hanging on them.
func (b Branch) Roots(scope FilterTrace) ([]*EdgedbRequirement, error) {

	if b.storage == nil || b.storage.client == nil {
		return nil, &ReadError{
			Err: fmt.Errorf("no connection; call InitDatabases first")}
	}

	read, err := b.readScopeOf(scope)
	if err != nil {
		return nil, err
	}

	//	the release, which is what a requirement calls its baseline
	//
	//	Left out until it was measured: without it this answered the roots of
	//	every release of the project and read every testcase of them with it -
	//	3.6 s for a configuration against 300 ms, and Memory.Roots answers one
	//	release. The nineteen-route comparison did not catch it, because the
	//	functions and features of small are the same in every release.
	read.Release = scope.Release

	roots, err := b.storage.ReadRoots(read)
	if err != nil {
		return nil, &ReadError{Err: err}
	}
	return HandedRoots(roots), nil
}

// Tree is the requirement tree of one release, narrowed to one library.
//
//	The roots of the scope and everything the scope holds under them, which is
//	five filtered queries where it was the whole branch until 2026-10-13.
//
//	The library narrows the read, which it did not until the same day: a filter
//	on equality would drop the architecture above the delivery, which carries no
//	library, and the rule turns on the level rather than on the library alone -
//	see ReadScope.Library. It is worth a read of its own -
//	for one library of small, 8,310 requirements of 23,510 and 7,655 testcases
//	of 83,866 - and it leaves nothing for a pass afterwards to drop.
func (b Branch) Tree(scope FilterTrace) ([]*EdgedbRequirement, error) {

	read, err := b.readScopeOf(scope)
	if err != nil {
		return nil, err
	}
	read.Release = scope.Release
	read.Library = scope.Library
	read.Libraries = scope.Libraries

	data, err := b.scoped(read)
	if err != nil {
		return nil, err
	}
	if len(data.Requirements) == 0 {
		return nil, nil
	}

	//	the roots of what came back
	//
	//	Found here and not asked of the server: the rows are in hand, and
	//	"not exists .childOf" is the one filter no index can serve. A root is
	//	a requirement no other requirement in this scope has in its parentOf,
	//	which is what hierarchyOf reads too.
	child := map[geltypes.UUID]bool{}
	for _, requirement := range data.Requirements {
		for _, under := range requirement.ParentOf {
			child[under.ID] = true
		}
	}
	var roots []*EdgedbRequirement
	for _, requirement := range data.Requirements {
		if !child[requirement.ID] {
			roots = append(roots, requirement)
		}
	}

	//	and no narrowing after the read, because the read was narrow
	//
	//	cloneTree does two things for Memory: it copies the process-wide tree,
	//	because the processing downstream writes into what it is handed, and it
	//	drops what does not belong to the library. A branch needs neither. The
	//	rows are this request's own, and read.Library left the other libraries
	//	in the storage - a link to a row that did not come back hangs on
	//	nothing, so the tree is narrow where it was stitched.
	//
	//	The roots are found after that filter, so a requirement whose parent
	//	belongs to another library is a root here where cloneTree would have
	//	dropped it with the parent. On generated data that is the same set: only
	//	SWE.3 and the SWE test levels are per library, and nothing hangs under
	//	SWE.3.
	return roots, nil
}

// readScopeOf is the scope a route's filter names, as a read can express it.
//
//	The projects are the vehicle project and its subsystems, because a release
//	holds the work of both: a filter on the vehicle project alone drops every
//	subsystem row. The hierarchy is read for them, which is 101 ms.
func (b Branch) readScopeOf(scope FilterTrace) (ReadScope, error) {

	read := ReadScope{Organization: scope.Organization}

	if scope.RProject == "" || scope.RProject == "*" {
		return read, nil
	}

	organizations, err := b.Hierarchy()
	if err != nil {
		return read, err
	}
	for name := range ProjectsOfRProject(organizations, scope.RProject) {
		read.Projects = append(read.Projects, name)
	}
	return read, nil
}

// scoped reads one scope and wraps what goes wrong.
func (b Branch) scoped(read ReadScope) (SyntheticDataModel, error) {

	if b.storage == nil || b.storage.client == nil {
		return SyntheticDataModel{}, &ReadError{
			Err: fmt.Errorf("no connection; call InitDatabases first")}
	}

	data, err := b.storage.ReadScoped(read)
	if err != nil {
		return SyntheticDataModel{}, &ReadError{Err: err}
	}
	return data, nil
}

// Branch is a Source, which the compiler checks here and not at a call site.
var _ Source = Branch{}

// Describe says which branch this reporter answers from.
//
//	The branch alone. The instance is named by an options file that holds a
//	password, and the host and the user the connection was made as belong in
//	the log - see Source.Describe.
func (b Branch) Describe() string {

	if b.storage == nil {
		return "gel:"
	}
	return "gel:" + b.storage.opts.Branch
}

// CompleteHead is completeHead for a store outside this package that holds
// the head as a branch does, one row per column - see sqlstore.
func CompleteHead(stored []EdgedbHeader) ([]EdgedbHeader, error) { return completeHead(stored) }
