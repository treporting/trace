package storage

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// swagger:model
type FilterTrace struct {
	Organization string `json:"organization,omitempty"`
	RProject     string `json:"rproject,omitempty"`
	Release      string `json:"release,omitempty"`
	LProject     string `json:"lproject,omitempty"`
	Library      string `json:"library,omitempty"`
	//	the libraries a star stands for, since 2026-11-25: each lproject of the
	//	rproject with the newest library it delivered in the release
	//
	//	A star on the lproject or the library is a star on both - the user's
	//	call of 2026-11-25. The lprojects of one rproject deliver libraries of
	//	their own names, library-1.2.1.30 beside library-1.2.3.30, so one
	//	library for all of them counted lproject-1.2.3 alone. The reporter fills this
	//	where it resolves the star; empty under a star is every library.
	//
	//	By lproject and not as a set of names: lprojects of one release also
	//	deliver libraries of the same names, P053.0 beside P053.1, and a set of
	//	names read an lproject in its older library where that is another
	//	lproject's newest.
	Libraries map[string]string `json:"libraries,omitempty"`
	//	the column a trace starts at, by key
	//
	//	A key and not a name since 2026-10-15: a project calls its levels what
	//	its data calls them, and an object's level is resolved to its column
	//	through Header - the project's head - where it is compared with this.
	Level string `json:"level,omitempty"`
	//	the level the rows of mode "testcases" are made of
	//
	//	Not Level, because the two are different levels: a SWE.4 TC hangs from
	//	SWE.3, so the trace is entered at SWE.3 while the rows are one per
	//	SWE.4 TC. Putting the testcase level in Level would make the
	//	first-level filter drop every row, since r7 is neither r7tc nor
	//	lies below it. A key, as Level is.
	TestcaseLevel string `json:"testcase_level,omitempty"`
	//	the process the request reads the project as - see Processes
	//
	//	Answered where the source holds generated data, which carries keys
	//	and is read as any process. Empty is the project's own head.
	Process string `json:"process,omitempty"`
	//	the launch half of a pair in the requirement's own MPlatformLaunch;
	//	Platform below is what the other half is compared against
	Launch   string `json:"launch,omitempty"`
	Function string `json:"function,omitempty"`
	Feature  string `json:"feature,omitempty"`
	//	which platform on the SYS levels, which stream on the SWE levels
	//
	//	The project says both with its own words - one project's platform P5 is
	//	another's P120 - so one of them cannot answer for the other. Platform is what a
	//	SYS testcase is written against, Stream what a SWE one is. A third
	//	field called Stream stood here and nobody ever read or wrote it; this
	//	is the one that is read.
	Platform string `json:"platform,omitempty"`
	Stream   string `json:"stream,omitempty"`
	Status   string `json:"status,omitempty"`
	Priority string `json:"priority,omitempty"`
	Safety   string `json:"safety,omitempty"`
	Coverage string `json:"coverage,omitempty"`
	//	whether the filter - function, feature, priority, safety, platform,
	//	launch and stream - narrows the objects linked below the rows of a
	//	table as well, or the rows alone
	//
	//	False by default, the user's call of 2026-12-29: the levels of a
	//	project carry features of their own, the user needs STATUS and SYS
	//	Trace, and narrowed on every level nothing was left below them. See
	//	BelowTheRows.
	Below bool `json:"below,omitempty"`

	//	the component and the unit of the code tab, since 2026-11-11: a
	//	function is in the component it carries and in the unit of the
	//	SWE.3 it implements - see OpensCode. Read nowhere else.
	Component string `json:"component,omitempty"`
	Unit      string `json:"unit,omitempty"`
	//	the columns the table has, which is the head of the project asked for
	//
	//	A comma-separated string of names until 2026-10-15, read in two places
	//	to ask "is this level one of the columns?" - by strings.Contains,
	//	which is a spelling comparison. A level is a name and a column is a
	//	key, two names may mean one column, and the answer then depended on
	//	how the project writes it.
	//
	//	The columns themselves, so the question is a lookup: resolve the level
	//	to its column, see Covers.
	Header Head `json:"header,omitempty"`

	//	the hazards above each SYS.1, by RequirementIdentity
	//
	//	What a table entered at a requirement writes into the hazard columns,
	//	upward: the measure that controls a SYS.1 and the hazard it controls.
	//	Empty, nothing is written there. The user's second way of 2026-10-18 -
	//	a SYS.1 no measure controls leaves the two columns empty. That is the
	//	ordinary case and not a gap: a hazard analysis is made of the system's
	//	functions, and only the requirements a measure asks for trace to one -
	//	ISO 26262, ISO 14971, EN 50126 alike. Whether a requirement was assessed
	//	is the safety's question, "" against QM. See writeAbove.
	Above HazardsAbove `json:"-"`

	//	the requirements above each requirement, by RequirementIdentity
	//
	//	What the requirements and the tests tab write upward beside a row, as
	//	the code tab does. Empty, nothing is written there. See writeChain.
	Chain RequirementsAbove `json:"-"`
}

// BelowTheRows is the scope the objects linked below the rows of a table are
// asked with: this one where Below asks for the filter there as well, and
// otherwise this one without its filter.
//
//	The rows are the first level of a table and are always narrowed by the
//	filter: the requirements the trace starts at, or the test cases of a
//	table of test cases. Without the filter, every object below them is in
//	the table whatever function, feature, priority, safety, platform, launch
//	and stream it carries. The rest stays: the head, the status, the
//	coverage, the component and the unit, and what is written above a row.
//
// @implements SR_66@2.1.1
func (filterTrace FilterTrace) BelowTheRows() FilterTrace {

	if filterTrace.Below {
		return filterTrace
	}
	below := filterTrace
	below.Function, below.Feature, below.Priority, below.Safety = "", "", "", ""
	below.Platform, below.Launch, below.Stream = "", "", ""
	return below
}

// Covers says whether this scope's table has a column for that level.
//
//	The level is a name - what the project's data calls it - and a column is a
//	key. The head is the one step between them: it says what this project
//	calls each of its columns.
//
//	A lookup and not strings.Contains over a joined header: "SYS.1" is a part
//	of "SYS.1 LH" and r1 is a part of r1tc and r1tr, so a comparison that only
//	asks whether one is contained in the other answers yes for a column the
//	table does not have.
func (filterTrace FilterTrace) Covers(level string) bool {

	return filterTrace.Header.KeyOf(level) != ""
}

// shownBelow is the requirements the table shows for one child: the child
// itself where the head has a column for its level, and where the level is
// a key the head has none for, what is shown below it.
//
//	A key without a column is a level the process does not have - medical
//	knows no r3 and no r4 - and the trace walks through it, the user's call of
//	2026-10-17. It stopped there until 2026-10-18: SysReq showed no SwReq,
//	because r5 hangs from r4 and r4 from r3, and the descent asked for a column
//	at every step. A level that is neither a name of the head nor a key stays
//	out, as before: data the head does not name is not walked into.
//
// @implements SR_34@1.1.1
func (filterTrace FilterTrace) shownBelow(child *EdgedbRequirement) []*EdgedbRequirement {

	var shown []*EdgedbRequirement
	seen := map[*EdgedbRequirement]bool{}

	var walk func(r *EdgedbRequirement)
	walk = func(r *EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true
		if filterTrace.Covers(r.Level) {
			shown = append(shown, r)
			return
		}
		if KindOfColumn(r.Level) == LevelUnknown {
			return
		}
		for _, below := range r.ParentOf {
			walk(below)
		}
	}
	walk(child)
	return shown
}

// OpensRows says whether a requirement passes the filters the trace table asks
// of its first level.
//
//	The one place these are asked. The table opens its rows from what passes,
//	and the chart beside it - /maturity/states - counts what passes, so the
//	bar of a release holds as many as the table of that release has rows. It
//	was written out inside ProcessRequirements until 2026-10-15, and the chart
//	asked three of the five questions on its own: the tests tab showed 194
//	rows at SYS.1 for R150 beside a bar of 614.
//
//	The level, and what hangs below it with nothing above: a requirement
//	written without a link upwards is its own start and sits below the level
//	asked for. The level is resolved to its column first.
//
//	Then function and feature, from the object: since 2026-10-10 a chosen
//	feature means that feature - FilterWantedEntry - and EntryEmpty asks for
//	the ones that carry none. A requirement on two features is one row named
//	after both, decided on 2026-10-10; the rows are the combinations that
//	occur.
//
//	Then processFilterOnRequirements: priority, the states that drop an
//	object, the platform and launch of its platform_launch, and the coverage.
//
// @implements SR_26@1.1.1, SR_27@3.1.1, SR_31@1.1.1
func OpensRows(requirement *EdgedbRequirement, filterTrace FilterTrace) bool {

	key := filterTrace.Header.KeyOf(requirement.Level)

	if filterTrace.Level != "" && key != filterTrace.Level && !KeyIsBelow(key, filterTrace.Level) {
		return false
	}
	if !FilterWantedEntry(requirement.MFunction, filterTrace.Function) {
		return false
	}
	if !FilterWantedEntry(requirement.MFeature, filterTrace.Feature) {
		return false
	}

	return processFilterOnRequirements(key, FilterOnState(false, key, requirement.MStatus, filterTrace.Status),
		requirement.MPlatformLaunch, requirement.Coverage, requirement.MPriority, requirement.MSafety, filterTrace)
}

// WantedTestcases is the testcases of one level a requirement opens rows for.
//
//	The table makes a row of each, and the chart beside it counts each - the
//	same list, so the two cannot come to differ. Held against the platform or
//	the stream, whichever its side reads, and against feature, function,
//	priority and safety, which a testcase carries itself: a SWE.4 TC hangs from a SWE.3,
//	and SWE.3 carries no feature at all, so the question is asked of the
//	object the row is made of.
//
// @implements SR_26@1.1.1, SR_28@1.1.1, SR_30@1.1.1, SR_31@1.1.1
func WantedTestcases(level string, tested []*EdgedbTest, filterTrace FilterTrace) []*EdgedbTest {

	if level == "" {
		return nil
	}

	var wanted []*EdgedbTest
	for _, tc := range tested {
		key := filterTrace.Header.KeyOf(tc.Level)
		if key != level {
			continue
		}
		if !FilterWanted(tc.Stream, StreamFilterFor(key, filterTrace)) {
			continue
		}
		if !FilterWantedEntry(tc.MFeature, filterTrace.Feature) ||
			!FilterWantedEntry(tc.MFunction, filterTrace.Function) ||
			!FilterWantedAlike(tc.MPriority, filterTrace.Priority) ||
			!FilterWantedEntry(tc.MSafety, filterTrace.Safety) {
			continue
		}
		wanted = append(wanted, tc)
	}
	return wanted
}

// what the first column of a row names, and the tests that belong to it
//
// One per row the mode opens. An empty name means "carry on in the row that
// is already open", which is how mode "feature" gathers a run of
// requirements of one feature into one row.
type traceSubject struct {
	name   string
	row    int
	tested []*EdgedbTest

	//	how the subject is shown to be met, beside its name: the
	//	verification_method of a requirement, the design_technique of a test
	//	case
	method string

	//	the title of the subject's object, as the extractor wrote it; empty
	//	for a feature
	title string

	//	the lproject of the subject's object; empty where it is the
	//	rproject's, and for a feature
	lproject string
}

// lprojectOf answers the project of an object where it is an lproject, and
// nothing where it is the rproject of the request.
//
// @implements SR_63@1.1.1
func lprojectOf(project string, filterTrace FilterTrace) string {
	if project == filterTrace.RProject {
		return ""
	}
	return project
}

// one subject per testcase of this level, each with that testcase alone
//
// The testcases of the other levels come along in every one of them: they
// hang from the same requirement and belong in the trace whichever row it
// is. Only the level the rows are made of is split, or two rows of one
// requirement would be the same row twice with a different first column.
//
//	The stream filter is asked here as well as in addTestsTo, and it has to
//	be: without it a testcase of the other stream opened a row of its own and
//	was then dropped out of that row's own cell - 400 of 1200 rows named a
//	SWE.4 TC in the first column with nothing under SWE.4 TC. The same rule,
//	read from the same place, so the two cannot come to disagree.
//
//	Feature and priority are asked here and not at the first level, which is
//	where they are asked for a requirement row. The row of this mode is a
//	testcase, and the requirement that opens it is the one the test was
//	written for: a SWE.4 TC hangs from a SWE.3, and SWE.3 carries no feature
//	at all. Filtering on the requirement would drop every row of two of the
//	six testcase levels. The testcase carries its own copy of both - see the
//	generator, and default.gel - so the question is asked of the object the
//	row is actually made of.
//
// @implements SR_20@3.1.1, SR_52@1.1.1, SR_55@1.1.1, SR_63@1.1.1
func testcaseSubjects(level string, tested []*EdgedbTest, filterTrace FilterTrace) (subjects []*traceSubject) {

	if level == "" {
		return nil
	}

	//	a test result level: a row per result, since 2026-12-09
	if KindOfColumn(level) == LevelTestresult {
		return resultSubjects(level, tested, filterTrace)
	}

	var otherLevels []*EdgedbTest
	for _, tc := range tested {
		if filterTrace.Header.KeyOf(tc.Level) != level {
			otherLevels = append(otherLevels, tc)
		}
	}

	for _, tc := range WantedTestcases(level, tested, filterTrace) {
		//	a slice of its own per subject
		//
		//	append(otherLevels, tc) once per subject reads right and is not: the
		//	same slice goes to append again and again, and as soon as it has
		//	spare capacity every subject writes its testcase into the same
		//	slot. The last one wins and every row shows that one.
		//
		//	It takes three of the other levels before there is spare capacity
		//	to write into, so with one or two the mistake cannot be seen -
		//	which is how the first version of the test passed against it.
		own := make([]*EdgedbTest, 0, 1+len(otherLevels))
		own = append(own, tc)
		for _, other := range otherLevels {
			if !ofASibling(other, tc, level, filterTrace) {
				own = append(own, other)
			}
		}

		subjects = append(subjects, &traceSubject{name: tc.ObjectKey, tested: own, method: tc.DesignTechnique,
			title: tc.ObjectTitle, lproject: lprojectOf(tc.Project, filterTrace)})
	}

	return subjects
}

// ofASibling says whether a test of another level belongs to another test of
// the row's level and not to the row's own: a procedure that carries out a
// sibling case, a case a sibling procedure carries out.
//
//	Until 2026-12-09 a row took every test of the other levels of its
//	requirement, so a test case's row named the procedures of its sibling
//	cases and their results - at SWE.3, two cases a requirement, the table
//	counted 6916 results beside 3458 cases and a chart of 3458. A row has
//	its own results; the tests of the other levels that belong to no
//	test of this level - another level's cases, a procedure that carries out
//	none - stay in every row, as before.
func ofASibling(other, own *EdgedbTest, level string, filterTrace FilterTrace) bool {

	if linked(other, own) {
		return false
	}
	for _, peer := range append(append([]*EdgedbTest{}, other.Implements...), other.ImplementedBy...) {
		if peer != own && filterTrace.Header.KeyOf(peer.Level) == level {
			return true
		}
	}
	return false
}

// linked says whether two tests are a case and a procedure that carries it
// out, either way round.
func linked(a, b *EdgedbTest) bool {
	return containsTest(a.ImplementedBy, b) || containsTest(a.Implements, b) ||
		containsTest(b.ImplementedBy, a) || containsTest(b.Implements, a)
}

// resultSubjects are the rows of a test result level: one per result, each
// with the tests it is a result of and that result alone.
//
//	A result hangs from the procedure that ran, and from each test case that
//	procedure carries out - see ThroughProcedures - so it is reached more than
//	once and taken once. The tests are copies holding this result only, so the
//	row names it and not the other runs of the same test.
//
// @implements SR_20@3.1.1, SR_55@1.1.1, SR_63@1.1.1
func resultSubjects(level string, tested []*EdgedbTest, filterTrace FilterTrace) (subjects []*traceSubject) {

	seen := map[*EdgedbTestresult]*traceSubject{}
	wantedResults(level, tested, filterTrace, func(test *EdgedbTest, result *EdgedbTestresult) {
		holder := *test
		holder.ResultOf = []*EdgedbTestresult{result}
		subject, there := seen[result]
		if !there {
			subject = &traceSubject{name: result.ObjectKey, title: result.ObjectTitle,
				lproject: lprojectOf(result.Project, filterTrace)}
			seen[result] = subject
			subjects = append(subjects, subject)
		}
		subject.tested = append(subject.tested, &holder)
	})
	return subjects
}

// WantedResults are the results of this level the tests of one requirement
// have, each once: those of its test cases and of its procedures, the ones
// that carry out no case included - what the tests tab makes a row of each
// of, and what its chart counts.
func WantedResults(level string, tested []*EdgedbTest, filterTrace FilterTrace) []*EdgedbTestresult {

	var results []*EdgedbTestresult
	seen := map[*EdgedbTestresult]bool{}
	wantedResults(level, tested, filterTrace, func(_ *EdgedbTest, result *EdgedbTestresult) {
		if !seen[result] {
			seen[result] = true
			results = append(results, result)
		}
	})
	return results
}

// wantedResults hands each result of this level of each test that passes the
// filters, with the test it hangs from - a result reached from two tests
// twice.
func wantedResults(level string, tested []*EdgedbTest, filterTrace FilterTrace, each func(*EdgedbTest, *EdgedbTestresult)) {

	for _, test := range tested {
		if !FilterWantedEntry(test.MFeature, filterTrace.Feature) ||
			!FilterWantedEntry(test.MFunction, filterTrace.Function) ||
			!FilterWantedAlike(test.MPriority, filterTrace.Priority) ||
			!FilterWantedEntry(test.MSafety, filterTrace.Safety) {
			continue
		}
		for _, result := range test.ResultOf {
			if filterTrace.Header.KeyOf(result.Level) != level {
				continue
			}
			if !FilterWanted(result.Stream, StreamFilterFor(level, filterTrace)) {
				continue
			}
			each(test, result)
		}
	}
}

// process requirements recursive and build the outputTable
//
//	mode = {feature, requirement} determines the content of first column
//	the list of requirements needs to be sorted based on features!
//
//	filterTrace.Level is only applied on first level
//	the filter - function, feature, priority, safety, platform, launch and stream - narrows the
//	rows, and what is linked below them only where filterTrace.Below asks for it, see BelowTheRows
//	-- re-check --> filterTrace.Launch, filterTrace.Status, filterTrace.Coverage and filterTrace.Stream are used on all levels
//	filterTrace.Header is used to input data based on level only for the ones defined at header
//
// @implements SR_7@1.2.1, SR_20@3.1.1, SR_25@1.1.1, SR_49@1.1.1, SR_51@1.1.1, SR_55@1.1.1, SR_63@1.1.1, SR_66@2.1.1
func ProcessRequirements(verbose bool, outputTable *EdgedbTraceTable, requirements []*EdgedbRequirement, filterTrace FilterTrace, mode string) {
	GetLogger().Debug(". ProcessRequirements .. mode = " + mode)
	if verbose {
		GetLogger().Debug(fmt.Sprintf("%+v", filterTrace))
	}

	//	the row each feature already has, for mode "feature"
	//
	//	A new row used to be opened where the feature differed from the
	//	*previous* requirement, so a feature that came round again got a second
	//	row and the number of rows depended on the order of the list. Measured
	//	on 2026-10-10, level SWE of the small preset: 44 rows for 34 distinct
	//	features. At SYS it did not show, because there the list is the roots
	//	and each carries its own - which is why the two levels disagreed about
	//	a count that is the same question.
	//
	//	GetRequirements carries "@todo: sort by feature!" and the comment below
	//	says the list has to be sorted. With this map it does not: sorting is
	//	what decides the order of the rows, not how many there are.
	featureRows := map[string]int{}
	var prefix = "-"
	var thisFeatureRowCount int     // holds the row# for the root feature
	var thisRequirementRowCount int // holds the row# for the root requirement

	for i := 0; i < len(requirements); i++ {

		//	the row of the requirement is opened per subject, below
		//
		//	It stood here, before the filters, and was filled once per
		//	requirement. With one row per testcase the second subject would
		//	have written into the first one's cells.

		// this requirement
		if verbose {
			GetLogger().Debug(prefix + " level = " + requirements[i].Level + ", name = " + requirements[i].ObjectKey + ", function = " + requirements[i].MFunction + ", feature = " + requirements[i].MFeature)
		}

		//	the filters of the first level, which the chart beside the table
		//	asks as well - see OpensRows
		if !OpensRows(requirements[i], filterTrace) {
			if verbose {
				GetLogger().Debug(prefix + "- --> FILTER OUT on the first level")
			}
			continue
		}

		//	what is linked below the rows, narrowed by the filter only where
		//	the request asks for it - see BelowTheRows
		below := filterTrace.BelowTheRows()

		//	the feature of this requirement, and the name of its row
		//
		//	From the object and not from the filter, the whole field with the
		//	line breaks spaced out - see OpensRows for why EntryEmpty is the
		//	entry that asks for the ones carrying none, and why a requirement
		//	on two features is one row named after both.
		feature := strings.Join(EntriesOf(requirements[i].MFeature), ", ")

		//
		// if flagBasedOnFeature than we add requirements based on features
		//	the list of requirements needs to be sorted based on features!
		//
		//	the subjects of the rows this requirement opens
		//
		//	The first column of the table names a subject, and the mode says
		//	what a subject is: the feature a requirement belongs to, the
		//	requirement itself, or one testcase of the level that was asked
		//	for. Everything below writes into that row, so the number of
		//	subjects is the number of rows.
		//
		//	A list and not one value, because a requirement carries more than
		//	one testcase of a level - 800 requirements carry 1200 SWE.4 TC in
		//	the generated data, and ten carry fifty SWE.5 TC. One row for all
		//	of them would be the requirements table under another name.
		var subjects []*traceSubject

		if mode == "feature" {

			// A new row for a feature not seen yet, and the row it already has
			// otherwise. Until 2026-08-23 the condition sat in the if above, so
			// an unchanged feature fell into the else and was reported as an
			// unsupported mode - which it is not, it is the ordinary case.
			if row, seen := featureRows[feature]; seen {
				//	the row this feature already has
				subjects = append(subjects, &traceSubject{row: row, tested: requirements[i].TestedBy})
			} else {
				subjects = append(subjects, &traceSubject{name: feature, tested: requirements[i].TestedBy})
			}

		} else if mode == "requirements" {

			//	a requirement that names no method is answered as unknown,
			//	not left out: an empty cell reads as no column at all
			//	(since 2026-12-09)
			method := requirements[i].VerificationMethod
			if method == "" {
				method = "unknown"
			}
			subjects = append(subjects, &traceSubject{name: requirements[i].ObjectKey, tested: requirements[i].TestedBy,
				method: method, title: requirements[i].ObjectTitle,
				lproject: lprojectOf(requirements[i].Project, filterTrace)})

		} else if mode == "testcases" {

			//	one row per testcase of the level asked for
			//
			//	filterTrace.TestcaseLevel and not filterTrace.Level: the level
			//	the rows are made of is not the level the trace starts at. A
			//	SWE.4 TC hangs from SWE.3, so the entry is SWE.3 and the
			//	first-level filter above would drop every row if it held the
			//	testcase level.
			subjects = testcaseSubjects(filterTrace.TestcaseLevel, requirements[i].TestedBy, filterTrace)
			if len(subjects) == 0 {
				//	nothing of that level here
				//
				//	GetRequirements selects what carries such a test, so this
				//	is the case where something below does and this one does
				//	not. The trace of it belongs to the rows of the
				//	requirement that carries the test, not to a row of its
				//	own.
				continue
			}

		} else {
			// Now this really is an unknown mode. Until 2026-08-23 it printed
			// and carried on, and two lines below
			// outputTable.Rows[thisFeatureRowCount] indexed a table with no
			// rows in it - so it did not report itself, it panicked.
			GetLogger().Error("not supported mode = " + mode)
			return
		}

		for _, subject := range subjects {

			//	the row this subject writes into
			if subject.name != "" {
				var thisFeatureRow EdgedbTraceRow
				thisFeatureRow.Names = make(map[string]string)
				thisFeatureRow.States = make(map[string]string)
				thisFeatureRow.Coverages = make(map[string]string)
				thisFeatureRow.Components = make(map[string]string)
				thisFeatureRow.Units = make(map[string]string)
				thisFeatureRow.Mode = subject.name
				thisFeatureRow.Feature = mode == "feature"
				thisFeatureRow.Method = subject.method
				thisFeatureRow.ObjectTitle = subject.title
				thisFeatureRow.LProject = subject.lproject
				outputTable.Rows = append(outputTable.Rows, thisFeatureRow)
				thisFeatureRowCount = len(outputTable.Rows) - 1

				//	and which feature this row belongs to, so the next
				//	requirement carrying it finds this row rather than
				//	opening a second one
				if mode == "feature" {
					featureRows[subject.name] = thisFeatureRowCount
				}
			} else {
				thisFeatureRowCount = subject.row
			}

			//	a row of its own per subject, or the second would write the
			//	first one's cells
			thisRow := EdgedbTraceRow{
				Names:      make(map[string]string),
				States:     make(map[string]string),
				Coverages:  make(map[string]string),
				Components: make(map[string]string),
				Units:      make(map[string]string),
			}

			//
			// add state to thisFeatureRowCount
			outputTable.Rows[thisFeatureRowCount].States[filterTrace.Header.KeyOf(requirements[i].Level)] = addStateToFeatureRow(outputTable.Rows[thisFeatureRowCount].States[filterTrace.Header.KeyOf(requirements[i].Level)], requirements[i].MStatus, filterTrace.Status)
			// add name to thisFeatureRowCount
			outputTable.Rows[thisFeatureRowCount].Names[filterTrace.Header.KeyOf(requirements[i].Level)] = outputTable.Rows[thisFeatureRowCount].Names[filterTrace.Header.KeyOf(requirements[i].Level)] + requirements[i].ObjectKey + ","

			thisRow.Names[filterTrace.Header.KeyOf(requirements[i].Level)] = requirements[i].ObjectKey
			thisRow.States[filterTrace.Header.KeyOf(requirements[i].Level)] = FilterOnState(false, filterTrace.Header.KeyOf(requirements[i].Level), requirements[i].MStatus, filterTrace.Status)

			thisRow.Coverages[filterTrace.Header.KeyOf(requirements[i].Level)] = requirements[i].Coverage
			thisRow.Components[filterTrace.Header.KeyOf(requirements[i].Level)] = requirements[i].Component
			thisRow.Units[filterTrace.Header.KeyOf(requirements[i].Level)] = requirements[i].Unit

			//	and what stands above it, a SYS.1's measure and hazard
			filterTrace.writeAbove(outputTable, thisFeatureRowCount, &thisRow, requirements[i])
			//	and the requirements above it, up to the roots
			filterTrace.writeChain(outputTable, thisFeatureRowCount, &thisRow, requirements[i])

			// add requirement to outputTable
			outputTable.Rows = append(outputTable.Rows, thisRow)
			thisRequirementRowCount = len(outputTable.Rows) - 1 // this is the row for this requirement that will be used to write the summary in from childs

			// @todo: ASPICE do not require Tests for SYS.1 .. how to deal with it?
			// in case there are no testcases add 'missingTestcase'
			if len(subject.tested) == 0 && needsATest(filterTrace.Header, filterTrace.Header.KeyOf(requirements[i].Level), requirements[i]) {
				outputTable.Rows[thisFeatureRowCount].States[filterTrace.Header.KeyOf(requirements[i].Level)] = addStateToFeatureRow(outputTable.Rows[thisFeatureRowCount].States[filterTrace.Header.KeyOf(requirements[i].Level)], "missingTestcase", filterTrace.Status)
			}

			// testcases
			//
			//	The same loop printRequirement runs for everything below this
			//	level. Neither the level of the last testcase nor the list of
			//	their keys is used here - printRequirement writes both into the
			//	row above it, and this is the row above.
			_, _ = addTestsTo(verbose, prefix, outputTable,
				&thisRow, thisFeatureRowCount, subject.tested, below)

			//	the code that implements it, as printRequirement writes it
			//	for every level below
			addCodeTo(outputTable, &thisRow, thisFeatureRowCount,
				requirements[i].ImplementedBy, below)

			// child requirements
			for j := 0; j < len(requirements[i].ParentOf); j++ {

				if requirements[i].Level == requirements[i].ParentOf[j].Level {
					thisRequirementRowCount = len(outputTable.Rows) // the upcoming next line
				}

				//	only a requirement the table has a column for, reached
				//	through a level the process does not have - see shownBelow
				shown := filterTrace.shownBelow(requirements[i].ParentOf[j])
				for _, child := range shown {
					printRequirement(verbose, outputTable, prefix+"-", *child, thisFeatureRowCount, thisRequirementRowCount, below)
				}
				if len(shown) == 0 && verbose {
					GetLogger().Debug(prefix + "- --> FILTER OUT on header/level = " + requirements[i].ParentOf[j].Level)
				}
			}

			// what is missing below it, missingLink or missingImplementation
			key := filterTrace.Header.KeyOf(requirements[i].Level)
			if gap := gapBelow(filterTrace.Header, key, requirements[i]); gap != "" {
				outputTable.Rows[thisFeatureRowCount].States[key] = addStateToFeatureRow(outputTable.Rows[thisFeatureRowCount].States[key], gap, filterTrace.Status)
				if verbose {
					GetLogger().Debug(prefix + "- --> " + gap)
				}
			}

		}
	}
}

// carriedBelowPasses says whether a requirement below the one the trace
// starts at passes a function or feature filter with what it carries.
//
//	By its own entries where it carries any. One carrying none carries its
//	parent's, and its parent passed, or the trace would not have come down
//	to it: the data carry them down at import, a tree built in memory need
//	not.
//
// @implements SR_31@1.1.1
func carriedBelowPasses(own, wanted string) bool {

	return len(ListOf(own)) == 0 || FilterWantedEntry(own, wanted)
}

// dump requirements to outputTable recursive
//
//	works on mstate
func printRequirement(verbose bool, outputTable *EdgedbTraceTable, prefix string, r EdgedbRequirement, firstFeatureRowCount int, firstRequirementRowCount int, filterTrace FilterTrace) {

	var thisRow EdgedbTraceRow
	thisRow.Names = make(map[string]string)
	thisRow.States = make(map[string]string)
	thisRow.Coverages = make(map[string]string)
	thisRow.Components = make(map[string]string)
	thisRow.Units = make(map[string]string)

	// this requirement
	if verbose {
		GetLogger().Debug(prefix + " r.Level = " + r.Level + ", name = " + r.ObjectKey)
	}
	thisRow.Names[filterTrace.Header.KeyOf(r.Level)] = r.ObjectKey
	thisRow.States[filterTrace.Header.KeyOf(r.Level)] = FilterOnState(false, filterTrace.Header.KeyOf(r.Level), r.MStatus, filterTrace.Status)
	thisRow.Coverages[filterTrace.Header.KeyOf(r.Level)] = r.Coverage
	thisRow.Components[filterTrace.Header.KeyOf(r.Level)] = r.Component
	thisRow.Units[filterTrace.Header.KeyOf(r.Level)] = r.Unit

	//
	// filter based on its own function and feature, then on Vernetzung/Anlauf
	if carriedBelowPasses(r.MFunction, filterTrace.Function) && carriedBelowPasses(r.MFeature, filterTrace.Feature) &&
		processFilterOnRequirements(filterTrace.Header.KeyOf(r.Level), thisRow.States[filterTrace.Header.KeyOf(r.Level)], r.MPlatformLaunch, r.Coverage, r.MPriority, r.MSafety, filterTrace) {

		// add requirement
		outputTable.Rows = append(outputTable.Rows, thisRow)

		//
		// add state to firstFeatureRowCount if not already exists
		if !strings.Contains(outputTable.Rows[firstFeatureRowCount].Names[filterTrace.Header.KeyOf(r.Level)], r.ObjectKey+",") {

			outputTable.Rows[firstFeatureRowCount].Names[filterTrace.Header.KeyOf(r.Level)] = outputTable.Rows[firstFeatureRowCount].Names[filterTrace.Header.KeyOf(r.Level)] + r.ObjectKey + ","
			outputTable.Rows[firstFeatureRowCount].States[filterTrace.Header.KeyOf(r.Level)] = addStateToFeatureRow(outputTable.Rows[firstFeatureRowCount].States[filterTrace.Header.KeyOf(r.Level)], r.MStatus, filterTrace.Status)

			// what is missing below it, missingLink or missingImplementation
			key := filterTrace.Header.KeyOf(r.Level)
			if gap := gapBelow(filterTrace.Header, key, &r); gap != "" {
				outputTable.Rows[firstFeatureRowCount].States[key] = addStateToFeatureRow(outputTable.Rows[firstFeatureRowCount].States[key], gap, filterTrace.Status)
				if verbose {
					GetLogger().Debug(prefix + "- --> " + gap)
				}
			}

			// in case there are no testcases add 'missingTestcase'
			// exception for r4, SYS.3=SWE.1, which is tested on the SWE side
			//
			//	By key. It was an "=" in the name, which is how one process
			//	happens to spell the bridge column.
			if len(r.TestedBy) == 0 && key != "r4" && needsATest(filterTrace.Header, key, &r) {
				outputTable.Rows[firstFeatureRowCount].States[filterTrace.Header.KeyOf(r.Level)] = addStateToFeatureRow(outputTable.Rows[firstFeatureRowCount].States[filterTrace.Header.KeyOf(r.Level)], "missingTestcase", filterTrace.Status)
			}
		}

		// testcases
		levelTestedBy, sumTestedByName := addTestsTo(verbose, prefix, outputTable,
			&thisRow, firstFeatureRowCount, r.TestedBy, filterTrace)

		//	the code that implements it, beside its tests
		addCodeTo(outputTable, &thisRow, firstFeatureRowCount, r.ImplementedBy, filterTrace)

		// add to the firstRequirementRowCount
		// 	wrong behaviour at excel: if cell.content.size > ? than content is written to new row ?!
		//
		if outputTable.Rows[firstRequirementRowCount].Names[levelTestedBy] == "" {
			outputTable.Rows[firstRequirementRowCount].Names[levelTestedBy] = "(" + sumTestedByName + ")"
		} else if !strings.Contains(outputTable.Rows[firstRequirementRowCount].Names[levelTestedBy], "("+sumTestedByName+")") {
			outputTable.Rows[firstRequirementRowCount].Names[levelTestedBy] = outputTable.Rows[firstRequirementRowCount].Names[levelTestedBy] +
				"\n(" + sumTestedByName + ")"
		}

		// child requirements
		for j := 0; j < len(r.ParentOf); j++ {

			//	only a requirement the table has a column for, reached
			//	through a level the process does not have - see shownBelow
			for _, child := range filterTrace.shownBelow(r.ParentOf[j]) {
				printRequirement(verbose, outputTable, prefix+"-", *child, firstFeatureRowCount, firstRequirementRowCount, filterTrace)
			}
		}
	} else {
		if verbose {
			GetLogger().Debug(prefix + "- --> FILTER OUT on processFilterOnRequirements")
		}
	}
}

// add state to feature.row
//
//	format: 'state.name = state.count'
//
// find matching state
//
//	for all requirementState
//		for all filterTrace.Status
//			requirementState == filterTrace.Status
//
// take value of matching state and add to currentFeatureState --> newFeatureState
//
// different input format for requirementState:
//
//	i: 'state.name = state.value \n state.name = state.value \n state.name = state.value'
//	ii: 'state.value'
//	iii: 'state.value, state.value, state.value'
//
// @todo: if requirementState has format iii
//
// @implements SR_5@1.2.1, SR_24@1.1.1
func addStateToFeatureRow(currentFeatureState, requirementState, filterState string) (newFeatureState string) {

	if requirementState == "" {
		return currentFeatureState
	}

	var matchState string
	ssRequirement := strings.Split(requirementState, "\n")
	ssFilter := strings.Split(filterState, ",")

	for i := 0; i < len(ssRequirement); i++ {
		sssRequirement := strings.Split(ssRequirement[i], "=")

		for j := 0; j < len(ssFilter); j++ {
			if strings.TrimSpace(sssRequirement[0]) == ssFilter[j] {
				matchState = strings.TrimSpace(sssRequirement[1])
				break
			}
		}
	}

	if !strings.Contains(requirementState, "=") {
		matchState = requirementState
	}
	if matchState == "" {
		return currentFeatureState
	}

	if currentFeatureState == "" {

		// this is case iii
		if strings.Contains(matchState, ",") {
			// The order is the order the states first appear in, kept in a
			// slice next to the map. Ranging over the map alone gave a
			// different string on every run - go randomises that - so the same
			// input produced "stable=5,approved=1" or "approved=1,stable=5"
			// depending on the day.
			ssStates := strings.Split(matchState, ",")
			states := make(map[string]int)
			var order []string
			for i := 0; i < len(ssStates); i++ {
				if _, seen := states[ssStates[i]]; !seen {
					order = append(order, ssStates[i])
				}
				states[ssStates[i]] = states[ssStates[i]] + 1
			}

			for _, k := range order {
				v := states[k]
				if newFeatureState == "" {
					newFeatureState = k + "=" + strconv.Itoa(v)
				} else {
					newFeatureState = newFeatureState + "," + k + "=" + strconv.Itoa(v)
				}
			}

			// this is case i and ii
		} else {
			newFeatureState = matchState + "=1"
		}
	} else {

		// this is case iii
		if strings.Contains(matchState, ",") {

			// see the note above: the order is kept next to the map, existing
			// entries first and new ones in the order they appear
			states := make(map[string]int)
			var order []string

			// insert existing entires to states-map
			ssCurrentStates := strings.Split(currentFeatureState, ",")
			for i := 0; i < len(ssCurrentStates); i++ {
				ssCurrentStatesValues := strings.Split(ssCurrentStates[i], "=")
				theValue, _ := strconv.Atoi(ssCurrentStatesValues[1])
				if _, seen := states[ssCurrentStatesValues[0]]; !seen {
					order = append(order, ssCurrentStatesValues[0])
				}
				states[ssCurrentStatesValues[0]] = theValue
			}

			// add new values to state-map
			ssStates := strings.Split(matchState, ",")
			for i := 0; i < len(ssStates); i++ {
				if _, seen := states[ssStates[i]]; !seen {
					order = append(order, ssStates[i])
				}
				states[ssStates[i]] = states[ssStates[i]] + 1
			}

			// make output
			for _, k := range order {
				v := states[k]
				if newFeatureState == "" {
					newFeatureState = k + "=" + strconv.Itoa(v)
				} else {
					newFeatureState = newFeatureState + "," + k + "=" + strconv.Itoa(v)
				}
			}

			// this is case i and ii
		} else {
			ssStates := strings.Split(currentFeatureState, ",")
			var foundState bool
			for i := 0; i < len(ssStates); i++ {
				ssNameValue := strings.Split(ssStates[i], "=")
				if ssNameValue[0] == matchState {
					foundState = true
					stateValue, _ := strconv.Atoi(ssNameValue[1])
					stateValue++
					if newFeatureState == "" {
						newFeatureState = ssNameValue[0] + "=" + strconv.Itoa(stateValue)
					} else {
						newFeatureState = newFeatureState + "," + ssNameValue[0] + "=" + strconv.Itoa(stateValue)
					}
				} else {
					if newFeatureState == "" {
						newFeatureState = ssStates[i]
					} else {
						newFeatureState = newFeatureState + "," + ssStates[i]
					}
				}
			}
			if !foundState {
				if newFeatureState == "" {
					newFeatureState = matchState + "=1"
				} else {
					newFeatureState = newFeatureState + "," + matchState + "=1"
				}
			}
		}
	}
	return newFeatureState
}

// which filter a test's stream is held against
//
//	A SYS or vehicle test is named by the platform it is written against, a
//	SWE test by the stream - see streamNameOf in the generator. Holding a SWE
//	result against filterTrace.Platform worked only while both namespaces said
//	"stream-N"; it dropped every SWE result the moment they differed, and said
//	nothing about it.
//
//	Its answer goes to FilterWanted, the same rule function, feature and
//	priority are read by. The three places that compare a stream used
//	strings.Contains until 2026-10-08, which carried the prefix fault those two
//	were fixed for: Contains("P120", "P12") is true, and so was
//	Contains("stream-10", "stream-1") for the names of the time.
//
//	It could not show on generated data then - every preset sets
//	maxCountStreams = 2, and stream-1 and stream-2 are no prefix pair. The
//	hardware generations of 2026-10-11 to 2026-12-04, HW7, HW70 and HW700,
//	were each a prefix of the next. The streams are stream-N again, as the
//	generator names them, so it shows from ten streams on, and
//	Test_TestcaseSubjects_AStreamIsNotAPrefix holds it with stream-10.
//
//	Contains was not carelessness. The converter left special cases open and
//	some values arrive as "xyz" + stream + "xyz", which only a substring test
//	finds - so this correction has to move there.
//	Compensating here means every reader of the field has to know.
//
//	The side is the column's view since 2026-10-15. It was "SYS" or
//	"Vehicle" found in the level's name, which is a spelling: a project that
//	calls its system tests otherwise read the stream instead of the platform.
//	The view as the project's head says it since 2026-12-03 - see
//	Head.StandsIn.
//
// @implements SR_28@1.1.1
func StreamFilterFor(key string, filterTrace FilterTrace) string {
	if filterTrace.Header.StandsIn(key, "sys") {
		return filterTrace.Platform
	}
	return filterTrace.Stream
}

// process filter on requirements
//
// check if
//
//		SYS.1: state == "n/a" || 'verworfen' --> false
//		filterTrace.Platform == "" && filterTrace.Launch == "" --> true
//	 vernetzungAnlauf is '\n' separate with format  = 'vernetzung = anlauf'
//			anlauf contains filterTrace.Launch --> true
//			vernetzung contains filterTrace.Platform --> true
//			if format  = 'xxx' = 'vernetzung' is assumed!
//		'coverage' and 'filterTrace.Coverage' is comma separated
//			coverage contains filterTrace.Coverage --> true
//
//		@todo: filter on states is on level='SYS'
//		@todo: filter on anlauf is on level='SYS' | 'SWE.1'
//
//	 @todo: 'filter out BSM-ZZ' is fixed to 'SYS.1'
//
// @implements SR_27@3.1.1, SR_28@1.1.1, SR_29@1.1.1, SR_30@1.1.1, SR_31@1.1.1, SR_32@1.1.1
func processFilterOnRequirements(key, state, vernetzungAnlauf, coverage, priority, safety string, filterTrace FilterTrace) (result bool) {

	//
	// filter on priority
	//
	//	An object without one is kept, the way an object without a
	//	vernetzung/anlauf is kept below: the priority does not have to be set
	//	at all. It comes down from SYS.1 in the generated data, where every
	//	level carries it, and the real data sets it where it sets it - a
	//	requirement with none makes no claim and is not the one to drop.
	//	"*" is every priority, the way it is every library
	if !FilterWantedAlike(priority, filterTrace.Priority) {
		return false
	}

	//	and the safety class, since 2026-10-17 - but by FilterWantedEntry
	//
	//	An empty safety says "not classified", which is a statement of its
	//	own and not the absence of one: QM is classified and says "not safety
	//	relevant". So the select offers EMPTY, a chosen class means that class
	//	alone, and EMPTY means the unclassified alone - the way function and
	//	feature do it, and not the way priority does.
	if !FilterWantedEntry(safety, filterTrace.Safety) {
		return false
	}

	//
	// filter on level
	// @todo: this is fixed
	//
	//	The top requirement column, by key. It was "SYS.1" found in the name,
	//	which also held for "SYS.1 LH" - both are r1.
	if key == "r1" {
		if state == "filter out BSM-ZZ != ja" {
			return false
		}
	}

	//
	// filter on state
	// if state is '' than filter out
	// if state is 'n/a' || 'verworfen' than filter out
	//	if strings.Contains(level, "SYS") {
	//		if state == "" ||		// 'SWE.3 c' has no state
	if state == "n/a" || state == "verworfen" {
		return false
	}
	//	}

	//
	// filter on vernetzung && anlauf
	//
	//	"*" is every platform and every launch, as for no narrowing.
	//	It went into the comparisons below as a value until 2026-12-09, and
	//	no field names a platform "*".
	platform, launch := filterTrace.Platform, filterTrace.Launch
	if !FilterChosen(platform) {
		platform = ""
	}
	if !FilterChosen(launch) {
		launch = ""
	}
	if vernetzungAnlauf == "" {
		result = true
	} else if platform == "" && launch == "" {
		result = true
	} else if platform != "" && launch != "" {
		ss := strings.Split(vernetzungAnlauf, "\n")
		var rresult bool
		for i := 0; i < len(ss); i++ {
			sss := strings.Split(ss[i], "=")
			if len(sss) == 1 { // the field is the vernetzung alone
				//	equal and not Contains, which would take P120 for
				//	P12 - the prefix fault stream, function and feature
				//	were freed of on 2026-10-08, left standing here.
				//
				//	What held it: three tests named SWE2_Anlauf, which passed
				//	a whole field of "stream-1_vernetzungA" and asked for the
				//	platform "vernetzungA". That was the special case where a
				//	SWE.2 field read as stream_vernetzung rather than
				//	"vernetzung = anlauf", and this function has not had it
				//	for a while. Neither the level nor the stream was read -
				//	the three went on passing with the level set to anything
				//	and filterTrace.Stream deleted - so what they held in
				//	place was the substring comparison alone. Every other
				//	test of this function is green on equality.
				if strings.TrimSpace(sss[0]) == platform {
					rresult = true
					break
				}
			}
			if len(sss) == 2 { // 'vernetzung = anlauf,'
				if strings.Contains(sss[0], "Anlauf") && strings.Contains(sss[1], platform) {
					rresult = true
					break
				} else if strings.Contains(sss[0], platform) && strings.Contains(sss[1], launch) {
					rresult = true
					break
				}
			}
		}
		if rresult {
			result = true
		} else {
			//fmt.Println("--> false: vernetzung/anlauf")
			return false
		}
	} else if platform != "" && launch == "" {
		if strings.Contains(vernetzungAnlauf, platform) {
			result = true
		}
	} else if platform == "" && launch != "" {
		if strings.Contains(vernetzungAnlauf, launch) {
			result = true
		}
	}

	//
	// filter on coverage is
	//	on level='SWE.3' only
	//	and if present
	//
	//	Its column, by key: "SWE.3" found in the name held for SWE.3, SWE.3 c
	//	and SWE.3 m, which are all r7.
	if key == "r7" {
		if coverage != "" && filterTrace.Coverage != "" {
			var rresult bool
			ssC := strings.Split(coverage, ",")
			ssF := strings.Split(filterTrace.Coverage, ",")
			for iC := 0; iC < len(ssC); iC++ {
				for iF := 0; iF < len(ssF); iF++ {
					if ssC[iC] == ssF[iF] {
						rresult = true
						break
					}
				}
			}
			if !rresult {
				//fmt.Println("--> false: coverage")
				return false
			}
		}
	}
	//fmt.Println("-->", result)
	return result
}

// filter on given state
//
//	key is the column, and only r1 is asked about
//
//	@todo: this is fixed
//	state = 'verworfen' || state = 'n/a' --> mstate = ''
//
//
//	example: multiple states
//		states = 'stateX = valueX\nstateY = valueY\nstateZ = valueZ'
//		'valueY' = filterTrace.Status(states, 'stateY')
//
//	example: single state
//		states = 'stateX'
//		'stateX' = filterTrace.Status(states, '')
func FilterOnState(debug bool, key, states, filterState string) (mstate string) {

	// level
	//
	//	The top requirement column, by key. It was the name "SYS.1 LH", which
	//	is what one project calls r1 and no other does.
	if key == "r1" {
		// @todo: this is fixed
		if strings.Contains(filterState, "BSM-ZZ=ja") &&
			!strings.Contains(states, "BSM-ZZ = ja") {

			return "filter out BSM-ZZ != ja"
		}
	}

	// no filter
	if filterState == "" {
		return states
	}

	// single state
	if !strings.Contains(states, "=") {
		return states
	}

	// multiple states
	ssS := strings.Split(states, "\n")
	ssF := strings.Split(filterState, ",")
	for s := 0; s < len(ssS); s++ {
		sss := strings.Split(ssS[s], "=")
		if debug {
			GetLogger().Debug(fmt.Sprint("+ ", sss))
		}
		for f := 0; f < len(ssF); f++ {
			if debug {
				GetLogger().Debug("++ " + ssF[f])
			}
			if ssF[f] == strings.TrimSpace(sss[0]) && len(sss) == 2 {
				mstate = strings.TrimSpace(sss[1])
				break
			}
		}
		// return early
		if mstate != "" {
			break
		}
	}

	// filter out
	// @todo: this is fixed
	if mstate == "verworfen" || mstate == "n/a" {
		mstate = ""
	}

	return mstate
}

// gapBelow is what a requirement misses below it: "missingLink" where no
// requirement is refined out of it, "missingImplementation" where it is the
// level the code is written under and no code implements it, "" otherwise.
//
//	The code is written under the last requirement level of the head - see
//	Head.LastRequirementLevel. That level has no requirement below it, so it
//	never counts a missingLink; what it lacks is code. It was exempt from
//	missingLink below the first level of the table and not at it, so a table
//	asked for r7 counted one on every requirement, until 2026-11-11.
//
//	Nor does a level the head has no requirement level below: there is
//	nothing it could be linked to. The tools' head ends its requirements at
//	r5, and every SR counted one - the user's call of 2026-11-16. Any level
//	below and not rN+1 alone since 2026-11-17: the head of process & tools
//	goes from r2 to r5, and an r2 without an r5 counted none.
//
//	missingImplementation was counted at r7 alone until 2026-11-25, the
//	level the generated code hangs from, whatever the head: the 11 of 131
//	r5 of tools T048.0 without code counted none. The user's call made at
//	the tools import, 2026-11-16, was the last requirement level of the
//	head, and only the missingLink half of it had been written.
//
// @implements SR_1@1.2.1, SR_3@2.2.1, SR_24@1.1.1
func gapBelow(head Head, key string, r *EdgedbRequirement) string {

	if key == head.LastRequirementLevel() {
		if len(r.ImplementedBy) == 0 {
			return "missingImplementation"
		}
		return ""
	}
	if len(r.ParentOf) == 0 && hasLevelBelow(head, key) {
		return "missingLink"
	}
	return ""
}

// needsATest says whether a requirement without a test misses one: where its
// column is verified and its verification_method names test, or names
// nothing at all.
//
//	A requirement verified by demonstration or inspection alone is shown
//	otherwise, and counted no missingTestcase - the user's call of
//	2026-11-16. One that names no method is counted as before. A column the
//	configuration says is not verified - PROC, approved by its merge -
//	counts none, since 2026-11-17: what an empty method means is said there
//	and never guessed from the data.
//
// @implements SR_2@1.2.1, SR_24@1.1.1
func needsATest(head Head, key string, r *EdgedbRequirement) bool {

	if !head.Verified(key) {
		return false
	}
	if r.VerificationMethod == "" {
		return true
	}
	for _, method := range strings.Split(r.VerificationMethod, ",") {
		if strings.TrimSpace(method) == "test" {
			return true
		}
	}
	return false
}

// hasLevelBelow says whether the head has a requirement level below the one
// of this key: an rM with M greater than the N of rN. false for a key not of
// that form.
func hasLevelBelow(head Head, key string) bool {

	n, ok := levelNumber(key)
	if !ok {
		return false
	}
	for _, column := range head {
		if m, ok := levelNumber(column.Key); ok && m > n {
			return true
		}
	}
	return false
}

// levelNumber is the N of a requirement level's key rN.
func levelNumber(key string) (int, bool) {

	if !strings.HasPrefix(key, "r") {
		return 0, false
	}
	n, err := strconv.Atoi(key[1:])
	return n, err == nil
}

// addCodeTo writes the code a requirement is implemented by into its row and
// into the feature row, the way addTestsTo writes its tests.
//
//	Only where the head has a column for it. The cell shows MStatus, which for
//	code is its change against the library before - new, changed,
//	unchanged. Nothing is a gap here: code is the bottom of the V, and its
//	tests are written for the requirement it implements.
func addCodeTo(outputTable *EdgedbTraceTable, thisRow *EdgedbTraceRow, featureRow int,
	codes []*EdgedbCode, filterTrace FilterTrace) {

	for _, code := range codes {
		key := filterTrace.Header.KeyOf(code.Level)
		if !filterTrace.Header.Has(key) {
			continue
		}

		thisRow.Names[key] = thisRow.Names[key] + code.ObjectKey + ","
		thisRow.States[key] = thisRow.States[key] + FilterOnState(false, key, code.MStatus, filterTrace.Status) + ","
		thisRow.Components[key] = code.Component

		if !strings.Contains(outputTable.Rows[featureRow].Names[key], code.ObjectKey+",") {
			outputTable.Rows[featureRow].Names[key] = outputTable.Rows[featureRow].Names[key] + code.ObjectKey + ","
			outputTable.Rows[featureRow].States[key] = addStateToFeatureRow(outputTable.Rows[featureRow].States[key], code.MStatus, filterTrace.Status)
		}
	}
}

// addTestsTo fills a row with the testcases of a requirement and their results.
//
//	The same eighty lines stood in ProcessRequirements and in printRequirement,
//	one walking the first level and the other everything below it. 88 per cent
//	of the text was the same, and the difference was a missing branch rather
//	than an intention: a SWE testcase of another stream reached the root row
//	and not the rows under it, for as long as both copies existed.
//
//	thisRow is filled in place, which is how the caller sees it: a row is
//	appended to the table before it is filled, and the copy in the table
//	shares the maps.
//
//	lastLevel is the level of the last testcase that got through the filter,
//	and sumNames the keys of all of them. printRequirement writes both into the
//	row of the requirement above it; ProcessRequirements has no use for either
//	and says so by ignoring them.
//
// @implements SR_4@1.2.1, SR_28@1.1.1
func addTestsTo(verbose bool, prefix string, outputTable *EdgedbTraceTable,
	thisRow *EdgedbTraceRow, featureRow int, tested []*EdgedbTest,
	filterTrace FilterTrace) (lastLevel, sumNames string) {

	for j := 0; j < len(tested); j++ {

		if verbose {
			GetLogger().Debug(prefix + " testedBy: level = " + tested[j].Level + ", name = " + tested[j].ObjectKey + ", stream = " + tested[j].Stream + ", mstate = " + tested[j].MStatus)
		}
		//	the testcase against the filter of its own side
		if !FilterWanted(tested[j].Stream,
			StreamFilterFor(filterTrace.Header.KeyOf(tested[j].Level), filterTrace)) {
			if verbose {
				GetLogger().Debug(prefix + "- --> FILTER OUT on stream = " + tested[j].Stream)
			}
			continue
		}

		lastLevel = filterTrace.Header.KeyOf(tested[j].Level)
		//
		// add to current row
		thisRow.Names[lastLevel] = thisRow.Names[lastLevel] + tested[j].ObjectKey + ","
		thisRow.States[lastLevel] = thisRow.States[lastLevel] + FilterOnState(false, lastLevel, tested[j].MStatus, filterTrace.Status) + ","
		sumNames = sumNames + tested[j].ObjectKey + ","
		//
		// add name and state to featureRow
		if !strings.Contains(outputTable.Rows[featureRow].Names[lastLevel], tested[j].ObjectKey+",") {
			outputTable.Rows[featureRow].Names[lastLevel] = outputTable.Rows[featureRow].Names[lastLevel] + tested[j].ObjectKey + ","
			outputTable.Rows[featureRow].States[lastLevel] = addStateToFeatureRow(outputTable.Rows[featureRow].States[lastLevel], tested[j].MStatus, filterTrace.Status)

			// in case there are no testresults add 'missingTestresult'
			if len(tested[j].ResultOf) == 0 {
				outputTable.Rows[featureRow].States[lastLevel] = addStateToFeatureRow(outputTable.Rows[featureRow].States[lastLevel], "missingTestresult", filterTrace.Status)
				if verbose {
					GetLogger().Debug(prefix + "- --> MISSING Testresults")
				}
			}
		}

		// testresults
		var levelResultOf string
		for k := 0; k < len(tested[j].ResultOf); k++ {

			if verbose {
				GetLogger().Debug(prefix + "- resultOf: level = " + tested[j].ResultOf[k].Level + ", name = " + tested[j].ResultOf[k].ObjectKey + ", stream = " + tested[j].ResultOf[k].Stream + ", mstate = " + tested[j].ResultOf[k].MStatus)
			}

			//	the platform of a system test, the stream of a software one
			//
			//	StreamFilterFor says which of the two the level means. A system
			//	test carries a platform in its stream field and a software test a
			//	stream, and the field is called the same on both.
			if !FilterWanted(tested[j].ResultOf[k].Stream,
				StreamFilterFor(filterTrace.Header.KeyOf(tested[j].ResultOf[k].Level), filterTrace)) {
				if verbose {
					GetLogger().Debug(prefix + "- --> FILTER OUT on stream = " + tested[j].ResultOf[k].Stream)
				}
				continue
			}

			levelResultOf = filterTrace.Header.KeyOf(tested[j].ResultOf[k].Level)

			//
			// add to current row, once
			//
			//	A result reaches a row once per test it belongs to, and since
			//	ThroughProcedures (2026-11-12) one result of a procedure belongs
			//	to the procedure and to each case it carries out - the cases and
			//	the procedure are one run, one verdict in the row.
			if !hasName(thisRow.Names[levelResultOf], tested[j].ResultOf[k].ObjectKey) {
				thisRow.Names[levelResultOf] = thisRow.Names[levelResultOf] + tested[j].ResultOf[k].ObjectKey + ","
				thisRow.States[levelResultOf] = thisRow.States[levelResultOf] + FilterOnState(false, levelResultOf, tested[j].ResultOf[k].MStatus, filterTrace.Status) + ","
			}

			//
			// add name and state to featureRow
			if !strings.Contains(outputTable.Rows[featureRow].Names[levelResultOf], tested[j].ResultOf[k].ObjectKey+",") {
				outputTable.Rows[featureRow].Names[levelResultOf] = outputTable.Rows[featureRow].Names[levelResultOf] + tested[j].ResultOf[k].ObjectKey + ","
				outputTable.Rows[featureRow].States[levelResultOf] = addStateToFeatureRow(outputTable.Rows[featureRow].States[levelResultOf], tested[j].ResultOf[k].MStatus, filterTrace.Status)
			}
		}
	}

	return lastLevel, sumNames
}

// hasName says whether a cell of names, "a,b,", holds this one - as a whole
// name, so TR_1 is not found in TR_11
func hasName(names, name string) bool {
	return strings.Contains(","+names, ","+name+",")
}

// LibrariesOf are the names of the libraries a scope narrows to, none for
// every one.
//
//	One library where one is named, the names a star stands for under a star,
//	sorted and each once, and none where nothing is named or the star stands
//	for nothing resolved. Which lproject is read in which of them is
//	HoldsLibraryOf.
func (filterTrace FilterTrace) LibrariesOf() []string {
	switch filterTrace.Library {
	case "":
		return nil
	case "*":
		return LibraryNames(filterTrace.Libraries)
	}
	return []string{filterTrace.Library}
}

// LibraryNames are the libraries of a star, sorted and each once.
func LibraryNames(libraries map[string]string) []string {

	var names []string
	for _, name := range libraries {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// LibraryOfLProjects is one library a star stands for, with the lprojects it
// is the newest of.
type LibraryOfLProjects struct {
	Name      string
	LProjects []string
}

// LProjectsByLibrary are the libraries of a star, each with the lprojects
// read in it, both sorted - for a store that narrows in its own query.
func LProjectsByLibrary(libraries map[string]string) []LibraryOfLProjects {

	var out []LibraryOfLProjects
	for _, name := range LibraryNames(libraries) {
		var lprojects []string
		for lproject, library := range libraries {
			if library == name {
				lprojects = append(lprojects, lproject)
			}
		}
		slices.Sort(lprojects)
		out = append(out, LibraryOfLProjects{Name: name, LProjects: lprojects})
	}
	return out
}

// NarrowsLibrary says whether the scope narrows by library at all: a library
// named, or a star the reporter resolved.
func (filterTrace FilterTrace) NarrowsLibrary() bool {
	switch filterTrace.Library {
	case "":
		return false
	case "*":
		return len(filterTrace.Libraries) > 0
	}
	return true
}

// HoldsLibraryOf says whether an object of this project delivered in this
// library is in the scope.
//
//	Every object where no library narrows the scope, the library named where
//	one is, and under a star the newest library of the object's own lproject;
//	an object of a project the star does not name is not held.
func (filterTrace FilterTrace) HoldsLibraryOf(project, library string) bool {
	switch filterTrace.Library {
	case "":
		return true
	case "*":
		if len(filterTrace.Libraries) == 0 {
			return true
		}
		newest, found := filterTrace.Libraries[project]
		return found && newest == library
	}
	return library == filterTrace.Library
}
