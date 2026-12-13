package generator

//	The levels of the synthetic data, as a table rather than as loop nesting.
//
//	synthetic.go builds one nesting per level, and the level name appears as a
//	string literal at eighteen places. Two levels are missing because adding one
//	meant adding a nesting - the file says so itself at the top, "@todo: insert
//	data for SWE.5". Here a level is a row.
//
//	PerItem is the shape this table intends, taken from what small and medium
//	produce. It is not what the generator does today, and that is the point:
//	counted on 2026-09-14, nine of the eleven ratios between a level and the
//	level above it differ between tiny and small, and two differ between small
//	and medium as well. The presets are not one model at three sizes, they are
//	three models - which is why large comes out smaller than medium and why a
//	byte target cannot work until there is one shape.
//
//	levels_test.go holds the structure against the generator, the arithmetic
//	against the table, and writes the divergence down.

// Kind is which of the three types a level builds.
import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/treporting/trace/generator/configuration"
	"github.com/treporting/trace/storage"
)

type Kind int

const (
	KindRequirement Kind = iota
	KindTestcase
	KindTestresult
)

func (k Kind) String() string {
	switch k {
	case KindRequirement:
		return "requirement"
	case KindTestcase:
		return "testcase"
	case KindTestresult:
		return "testresult"
	}
	return "unknown"
}

// Module is one module of a level, with its share of that level's items.
//
//	A list and not a count, because the real data is not even: over the
//	SourceIDs of every SYS-LH requirement the four modules configured on SYS.1
//	carry 298692, 257682, 165371 and 27193 references. A count would make four
//	equal ones.
type Module struct {
	Name   string
	Weight float64

	//	how many revisions this module reaches over the whole run
	//
	//	Zero means one per release, which is the simple case. A larger number
	//	means the module is revised more often than baselines are drawn - the
	//	real data does this: a release holds one module at 0.10, 0.11, 0.12
	//	and 0.13.2, four states of one module under one baseline.
	Revisions int
}

// Level is one level of the trace, and its place in the graph.
type Level struct {
	Name string
	Kind Kind

	//	whether a level of testcases holds the test procedures rather than
	//	the test cases - SWE.6 TP beside SWE.6 TC. A test case carries the
	//	results; a procedure is how it is run, which a contractor delivers
	//	where testing is let as a work package - the user's case, and the
	//	naming of 2026-10-19 (it was TS and TI, the other way round). Said
	//	here and not read off the name: it decides the artifact's category,
	//	see Category.
	Procedure bool

	//	the level above; "" for a root
	Under string

	//	how many items per item of the level above
	//
	//	A ratio and not a count: SWE.2 has one item per four of SWE.1, which
	//	the generator writes as maxDivRequirementsSwe2 = 4.
	PerItem float64

	//	the store the level's objects live in, "s-1" to "s-7"
	//
	//	Seven stores, not three: the system side and the software side keep
	//	their requirements apart, and test cases and test results are separate
	//	stores again on each side.
	//
	//	  s-1  SYS.1, SYS.2, SYS.3
	//	  s-2  SYS.3=SWE.1, SWE.1, SWE.2
	//	  s-3  SWE.3 and the SWE test cases
	//	  s-4  the SYS test cases       s-5  the SYS test results
	//	  s-7  the SWE test results
	//
	//	The software design and the tests written for it are one store: they
	//	are the same file tree, checked out together, and SWE.4, SWE.5 and
	//	SWE.6 live beside the units they test. s-6 holds nothing now.
	//
	//	It had been one store per kind - every requirement in s-1, every test
	//	case in s-2, every result in s-3 - which put SWE.3 and SYS.1 in the same
	//	store and no report could tell them apart.
	System string

	//	the prefix of the ObjectKey, "SYS 2." and so on
	Label string

	Modules []Module

	//	whether this level lives inside an lproject
	//
	//	The old nesting starts a loop over lprojects at SYS.3, so SYS.3 and
	//	everything below it is built once per lproject and carries the lproject
	//	name in Project rather than the release name. GetRequirements filters on
	//	exactly that - it keeps the third level only where Project equals the
	//	lproject asked for - so it is part of the shape, not a detail.
	InLProject bool

	//	how many items this level has per subsystem and release, all told
	//
	//	A count and not a ratio, for a level whose size does not follow the one
	//	above it: the design has about as many pieces as the architecture has
	//	components, however many requirements there are. Where it is set,
	//	PerItem is what the arithmetic of MultipliersFor uses and this is what the
	//	generator builds.
	//	PlusComponents adds the components of the subsystem to it, so the count
	//	follows the preset rather than repeating a number worked out from it
	//	once.
	Total          int
	PlusComponents bool

	//	whether this level is written per unit of a component
	//
	//	The architecture cuts the subsystem into components and each of those
	//	into units, and the detailed design and its tests are written per unit:
	//	one artifact each, module_id the unit, and the path beside it naming
	//	the component - {unit}{unit_ext} and {component} in the configuration file.
	//
	//	It also says there is no stream here. A stream separates platforms, and
	//	the design of a unit is not cut along that line.
	PerUnit bool

	//	where an artifact of this level sits: the path of the configuration
	//	file, placeholders in braces
	//
	//	The file's since 2026-12-04. It was a place under the system or the
	//	subsystem until then, with a "%d" filled from PathFill, and empty below
	//	SYS.3, where the generator built the path out of the architecture.
	Path string

	//	the stores of a level that is run per stream, one per platform
	//
	//	Where it is set it replaces System: the first entry is the store of the
	//	first stream, the second of the second. The system test results are written
	//	to SVN on one platform and to a document management system on the
	//	other, and a report that asks where a result is kept has to be told.
	SystemPerStream []string

	//	which stream runs the whole set, the others running half of it
	//
	//	The first by default. The system tests are the other way round: the
	//	second platform runs everything and the first half of it.
	FullStream int

	//	whether this level belongs to a component rather than to a unit
	//
	//	SWE.5 integrates the components, so its tests sit under the component
	//	they integrate - beside its units folder, not in it. Only the
	//	architecture requirements that describe a component carry one; the
	//	twenty beside them are the architecture at large and are not integrated
	//	one by one.
	//
	PerComponent bool

	//	whether this level is run once per stream
	//
	//	A stream is a platform. The design of a unit is one thing whatever it
	//	runs on, but its results are not: the same tests are run on each
	//	platform and each run is its own file. So a level marked here has one
	//	object per stream, and its artifact is named after both the unit and
	//	the stream.
	//
	//	Not every stream does all of them. stream-1 runs the whole set,
	//	stream-2 half of it - the second platform lags the first, which is what
	//	a report of coverage per platform is for in the first place.
	PerStream bool

	//	whether this level's work is redone in every library
	//
	//	A library is a delivery of the subsystem, and what it delivers is the
	//	implementation and the tests of it: SWE.3 and SWE.4, SWE.5, SWE.6. The
	//	architecture and the design above them belong to the release and are
	//	not cut again for every one.
	//
	//	A level so marked gets an artifact per library of the release rather
	//	than one under the library that was current when it closed.
	PerLibrary bool

	//	how many of this level's requirements hang from nothing
	//
	//	A requirement that was written without a link to the level above it.
	//	Real modules carry them, and a report about traceability is there to
	//	find them - so the synthetic data has to contain some, or the report
	//	has nothing to show and nothing to be tested against.
	//
	//	They differ from their siblings in exactly one way: no parent. They
	//	carry the same revision and baseline, they are tested the same way and
	//	they have the same levels below them. They have no function and no
	//	feature, because those come down the tree from the root.
	//
	//	A count per release, and per lproject for a level inside one - not per
	//	tree, or the number would be multiplied by the functions and features.
	Orphans int

	//	whether this level is what was built rather than written down
	//
	//	The bottom of the V: source code, and later object code. Its objects
	//	are carried as requirements and are none, so its artifacts are not
	//	requirement documents either - see Category. Built by a pass of its
	//	own, BuildSourceCode, not by the tree.
	Built bool

	//	whether this level is settled in the last release
	//
	//	The SYS requirements are done by the end: every one of them approved,
	//	whatever share the revision hands the rest. Settled is approved, on a
	//	requirement and on a testcase, the same word the shares use.
	//
	//	The items of such a level are set aside rather than counted, so the
	//	levels that do follow the shares still meet them among themselves.
	SettledAtTheEnd bool
}

// Levels is the trace as it stands: the levels of the configuration file,
// with what the code adds to each.
//
//	Read from the file since 2026-12-04: the store, the level above, the count
//	per parent, the orphans, the platforms or streams, whether a level is
//	built per library, its category, its module and path, and the revisions
//	of the SYS.1 modules.
//	What the file has no place for is levelsInCode's, matched by the name.
//	Hazards and clauses are levels of the file too and no rows here - their own
//	builders make them, and storeHolds names them under their stores.
//
//	Set once at the start: from the delivered file here, and anew by
//	UseConfiguration where a file is named on the command line. Read it, never
//	write it.
var Levels, storeCategories, storeHolds = levelsOfDelivered()

// levelsInCode is what a level needs beyond the configuration file, by its
// name: the label, whether a level is built per unit, per component or per
// subsystem, a count of its own.
//
//	SWE.5 TC and SWE.5 TR SiL were rows with a PerItem of 0 for a long while -
//	present in the table, never filled by the generator. They now carry the
//	same PerItem as SWE.4 and SWE.6, so SWE.3 is tested on all three.
//
//	PerItem stands here only where the file leaves per_parent out: a test
//	result follows the runs of its revision, SWE.2 and SWE.3 a count of their
//	own, and the source code is built by a pass of its own.
var levelsInCode = map[string]Level{
	//	the feature and the function come down the tree from SYS.1
	//
	//	They used to stop at SYS.1, so asking the trace for a feature with the
	//	view set to SWE found nothing at all: the trace starts at SWE.1 and no
	//	SWE.1 carried one. One switch for both, which is what the project asked
	//	for - a requirement reached from a function belongs to that function as
	//	much as to its feature.
	//
	//	The modules, one per function, are module_revisions of the file.
	"SYS.1": {PerItem: 1, Label: "SYS 1.",
		SettledAtTheEnd: true},
	"VAL.1 TC": {Label: "VAL.1 TC."},
	"VAL.1 TR": {PerItem: 1, Label: "VAL.1 TR."},

	"SYS.2": {Label: "SYS 2.",
		SettledAtTheEnd: true},
	"SYS.5 TC": {Label: "SYS.5 TC."},
	"SYS.5 TR": {PerItem: 1, Label: "SYS.5 TR."},

	"SYS.3": {Label: "SYS 3.",
		SettledAtTheEnd: true, InLProject: true},
	"SYS.4 TC":     {Label: "SYS.4 TC.", InLProject: true},
	"SYS.4 TR HiL": {PerItem: 1, Label: "SYS.4 TR.", InLProject: true},

	"SYS.3=SWE.1": {Label: "SYS 3=SWE 1.", InLProject: true},
	"SWE.1":       {Label: "SWE 1.", InLProject: true},
	//	the specification of the qualification test, beside its implementation
	//
	//	What the test is to show, written down before it is coded: a testcase
	//	as specified, where SWE.6 TC below is the testcase as implemented. The
	//	one level that has both since 2026-10-15 - the user's choice, so the
	//	tests tab has a specification to show beside the implementation and
	//	the results. Written once and not per platform, so no stream; in DOORS
	//	with the other specifications and not in the code, so s-4 and a path.
	//	Delivered per library like the implementation and its results, so the
	//	three share an axis in the chart - it was per release for a day, and
	//	the user corrected it. Nothing is run from it - the results hang from
	//	the implementation.
	"SWE.6 TP": {Procedure: true, Label: "SWE.6 TP.", InLProject: true},
	//	SWE.6 TC and not TC since 2026-10-16: beside a specification, TC no
	//	longer said which of the two it is
	"SWE.6 TC":     {Label: "SWE.6 TC.", InLProject: true},
	"SWE.6 TR PiL": {PerItem: 1, Label: "SWE.6 TR.", InLProject: true},

	//	the design is as big as the architecture, not as big as the
	//	requirements: components and twenty more
	"SWE.2": {PerItem: 2, Label: "SWE 2.",
		Total: 20, PlusComponents: true, InLProject: true},
	"SWE.3": {PerItem: 2, Label: "SWE 3.",
		PerUnit: true, InLProject: true},
	//	the source code, one object per unit, under every SWE.3 of the unit
	//
	//	PerItem 0, so the tree passes it by: a unit's requirements come from
	//	several trees, and BuildSourceCode makes the object once they all
	//	stand. The row is here for the key, the store and the artifacts.
	"SC": {PerItem: 0, Label: "SC.", InLProject: true},
	"SWE.4 TC": {Label: "SWE.4 TC.",
		PerUnit: true, InLProject: true},
	"SWE.4 TR MiL": {PerItem: 1, Label: "SWE.4 TR.", InLProject: true},

	//	SWE.5 tests SWE.2, the way SWE.4 tests SWE.3 and SWE.6 tests SWE.1 - the
	//	architecture is what an integration test verifies. It hung from SWE.3
	//	until 2026-09-15, copied off the SWE.4 pair above it when these two rows
	//	were written, and with PerItem 0 nothing ever built it to say so.
	"SWE.5 TC": {Label: "SWE.5 TC.",
		PerComponent: true, InLProject: true},
	"SWE.5 TR SiL": {PerItem: 1, Label: "SWE.5 TR.",
		PerComponent: true, InLProject: true},
}

// builtApart is the categories of the file a builder of their own makes:
// their levels are no rows of Levels.
var builtApart = map[string]bool{"Hazard": true, "Normative": true}

// levelsOfDelivered is the level table and the stores of the delivered
// configuration file.
//
//	A delivered file the code cannot build from is a broken build, so the
//	package does not start.
func levelsOfDelivered() ([]Level, map[string]string, map[string][]string) {
	levels, categories, holds, err := levelsOf(configuration.Current())
	if err != nil {
		panic("generator/configuration/configuration.yaml: " + err.Error())
	}
	return levels, categories, holds
}

// UseConfiguration builds the level table and the stores anew from a
// configuration - the file named on the command line.
//
//	Called once at the start, before anything is read; the tables built from
//	Levels are built again on their next use.
func UseConfiguration(c *configuration.Configuration) error {
	levels, categories, holds, err := levelsOf(c)
	if err != nil {
		return err
	}
	Levels, storeCategories, storeHolds = levels, categories, holds
	tables.Store(nil)
	return nil
}

// levelsOf is the level table, the category of each store and what a store
// holds besides the levels, out of a configuration.
func levelsOf(c *configuration.Configuration) ([]Level, map[string]string, map[string][]string, error) {

	categories := make(map[string]string, len(c.Stores))
	for name, store := range c.Stores {
		categories[name] = store.Category
	}

	holds := map[string][]string{}
	var levels []Level
	categoryInFile := map[string]string{}
	for _, entry := range c.Levels {
		if builtApart[entry.Category] {
			//	by the file's name, which has to be the head's: the reporter
			//	finds a level of a store's text by its name in the head
			if key := storage.SyntheticHead().KeyOf(entry.Name); key != entry.Key {
				return nil, nil, nil, fmt.Errorf("level %s: key %s in the file, %s in the head", entry.Name, entry.Key, key)
			}
			for _, store := range entry.Stores() {
				holds[store] = append(holds[store], entry.Name)
			}
			continue
		}
		lvl, err := levelOf(entry)
		if err != nil {
			return nil, nil, nil, err
		}
		levels = append(levels, lvl)
		categoryInFile[lvl.Name] = entry.Category
	}

	//	the category the code gives a level is the one the file gives it
	//
	//	Asked once the whole table stands: a level of test cases is a
	//	specification where a level of procedures sits beside it.
	for _, lvl := range levels {
		if got := lvl.categoryAmong(levels); got != categoryInFile[lvl.Name] {
			return nil, nil, nil, fmt.Errorf("level %s: category %s in the file, the code makes it %s",
				lvl.Name, categoryInFile[lvl.Name], got)
		}
	}

	return levels, categories, holds, nil
}

// levelOf is one level: the file's entry and what the code adds to it.
func levelOf(entry configuration.Level) (Level, error) {

	lvl, ok := levelsInCode[entry.Name]
	if !ok {
		return Level{}, fmt.Errorf("level %s: the code knows nothing of it beyond the file", entry.Name)
	}
	if key := storage.SyntheticHead().KeyOf(entry.Name); key != entry.Key {
		return Level{}, fmt.Errorf("level %s: key %s in the file, %s in the head", entry.Name, entry.Key, key)
	}
	//	where the level stands in the trace is the storage's, which reads
	//	every project by it: data generated otherwise would not read back as
	//	it was written
	if under := storage.SyntheticHead().KeyOf(entry.Under); under != storage.UnderOfKey(entry.Key) {
		return Level{}, fmt.Errorf("level %s: under %s in the file, %s in the storage", entry.Name, under, storage.UnderOfKey(entry.Key))
	}
	if entry.PerLibrary != storage.IsPerLibrary(entry.Key) {
		return Level{}, fmt.Errorf("level %s: per_library %v in the file, %v in the storage", entry.Name, entry.PerLibrary, storage.IsPerLibrary(entry.Key))
	}
	if built := entry.Category == "Sourcecode"; built != storage.IsBuilt(entry.Key) {
		return Level{}, fmt.Errorf("level %s: built %v in the file, %v in the storage", entry.Name, built, storage.IsBuilt(entry.Key))
	}

	lvl.Name = entry.Name
	lvl.Under = entry.Under
	switch entry.Category {
	case "Requirement":
		lvl.Kind = KindRequirement
	case "Sourcecode":
		lvl.Kind, lvl.Built = KindRequirement, true
	case "Testprocedure", "Testspecification":
		lvl.Kind = KindTestcase
	case "Testreport":
		lvl.Kind = KindTestresult
	default:
		return Level{}, fmt.Errorf("level %s: category %q is none the code builds", entry.Name, entry.Category)
	}
	if entry.PerParent > 0 {
		lvl.PerItem = float64(entry.PerParent)
	}
	lvl.Orphans = entry.Orphans
	lvl.PerStream = entry.Per != ""
	lvl.FullStream = entry.Full
	lvl.PerLibrary = entry.PerLibrary
	lvl.System = entry.Store
	if len(entry.StorePerPlatform) > 0 {
		lvl.System = entry.StorePerPlatform[0]
		lvl.SystemPerStream = append([]string(nil), entry.StorePerPlatform...)
	}

	//	the module and the path, placeholders in braces; a module per function,
	//	each with the revisions it runs through, where the file gives them
	lvl.Path = entry.Path
	lvl.Modules = []Module{{Name: entry.Module, Weight: 1}}
	if len(entry.ModuleRevisions) > 0 {
		lvl.Modules = nil
		for i, revisions := range entry.ModuleRevisions {
			lvl.Modules = append(lvl.Modules, Module{
				Name:      strings.ReplaceAll(entry.Module, "{f}", strconv.Itoa(i+1)),
				Weight:    1,
				Revisions: revisions,
			})
		}
	}

	return lvl, nil
}

// LevelsBelow is the table inverted: the name of a level to the levels under it.
func LevelsBelow() map[string][]Level {
	below := make(map[string][]Level, len(Levels))
	for _, l := range Levels {
		below[l.Under] = append(below[l.Under], l)
	}
	return below
}

// levelTables is what is built from Levels once and read many times.
//
//	levelByName was a fresh map of the nineteen levels on every call, and
//	InNoBaseline calls it per testcase and per testresult: 3.2 MB of one
//	request of maturity/requirements, and in the memory profile every byte of
//	LevelByName came from that one caller.
//
//	Built on first use and again after UseConfiguration. The maps are shared:
//	read an entry, never write one.
type levelTables struct {
	byName map[string]Level
}

var tables atomic.Pointer[levelTables]

// currentTables is the tables of the current Levels.
//
//	Two callers at once may both build them; they build the same.
func currentTables() *levelTables {
	if t := tables.Load(); t != nil {
		return t
	}

	t := &levelTables{
		byName: make(map[string]Level, len(Levels)),
	}
	for _, l := range Levels {
		t.byName[l.Name] = l
	}
	tables.Store(t)
	return t
}

func levelByName() map[string]Level {
	return currentTables().byName
}

// LevelByName is the table by name.
func LevelByName() map[string]Level {
	return levelByName()
}

// Key is the column of the level, by key - what the generated data carries
// as its level since 2026-10-17.
//
//	The table spells its levels the way ASPICE does, and that is the
//	generator's own vocabulary and nothing more: the data it writes says r1,
//	r7tc and so on, and a project's head says what a process calls them. So
//	one generated set serves every process - the reporter puts the names of
//	the chosen one on at the answer, see Processes.
func (l Level) Key() string {
	return storage.SyntheticHead().KeyOf(l.Name)
}

// Header is the head of the generated data: the columns of ASPICE of the
// levels the configuration generates, and no other.
//
//	One head for every vehicle project the generator makes. A column of
//	ASPICE the configuration has no level for - SWE.4 TP, the object code -
//	holds no object, and a head that named it would show an empty column.
//	Read off the levels of the configuration - the hazards and the clauses
//	among them, which Levels leaves to their own builders - so a level the
//	configuration adds is a column of its own.
func Header() []storage.NamedColumn {

	var keys []string
	for _, entry := range configured().Levels {
		keys = append(keys, entry.Key)
	}
	return storage.HeaderOver(storage.SyntheticHeader, keys)
}

// OrphanStartsBelow is how many orphans sit below a level, per release and
// per lproject.
//
//	They are starts of their own: a requirement written without a link upwards
//	has no ancestor at the level asked for, so a count of that level takes them
//	on top of the trees and of what the orphans above reach down into.
//
//	No requirement asks the generator for it: a test of the reporter counts
//	the starts of a trace against it, and cannot call a helper of this
//	package's tests.
func OrphanStartsBelow(level string) int {
	var sum int
	for _, lvl := range Levels {
		head := storage.SyntheticHead()
		if lvl.Orphans > 0 && storage.KeyIsBelow(head.KeyOf(lvl.Name), head.KeyOf(level)) {
			sum += lvl.Orphans
		}
	}
	return sum
}

// GovernedByUnits is true where the units say how many objects a level makes.
//
//	The design: SWE.3 is written per unit, and the number of units times
//	maxCountRequirementsPerUnitSwe3 is how much of it there is. Like a level
//	with a Total it stops at a number, so the multipliers - which are ratios
//	down the tree - cannot describe it, and neither can they describe the
//	testcases and results that hang under it.
func (l Level) GovernedByUnits() bool {
	return l.PerUnit && l.Kind == KindRequirement
}

// Category is what kind of document a level's artifacts are.
//
//	"Requirement", "Testspecification", "Testprocedure" or "Testreport". The
//	artifact carries it beside its level, so a reader who does not know the
//	level table can still tell what a document is.
//
//	The document and not the object, since 2026-10-19 - the user's
//	clearing: the artifacts tab shows documents, the trace tabs the logical
//	objects in them. A test case lives in a test specification where its
//	procedure is a document of its own beside it - a level with a TP column,
//	which is SWE.6 here, the work package let to a contractor - and in a
//	test procedure otherwise: a script holds its cases, and ISTQB calls a
//	script an automated test procedure. A procedure is a test procedure, and
//	results stand in a test report. The categories were the objects' until
//	then - Testcase, Testprocedure, Testresult.
func (l Level) Category() string {
	return l.categoryAmong(Levels)
}

// categoryAmong is Category for a level of this table.
func (l Level) categoryAmong(levels []Level) string {

	if l.Built {
		return "Sourcecode"
	}

	switch l.Kind {
	case KindRequirement:
		return "Requirement"
	case KindTestcase:
		if l.Procedure || !l.hasOwnProcedureAmong(levels) {
			return "Testprocedure"
		}
		return "Testspecification"
	case KindTestresult:
		return "Testreport"
	}

	return ""
}

func (l Level) hasOwnProcedureAmong(levels []Level) bool {

	for _, other := range levels {
		if other.Kind == KindTestcase && other.Procedure && other.Under == l.Under {
			return true
		}
	}
	return false
}

// Store is one of the seven stores, and what the level table puts in it.
type Store struct {
	Name string

	//	the tool the store is kept in
	//
	//	Not what kind of object is in it - that follows from the levels - but
	//	which system of record it is: the requirements are in DOORS, the
	//	sources and their tests in git, the system test results in SVN and a
	//	document management system, the software test results in an artifact
	//	repository.
	Category string

	//	the levels kept here, in the order the table lists them
	Text string
}

// Stores is the seven stores and what each of them holds.
//
//	Read off the level table rather than written down beside it: the table is
//	where a level's store is decided, and a second list would say something
//	else the day a level moved. It moved twice already - SWE.3 out of the one
//	store per kind, and the SWE test cases from s-6 to s-3.
//
//	The category of each store, and what a store holds that is no row of the
//	level table - the standards and the hazards, which their own builders
//	make - are storeCategories and storeHolds, read with Levels from the
//	configuration file since 2026-12-04.
func Stores() []Store {

	order := []string{}
	levels := map[string][]string{}

	for name := range storeCategories {
		order = append(order, name)
		levels[name] = nil
	}

	for _, lvl := range Levels {
		for _, name := range lvl.Systems() {
			if _, known := levels[name]; !known {
				order = append(order, name)
			}
			levels[name] = append(levels[name], lvl.Name)
		}
	}
	//	by the names the file gives them, which the file's reading
	//	holds to the head's - see levelsOf
	for name, names := range storeHolds {
		levels[name] = append(levels[name], names...)
	}
	sort.Strings(order)

	stores := make([]Store, 0, len(order))
	for _, name := range order {
		stores = append(stores, Store{
			Name:     name,
			Category: storeCategories[name],
			Text:     strings.Join(levels[name], ", "),
		})
	}

	return stores
}

// Systems is the stores a level's objects are kept in.
//
//	One, unless the level is run per stream and each platform files its results
//	somewhere else - the system test results go to SVN on the first platform
//	and to a document management system on the second.
func (l Level) Systems() []string {

	if len(l.SystemPerStream) > 0 {
		return l.SystemPerStream
	}
	if l.System == "" {
		return nil
	}

	return []string{l.System}
}
