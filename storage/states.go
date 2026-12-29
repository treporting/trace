package storage

// What the chart of a tab counts, which is what the table beside it shows.
//
//	/maturity/states draws one bar per release, or per library where a level
//	is delivered per library, and /maturity/requirements draws the table of
//	one release and library. With the same choices in the band, a bar holds as
//	many objects as the table of its release has rows - and the way to keep
//	that true is to count the rows the table would make, with the functions it
//	makes them with, rather than to ask the same questions a second time.
//	The chart asked three of them on its own until 2026-10-15 and showed 614
//	where the table had 194. The counting lived in the reporter until
//	2026-12-12; the reporter makes its answer of the counts.

import (
	"strconv"
)

// one row per object, in the order they arrived
//
//	The same object reaches this list once per path the trace took to it, and
//	the rows would repeat without this. The object is its module and its
//	number in it - see RequirementKey.
//
//	The key has to be compared whole. Until 2026-10-10 the test was whether the
//	key appeared anywhere in the keys taken so far, joined by commas, and a
//	shorter key is a substring of a longer one: "function-1_326" counted as
//	seen because "function-1_3266" had been taken first. Object 326 never
//	reached the answer - one row short on SWE.1 and one on SWE.3 of the small
//	preset, silently, because a row that is not there looks like a row the
//	filter removed. The function is itself a newline-joined list where a
//	requirement hangs on several, so the keys are long and share long
//	beginnings, which makes the collision likelier rather than rarer.
func DistinctRequirements(in []*EdgedbRequirement) []*EdgedbRequirement {

	var out []*EdgedbRequirement
	seen := make(map[string]bool, len(in))

	for i := 0; i < len(in); i++ {
		key := RequirementKey(in[i])
		if !seen[key] {
			seen[key] = true
			out = append(out, in[i])
		}
	}

	return out
}

// RequirementKey is what tells one requirement from another when counting.
//
//	The object is its module and its number in that module, the way DOORS
//	numbers it. The number alone stopped being enough on 2026-10-17, when
//	every module began counting from 1 - SWE3U1.1.2.3:5 and SWE3U1.1.2.4:5
//	are two requirements with the number 5.
//
//	Not the version: a stored row is module, number and version, but what is
//	counted in a release is the object, once. Two versions of one object in
//	one release are a fault of the assignment and not of the counting: one object,
//	one version per release and library. Held
//	for an hour that day and taken out again.
//
//	Not the ObjectKey, which says the same thing and is what this read for a
//	day: the key is a designation built for the eye, and the reduced read of
//	a branch did not carry it, so on the live branch every requirement of a
//	function came out as one - 3 a release in the chart where the table had
//	90. module_id and object_id are identity, and every read carries them.
//
//	No function. It was part of the key from 2025-01-18 on, when the id was a
//	label like "SYS 1.3" that every function's tree counted afresh; an object
//	carries one function field however many paths reach it, so module and id
//	say which object it is without it.
//
//	The two are joined by a character neither of them holds: a module is a
//	file name with "_" in it.
func RequirementKey(r *EdgedbRequirement) string {
	return r.ModuleID + "|" + strconv.FormatInt(r.ObjectID, 10)
}

// StatesOf is what the table of one release and library is made of,
// counted by state - out of the flat lists of the whole rproject: the
// number of objects per mapped state, under "" those with none.
//
//	The table reads the tree of its release and library, because its cells
//	are the chain from SYS.1 down. A bar needs only the objects of its first
//	column, so the chart reads every requirement and testcase once and narrows
//	here, with the rules the tree is cut by (inRelease) and the questions the
//	table asks (DistinctRequirements, OpensRows, WantedTestcases). It read the
//	tree once per bar until the same day: twenty libraries were twenty reads,
//	six seconds on the live branch.
//
//	filterTrace carries the band's choices and the project's head. The level
//	is a requirement column, a testcase column, or a result column - for a
//	result column the rows are the testcases those results came out of, and
//	what is counted are their results, held against the same platform or
//	stream.
//
// @implements SR_6@1.2.1, SR_8@1.2.1, SR_9@1.2.1, SR_26@1.1.1
func StatesOf(data SyntheticDataModel, filterTrace FilterTrace, projects map[string]bool, release, library string) map[string]int {
	return statesIn(data, filterTrace, inRelease{projects: projects, release: release, library: library})
}

// Delivered is the release and the library one project is counted in.
type Delivered struct {
	Release string
	Library string
}

// StatesOfNewest is StatesOf with each project in a release and library of
// its own: the release and library newest names for it, and no project newest
// leaves out.
//
//	What a day of the view over time under every subsystem is made of: the
//	subsystems ended their libraries on days of their own, and a day counts
//	each in the newest it had ended by then - a name such as P053.1 counted
//	only the subsystems that delivered a library of that name.
func StatesOfNewest(data SyntheticDataModel, filterTrace FilterTrace, newest map[string]Delivered) map[string]int {
	return statesIn(data, filterTrace, inRelease{newest: newest})
}

// statesIn is StatesOf for the objects in says belong to the table.
func statesIn(data SyntheticDataModel, filterTrace FilterTrace, in inRelease) map[string]int {

	level := filterTrace.Level
	kind := KindOfColumn(level)

	//	the column the table is made of
	rows := level
	if kind == LevelTestresult {
		rows = testcaseColumnOf(filterTrace.Header, level)
	}

	//	what the route does before ProcessRequirements: the level is cleared,
	//	because the trace enters at it and the first-level filter would hold a
	//	testcase level against a requirement
	first := filterTrace
	first.Level = ""

	//	a hazard column counts the hazards or measures the table opens rows
	//	for - ProcessHazards asks OpensHazard of each, so this does too
	if kind == LevelHazard {
		counted := map[string]int{}
		for _, hazard := range data.Hazards {
			if filterTrace.Header.KeyOf(hazard.Level) != level || !in.hazard(hazard) ||
				!OpensHazard(hazard, first) {
				continue
			}
			counted[hazard.MStatus]++
		}
		return counted
	}

	//	the requirements the table starts from
	//
	//	At a requirement column the ones of that column; at a testcase column
	//	the ones carrying such a testcase in this release and library, which
	//	is what testedAt selects from the tree.
	//	the functions of the code tab, with the filters they carry themselves
	if kind == LevelImplementation {
		counted := map[string]int{}
		for _, code := range codesCounted(data, filterTrace, in) {
			counted[code.MStatus]++
		}
		return counted
	}

	var candidates []*EdgedbRequirement
	tested := map[*EdgedbRequirement][]*EdgedbTest{}
	for _, requirement := range data.Requirements {
		if !in.requirement(requirement) {
			continue
		}
		if KindOfColumn(rows) == LevelRequirement {
			if filterTrace.Header.KeyOf(requirement.Level) == rows {
				candidates = append(candidates, requirement)
			}
			continue
		}
		var mine []*EdgedbTest
		carries := false
		for _, testcase := range requirement.TestedBy {
			if !in.testcase(testcase) {
				continue
			}
			mine = append(mine, testcase)
			if filterTrace.Header.KeyOf(testcase.Level) == rows {
				carries = true
			}
			//	a result level: any test with a result at it, as testedAt
			//	selects for the table
			if kind == LevelTestresult {
				for _, result := range testcase.ResultOf {
					if filterTrace.Header.KeyOf(result.Level) == level {
						carries = true
					}
				}
			}
		}
		if carries {
			candidates = append(candidates, requirement)
			tested[requirement] = mine
		}
	}

	counted := map[string]int{}
	for _, requirement := range DistinctRequirements(candidates) {

		if !OpensRows(requirement, first) {
			continue
		}

		switch {
		case KindOfColumn(rows) == LevelRequirement:
			counted[requirement.MStatus]++

		case kind == LevelTestresult:
			//	every result of the level, of a case or of a procedure that
			//	carries out none, each once - the rows of the table since
			//	2026-12-09. The results of the cases alone before, which
			//	left out those of a procedure without a case.
			for _, result := range WantedResults(level, tested[requirement], first) {
				if in.testresult(result) {
					counted[result.MStatus]++
				}
			}

		default:
			for _, testcase := range WantedTestcases(rows, tested[requirement], first) {
				counted[testcase.MStatus]++
			}
		}
	}

	return counted
}

// codesCounted are the functions of a level of code a bar of the code tab is
// made of: those of its release and library the table opens a row for, with
// the filters they carry themselves.
func codesCounted(data SyntheticDataModel, filterTrace FilterTrace, in inRelease) []*EdgedbCode {

	first := filterTrace
	first.Level = ""
	var codes []*EdgedbCode
	for _, code := range data.Codes {
		if filterTrace.Header.KeyOf(code.Level) == filterTrace.Level && in.code(code) &&
			OpensCode(code, first) {
			codes = append(codes, code)
		}
	}
	return codes
}

// CodeCoverage is the coverage of the code of one bar, counted: the functions
// whose coverage is measured, those the tests call, the statements of those
// functions and those the tests run.
type CodeCoverage struct {
	Functions       int
	FunctionsCalled int
	Statements      int
	StatementsRun   int
}

// CoverageOf counts the coverage of the functions the bar of a level of code
// in one release and library is made of - the same functions StatesOf counts
// the changes of. A function is measured where its coverage is not empty; one
// that is not counts nowhere, so a library none of whose functions is measured
// counts none at all.
//
// @implements SR_59@1.1.1
func CoverageOf(data SyntheticDataModel, filterTrace FilterTrace, projects map[string]bool, release, library string) CodeCoverage {
	return coverageIn(data, filterTrace, inRelease{projects: projects, release: release, library: library})
}

// CoverageOfNewest is CoverageOf with each project in the release and library
// newest names for it, as StatesOfNewest counts them.
func CoverageOfNewest(data SyntheticDataModel, filterTrace FilterTrace, newest map[string]Delivered) CodeCoverage {
	return coverageIn(data, filterTrace, inRelease{newest: newest})
}

// coverageIn is CoverageOf for the functions in says belong to the bar.
func coverageIn(data SyntheticDataModel, filterTrace FilterTrace, in inRelease) CodeCoverage {

	var counted CodeCoverage
	if KindOfColumn(filterTrace.Level) != LevelImplementation {
		return counted
	}
	for _, code := range codesCounted(data, filterTrace, in) {
		if code.Coverage == "" {
			continue
		}
		counted.Functions++
		if code.CoverageCalled {
			counted.FunctionsCalled++
		}
		counted.Statements += int(code.CoverageStatements)
		counted.StatementsRun += int(code.CoverageStatementsRun)
	}
	return counted
}

// inRelease says whether an object belongs to the tree of one release and
// library - the rule the tree is cut by, asked of a flat list.
//
//	The projects of the rproject first: release names may repeat
//	across rprojects - every one had an R110 until 2026-12-03 - and
//	the tree of a release is
//	the tree of one of them. Without it the medium preset counted three
//	rprojects into each bar.
//
//	The library as cloneTree takes it: a requirement with none stays, a test
//	with none stays where its level is not delivered per library, and nothing
//	of another library does. An empty library is the whole release, which is
//	what a bar of a level not delivered per library is.
type inRelease struct {
	projects map[string]bool
	release  string
	library  string

	//	each project in a release and library of its own, where it is set:
	//	a project it does not name belongs to none - see StatesOfNewest
	newest map[string]Delivered
}

// of says whether a project's objects are counted at all.
func (in inRelease) of(project string) bool {
	_, _, counted := in.at(project)
	return counted
}

// at is the release and library a project's objects are held against, and
// whether they are counted at all.
func (in inRelease) at(project string) (release, library string, counted bool) {
	if in.newest != nil {
		delivered, found := in.newest[project]
		return delivered.Release, delivered.Library, found
	}
	return in.release, in.library, in.projects == nil || in.projects[project]
}

func (in inRelease) hazard(h *EdgedbHazard) bool {
	release, _, counted := in.at(h.Project)
	return counted && h.Release == release
}

func (in inRelease) requirement(r *EdgedbRequirement) bool {
	release, library, counted := in.at(r.Project)
	if !counted || r.Release != release {
		return false
	}
	return library == "" || r.Library == "" || r.Library == library
}

func (in inRelease) code(c *EdgedbCode) bool {
	release, library, counted := in.at(c.Project)
	if !counted || c.Release != release {
		return false
	}
	return library == "" || c.Library == library
}

func (in inRelease) testcase(tc *EdgedbTest) bool {
	release, library, counted := in.at(tc.Project)
	if !counted || tc.Release != release {
		return false
	}
	if library == "" {
		return true
	}
	if tc.Library != "" && tc.Library != library {
		return false
	}
	return !InNoBaseline(tc.Level, tc.Library)
}

func (in inRelease) testresult(tr *EdgedbTestresult) bool {
	release, library, counted := in.at(tr.Project)
	if !counted || tr.Release != release {
		return false
	}
	if library == "" {
		return true
	}
	if InNoBaseline(tr.Level, tr.Library) {
		return false
	}
	return tr.Library == "" || tr.Library == library
}

// testcaseColumnOf is the testcase column of the head whose results a result
// column holds - the implementation where both are there, as the tests tab
// asks for it.
func testcaseColumnOf(head Head, resultKey string) string {

	verifies := VerifiesOfKey(resultKey)
	found := ""
	for _, column := range head {
		if VerifiesOfKey(column.Key) != verifies || column.Key == resultKey {
			continue
		}
		switch KindOfColumn(column.Key) {
		case LevelTestcase:
			return column.Key
		case LevelTestprocedure:
			found = column.Key
		}
	}
	return found
}
