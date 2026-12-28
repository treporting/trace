package storage

//
// Reading what a route asks for, and not the branch.
//
//	ReadSyntheticData reads everything: sixteen queries, 4 s on a small branch,
//	279 MB in memory. It is right for a reporter that was given a branch at
//	startup and wrong for one that answers per request, and it is what the
//	three expensive Source methods used until 2026-10-13.
//
//	So three narrow reads, one per thing a route actually wants:
//
//	    ReadHierarchy    the names a client picks from, and nothing under them
//	    ReadRoots        the roots of one release, with their testcases
//	    ReadScoped       the requirements of one scope, with their tests
//
//	Each filters in EdgeQL. A filter on a property is cheap - 17 to 41 ms for
//	a scope of 400 rows out of 23,510 - and default.gel indexes the four a
//	scope names since the same day.
//

import (
	"fmt"
	"sort"
	"strings"

	"github.com/geldata/gel-go/geltypes"
)

// ReadScope is what a route narrows by, as a read can express it.
//
//	Only the four a requirement carries as properties. The level, the feature,
//	the function and the three platform keys are narrowings the processing does
//	- some of them per line of a field - and a read that took them would answer
//	less than the processing needs.
//
//	An empty field is no narrowing, not a narrowing to the empty value: a
//	requirement above SWE.3 carries no library, so a scope that named one would
//	drop the architecture above the delivery.
type ReadScope struct {
	Organization string

	//	the projects a requirement may belong to
	//
	//	An rproject and its subsystems, because a release holds the work
	//	of both: hierarchyOf places a requirement under the rproject its
	//	own project belongs to, so filtering on the rproject alone drops
	//	every subsystem row. ProjectsOfRProject answers the set.
	Projects []string

	//	the release of a requirement, a test, a hazard, a normative or code
	Release string

	//	the delivery of a subsystem, SWE.3 and below
	//
	//	Not an equality, and not "this library or none" either. The rule turns
	//	on the level:
	//
	//	    written per library    SWE.3 and the SWE test levels: the library
	//	                           is this library. It cannot be absent - the
	//	                           work is checked in per delivery, so a row
	//	                           with no library belongs to no delivery and
	//	                           so to no baseline. InNoBaseline.
	//	    not                    SYS.*, SWE.1, SWE.2, Vehicle: no library,
	//	                           and the release holds them whichever
	//	                           delivery is being looked at.
	//
	//	wantTestcase and wantTestresult say this in Go. wantRequirement says
	//	less: it keeps an SWE.3 row with no library, which the rule drops. No
	//	generated branch holds one - measured, 0 of 15,600 - so the two agree
	//	on this data and would differ on a branch that had one.
	Library string
	//	the libraries a star stands for, each lproject with its own - see
	//	FilterTrace.Libraries; read only where Library is the star
	Libraries map[string]string
}

// where is the scope as an EdgeQL filter, or "" where it narrows nothing.
//
//	of names the type whose rows are being selected, because the library
//	clause asks about the level and the levels written per library differ by
//	type. For a link table it is the type the links hang off.
func (scope ReadScope) where(of ReadTypes) string {

	var parts []string
	if scope.Organization != "" && scope.Organization != "*" {
		parts = append(parts, "."+"organization = "+quoted(scope.Organization))
	}
	if len(scope.Projects) > 0 {
		var names []string
		for _, name := range scope.Projects {
			names = append(names, quoted(name))
		}
		sort.Strings(names)
		parts = append(parts, ".project in {"+strings.Join(names, ", ")+"}")
	}
	if scope.Release != "" && scope.Release != "*" {
		parts = append(parts, ".release = "+quoted(scope.Release))
	}
	if scope.Library != "" && (scope.Library != "*" || len(scope.Libraries) > 0) {
		parts = append(parts, scope.libraryFilter(of))
	}

	if len(parts) == 0 {
		return ""
	}
	return " filter " + strings.Join(parts, " and ")
}

// libraryFilter is this library at a level written per library, or none at a
// level that is not.
//
//	The narrowing the processing used to do in Go after the read - cloneTree
//	copied the tree and dropped what did not belong to the library. A branch
//	reads its own rows per request, so there is nothing to copy, and a read
//	that leaves the rows out needs no pass that drops them: the stitching only
//	hangs a link whose other end came back.
func (scope ReadScope) libraryFilter(of ReadTypes) string {

	mine := ".library = " + quoted(scope.Library)
	if scope.Library == "*" {
		var each []string
		for _, library := range LProjectsByLibrary(scope.Libraries) {
			var projects []string
			for _, project := range library.LProjects {
				projects = append(projects, quoted(project))
			}
			each = append(each, "(.library = "+quoted(library.Name)+
				" and .project in {"+strings.Join(projects, ", ")+"})")
		}
		mine = "(" + strings.Join(each, " or ") + ")"
	}

	perLibrary := perLibraryLevels(of)
	if len(perLibrary) == 0 {
		return "(" + mine + " or .library = '')"
	}
	return "(" + mine + " or (.library = '' and .level not in {" +
		strings.Join(perLibrary, ", ") + "}))"
}

// perLibraryLevels are the levels of one type that a library is written at.
//
//	Out of keyColumns, so a level that becomes per library is carried
//	here by changing one field and not by remembering this filter. Seven of
//	the nineteen are: SWE.3, and the SWE test levels.
func perLibraryLevels(of ReadTypes) []string {

	var names []string
	for _, name := range PerLibraryLevels(of) {
		names = append(names, quoted(name))
	}
	sort.Strings(names)
	return names
}

// PerLibraryLevels are the levels of one type a library is written at, by
// name and by key, unquoted - for a store that builds its own filter.
//
//	The key and the name of each: a branch written since 2026-10-17 carries
//	keys, one written before it the table's names.
func PerLibraryLevels(of ReadTypes) []string {

	var names []string
	for _, column := range SyntheticHead() {
		if IsPerLibrary(column.Key) && TypesOfKey(column.Key) == of {
			names = append(names, column.Name, column.Key)
		}
	}
	sort.Strings(names)
	return names
}

// quoted is a value in an EdgeQL string literal.
//
//	Single quotes doubled, which is how EdgeQL escapes them, and a backslash
//	doubled with it. The values here are organization, project, baseline and
//	library names out of a filter a client sent, so they are not this service's
//	to trust - and write.go built its filters by concatenation for a year
//	without saying anything about it.
func quoted(value string) string {

	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `'`, `\'`)
	return "'" + value + "'"
}

// ReadHierarchy is organization -> rproject -> {releases, lprojects}, names only.
//
//	Four queries and no requirement: the projects with the tree they are cut
//	along, and the baselines with their spans. 90 ms on a small branch against
//	the 4 s of a whole one.
//
//	The releases come back with no requirements under them, which is the
//	difference from what ReadSyntheticData builds. GetConfiguration reads the
//	names; GetFunctions, GetFeatures and the stream list read the roots and ask
//	ReadRoots for them.
func (s *Storage) ReadHierarchy() (data SyntheticDataModel, err error) {

	if s.client == nil {
		return data, fmt.Errorf("no connection; call InitDatabases first")
	}

	var projects []EdgedbProject
	var baselines []EdgedbBaseline
	for _, read := range []struct {
		what  string
		query string
		into  interface{}
	}{
		{"projects", readProjects, &projects},
		{"baselines", readBaselines, &baselines},
	} {
		if err = s.client.Query(s.ctx, read.query, read.into); err != nil {
			return data, fmt.Errorf("reading the %s: %w", read.what, err)
		}
	}

	for i := range projects {
		data.Projects = append(data.Projects, &projects[i])
	}
	for i := range baselines {
		data.Baselines = append(data.Baselines, &baselines[i])
	}

	projectByID := make(map[geltypes.UUID]*EdgedbProject, len(data.Projects))
	for _, project := range data.Projects {
		projectByID[project.ID] = project
	}

	subsystems, err := s.linkTable("project tree", readSubsystems)
	if err != nil {
		return data, err
	}
	for _, project := range data.Projects {
		for _, id := range subsystems[project.ID] {
			if found, there := projectByID[id]; there {
				project.ParentOf = append(project.ParentOf, found)
			}
		}
	}

	data.Organizations = hierarchyOf(&data)
	return data, nil
}

// linkTable reads one link table as source id -> target ids.
func (s *Storage) linkTable(what, query string) (map[geltypes.UUID][]geltypes.UUID, error) {

	var rows []linksOf
	if err := s.client.Query(s.ctx, query, &rows); err != nil {
		return nil, fmt.Errorf("reading the %s: %w", what, err)
	}

	out := make(map[geltypes.UUID][]geltypes.UUID, len(rows))
	for _, row := range rows {
		for _, target := range row.Targets {
			out[row.ID] = append(out[row.ID], target.ID)
		}
	}
	return out, nil
}

// ReadRoots is the roots of one release, with the testcases hanging on them.
//
//	A root is a requirement that is nobody's child, which is a question about a
//	link and cannot be indexed - "cannot use SET OF operator 'std::EXISTS' in
//	an index expression". Narrowed by a scope first it is asked of hundreds of
//	rows instead of tens of thousands, and the scope itself is indexed.
//
//	The testcases come with them because the stream list reads them: for each
//	root, the library and the stream of every testcase under it. Their results
//	do not, because nothing on this path reads one.
func (s *Storage) ReadRoots(scope ReadScope) (roots []*EdgedbRequirement, err error) {

	if s.client == nil {
		return nil, fmt.Errorf("no connection; call InitDatabases first")
	}

	//	the roots by the property, not by the link
	//
	//	"not exists .childOf" was 188 ms over 23,510 rows and cannot be
	//	indexed; asking it from the other side with
	//	"not exists .<parentOf[is Requirement]" is 315 ms. is_root is a
	//	property, it is in the scope's index, and it stays right whether or not
	//	the reverse link was written at all - which is what -back-reference
	//	decides.
	where := scope.where(TypeRequirement)
	rootFilter := " filter .is_root"
	if where != "" {
		rootFilter = where + " and .is_root"
	}

	var rows []EdgedbRequirement
	query := "select Requirement { id, " + shapeRequirement + " }" + rootFilter + " order by .object_id"
	if err = s.client.Query(s.ctx, query, &rows); err != nil {
		return nil, fmt.Errorf("reading the roots: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil
	}

	for i := range rows {
		roots = append(roots, &rows[i])
	}

	//	the testcases of the scope, and the links from these roots to them
	//
	//	The testcases are read by the same scope rather than through the link,
	//	because a filter that walks a link is the expensive one: 1,091 testcases
	//	selected over .testFor cost 1,578 ms where all 83,866 unfiltered cost
	//	737 ms. A scope of them is a property filter and cheap.
	var testcaseRows []EdgedbTest
	query = "select Test { id, " + shapeTestcase + " }" + scope.where(TypeTestcase) +
		" order by .object_id"
	if err = s.client.Query(s.ctx, query, &testcaseRows); err != nil {
		return nil, fmt.Errorf("reading the testcases of the scope: %w", err)
	}
	testcaseByID := make(map[geltypes.UUID]*EdgedbTest, len(testcaseRows))
	for i := range testcaseRows {
		testcaseByID[testcaseRows[i].ID] = &testcaseRows[i]
	}

	//	and the link table of the scope, not of the branch
	//
	//	The filter is on the Requirement the links hang off, so the same scope
	//	serves. Read whole it was 732 ms and the whole of ReadRoots a second;
	//	it is the one read here that was still asking for everything.
	testedBy, err := s.linkTable("testedBy links",
		"select Requirement { id, targets := .testedBy { id } }"+where)
	if err != nil {
		return nil, err
	}
	for _, root := range roots {
		for _, id := range testedBy[root.ID] {
			if found, there := testcaseByID[id]; there {
				root.TestedBy = append(root.TestedBy, found)
			}
		}
		sortTestcases(root.TestedBy)
	}

	return roots, nil
}

// sortTestcases puts a requirement's testcases in a settled order.
//
//	A select without an order by answers in whatever order the storage finds
//	the rows, and two reads of one branch need not agree. The generated tree
//	appends them, so object_id is the order it has.
func sortTestcases(testcases []*EdgedbTest) {
	sort.SliceStable(testcases, func(i, j int) bool {
		return testcases[i].ObjectID < testcases[j].ObjectID
	})
}

// ReadScoped is the requirements of one scope with their tests hung on them.
//
//	For the two routes that walk from a requirement to its testcases and on to
//	their results, and for the tree of one release. Five queries: the three
//	object types and the two link tables, every one of them filtered by the
//	same scope.
//
//	What it does not do is find the roots. A caller that wants the tree walks
//	parentOf from the roots ReadRoots gave it, or asks for a scope narrow
//	enough that the roots of it are the roots of the answer.
func (s *Storage) ReadScoped(scope ReadScope) (data SyntheticDataModel, err error) {

	return s.readScoped(scope, TypeRequirement|TypeTestcase|TypeTestresult|TypeCode,
		shapeRequirement, shapeTestcase, shapeTestresult)
}

// readScoped is ReadScoped and ReadScopedReduced, which differ in three shapes
// and in nothing else.
//
//	One function, so the stitching cannot come to differ between the full read
//	and the reduced one - the link tables, the maps and the sort order are the
//	same work either way.
func (s *Storage) readScoped(scope ReadScope, types ReadTypes,
	requirementShape, testcaseShape, testresultShape string) (data SyntheticDataModel, err error) {

	if s.client == nil {
		return data, fmt.Errorf("no connection; call InitDatabases first")
	}

	whereRequirement := scope.where(TypeRequirement)
	whereTestcase := scope.where(TypeTestcase)
	whereTestresult := scope.where(TypeTestresult)

	var requirements []EdgedbRequirement
	var testcases []EdgedbTest
	var testresults []EdgedbTestresult
	for _, read := range []struct {
		what  string
		of    ReadTypes
		query string
		into  interface{}
	}{
		{"requirements", TypeRequirement, "select Requirement { id, " + requirementShape + " }" +
			whereRequirement + " order by .object_id", &requirements},
		{"testcases", TypeTestcase, "select Test { id, " + testcaseShape + " }" +
			whereTestcase + " order by .object_id", &testcases},
		{"testresults", TypeTestresult, "select Testresult { id, " + testresultShape + " }" +
			whereTestresult + " order by .object_id", &testresults},
	} {
		if !types.has(read.of) {
			continue
		}
		if err = s.client.Query(s.ctx, read.query, read.into); err != nil {
			return data, fmt.Errorf("reading the %s: %w", read.what, err)
		}
	}

	if types.has(TypeNormative) {
		var clauses []EdgedbNormative
		if err = s.client.Query(s.ctx, "select Normative { id, "+shapeNormative+" }"+
			scope.where(TypeNormative)+" order by .object_id", &clauses); err != nil {
			return data, fmt.Errorf("reading the normatives: %w", err)
		}
		for i := range clauses {
			data.Normatives = append(data.Normatives, &clauses[i])
		}
	}
	var codes []EdgedbCode
	if types.has(TypeCode) {
		if err = s.client.Query(s.ctx, "select Code { id, "+shapeCode+" }"+
			scope.where(TypeCode)+" order by .object_id", &codes); err != nil {
			return data, fmt.Errorf("reading the code: %w", err)
		}
		for i := range codes {
			data.Codes = append(data.Codes, &codes[i])
		}
	}
	if types.has(TypeHazard) {
		var hazards []EdgedbHazard
		if err = s.client.Query(s.ctx, "select Hazard { id, "+shapeHazard+" }"+
			scope.where(TypeHazard)+" order by .object_id", &hazards); err != nil {
			return data, fmt.Errorf("reading the hazards: %w", err)
		}
		for i := range hazards {
			data.Hazards = append(data.Hazards, &hazards[i])
		}
	}

	for i := range requirements {
		data.Requirements = append(data.Requirements, &requirements[i])
	}
	for i := range testcases {
		data.Testcases = append(data.Testcases, &testcases[i])
	}
	for i := range testresults {
		data.Testresults = append(data.Testresults, &testresults[i])
	}

	requirementByID := make(map[geltypes.UUID]*EdgedbRequirement, len(data.Requirements))
	for _, requirement := range data.Requirements {
		requirementByID[requirement.ID] = requirement
	}
	testcaseByID := make(map[geltypes.UUID]*EdgedbTest, len(data.Testcases))
	for _, testcase := range data.Testcases {
		testcaseByID[testcase.ID] = testcase
	}
	testresultByID := make(map[geltypes.UUID]*EdgedbTestresult, len(testresults))
	for i := range testresults {
		testresultByID[testresults[i].ID] = &testresults[i]
	}

	//	the three link tables of the scope
	//
	//	The filter is on the type the links hang off, so the same scope serves
	//	for all three. resultOf hangs off a Testcase, which carries the same
	//	four properties a requirement does.
	//	and only the link tables whose two ends were both read
	//
	//	A link to an object the read left out hangs on nothing, so reading it
	//	would be work for a map nobody can look anything up in. testedBy needs
	//	the testcases, resultOf needs the testresults - and they are the
	//	expensive two: 962 ms and 1.159 s against the requirements' 238 ms,
	//	because each walks a link per row.
	var parentOf, testedBy, resultOf, implementedBy, implements map[geltypes.UUID][]geltypes.UUID
	if types.has(TypeRequirement) && types.has(TypeCode) {
		if implementedBy, err = s.linkTable("implementedBy links",
			"select Requirement { id, targets := .implementedBy { id } }"+whereRequirement); err != nil {
			return data, err
		}
	}
	codeByID := make(map[geltypes.UUID]*EdgedbCode, len(codes))
	for i := range codes {
		codeByID[codes[i].ID] = &codes[i]
	}
	//	object code to the source code it is built from, both ends code
	var builtFrom map[geltypes.UUID][]geltypes.UUID
	if types.has(TypeCode) {
		if builtFrom, err = s.linkTable("builtFrom links",
			"select Code { id, targets := .builtFrom { id } }"+scope.where(TypeCode)); err != nil {
			return data, err
		}
	}
	if types.has(TypeRequirement) {
		if parentOf, err = s.linkTable("parentOf links",
			"select Requirement { id, targets := .parentOf { id } }"+whereRequirement); err != nil {
			return data, err
		}
	}
	if types.has(TypeRequirement) && types.has(TypeTestcase) {
		if testedBy, err = s.linkTable("testedBy links",
			"select Requirement { id, targets := .testedBy { id } }"+whereRequirement); err != nil {
			return data, err
		}
	}
	//	a procedure to the cases it carries out, both ends tests
	if types.has(TypeTestcase) {
		if implements, err = s.linkTable("implements links",
			"select Testprocedure { id, targets := .implements { id } }"+whereTestcase); err != nil {
			return data, err
		}
	}
	if types.has(TypeTestcase) && types.has(TypeTestresult) {
		if resultOf, err = s.linkTable("resultOf links",
			"select Test { id, targets := .resultOf { id } }"+whereTestcase); err != nil {
			return data, err
		}
	}

	for _, requirement := range data.Requirements {
		for _, id := range parentOf[requirement.ID] {
			if found, there := requirementByID[id]; there {
				requirement.ParentOf = append(requirement.ParentOf, found)
			}
		}
		for _, id := range testedBy[requirement.ID] {
			if found, there := testcaseByID[id]; there {
				requirement.TestedBy = append(requirement.TestedBy, found)
			}
		}
		for _, id := range implementedBy[requirement.ID] {
			if found, there := codeByID[id]; there {
				requirement.ImplementedBy = append(requirement.ImplementedBy, found)
				found.Implements = append(found.Implements, requirement)
			}
		}
		sortRequirements(requirement.ParentOf)
		sortTestcases(requirement.TestedBy)
		sortCodes(requirement.ImplementedBy)
	}
	for _, object := range data.Codes {
		for _, id := range builtFrom[object.ID] {
			if found, there := codeByID[id]; there {
				object.BuiltFrom = append(object.BuiltFrom, found)
				found.BuiltInto = append(found.BuiltInto, object)
			}
		}
	}
	ThroughSourceCode(data.Codes)
	for _, testcase := range data.Testcases {
		for _, id := range resultOf[testcase.ID] {
			if found, there := testresultByID[id]; there {
				testcase.ResultOf = append(testcase.ResultOf, found)
			}
		}
		sortTestresults(testcase.ResultOf)
	}
	for _, procedure := range data.Testcases {
		for _, id := range implements[procedure.ID] {
			if found, there := testcaseByID[id]; there {
				procedure.Implements = append(procedure.Implements, found)
				found.ImplementedBy = append(found.ImplementedBy, procedure)
			}
		}
	}
	ThroughProcedures(data.Requirements, data.Testcases)

	return data, nil
}

func sortRequirements(requirements []*EdgedbRequirement) {
	sort.SliceStable(requirements, func(i, j int) bool {
		return requirements[i].ObjectID < requirements[j].ObjectID
	})
}

func sortCodes(codes []*EdgedbCode) {
	sort.SliceStable(codes, func(i, j int) bool {
		return codes[i].ObjectID < codes[j].ObjectID
	})
}

func sortTestresults(testresults []*EdgedbTestresult) {
	sort.SliceStable(testresults, func(i, j int) bool {
		return testresults[i].ObjectID < testresults[j].ObjectID
	})
}

//
// The reduced read, for the two maturity routes.
//
//	They read every requirement, testcase and testresult of an organization -
//	that is what a chart over the libraries of a release is - and touch a
//	handful of fields of each. At 188,303 rows the shape is the cost and not
//	the filter: 1.97 s for the three full shapes against 733 ms for these,
//	2.7x. At 440 rows it is the other way round, which is how the optimisation
//	list came to say a narrow shape was free.
//
// One type and not two
//
//	It fills EdgedbRequirement, EdgedbTest and EdgedbTestresult, partly.
//	A type of its own would make the compiler refuse a field that is not read,
//	which is safer - and it would be a second type to keep in step with the
//	first, which is the fault this repository already guards against in three
//	places. So: one type, a name that says the objects are reduced, and the
//	fields written out here.
//
//	What is set, and nothing else:
//
//	    Requirement   library release project level mstatus
//	                  mfeature mfunction mpriority msafety component module_id
//	                  object_id object_key version mplatform_launch coverage
//	                  unit
//	    Testcase      library release project level mstatus
//	                  mfeature mfunction mpriority msafety stream
//	    Testresult    library release project level mstatus stream
//
//	Every other field is the zero value. GetStates and GetComponentStates are
//	the two callers, and they read exactly these - counted on 2026-10-13, and
//	Test_ReducedShapes_AreWhatTheRoutesRead counts them again. The four on
//	the third line and the two streams came on 2026-10-15, when GetStates
//	began to ask what the table asks: object_id for DistinctRequirements,
//	mplatform_launch and coverage for OpensRows, stream for WantedTestcases.
//	object_key came on 2026-10-17, a day late: DistinctRequirements tells
//	requirements apart by the key since the ObjectID counts per module, and
//	the reduced read left it "" - every requirement of a function was one,
//	and the chart of the live branch showed 3 a release where it had 90.
//	version the same day: it is identity beside module_id and object_id, and
//	a reader of a reduced row should not find it "" - though the count goes
//	by module and number alone, see RequirementKey. unit
//	came on 2026-11-14: GetComponentStates counts a requirement under the
//	units the import derived for it, and read "" counted the tools repo's
//	under none.
//
//	A reader that needs a field outside the list has three ways out: add it
//	here, use Requirements instead, or - the one that must not happen - read it
//	and get "" without noticing. That is the shape of the four write-side
//	faults that hid for months, which is why the list above is in words and in
//	a test rather than in a comment alone.
//

// ReadTypes says which object types a scoped read fetches.
//
//	A bitmask, because the two routes want different sets of the same three and
//	the link tables follow from the set: parentOf needs the requirements,
//	testedBy needs the requirements and the testcases, resultOf needs the
//	testcases and the testresults.
//
//	It exists because the name was misleading. RequirementsReduced read requirements,
//	testcases and testresults and answered the requirements alone, with the
//	other two hanging on them - and GetComponentStates, which follows no such
//	link, paid 2.712 s of a 3.313 s read for data it never touched. 82%.
type ReadTypes int

const (
	TypeRequirement ReadTypes = 1 << iota
	TypeTestcase
	TypeTestresult
	TypeHazard
	TypeNormative

	//	what was built, sc1 and oc1 - its own type since 2026-11-11
	TypeCode
)

// TypeNone is the empty set: a scoped read of it reads no table.
const TypeNone ReadTypes = 0

// has says whether this set names that type.
func (types ReadTypes) has(one ReadTypes) bool { return types&one != 0 }

const (
	shapeRequirementReduced = "library, release, project, level, mstatus, " +
		"mfeature, mfunction, mpriority, msafety, component, module_id, " +
		"object_id, object_key, version, mplatform_launch, coverage, unit"
	shapeTestcaseReduced = "library, release, project, level, mstatus, " +
		"mfeature, mfunction, mpriority, msafety, stream"
	shapeTestresultReduced = "library, release, project, level, mstatus, stream"
)

// ReadScopedReduced is ReadScoped with the fields the maturity routes read,
// fetching the types this set names.
//
//	The same stitching; the three shapes are narrower and the queries are the
//	ones the set asks for. See the block above for what is set and what is not.
func (s *Storage) ReadScopedReduced(scope ReadScope, types ReadTypes) (SyntheticDataModel, error) {

	return s.readScoped(scope, types, shapeRequirementReduced, shapeTestcaseReduced,
		shapeTestresultReduced)
}

// TypesOfKey is the table a column is carried in, as a set for ScopedReduced.
//
//	The levels do not overlap: a level is carried by Requirement, by Testcase
//	or by Testresult, never by two. Of the twenty HeaderASPICE names, seven
//	are requirements, seven testcases and six testresults - checked against
//	a branch by Test_WhichLevelsEachTypeCarries, 7 + 7 + 6 = 20. The seventh
//	testcase level is SWE.6 TP since 2026-10-15, a specification beside the
//	implementation; a specification is a Testcase object like any other.
//
//	    SYS.1 SYS.2 SYS.3 SYS.3=SWE.1 SWE.1 SWE.2 SWE.3      Requirement
//	    SWE.4 TC SWE.5 TC SWE.6 TP SWE.6 TC SYS.4 TC
//	    SYS.5 TC VAL.1 TC                                   Testcase
//	    SWE.4 TR MiL SWE.5 TR SiL SWE.6 TR PiL SYS.4 TR HiL
//	    SYS.5 TR VAL.1 TR                                   Testresult
//
//	So a route that answers one level reads one type. GetStates read all three
//	until 2026-10-13 and threw away 164,793 rows of the two that cannot match.
//
//	None for a key no column has, and for the empty one. It was all
//	three until 2026-10-15, called the honest answer to a question about
//	nothing - but it read every table of the rproject to throw every
//	row away, and an empty answer came back as if the data were empty. A
//	route refuses such a level before it reads; this is what is left when one
//	does not.
func TypesOfKey(key string) ReadTypes {
	return typesOfKind(KindOfColumn(key))
}

// typesOfKind is the table a kind of column is carried in.
func typesOfKind(kind LevelKind) ReadTypes {

	//	out of the kind, which is the one place the column's key is read
	//
	//	A specification and an implementation are both Testcase objects - same
	//	table, same shape, told apart by their level - so two kinds answer one
	//	type here. That is not the two being the same thing; it is this
	//	function answering which table to read and nothing else.
	//
	//	It read " TR" and " TC" out of the level's name until 2026-10-15, which
	//	is the one thing a name may not be used for: a project calls its levels
	//	what its data calls them. So it said nothing about TC and TP when those
	//	arrived, and both fell through to all three types.
	switch kind {
	case LevelTestresult:
		return TypeTestresult
	case LevelTestprocedure, LevelTestcase:
		return TypeTestcase
	case LevelHazard:
		return TypeHazard
	case LevelNormative:
		return TypeNormative
	case LevelRequirement:
		return TypeRequirement
	case LevelImplementation:
		//	the bottom of the V, in a type of its own since 2026-11-11 - it
		//	read the Requirement table until then
		return TypeCode
	}

	//	a level no column declares, and the empty one: no table to read
	return TypeNone
}
