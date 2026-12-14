package generator

import "github.com/treporting/trace/storage"

// generated is the data being generated: the tree the generator hands the
// storage, and beside it what the generator looks things up by while it
// builds.
//
//	The lookups were private fields of the tree until 2026-12-03, when the
//	generator moved out of the storage. They are the generator's alone - the
//	storage reads none of them - so they stay here and the tree carries data
//	only.
type generated struct {
	*storage.SyntheticDataModel

	//	what addProjectSystemBaselineArtifactFromObjects looks things up by
	//
	//	It searched the four slices linearly on every call. The artifact search
	//	compares seven fields and one of them is the object key, so it never
	//	found anything and always ran the whole list: medium took 5 m 21 s for
	//	49750 requirements. With these it is seconds.
	projectIndex  map[string]*storage.EdgedbProject
	systemIndex   map[string]*storage.EdgedbSystem
	baselineIndex map[string]*storage.EdgedbBaseline
	artifactIndex map[string]*storage.EdgedbArtifact
	storedAt      map[string]bool

	//	the project-to-baseline pairs already linked
	//
	//	The baselines exist before anything is put under them now, so "newly
	//	created" is no longer the same as "not linked yet".
	baselineOf map[string]bool

	//	the running number and the ObjectID of every path, the counter of the
	//	running numbers of every level in a project, and the counter of every
	//	DOORS module - see levelBuilder.serialOf and objectIDOf
	serials        map[string]int64
	serialCounters map[string]int64
	objectIDs      map[string]int64
	moduleCounters map[string]int64

	//	what each function of the source code and each test procedure stood
	//	for in each library, by project, object and library - see changeOf
	revisionBefore map[string]string

	//	how many test procedures of each library were compared with their
	//	last revision so far, by project and library - see procedureChange
	proceduresCompared map[string]int

	//	the libraries of each lproject in the order they were delivered, and
	//	the place of each, for the library before - see libraryBefore
	libraryOrder map[string][]string
	libraryPlace map[string]int

	//	the revision each module is at, by rproject and module
	//
	//	A revision belongs to a module and counts up as that module changes -
	//	it has nothing to do with the release. The generator wrote
	//	"revision-" + the release number for every module alike, which made
	//	the two look like one thing.
	moduleRevision map[string]int

	//	the objects of a level per library the release before held, by rproject
	//
	//	A release continues the one before it: what it already had keeps its key
	//	and is in every library of the new release, and only what it did not
	//	hold is new and enters one library at a time. Held by project and text,
	//	the identity of an object across releases, and not by a count:
	//	a count let an old object slip beyond it when the trees before it grew,
	//	and it entered late like a new one (trace#107).
	held map[string]map[string]bool
}
