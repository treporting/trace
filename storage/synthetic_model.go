package storage

//
// The data set a reporter answers from, as one tree.
//
// What the generator hands the storage (generator-trace), what a file holds
// (Write, Read) and what a branch is read back into (ReadSyntheticData). The
// generator lived here until 2026-12-03, in this package, and kept what it
// looks things up by while it builds in private fields of this type; both
// went to generator-trace, so the storage holds the tree and nothing of how
// it was made.
//

// the one body of data a reporter answers from
//
//	Filled by exactly one of three at startup: CreateSyntheticData generates
//	it, SyntheticDataModel.Read builds it out of json, or ReadSyntheticData
//	reads it out of a branch. Which one is a decision of the run - see
//	the reporter, which refuses more than one.
//
//	One variable and not two. There was a FromEdgedb beside it for a few hours
//	on 2026-10-12, so that a request could pick a tree with "source" and the
//	generated data could be compared against the same data read back; it found
//	four faults on the write side and then went, because two bodies of the same
//	data in one process is not a design, it is a measurement.
var SyntheticData SyntheticDataModel

type SyntheticDataModel struct {
	Name string

	//	the sizes this data was generated with
	//
	//	Carried by the data and not kept beside it, so that a test asking how
	//	many of something to expect asks the data it is looking at. Zero for
	//	data read from a file or a branch, which says nothing about how it was
	//	made.
	Sizes SyntheticSizeSet `json:"-"`

	Organizations []Organization
	//
	// used to store unique
	Requirements []*EdgedbRequirement `json:"-"`
	Testcases    []*EdgedbTest        `json:"-"`

	//	the testresults as a list, beside hanging on their testcases
	//
	//	A level names one type - the seven requirement levels, the seven TP
	//	and TC and the six TR do not overlap - so a route that answers one level walks one
	//	list. Reaching the TR levels through requirement -> testedBy ->
	//	resultOf meant reading all three types to answer six of nineteen
	//	levels. See Source.ScopedReduced.
	Testresults []*EdgedbTestresult `json:"-"`

	//	the hazards and their measures as one list, h1 and h2, beside hanging
	//	in their release
	Hazards []*EdgedbHazard `json:"-"`

	//	the code, the functions of the units' source files, each hanging
	//	from the requirements it implements - see BuildSourceCode
	Codes []*EdgedbCode `json:"-"`

	//	the clauses as one list, beside hanging in their release
	Normatives []*EdgedbNormative `json:"-"`
	//
	Baselines  []*EdgedbBaseline
	Artifacts  []*EdgedbArtifact `json:"-"`
	Systems    []*EdgedbSystem   `json:"-"`
	Projects   []*EdgedbProject
	Components []*EdgedbComponent
}
