package storage

import (
	"sync/atomic"
)

//
// Where the data comes from, as the reporters see it.
//
//	A reporter asks its Source for rows and does the rest itself:
//
//	    Get*            the answer of a route: a table, a csv, a tree
//	      |
//	    Source          the rows of the scope - one implementation per storage
//	      |
//	    storage         edgedb, per request | memory, filled at startup
//
//	The line matters because only the top and the bottom differ. What a route
//	makes of its rows - the states, the sort keys, the counting, the trace -
//	is the same whether the rows came out of a branch or out of a tree in
//	memory, and it stays in one place. What differs is the reading, and that
//	is this interface.
//
//	There is one Source per process. Which one is a decision of the run, see
//	the reporter: generated data and a json file
//	are read once at startup into memory, a gel branch is read per request.
//

// Source is the rows a reporter answers from.
//
//	Every method may fail, because one implementation of it talks to a server
//	over a network. A memory source cannot fail and says so by never returning
//	an error - which is not a reason to leave the error out of the signature:
//	the caller that ignores it would be the one that cannot report "the
//	instance went away".
//
//	Which methods take a filter and which do not is not a matter of taste. A
//	method narrows by what *every* one of its callers narrows by, and no
//	further - a filter pushed down past one caller that does not want it drops
//	rows, and an answer short of rows looks exactly like an answer.
//
//	Counted over the eleven Get* on 2026-10-12:
//
//	    Artifacts       4 readers, all four filter on organization
//	    Systems         1 reader,  filters on organization
//	    Requirements    3 readers, all three filter on organization
//	    Projects        2 readers, one of them reads every row
//	    Baselines       6 readers, four of them read every row
//	    Components      2 readers, one of them reads every row
//
//	The readers that take everything are the ones building a map out of the
//	links - childOf out of parentOf, a baseline's deliveries, a project's
//	subsystems. Nothing says a link stays inside one organization, so the map
//	has to be built over all of them and then read with a key that names one.
//
// @implements SR_38@1.1.1, SR_45@1.1.1
type Source interface {

	//	Hierarchy is organization -> rproject -> {releases, lprojects}.
	//
	//	No filter: GetConfiguration answers the lists a client picks from, so
	//	it needs the names of every scope and not the one already picked.
	//
	//	The names and spans alone, nothing that hangs on a release or a
	//	library and no head - see HandedHierarchy, which every mode answers
	//	through.
	Hierarchy() ([]Organization, error)

	//	the flat lists, in the order the storage holds them
	//
	//	The order is part of the contract. Several Get* sort what they return
	//	and several do not, and the ones that do not answer in this order -
	//	changing it changes a table without changing a number in it.
	//
	//	Components and artifacts are the objects the tree is made of, not
	//	copies of them: GetArtifacts hands them to the client as they are.
	//
	//	Projects, baselines and systems are copies with the links each
	//	carries one step deep and no other - a project its subsystems, its
	//	baselines and its systems, a baseline the libraries it delivered and
	//	the projects it is assigned to, a system none - the same in every
	//	mode, see HandedProjects. A reader
	//	finds a linked object in the list by what names it, not by pointer.
	Projects() ([]*EdgedbProject, error)
	Baselines() ([]*EdgedbBaseline, error)
	Components() ([]*EdgedbComponent, error)
	Systems(organization string) ([]*EdgedbSystem, error)
	Artifacts(organization string) ([]*EdgedbArtifact, error)

	//	Tree is the requirement tree of one release, narrowed to one library.
	//
	//	The one method that takes the whole scope, because it is the one whose
	//	answer is a shape rather than a list: the roots of that release with
	//	everything under them, and below SWE.3 only what that library carries.
	//
	//	The memory implementation copies. That is not a precaution against
	//	writing into a shared tree - though it is also that, since the
	//	filtering in GetRequirements writes into what it is given - it is the
	//	release-and-library assignment itself, which the processing after it
	//	rests on. A branch does the same assignment in the query.
	Tree(scope FilterTrace) ([]*EdgedbRequirement, error)

	//	Roots is the roots of one release, with the testcases hanging on them.
	//
	//	The three readers of it - GetFunctions, GetFeatures and the stream list
	//	- read one level off a root: its function, its feature, the platforms
	//	and launches it names, and the library and stream of each testcase
	//	under it. None of them descends, and the roots are copies that carry
	//	their tests one step deep and no other link - see HandedRoots.
	//
	//	It is a method and not a walk of the hierarchy because of what that
	//	cost: the hierarchy used to carry these requirements, so answering the
	//	lists a client picks from meant reading every requirement, every
	//	testcase and every testresult of a branch. 4.638 s against 101 ms.
	Roots(scope FilterTrace) ([]*EdgedbRequirement, error)

	//	Carried is the function, feature and priority the objects of some
	//	levels carry in one scope, each combination once, in no order.
	//
	//	The objects Tree hands over and not one more or less: the lists of
	//	the filters offer what the tabs show. The levels are the names the
	//	objects store the level under, and of the type that carries it -
	//	see TypesOfKey; no level is the roots of the scope.
	//
	//	A method of its own and not a walk of Tree because of what that
	//	cost: Tree reads the links and builds the tree for three fields of it,
	//	3.4 s per list on large.
	Carried(scope FilterTrace, levels []string, of ReadTypes) ([]Carried, error)

	//	Hazards is the hazards of the release this scope names, h1, each
	//	with its measures (h2) in ParentOf.
	//
	//	A measure's Controls are the SYS.1 requirements it asks for, carrying
	//	at least what names one within a release - see RequirementIdentity.
	//	A trace that starts at a hazard finds each of them in Tree's answer by
	//	that, so the library narrowing and the copy stay Tree's. Read only:
	//	Memory answers the tree it holds.
	Hazards(scope FilterTrace) ([]*EdgedbHazard, error)

	//	Normatives is the clauses of the release this scope names, n1.
	//
	//	The requirements that address a clause come with what names each
	//	within the release, the way a measure's Controls do: the compliance
	//	route finds each in Tree's answer by that. Read only.
	Normatives(scope FilterTrace) ([]*EdgedbNormative, error)

	//	ScopedReduced is the objects of a scope, with the fields the two
	//	maturity routes read and the types this set names.
	//
	//	It answers a model and not one list, because it reads more than one
	//	type: a method called RequirementsReduced read requirements, testcases
	//	and testresults and answered the requirements alone, with the other two
	//	hanging on them as links. The name said one thing and the work was
	//	another, and GetComponentStates - which follows no such link - paid
	//	2.712 s of a 3.313 s read for data it never touched.
	//
	//	So the set says what is read and the answer carries it. GetStates asks
	//	for all three because it walks requirement -> testedBy -> resultOf;
	//	GetComponentStates asks for the requirements alone.
	//
	//	Which fields, and the reason it is the same type partly filled rather
	//	than a type of its own, is written out at ReadScopedReduced. A caller
	//	that needs a field outside the list adds it there; reading it and
	//	getting "" is the one thing that must not happen quietly.
	//
	//	Memory answers whole objects whatever the set says, because it has them
	//	and reducing a tree in memory saves nothing. So the two implementations
	//	differ in what they leave at zero, and the comparison between them is
	//	what holds that no route reads one of those fields.
	ScopedReduced(scope FilterTrace, types ReadTypes) (SyntheticDataModel, error)

	//	Describe says which data this process answers from, for /version.
	//
	//	    mem=medium          generated, and which preset
	//	    file=/data/x.json   read from that json
	//	    gel:testdata        read from that gel branch, per request
	//
	//	A gel branch said "db:" until 2026-11-26, when sqlite, mysql and pg
	//	joined it as stores: the store is named, gel among them.
	//
	//	The source says it rather than the startup options, so the answer comes
	//	from the thing that is actually being read. A reporter started with -fo
	//	and silently falling back to a generated tree would say "gel:" and be wrong,
	//	and the two trees hold data of the same shape - which is how an hour
	//	went on 2026-10-12 before -fo was made to clear the default of
	//	-synthetic.
	//
	//	The branch and not the instance: the options file holds a password and
	//	its path, the host and the user the reporter connected as are the log's
	//	business and not a client's.
	//
	//	No error. A source that cannot say what it is has nothing to report
	//	that a failing read would not report better.
	Describe() string

	//	Header is the trace table's head of one rproject.
	//
	//	The one place the head comes from. It stood in four until 2026-10-14 -
	//	a constant, the json tags of ReactTraceRow, the positions in setValue
	//	and the viewer's own column list - and the two trace routes read the
	//	constant directly, so the head of the project that was asked for was
	//	never looked at.
	//
	//	A method of its own and not a walk of Hierarchy(): the head is one
	//	project's and the hierarchy is every scope of every organization, which
	//	on a branch is a read of its own. The routes need the one.
	//
	//	The columns and not the comma-separated string, because a column is
	//	more than its name: it carries the key its cell travels under and the
	//	views it stands in, and both used to sit in the viewer. HeaderOfColumns
	//	spells the string for the callers that read one.
	//
	//	A project that names no head gets the columns of HeaderASPICE, which is
	//	what every project had when that constant was the only head there was.
	Header(organization, rproject string) ([]EdgedbHeader, error)

	//	LevelCounts is the levels one rproject's data carries, with
	//	how many objects carry each.
	//
	//	The other half of the check that the data and the head agree: a level
	//	the head does not name resolves to no column, and every object of it
	//	falls out of every answer. Head.UnmappedLevels compares the two.
	LevelCounts(organization, rproject string) (map[string]int, error)

	//	Counts is how many objects of each type the source holds - what
	//	/api/v1/version answers beside Describe.
	Counts() (ObjectCounts, error)
}

// ReadError says that a read failed, as against data that came back wrong.
//
//	Two different failures travel on one error channel out of the Get*: a
//	source that cannot be reached, and a tree that cannot be walked. The second
//	one has been there since cloneTree was written - a cycle in the requirements
//	is logged and the answer is still served, see Test_GetRequirements_CloneError
//	- and the first arrived on 2026-10-12 with reading per request.
//
//	Told apart because they deserve opposite answers. A cycle in the data is
//	worth logging and answering around; an unreachable instance answered around
//	is an empty table with status 200, which a client cannot tell from a release
//	that holds nothing.
//
//	Wrapped by the implementation and not by its callers. There are twenty
//	places in the Get* that pass a read error upwards and one place per Source
//	that produces one, so the wrapping belongs at the bottom - a caller that
//	forgot to wrap would turn a 503 back into a logged line.
//
// @implements SR_46@1.1.1
type ReadError struct{ Err error }

func (e *ReadError) Error() string { return "cannot read the source: " + e.Err.Error() }

func (e *ReadError) Unwrap() error { return e.Err }

// Data is the source this process answers from.
//
//	A package variable and not an argument through eleven Get* and thirteen
//	handlers, for the same reason SyntheticData was one: it is set once, at
//	startup, and no request chooses it.
var Data Source = Memory{}

// dataPending says the source is still being filled and must not be read.
//
//	Reading it while it is being filled is two faults at once. The tree is
//	built in place, so a read sees part of it and answers numbers that look
//	like an answer; and Data itself is assigned at the end, which a concurrent
//	read of an interface value makes a race.
//
//	Both are closed by refusing before Data is touched at all - see
//	the reporter's refusal while data is pending. The flag is atomic so
//	the refusal is the synchronisation as well: the store of false is a
//	release and the load that sees it an acquire, so everything the filling
//	wrote is visible to the request that is let through.
//
//	Ready by default. A process that fills the source before it serves - which
//	is every one but reporter-trace since 2026-10-14 - and every test that
//	sets SyntheticData by hand needs no call. Only a server that serves first
//	says it is pending, which is where that decision belongs.
var dataPending atomic.Bool

// SetDataPending says whether the source is still being filled.
func SetDataPending(pending bool) {

	dataPending.Store(pending)
}

// DataIsPending says the source cannot be read yet.
func DataIsPending() bool {

	return dataPending.Load()
}

// Memory answers out of SyntheticData, the tree read at startup.
//
//	Generated by CreateSyntheticData or read from json by SyntheticDataModel.Read.
//	Neither can change while the process runs, so there is nothing to re-read and
//	no error to report.
//
//	It holds no reference to the tree. SyntheticData is replaced whole at
//	startup, so a Memory captured before that would answer out of an empty one.
//
// @implements SR_44@1.1.1
type Memory struct {

	//	what filled the tree, as /version reports it
	//
	//	Memory cannot work it out for itself - a generated tree and one read
	//	from json are the same tree - so prepareData says which, and an empty
	//	one answers "mem" rather than guessing.
	From string
}

func (m Memory) Describe() string {

	if m.From == "" {
		return "mem"
	}
	return m.From
}

func (Memory) Hierarchy() ([]Organization, error) {

	return HandedHierarchy(SyntheticData.Organizations), nil
}

// Header is the head the generated tree carries for this rproject.
//
//	Out of the hierarchy it already holds, which is where CreateSyntheticData
//	puts it - no read and no second copy. The tree stores the head as a
//	string, so the columns are spelled out of it here: the key and the views
//	of each one are known, see ColumnsOfHeader.
//
//	A project the tree does not have gets HeaderASPICE rather than an error:
//	the routes refuse an unknown project on their own, and answering no
//	columns would be a table with no columns for a project that is simply not
//	in this preset.
//
// @implements SR_36@1.3.1
func (Memory) Header(organization, rproject string) ([]EdgedbHeader, error) {

	header := DefaultHeader
	for _, organizationOfTree := range SyntheticData.Organizations {
		if organizationOfTree.Name != organization {
			continue
		}
		for _, project := range organizationOfTree.RProjects {
			if project.Name == rproject && len(project.Header) > 0 {
				header = project.Header
			}
		}
	}

	return ColumnsOfHeader(header)
}

func (Memory) Projects() ([]*EdgedbProject, error) {

	return HandedProjects(SyntheticData.Projects), nil
}

func (Memory) Baselines() ([]*EdgedbBaseline, error) {

	return HandedBaselines(SyntheticData.Baselines), nil
}

func (Memory) Components() ([]*EdgedbComponent, error) {

	return SyntheticData.Components, nil
}

func (Memory) Systems(organization string) ([]*EdgedbSystem, error) {

	var out []*EdgedbSystem
	for _, system := range SyntheticData.Systems {
		if system.Organization == organization {
			out = append(out, system)
		}
	}
	return HandedSystems(out), nil
}

func (Memory) Artifacts(organization string) ([]*EdgedbArtifact, error) {

	var out []*EdgedbArtifact
	for _, artifact := range SyntheticData.Artifacts {
		if artifact.Organization == organization {
			out = append(out, artifact)
		}
	}
	return out, nil
}

// Requirements is every requirement of one organization, whole.
//
//	Not on the Source interface since 2026-10-13: the two routes that read
//	requirements read them reduced, so an interface method for the full shape
//	was a name nothing called. It stays here because RequirementsReduced is
//	this, for a tree that has every field already.
func (Memory) Requirements(organization string) ([]*EdgedbRequirement, error) {

	var out []*EdgedbRequirement
	for _, requirement := range SyntheticData.Requirements {
		if requirement.Organization == organization {
			out = append(out, requirement)
		}
	}
	return out, nil
}

// Roots is the roots of the release this scope names.
//
//	The tree in memory has them hanging in the release already - the generator
//	appends them there - so this is the walk Tree does, without the copy. The
//	copy is for a caller that writes into what it is given, and the three
//	readers of this one do not.
func (Memory) Roots(scope FilterTrace) ([]*EdgedbRequirement, error) {

	for o := range SyntheticData.Organizations {
		if SyntheticData.Organizations[o].Name != scope.Organization {
			continue
		}
		for p := range SyntheticData.Organizations[o].RProjects {
			if SyntheticData.Organizations[o].RProjects[p].Name != scope.RProject {
				continue
			}
			for r := range SyntheticData.Organizations[o].RProjects[p].Releases {
				release := &SyntheticData.Organizations[o].RProjects[p].Releases[r]
				if release.Name == scope.Release {
					return HandedRoots(release.Requirements), nil
				}
			}
		}
	}
	return nil, nil
}

// ScopedReduced is the whole objects, whatever the set says: a tree in memory
// has every field and every link already, and leaving some out would cost a
// copy to save nothing.
func (m Memory) ScopedReduced(scope FilterTrace, types ReadTypes) (SyntheticDataModel, error) {

	requirements, err := m.Requirements(scope.Organization)
	if err != nil {
		return SyntheticDataModel{}, err
	}

	var data SyntheticDataModel
	if types.has(TypeRequirement) {
		data.Requirements = requirements
	}
	if types.has(TypeHazard) {
		data.Hazards = m.hazardsOf(scope.Organization)
	}
	if types.has(TypeCode) {
		for _, code := range SyntheticData.Codes {
			if code.Organization == scope.Organization {
				data.Codes = append(data.Codes, code)
			}
		}
	}
	if types.has(TypeNormative) {
		for _, clause := range SyntheticData.Normatives {
			if clause.Organization == scope.Organization {
				data.Normatives = append(data.Normatives, clause)
			}
		}
	}

	//	the testcases and the testresults as lists, gathered from the tree
	//
	//	A branch answers them as lists because that is how they are read; a
	//	tree in memory has them hanging on their parents. Both have to answer
	//	the same shape, or the route that walks one list would need a second
	//	walk for the other source - which is the thing an interface is for.
	//
	//	Collected by pointer: a testcase hangs under every requirement tested
	//	by it, so a walk offers the same one more than once.
	if types.has(TypeTestcase) || types.has(TypeTestresult) {
		seenTestcase := map[*EdgedbTest]bool{}
		seenTestresult := map[*EdgedbTestresult]bool{}
		for _, requirement := range requirements {
			for _, testcase := range requirement.TestedBy {
				if !seenTestcase[testcase] {
					seenTestcase[testcase] = true
					if types.has(TypeTestcase) {
						data.Testcases = append(data.Testcases, testcase)
					}
				}
				if !types.has(TypeTestresult) {
					continue
				}
				for _, testresult := range testcase.ResultOf {
					if !seenTestresult[testresult] {
						seenTestresult[testresult] = true
						data.Testresults = append(data.Testresults, testresult)
					}
				}
			}
		}
	}

	return data, nil
}

// @implements SR_40@1.1.1
func (Memory) Tree(scope FilterTrace) ([]*EdgedbRequirement, error) {

	//	the release this scope names, found by walking to it
	//
	//	Four names deep and not a lookup, because that is the shape the tree
	//	has: a release belongs to an rproject of an organization, and two
	//	rprojects of one organization may name a release alike - both
	//	had an "R110" until 2026-12-03.
	for o := range SyntheticData.Organizations {
		if SyntheticData.Organizations[o].Name != scope.Organization {
			continue
		}
		for p := range SyntheticData.Organizations[o].RProjects {
			if SyntheticData.Organizations[o].RProjects[p].Name != scope.RProject {
				continue
			}
			for r := range SyntheticData.Organizations[o].RProjects[p].Releases {
				release := &SyntheticData.Organizations[o].RProjects[p].Releases[r]
				if release.Name != scope.Release {
					continue
				}
				return cloneTree(release.Requirements, scope.LibrariesOf())
			}
		}
	}

	//	no such release is no rows and not an error
	//
	//	An unknown filter selects nothing, which every other method here does
	//	too - GetConfiguration says the same about its own selection. An error
	//	would be read as a failed read and answered 503.
	return nil, nil
}
