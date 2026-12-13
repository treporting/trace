package storage

//	What changes from one revision to the next.
//
//	The level table says what the trace is made of; this says how much of it
//	each revision carries. They are two different questions: a level sits where
//	it sits whatever the revision, and the counts grow as work goes on -
//	requirements are added, testcases follow them, results follow the testcases.
//
//	Before this, every revision of the synthetic data was identical: all 15
//	releases of medium held the same 200 roots and the same 21312 nodes,
//	counted one by one on 2026-09-14. A model where nothing changes between
//	baselines cannot show anything a report about baselines would show.

// Revision is the shape of one revision.
//
//	The sequence of them, one per release, is revisions of configuration.yaml
//	in generator-trace since 2026-12-04, and the generator's RevisionAt reads
//	it. It was the table Revisions here until then, which only the generator
//	and the tests read.
type Revision struct {
	//	how many requirements the root level makes per feature
	Roots int

	//	how many testcases each requirement carries, and how many results each
	//	testcase carries
	TestcasesPerRequirement float64
	TestresultsPerTestcase  float64

	//	the share of the testresults that come out failed, 0 to 1
	FailedShare float64

	//	the share of the test procedures of a library whose description
	//	changes, 0 to 1 - a tester or an AI reworks one, for no
	//	reason the data could give
	ChangedShare float64

	//	the shares of draft, review and settled among the requirements and the
	//	testcases of this revision, adding to 1
	//
	//	The settled state is approved, on a requirement and on a testcase -
	//	they mature at the same rate.
	//	A test result is neither: it is passed or failed, and FailedShare says
	//	how many of each.
	//
	//	Work matures: a first revision is all draft, and by the fourth most of
	//	it has settled. Held apart from the failure share because they say
	//	different things - one is how far the writing has got, the other how far
	//	the testing has.
	DraftShare   float64
	ReviewShare  float64
	SettledShare float64

	//	RepeatRuns says whether a testcase that was run gets run again.
	//
	//	Off, a testcase has one run: one artifact, one revision, one system,
	//	one library. On, it has as many as TestresultsPerTestcase asks for - two
	//	from the third revision on - each a revision of its own artifact, and
	//	only the last of them is in the baseline. The earlier ones are in the
	//	system and in no delivery, which is what a re-run looks like: the tests
	//	were run, some failed, something was changed and they were run again.
	//
	//	Off by default, because it doubles every result level and the thing
	//	that is meant to change as work goes on is the outcome - FailedShare
	//	says that already. On for the day the repeat itself is the question.
	//
	//	A field of the shape and not a package variable since 2026-10-15: the
	//	generator sets it from the sizes it was handed, so a test that switches
	//	it on does so for its own run and leaves nothing behind for the next.
	RepeatRuns bool
}

// RunsPerTestcase is how many runs of a testcase are generated at this shape.
//
//	The table says how many runs the work has had by this revision. Only one
//	of them is generated while RepeatRuns is off, because the earlier runs are
//	in no baseline and every level under them would be built for nothing - see
//	RepeatRuns.
//
//	Read by countFor, which builds them, and by MultipliersFor, which says how
//	many records a size target gives. The two had the cap in one place only,
//	and the sizing then promised twice the results the generator makes.
func RunsPerTestcase(shape Revision) float64 {
	if !shape.RepeatRuns && shape.TestresultsPerTestcase > 1 {
		return 1
	}
	return shape.TestresultsPerTestcase
}
