package generator

import (
	"math/big"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/treporting/trace/generator/configuration"
	"github.com/treporting/trace/storage"
)

//	Building the trace from the level table rather than from loop nesting.
//
//	synthetic.go writes one nesting per level - 530 lines between the function
//	loop and the release append - and the level name appears in it as a string
//	literal eighteen times. This does the same walk over Levels, so a level is
//	a row and SWE.5 is two rows that are already written.

// buildContext is what a level inherits from the one above it.
type buildContext struct {
	//	the sizes of this run, handed down from CreateSyntheticDataWith - the
	//	one place the generator reads them, so nothing is left between runs
	sizes storage.SyntheticSizeSet

	organization string
	project      string
	baseline     string
	revision     string
	version      string

	//	the three the roots carry and everything below them keeps
	//
	//	function and feature come from the loop that builds one tree per pair
	//	of them. priority is drawn on the root object itself, because a tree is
	//	one function and one feature but has many roots, and the shares are
	//	meant over the requirements and not over the trees.
	function string
	feature  string
	priority string

	//	the safety class, drawn on a root like the priority and kept below it
	safety string

	//	the platform/launch field: the tree's on a root, the parent's below
	launch string

	//	the numbers a module name is filled from
	//
	//	rprojectNumber is carried and not read out of ctx.rproject. It was
	//	numberIn(ctx.rproject) until 2026-10-11, when an rproject was
	//	called "o-1.rp-2" and its number was the tail of that name. "PAB" has
	//	no tail to read, numberIn answered 0, and every rproject got the
	//	path and the components of the first - silently, because a path that
	//	exists for one project is a path.
	stream         int
	lproject       int
	rprojectNumber int

	//	the lprojects of this rproject, by name, and whether we are inside one
	lprojects  []string
	inLProject bool

	//	the span of the release this is being built for
	startAt string
	endAt   string

	//	which run of a testcase this result came out of, from 1
	//
	//	A run is an artifact with a revision, and two runs of one testcase are
	//	two revisions of that artifact. Without this both carried the revision
	//	of the module - same artifact, same revision, same system, same
	//	library, two different outcomes - which cannot exist in a system that
	//	stores them. All 14400 pairs of -synthetic small were like that.
	//
	//	Zero everywhere but on a result, so a requirement and a testcase keep
	//	the revision of their module exactly as before.
	run int

	//	the library the item above this one was delivered in
	//
	//	Handed down so a testcase and its results go where their requirement
	//	went: a delivery holds them together.
	library string

	//	the library of each lproject that this release delivers, in the same
	//	order as lprojects
	//
	//	What the artifact rows carry: a row below SYS.3 is labelled with a
	//	library. All of them, for a level whose work every library redoes -
	//	SWE.3 and the tests of it; the one current at the end of the release
	//	for the levels above, whose work the release cuts once.
	libraries [][]storage.Library

	//	the unit of the SWE.3 above, with its extension, "" where there is none
	//
	//	Handed down so that the tests of a unit and their results fill {unit}
	//	in the configuration file from the design they test, the way they take
	//	its component. A testcase does not carry its unit, and reading it back
	//	out of the testcase's file would be naming the file in code again.
	unit string

	//	the rproject, which is what an artifact outside an lproject belongs to
	//
	//	The old nesting passed rproject.Name for the seven levels above SYS.3
	//	and the object's own project for the ten inside an lproject.
	//	GetArtifacts filters on Project being the rproject or the lproject, so
	//	an artifact carrying the release name matches neither.
	rproject string

	//	the ObjectKey of the item above, so a key composes down the trace
	parentKey string

	//	which revision this is, counted from 1, how many there are, and what
	//	this one asks for
	revisionNr int
	releases   int
	shape      storage.Revision

	//	how many testresults this release has already made, so the failed
	//	share comes out as a share and not as a coin toss
	failuresPerLibrary *int
}

// levelBuilder walks the table once per release.
type levelBuilder struct {
	data  *generated
	below map[string][]Level

	//	the running object id, shared with synthetic.go
	objectID *int64

	//	one label counter per level, so keys read "SYS 2.1", "SYS 2.2"
	keyCounter map[string]int

	//	the remainder of a fractional PerItem
	//
	//	SWE.2 has one item per four of SWE.1, so three calls give none and the
	//	fourth gives one. Without the carry a ratio below 1 would give nothing
	//	at all.
	carry map[string]float64

	//	how many requirements and how many testcases this release has built
	//
	//	The shares of draft, review and approved are counted out over the whole
	//	release, one running number per kind, so that each kind meets its share
	//	on its own rather than the two of them sharing one run.
	//	the run of states, one per kind and per library
	//
	//	Per library as well, because each of them has its own shares: a
	//	library early in the release is mostly draft and a late one mostly
	//	settled, and each has to meet its own share exactly.
	runOfRequirements map[string]*stateRun
	runOfTestcases    map[string]*stateRun
	//	the own status of the hazards and measures of a release
	runOfHazards map[string]*stateRun

	//	how many objects of a level this release has made so far
	//
	//	Apart from the key counters, which run per parent so that the copies
	//	of one object carry one key. The priority is dealt out over the level
	//	as a whole, so it needs a number that runs through the level.
	numbers map[string]int

	//	how many new objects of a level this release has made so far, the k that
	//	says which library a new one enters, and the objects of a level per library it holds, for the next
	fresh map[string]int
	holds map[string]bool

	//	the library a new test procedure enters, by its key: the first one a
	//	test case it carries enters - see procedureEntries
	procedureEntry map[string]int

	//	how many a level with a count of its own has made
	total map[string]int

	//	which library the next object of a level goes to
	roundRobin map[string]int

	//	how many testresults a library has had, for counting out its share
	failuresPerLibrary map[string]int

	//	which component an architecture requirement describes, once per object
	//
	//	SWE.2 is the components and twenty more: the first N of them describe
	//	the N components one by one, the rest are the architecture at large.
	//	Held by object key rather than counted where the object is built,
	//	because a library is a snapshot and builds the same object again - a
	//	counter would run on and the requirement would describe a different
	//	component in every delivery.
	componentOfArchitecture map[string]string
	architectureCounter     map[string]int

	//	the revisions a module gained in a release, worked out once
	//
	//	A revision belongs to the module, not to the object that was built
	//	first, so every object of a module in one release reads the same span.
	spans map[string]span

	//	the text of the first test result this release generated, which
	//	writes the unknown verdict in every copy
	firstResult string
}

func newLevelBuilder(data *generated, objectID *int64) *levelBuilder {
	return &levelBuilder{
		data:              data,
		below:             LevelsBelow(),
		objectID:          objectID,
		keyCounter:        map[string]int{},
		carry:             map[string]float64{},
		runOfRequirements: map[string]*stateRun{},
		runOfTestcases:    map[string]*stateRun{},
		runOfHazards:      map[string]*stateRun{},

		componentOfArchitecture: map[string]string{},
		architectureCounter:     map[string]int{},
		total:                   map[string]int{},
		numbers:                 map[string]int{},
		fresh:                   map[string]int{},
		procedureEntry:          map[string]int{},
		holds:                   map[string]bool{},
		roundRobin:              map[string]int{},
		failuresPerLibrary:      map[string]int{},
		spans:                   map[string]span{},
	}
}

// countFor is how many items this level makes under one item of the level above.
// @implements SR_8@2.2.1, SR_27@3.1.1, SR_33@4.1.1, SR_36@2.1.1, SR_52@1.2.1
func (b *levelBuilder) countFor(lvl Level, ctx buildContext) int {

	//	a level with a count of its own stops when it is full
	//
	//	The design has about as many pieces as the architecture has
	//	components, however many requirements hang above it. Counted per
	//	subsystem and release, and taken from the first parents that ask -
	//	which of them carries it does not say anything.
	if lvl.Total > 0 {
		total := lvl.Total
		if lvl.PlusComponents {
			total += shapeOfSubsystem(ctx.sizes, ctx.lproject).Components
		}

		key := lvl.Name + "|" + ctx.project + "|" + ctx.baseline
		if b.total[key] >= total {
			return 0
		}
		b.total[key]++
		return 1
	}

	perItem := lvl.PerItem

	//	the test levels follow the revision, not the table
	//
	//	How many testcases a requirement has and how many results a testcase
	//	has is what changes as work goes on - the revisions of configuration.yaml say it once, rather
	//	than every test level saying it again.
	switch lvl.Kind {
	case KindTestcase:
		perItem *= ctx.shape.TestcasesPerRequirement
	case KindTestresult:
		perItem *= storage.RunsPerTestcase(ctx.shape)
	}

	//	the design is as big as there are units to write it for
	//
	//	SWE.3 hangs under SWE.1 with PerItem of its own, so it used to be as
	//	large as the architecture above it and the units only divided it up:
	//	34 requirements in a unit of the first subsystem and 113 in one of the
	//	third, because the third has fewer units to spread the same share over.
	//	maxCountRequirementsPerUnitSwe3 said 3 and nothing read it.
	//
	//	The units drive it now - units times that number, per subsystem and
	//	release - and they carry the size of the subsystem with them, so the
	//	no share of the design is applied on top. Applying both would cut twice:
	//	the second subsystem has a third of the units already.
	//
	//	Taken from the first parents that ask, the way a level with a Total is,
	//	and for the same reason: which SWE.1 requirement carries which piece of
	//	the design does not say anything.
	if lvl.GovernedByUnits() && ctx.sizes.RequirementsPerUnitSwe3 > 0 {

		//	the design is as big as there are units, and the features share it
		//
		//	One pot per subsystem and release, and every feature tree takes its
		//	share of it. With one pot and no share the first trees drank it
		//	dry: feature-1.1 to feature-1.10 carried the whole design of the
		//	subsystem and feature-1.11 onwards carried none, function-2 and
		//	function-3 none at all. Nothing said so - an empty column reads
		//	like a level nobody has written for.
		//
		//	The pot is no cap any longer since 2026-11-11: it is what the first
		//	parents share two by two, and every one after it gets one - see
		//	below.
		total := unitsOfSubsystem(ctx.sizes, ctx.lproject) * ctx.sizes.RequirementsPerUnitSwe3
		trees := countOfFeatureTrees(ctx.sizes)
		share := (total + trees - 1) / trees

		keyAll := lvl.Name + "|" + ctx.project + "|" + ctx.baseline
		keyTree := keyAll + "|" + ctx.function + "|" + ctx.feature

		left := share - b.total[keyTree]
		if rest := total - b.total[keyAll]; rest < left {
			left = rest
		}

		//	no SWE.1 without a design below it
		//
		//	The pot ran dry after the first parents, and every SWE.1 a later
		//	release added had nothing below it: over small, 144 of 1025 in R150
		//	had a SWE.3 and so a function, the same 144 in every release. One
		//	each once the pot is empty, the user's call of 2026-11-11 - so the
		//	units grow with the requirements above them, and a missing
		//	implementation is a gap the data is given on purpose, not the
		//	shape of the pot.
		if left <= 0 {
			b.total[keyAll]++
			b.total[keyTree]++
			return 1
		}

		n := int(perItem)
		if n < 1 {
			n = 1
		}
		if n > left {
			n = left
		}
		b.total[keyAll] += n
		b.total[keyTree] += n

		return n
	}

	if perItem <= 0 {
		return 0
	}
	b.carry[lvl.Name] += perItem
	n := int(b.carry[lvl.Name])
	b.carry[lvl.Name] -= float64(n)
	return n
}

// moduleFor is which of a level's modules an object belongs to.
//
//	One entry is the common case. Where a level lists several - SYS.1 has one
//	per function - the function picks, so that function 2 always lands in the
//	same module and that module can keep its own revision count.
//
// @implements SR_19@5.1.1
func (b *levelBuilder) moduleFor(lvl Level, ctx buildContext) Module {
	if len(lvl.Modules) == 1 {
		return lvl.Modules[0]
	}
	n := numberIn(ctx.function)
	if n < 1 {
		n = 1
	}
	if n <= len(lvl.Modules) {
		return lvl.Modules[n-1]
	}
	return moduleOfFunction(lvl.Modules, n)
}

// moduleOfFunction is the module of a function the level table lists no
// module for: one of its own, named like the last of the list and revised
// once more for every function past it.
//
//	The table lists three modules on SYS.1, and large and big have four and
//	five functions. Until 2026-12-03 every function past the third fell back
//	to the module of function-1, so its SYS.1 stood in the document of
//	another function and had none of its own.
//
// @implements SR_19@5.1.1, SR_50@2.2.1
func moduleOfFunction(modules []Module, n int) Module {
	last := modules[len(modules)-1]
	m := last
	if i := strings.LastIndex(last.Name, "-"); i > 0 {
		m.Name = last.Name[:i+1] + strconv.Itoa(n)
	}
	if last.Revisions > 0 {
		m.Revisions = last.Revisions + n - len(modules)
	}
	return m
}

// moduleOf is the module of this level as the configuration file names it,
// its placeholders filled.
//
//	component and unit are those of the object, "" where it has none. The
//	module was a name with a "%d" or a "%s" and a Fill saying what goes in it
//	until 2026-12-04; the braces say that themselves.
//
// @implements SR_19@5.1.1
func (b *levelBuilder) moduleOf(lvl Level, ctx buildContext, component, unit string) string {
	if len(lvl.Modules) == 0 {
		return "module-" + lvl.Key()
	}

	return fillIn(b.moduleFor(lvl, ctx).Name, ctx, component, unit)
}

// fillIn is a module or a path of the configuration file with its
// placeholders filled.
//
//	{rp}, {lp}, {p}, {s} and {f} are where the builder stands - the rproject,
//	the lproject in it, the platform or stream and the function, each 1
//	where the builder stands in none. {component} is the name of the
//	object's component. unit is the name of its unit with the extension, as
//	the generator names it: {unit} is that name without the extension, and
//	{unit_ext}, {test_ext} and {source_ext} are the extensions of its
//	language in the file. {standard} is filled by the builder of the
//	standards, which is the one that knows it.
//
// @implements SR_19@5.1.1
func fillIn(template string, ctx buildContext, component, unit string) string {
	if !strings.Contains(template, "{") {
		return template
	}

	name, language := unit, configuration.Language{}
	if i := strings.LastIndex(unit, "."); i > 0 {
		name = unit[:i]
		var known bool
		if language, known = configured().LanguageOf(unit[i:]); !known {
			panic("unit " + unit + " is of no language of the configuration file")
		}
	}

	value := func(key string) (string, bool) {
		switch key {
		case "{rp}":
			return strconv.Itoa(max(1, ctx.rprojectNumber)), true
		case "{lp}":
			return strconv.Itoa(max(1, ctx.lproject)), true
		case "{p}", "{s}":
			return strconv.Itoa(max(1, ctx.stream)), true
		case "{f}":
			return strconv.Itoa(max(1, numberIn(ctx.function))), true
		case "{component}":
			return component, true
		case "{unit}":
			return name, true
		case "{unit_ext}":
			return language.Unit, true
		case "{test_ext}":
			return language.Test, true
		case "{source_ext}":
			return language.Source, true
		}
		return "", false
	}
	//	a placeholder that is none of these, e.g. {standard}, stays as it is
	var out strings.Builder
	out.Grow(len(template) + 16)
	for i := 0; i < len(template); {
		if template[i] == '{' {
			if end := strings.IndexByte(template[i:], '}'); end > 0 {
				if v, known := value(template[i : i+end+1]); known {
					out.WriteString(v)
					i += end + 1
					continue
				}
			}
		}
		out.WriteByte(template[i])
		i++
	}
	return out.String()
}

// the streams a level is run on: all of them, or the one everything else has
func streamsOf(lvl Level, streams int) int {

	if !lvl.PerStream {
		return 1
	}

	return max(1, streams)
}

// the stream a level's work is done in, and "" where the level knows none
//
//	A stream separates platforms. The design of a unit is not cut along that
//	line - SWE.3 is written once and the platforms share it - so a requirement
//	written per unit leaves it empty rather than saying "stream-1" for
//	everything.
//
//	Every testcase and every test result carries one. They did not: the levels
//	written per unit left it empty whatever they produced, so SWE.4 TC came out
//	with no stream, and the trace filters testcases on it - SWE.4 TC and the
//	results under it were missing from the maturity table altogether.
//	A SYS or vehicle test is named by the platform it is written against, a
//	SWE test by the stream - the trace filters the two on separate fields,
//	filterTrace.Platform and filterTrace.Stream, because the project names them
//	in separate namespaces. Both said "stream-N" once, so a platform filter
//	matched a SWE test's stream by accident and vice versa.
func streamOf(lvl Level, ctx buildContext) string {

	if lvl.PerUnit && lvl.Kind == KindRequirement {
		return ""
	}

	return streamNameOf(lvl, ctx.stream)
}

// streamNameOf is the name of the n-th stream or platform a level's tests run
// on.
//
//	The whole name and not a prefix to append a number to. It was namespaceOf,
//	answering "platform-" or "stream-", and the caller wrote the number after
//	it - which a stream has no room for any more.
//
//	stream-1 to stream-N, as platform-1 to platform-N. They were the
//	project's hardware generations from 2026-10-11 until 2026-12-04, HW7,
//	HW70, HW700, each a prefix of the next.
//
//	The one place either name is written. The tests build the names they expect
//	from here rather than spelling them out, so a change here cannot leave a
//	test asserting a name nothing produces.
//
// @implements SR_17@1.2.1
func streamNameOf(lvl Level, n int) string {

	n = max(1, n)

	if onPlatform(lvl) {
		return "platform-" + strconv.Itoa(n)
	}

	return "stream-" + strconv.Itoa(n)
}

// onPlatform says whether a level's tests are written against a platform -
// the SYS and vehicle tests - and not in a stream.
//
//	By the key: r1 to r4 and their tests are the system side. It read the
//	name, "SYS" or "Vehicle", until the vehicle test became VAL.1 on
//	2026-10-18 and its results went to a stream.
func onPlatform(lvl Level) bool {
	key := lvl.Key()
	return len(key) >= 2 && key[0] == 'r' && key[1] >= '1' && key[1] <= '4'
}

// where an artifact of a level was delivered: on a platform, or in a stream
//
//	An artifact carries the two apart since 2026-10-17. They shared Stream,
//	the way a testcase still does, and the artifacts table read "platform-1"
//	under stream for every SYS and vehicle test. Neither where the level is
//	not written per stream: a requirement and a specification are written
//	once for every platform and stream, and they carried the first one -
//	platform-1 on SYS.1, HW7 on SWE.1 - for no reason but a default.
func deliveryOf(lvl Level, ctx buildContext) (platform, stream string) {

	if !lvl.PerStream {
		return "", ""
	}
	name := streamNameOf(lvl, ctx.stream)
	if onPlatform(lvl) {
		return name, ""
	}
	return "", name
}

// numberIn is the number at the end of "function-2".
func numberIn(s string) int {
	i := strings.LastIndex(s, "-")
	if i < 0 {
		return 0
	}
	n, err := strconv.Atoi(s[i+1:])
	if err != nil {
		return 0
	}
	return n
}

// revisionOf is the revision this module is at, counting up per module.
//
//	A revision is a state of one module and counts up as that module changes.
//	Every module here changes in every release, so the numbers still run
//	parallel to the releases - what has changed is that they are now separate
//	counters, so a module that skips a release would fall behind rather than
//	silently carry the release number.
//
//	The form is the one DOORS uses, 0.1, 0.2, 0.3.
//
// @implements SR_50@2.2.1
func (b *levelBuilder) revisionOf(lvl Level, ctx buildContext, moduleID, library string) string {
	from, _ := b.spanOf(lvl, ctx, moduleID)
	return "0." + strconv.Itoa(from+b.libraryOffset(lvl, ctx, library)+runOffset(ctx))
}

// libraryOffset is how far a library moves the revision of a module that is
// delivered per library: each library of the release is a revision on.
//
//	Every library is a baseline, and a baseline names a state of the module
//	that the one before it did not - the user's rule of 2026-10-19. Until
//	then every library of a release carried the release's revision, so
//	v1.24.16.1 to v1.24.22.1 all named 0.2 of the same test file. Zero for a
//	level delivered once per release, and for a library the release does not
//	have.
//
// @implements SR_50@2.2.1
func (b *levelBuilder) libraryOffset(lvl Level, ctx buildContext, library string) int {

	labels := b.labelsFor(lvl, ctx)
	if len(labels) < 2 || library == "" {
		return 0
	}
	for i, label := range labels {
		if label.Library == library {
			return i
		}
	}
	return 0
}

// how far a run moves the revision of its artifact
//
// A revision is a state of the whole module, which is why spanOf computes
// one per module and release - see the note there. A second run of a
// testcase is a second state of that module: the tests were run, some
// failed, something was changed and they were run again, and the file that
// holds the results is at its next revision.
//
// Only the runs move it. ctx.run is zero everywhere else, so a requirement
// and a testcase keep the revision of their module.
// @implements SR_37@1.2.1, SR_51@1.2.1
func runOffset(ctx buildContext) int {
	if ctx.run <= 1 {
		return 0
	}
	return ctx.run - 1
}

// spanOf is the revisions a module gains in this release, first and last.
//
//	A module with Revisions 7 over 5 releases is revised more than once in
//	some of them, which is what the real data looks like: release X103 holds
//	Partner-A at 0.10, 0.11, 0.12, 0.13.2. Zero means one per release.
//
//	The first of them is the one the release baselines - a baseline is handed
//	out once, and it names one revision per module. The ones after it are
//	states the module passed through that no release ever labelled.
//
// @implements SR_50@2.2.1
func (b *levelBuilder) spanOf(lvl Level, ctx buildContext, moduleID string) (from, to int) {
	if b.data.moduleRevision == nil {
		b.data.moduleRevision = map[string]int{}
	}
	key := ctx.rproject + "|" + moduleID
	perRelease := key + "|" + ctx.baseline

	//	computed once per module and release, so that every object of the
	//	module carries the same revision - a revision is a state of the whole
	//	module, not of the object that happened to be built first
	if sp, found := b.spans[perRelease]; found {
		return sp.from, sp.to
	}

	//	one revision per release the module is built in, unless the table
	//	names a total
	//
	//	Without a total this counts the module's own appearances, which is what
	//	a module that starts late needs: the test results begin at revision 2,
	//	because revision 1 has test cases and no results, and that module is at
	//	its own 0.1 there rather than jumping to catch up with the release.
	from = b.data.moduleRevision[key] + 1
	to = from
	if total := b.moduleFor(lvl, ctx).Revisions; total > 0 && ctx.releases > 0 {
		to = int(float64(total)*float64(ctx.revisionNr)/float64(ctx.releases) + 0.5)
		if to < from {
			to = from
		}
	}
	//	a revision for every library of the release, where the level is
	//	delivered per library - see libraryOffset
	if libraries := len(b.labelsFor(lvl, ctx)); libraries > 1 && to < from+libraries-1 {
		to = from + libraries - 1
	}

	b.data.moduleRevision[key] = to
	b.spans[perRelease] = span{from: from, to: to}
	return from, to
}

// span is the first and the last revision of a module within one release.
type span struct {
	from int
	to   int
}

// keyOf is the object's path: the parent's path, then this level's label and count.
//
//	It was the ObjectKey until 2026-10-17 and is the ObjectText now. The key
//	is PREFIX:ID, the way DOORS writes it - see objectKeyOf - and the path is
//	what tells a reader where in the trace the object hangs.
//
// @implements SR_21@3.1.1
func (b *levelBuilder) keyOf(lvl Level, ctx buildContext) (string, int) {

	//	counted per parent, not per level
	//
	//	A library is a snapshot of the tree, so the same testcase stands under
	//	every copy of its requirement and has to carry the same key there. One
	//	counter for the level gave each copy's testcases a number of their
	//	own, and the snapshots no longer lined up: the counts per library
	//	jumped about instead of growing.
	//
	//	And per library of that parent. Below SWE.3 the children are built
	//	again under every copy of it, and a counter over the copies ran on:
	//	the same SWE.4 testcase was TC.1 in the first library, TC.3 in the
	//	second and TC.5 in the third, each with a key of its own - three
	//	objects where one should stand in every library.
	counter := lvl.Name + "|" + ctx.library + "|" + ctx.parentKey
	b.keyCounter[counter]++
	number := b.keyCounter[counter]
	label := lvl.Label + strconv.Itoa(number)
	if ctx.parentKey == "" {
		return label, number
	}
	return ctx.parentKey + "_" + label, number
}

// serialOf is the running number of the object at this path, the same in
// every release.
//
//	What the generator draws from: the component, the unit, the platforms
//	and the shared SYS.2 are each a remainder of it. It is not the ObjectID.
//	That one counts per DOORS module from 1 - see objectIDOf - and the unit
//	of a SWE.3 requirement is its module, so the unit cannot be drawn from a
//	number that is only known once the unit is.
//
//	One per object, not one per release: the same requirement was 5 in R110
//	and 3564 in R120 until 2026-10-17. The path is unique within a project
//	and the same in every release, so it is what the number is looked up by.
//
//	Counted per level in a project. One count over every level put
//	the objects of a level at the interval of a whole subtree, the way the
//	ids did for the priorities - see priorityOf - so "a multiple of 2" ran
//	none of 48 SYS tests on platform-1 of small and 605 of 710 SWE.3 tests on
//	stream-2, where about half are asked for (trace#105).
//
// @implements SR_35@4.1.1
func (b *levelBuilder) serialOf(lvl Level, ctx buildContext, path string) int64 {

	if b.data.serials == nil {
		b.data.serials = map[string]int64{}
		b.data.serialCounters = map[string]int64{}
	}

	at := ctx.organization + "|" + ctx.project + "|" + path
	if serial, known := b.data.serials[at]; known {
		return serial
	}

	level := ctx.organization + "|" + ctx.project + "|" + lvl.Name
	b.data.serialCounters[level]++
	b.data.serials[at] = b.data.serialCounters[level]
	return b.data.serialCounters[level]
}

// serialOfRequirement is the running number of a requirement already built.
func (b *levelBuilder) serialOfRequirement(r *storage.EdgedbRequirement) int64 {
	return b.data.serials[r.Organization+"|"+r.Project+"|"+r.ObjectText]
}

// objectIDOf is the ObjectID of the object at this path: its absolute number
// in its DOORS module, counted from 1.
//
//	Each module counts on its own, the way DOORS does - the three SYS.1
//	modules of the three functions each start at 1, and so does every unit.
//	The counter belongs to the prefix, which names exactly one module, so
//	PREFIX:ID is unique within a project. Looked up by the module and the
//	path, so an object keeps its number in every library and every release.
//
//	The module belongs in the lookup. A root's path is numbered across all
//	the feature trees of a release, so "SYS 1.11" is in function-2 in one
//	release and in function-1 in the next, once the trees before it grew.
//	Looked up by the path alone it brought its number from the other module
//	along, and two objects of SYS1F1 were both 11.
//
// @implements SR_20@2.2.1, SR_51@1.2.1
func (b *levelBuilder) objectIDOf(ctx buildContext, prefix, path string) int64 {

	if b.data.objectIDs == nil {
		b.data.objectIDs = map[string]int64{}
		b.data.moduleCounters = map[string]int64{}
	}

	at := ctx.organization + "|" + ctx.project + "|" + prefix + "|" + path
	if id, known := b.data.objectIDs[at]; known {
		return id
	}

	module := ctx.organization + "|" + ctx.project + "|" + prefix
	b.data.moduleCounters[module]++
	b.data.objectIDs[at] = b.data.moduleCounters[module]
	return b.data.moduleCounters[module]
}

// prefixOf is the DOORS module prefix of an object: level, module, stream.
//
//	R1F2                  a module per function
//	R3P1                  a module per subsystem
//	R7U1.1.2.3            a unit is a module
//	R7TCU1.1.2.3STREAM1   and so is its test file, one per stream
//	R6TCC1.1.2STREAM1     a test module per component, per stream
//	R5TCS1STREAM1         a test module per subsystem, per stream
//
//	The stream is part of the module wherever the level is written per
//	stream. Spelled the way ObjectKeyPrefix spells a real one - no dashes,
//	upper case - so the artifact carries what the key begins with. The
//	numbers inside a unit or a component keep their dots, or unit 1-11-1 and
//	unit 11-1-1 would both be U1111.
//
// @implements SR_20@2.2.1
func prefixOf(lvl Level, module, stream string) string {

	parts := []string{lvl.Key()}
	if tag := moduleTagOf(module); tag != "" {
		parts = append(parts, tag)
	}
	if lvl.PerStream && stream != "" {
		if n, isPlatform := strings.CutPrefix(stream, "platform-"); isPlatform {
			stream = "PL" + n
		}
		parts = append(parts, stream)
	}

	return storage.ObjectKeyPrefix(strings.Join(parts, "-"))
}

// moduleTagOf is what tells one module of a level from the others.
//
//	A module of the level table is told apart by what fills it - a function,
//	a subsystem - and by nothing where the level has one module or one per
//	stream, the stream being added by prefixOf. A unit, a component or a
//	subsystem file is told apart by its numbers; its stream and its
//	extension are cut off, the stream coming from prefixOf as well.
//
// @implements SR_20@2.2.1
func moduleTagOf(module string) string {

	if rest, isTable := strings.CutPrefix(module, "module-"); isTable {
		i := strings.LastIndex(rest, ":")
		if i < 0 {
			return ""
		}
		if n, ok := strings.CutPrefix(rest[i+1:], "function-"); ok {
			return "F" + n
		}
		if n, ok := strings.CutPrefix(rest[i+1:], "project-"); ok {
			return "P" + n
		}
		return ""
	}

	for _, kind := range []struct{ name, tag string }{
		{"unit-", "U"}, {"component-", "C"}, {"subsystem-", "S"},
	} {
		if numbers, ok := strings.CutPrefix(module, kind.name); ok {
			if i := strings.IndexAny(numbers, "._"); i >= 0 {
				numbers = numbers[:i]
			}
			return kind.tag + strings.ReplaceAll(numbers, "-", ".")
		}
	}

	return module
}

// emit builds one level under one item of the level above, and recurses.
//
//	parent is the requirement or testcase this level hangs from, and nil for a
//	root. release takes the roots, which is what the old code appended at the
//	end of the function loop.
//
// @implements SR_29@1.2.1
func (b *levelBuilder) emit(lvl Level, parentReq *storage.EdgedbRequirement, parentTc *storage.EdgedbTest,
	ctx buildContext, release *storage.Release) {

	//	the first level inside an lproject is built once per lproject
	//
	//	The old nesting opens a loop over lprojects at SYS.3 and everything
	//	below it carries the lproject name in Project. GetRequirements filters
	//	on exactly that, so it is the shape and not a detail.
	if lvl.InLProject && !ctx.inLProject && len(ctx.lprojects) > 0 {
		for i, name := range ctx.lprojects {
			inner := ctx
			inner.inLProject = true
			inner.lproject = i + 1
			inner.project = name
			b.emitN(lvl, parentReq, parentTc, inner, release, b.countFor(lvl, ctx))
		}
		return
	}

	b.emitN(lvl, parentReq, parentTc, ctx, release, b.countFor(lvl, ctx))
}

// emitN is emit with the count given, which is how a root is made.
// @implements SR_21@3.1.1, SR_27@3.1.1, SR_37@1.2.1, SR_54@1.2.1
func (b *levelBuilder) emitN(lvl Level, parentReq *storage.EdgedbRequirement, parentTc *storage.EdgedbTest,
	ctx buildContext, release *storage.Release, count int) {

	for i := 0; i < count; i++ {

		switch lvl.Kind {

		case KindRequirement:
			//	one object, one copy per library it lives in
			//
			//	The key and the id are the object's, the same in every copy:
			//	a library is a snapshot of the tree, not a piece of it, so the
			//	same requirement stands in every snapshot from its birth on,
			//	with the state it had reached there.
			key, _ := b.keyOf(lvl, ctx)
			b.numbers[lvl.Name]++
			id := b.serialOf(lvl, ctx, key)

			for _, in := range b.snapshots(lvl, ctx, key) {
				r, unit := b.requirement(lvl, ctx, key, id, in.library, in.i, in.n)
				if parentReq != nil {
					parentReq.ParentOf = append(parentReq.ParentOf, r)
				} else {
					release.Requirements = append(release.Requirements, r)
				}
				b.data.Requirements = append(b.data.Requirements, r)

				next := ctx
				next.parentKey = r.ObjectText
				next.library = r.Library
				//	what this requirement carries, for everything under it
				next.priority = r.MPriority
				next.safety = r.MSafety
				next.launch = r.MPlatformLaunch
				next.unit = unit
				for _, l := range b.below[lvl.Name] {
					b.emit(l, r, nil, next, release)
				}
			}

		case KindTestcase:
			if parentReq == nil {
				continue //	a testcase hangs from a requirement
			}
			if lvl.Procedure && i == 0 {
				b.procedureEntries(lvl, ctx, parentReq)
			}

			//	only what describes a component is integrated as one
			//
			//	SWE.2 is the components and twenty more. The twenty are the
			//	architecture at large and have no component to integrate, so
			//	SWE.5 passes them by.
			if lvl.PerComponent && parentReq.Component == "" {
				continue
			}
			//	one testcase per platform that runs these tests
			//
			//	A testcase is written for a platform, the same way a result is
			//	run on one. They were written once, in the context of the first
			//	stream, so the second platform had no testcase at all and no
			//	result either - a result hangs from a testcase.
			//
			//	Not every platform runs all of them: inStream says which, and
			//	FullStream in the level table says which platform is the full
			//	one. The SWE levels are written for the first and the SYS
			//	levels for the second.
			for stream := 1; stream <= streamsOf(lvl, ctx.sizes.Streams); stream++ {
				if !inStream(lvl, ctx.sizes.Streams, stream, b.serialOfRequirement(parentReq)) {
					continue
				}

				perStream := ctx
				perStream.stream = stream

				key, _ := b.keyOf(lvl, perStream)
				b.numbers[lvl.Name]++
				id := b.serialOf(lvl, perStream, key)

				for _, in := range b.snapshots(lvl, perStream, key) {
					tc := b.testcase(lvl, perStream, key, id, in.library, in.i, in.n, parentReq)
					parentReq.TestedBy = append(parentReq.TestedBy, tc)

					next := perStream
					next.parentKey = tc.ObjectText
					next.library = tc.Library
					for _, l := range b.below[lvl.Name] {
						b.emit(l, nil, tc, next, release)
					}
				}
			}

		case KindTestresult:
			if parentTc == nil {
				continue //	a testresult hangs from a testcase
			}
			//	the result runs on the platform its testcase is written for
			//
			//	Both used to be chosen here, and the testcase was written once
			//	for all platforms. Now that a testcase belongs to a platform,
			//	choosing again would multiply: a testcase of the first stream
			//	would carry results of the second as well, and the share the
			//	level table asks for would be taken twice.
			{
				perStream := ctx

				//	which run of the testcase this is, counted from 1
				//
				//	The loop of emitN runs once per run the revision asks
				//	for, so i is the run. Each run is a revision of the
				//	artifact that holds its results - see runOffset. Without
				//	RepeatRuns there is one, and this is always 1.
				perStream.run = i + 1
				inBaseline := i == count-1

				key, _ := b.keyOf(lvl, perStream)
				b.numbers[lvl.Name]++
				id := b.serialOf(lvl, perStream, key)

				for _, in := range b.snapshots(lvl, perStream, key) {

					tr := b.testresult(lvl, perStream, key, id, in.library, in.i, in.n, parentTc)
					if b.firstResult == "" {
						b.firstResult = tr.ObjectText
					}

					//	only the last run is in a baseline
					//
					//	A library is a baseline, taken at one revision of the
					//	artifact. The earlier runs are in the system and in no
					//	baseline, which is said by having no library: the
					//	level is PerLibrary, so an empty one means "not
					//	delivered" and not "this level has none at all" - see
					//	InNoBaseline.
					//
					//	Cleared after the object is built, so outcome still
					//	draws the state from the library the run happened in.
					//	Handing testresult an empty library instead put every
					//	earlier run in a bucket of its own, and that moved
					//	which of them failed.
					if !inBaseline {
						tr.Library = ""
					}

					parentTc.ResultOf = append(parentTc.ResultOf, tr)
				}
			}
		}
	}
}

// librariesOfObject is the libraries an object of this level lives in.
//
//	Empty above SWE.3: the architecture and the design are the release's work
//	and belong to no delivery.
//
//	Which is the process and not an arrangement of this generator. SWE.3 is
//	where the subsystem's own work begins: its requirements and its testcases
//	are written and checked into git, the tests are run and the results land in
//	jfrog, and at every one of those steps the delivery they belong to is
//	known. Above SWE.3 the work is the rproject's and is delivered per
//	release, so there is no library to name.
//
//	Measured on a small branch on 2026-10-13, which is the same statement read
//	off the data:
//
//	    with a library     SWE.3 15,600
//	                       SWE.4 TC 41,220  SWE.5 TC 2,345  SWE.6 TC 33,391
//	                       SWE.4 TR 39,600  SWE.5 TR 2,270  SWE.6 TR 32,492
//	    without one        SYS.1 400  SYS.2 815  SYS.3 1,630  SYS.3=SWE.1 1,630
//	                       SWE.1 3,285  SWE.2 150
//	                       SYS.4 TC 3,923  SYS.5 TC 2,043  VAL.1 TC 944
//	                       SYS.4 TR 3,725  SYS.5 TR 1,944  VAL.1 TR 896
//
//	"Above" is up the trace and not up the process order: SWE.1 and SWE.2 are
//	above SWE.3 and carry none, the SWE test levels are below it and carry one.
//
//	Below it a release continues the one before it. What that release already
//	had keeps its key and is in every library of this one; what is new enters
//	one library at a time, so a library holds everything up to its own point
//	and the count can only grow. That is what a snapshot is - the whole tree
//	as it stood, not a share of it.
//
//	A test goes where the requirement it tests went, which is handed down.
//
// @implements SR_30@4.1.1
func (b *levelBuilder) librariesOfObject(lvl Level, ctx buildContext, key string) []storage.Library {
	if !lvl.PerLibrary || !ctx.inLProject ||
		ctx.lproject < 1 || ctx.lproject > len(ctx.libraries) {
		return nil
	}
	libraries := ctx.libraries[ctx.lproject-1]
	if len(libraries) == 0 {
		return nil
	}

	//	from its birth on
	//
	//	What the release before this one already had is in every library of
	//	this one - it did not come into being here. The new ones enter one
	//	after another, round the libraries in turn, so each library holds
	//	everything up to its own point and the count only grows.
	//	a child stands in the snapshot its parent copy is being built for
	//
	//	It is created fresh under every copy, so it needs no birth of its own:
	//	it is there wherever its parent is.
	if ctx.library != "" {
		for i := range libraries {
			if libraries[i].Name == ctx.library {
				return libraries[i : i+1]
			}
		}
		return nil
	}

	//	new is what the release before did not hold
	//
	//	By project and text, not by a count: the position of an object among
	//	those of its level moves when the trees before it grow, and an object
	//	the release before had then entered late like a new one (trace#107).
	at := ctx.project + "|" + key
	b.holds[at] = true
	if b.data.held[ctx.rproject][at] {
		return libraries
	}
	//	a new test procedure is not counted: it enters with the first test
	//	case it carries, so no procedure stands in a library without
	//	a case and no case without its procedure (trace#125)
	if lvl.Procedure {
		return libraries[b.procedureEntry[at]%len(libraries):]
	}
	b.fresh[lvl.Name]++
	return libraries[(b.fresh[lvl.Name]-1)%len(libraries):]
}

// procedureEntries works out, before the test procedures of a requirement
// are built, the library each new one enters: the first that one of the test
// cases it carries enters.
//
//	The procedures are built before the cases - SWE.6 TP stands before
//	SWE.6 TC in the file - so the cases are counted ahead here the way they
//	will be built: the i-th of each stream in stream order before the
//	(i+1)-th, keyed under the requirement, new where the release before does
//	not hold them, the k-th new one of the level entering library
//	((k-1) mod L)+1. Nothing is counted for real; building the cases counts
//	them again the same way.
//
// @implements SR_30@4.1.1
func (b *levelBuilder) procedureEntries(procedure Level, ctx buildContext, parent *storage.EdgedbRequirement) {
	if !procedure.PerLibrary || !ctx.inLProject || ctx.library != "" ||
		ctx.lproject < 1 || ctx.lproject > len(ctx.libraries) {
		return
	}
	libraries := len(ctx.libraries[ctx.lproject-1])
	if libraries == 0 {
		return
	}
	var cases Level
	found := false
	for _, l := range Levels {
		if l.Kind == KindTestcase && !l.Procedure && l.Under == procedure.Under {
			cases, found = l, true
		}
	}
	if !found {
		return
	}

	perItem := cases.PerItem * ctx.shape.TestcasesPerRequirement
	count := int(b.carry[cases.Name] + perItem)
	fresh := b.fresh[cases.Name]
	number := b.keyCounter[cases.Name+"|"+ctx.library+"|"+ctx.parentKey]
	serial := b.serialOfRequirement(parent)

	first := map[int]int{} //	i -> the first library a case i enters
	for i := 1; i <= count; i++ {
		for stream := 1; stream <= streamsOf(cases, ctx.sizes.Streams); stream++ {
			if !inStream(cases, ctx.sizes.Streams, stream, serial) {
				continue
			}
			number++
			key := ctx.parentKey + "_" + cases.Label + strconv.Itoa(number)
			entry := 0
			if !b.data.held[ctx.rproject][ctx.project+"|"+key] {
				fresh++
				entry = (fresh - 1) % libraries
			}
			if at, known := first[i]; !known || entry < at {
				first[i] = entry
			}
		}
	}
	for i, entry := range first {
		key := ctx.parentKey + "_" + procedure.Label + strconv.Itoa(i)
		b.procedureEntry[ctx.project+"|"+key] = entry
	}
}

// snapshot is one snapshot an object stands in, and where it stands in the run.
type snapshot struct {
	library storage.Library
	i, n    int
}

// snapshots is the snapshots an object of this level stands in.
//
//	One without a library - the release's own work - and one per library from
//	the object's birth on below SWE.3. i and n are its place among the
//	libraries of the release, which is what the shares of its state read.
func (b *levelBuilder) snapshots(lvl Level, ctx buildContext, key string) []snapshot {

	ours := b.librariesOfObject(lvl, ctx, key)
	if len(ours) == 0 {
		if lvl.PerLibrary && ctx.inLProject {
			return nil //	born after the snapshot being built
		}
		return []snapshot{{}}
	}

	all := ctx.libraries[ctx.lproject-1]
	position := map[string]int{}
	for i := range all {
		position[all[i].Name] = i
	}

	snapshots := make([]snapshot, 0, len(ours))
	for _, l := range ours {
		snapshots = append(snapshots, snapshot{library: l, i: position[l.Name], n: len(all)})
	}
	return snapshots
}

// label is one label an artifact row can carry.
type label struct {
	Name     string
	Category string
	Library  string
	StartAt  string
	EndAt    string
}

// labelsFor is what this level's work is labelled with in this release.
//
//	Above SYS.3 the release, and one label. Below it a library, and how many
//	depends on the level: SWE.3 and the tests of it are cut again in every
//	library of the release, so each of them gets its own row. The
//	architecture and the design above them are the release's work and carry
//	the library that was current when it closed.
func (b *levelBuilder) labelsFor(lvl Level, ctx buildContext) []label {

	release := label{Name: ctx.baseline, Category: "release",
		StartAt: ctx.startAt, EndAt: ctx.endAt}

	//	a level whose work is not redone per library is the release's work
	//
	//	It used to take the library that was current when the release closed,
	//	which put the first artifact of module-SYS.3:project-1 under l-2 - the
	//	second library of the first release. Its objects carry no library at
	//	all, so the artifact should not either: a library begins at SWE.3.
	if !lvl.PerLibrary || !ctx.inLProject ||
		ctx.lproject < 1 || ctx.lproject > len(ctx.libraries) {
		return []label{release}
	}
	libraries := ctx.libraries[ctx.lproject-1]
	if len(libraries) == 0 {
		return []label{release}
	}

	all := make([]label, 0, len(libraries))
	for _, l := range libraries {
		all = append(all, label{Name: l.Name, Category: "library", Library: l.Name,
			StartAt: l.StartAt, EndAt: l.EndAt})
	}
	return all
}

// register the project, storage, baseline and artifact an item belongs to
//
//	One artifact per revision the module gained in this release, not per
//	object: an artifact is a module at one revision.
//
//	The baseline goes on the first of them only. A baseline is handed out
//	once and names one revision per module; a module revised again before the
//	next release passed through a state no release ever labelled, and that
//	artifact carries no baseline.
//
// @implements SR_19@5.1.1, SR_50@2.2.1
func (b *levelBuilder) register(lvl Level, ctx buildContext, system, moduleID, modulePath, prefix string) {
	//	the rproject, or the subsystem where one was opened
	//
	//	Which is what ctx.project now holds either way, so there is nothing to
	//	choose here any more.
	project := ctx.project
	//	what this row is labelled with, and the span that label covers
	//
	//	The release above SYS.3 and the library below it: each of the two is
	//	the baseline of its own side, the product and the portion of it. The
	//	release it was delivered into goes on the row either way.
	from, to := b.spanOf(lvl, ctx, moduleID)

	for _, label := range b.labelsFor(lvl, ctx) {

		//	who the label belongs to
		//
		//	A release is the rproject's, a library the subsystem's. The
		//	artifact's own project is not the answer: the levels inside an
		//	lproject that still carry release baselines - SWE.1, SWE.2 - made
		//	a second copy of every release under the subsystem, so the first
		//	release existed once as the rproject's and once as the
		//	subsystem's. The two
		//	were identical in every field, so nothing went wrong and nothing
		//	said anything either; the baselines table simply showed each
		//	release twice.
		ofLabel := project
		if label.Category == "release" {
			ofLabel = ctx.rproject
		}

		//	a library is a baseline of its own and names its own revision -
		//	see libraryOffset; a release names the first of its span
		if label.Category == "library" {
			n := from + b.libraryOffset(lvl, ctx, label.Library)
			platform, stream := deliveryOf(lvl, ctx)
			addProjectSystemBaselineArtifactFromObjects(b.data,
				ctx.organization, project, ofLabel, label.Name, label.StartAt, label.EndAt,
				label.Category, ctx.baseline,
				system, moduleID, "0."+strconv.Itoa(n), storage.ArtifactName(lvl.Category(), lvl.Key()), modulePath, platform, stream,
				lvl.Key(), lvl.Category(), prefix)
			continue
		}

		for n := from; n <= to; n++ {
			baseline := ""
			if n == from {
				baseline = label.Name
			}
			//	the platform or the stream the work was delivered on - see
			//	deliveryOf
			platform, stream := deliveryOf(lvl, ctx)

			addProjectSystemBaselineArtifactFromObjects(b.data,
				ctx.organization, project, ofLabel, baseline, label.StartAt, label.EndAt,
				label.Category, ctx.baseline,
				system, moduleID, "0."+strconv.Itoa(n), storage.ArtifactName(lvl.Category(), lvl.Key()), modulePath, platform, stream,
				lvl.Key(), lvl.Category(), prefix)
		}
	}
}

// the component a SWE.3 requirement belongs to, or "" for every other level
//
//	The architecture cuts the subsystem into components and the detailed design
//	is written per component, so only SWE.3 carries one.
//
//	The share is weighted, not even: with N components the weight of the n-th
//	is n * (100/N), so they stand 1:2:3:4:5 to each other and the treemap shows
//	tiles that differ. Weights that sum to S = N(N+1)/2 turn into a repeating
//	pattern of that length - the first slot goes to component 1, the next two
//	to component 2, and so on - and the object id says which slot an object is
//	in.
//
//	The id and not a running index within the level: a library is a snapshot of
//	the whole tree and keeps the ids of the one before it. An index would be
//	counted afresh per library and per release, and a requirement would change
//	component between two snapshots of the same subsystem.
//	how much of the design a subsystem carries
//
//	The subsystems of one rproject are not the same size. They used to
//	be, down to the count: ten components of eight to twelve units each, three
//	times over, which made the components table the same ten names repeated and
//	said nothing about where the work sits.
//
//	The shapes, first subsystem first, are components of configuration.yaml
//	since 2026-12-04; a subsystem past the last entry takes the last.
//	A share of the SWE.3 requirements stood beside them, read by nothing, and
//	went.
type subsystemShape struct {
	Components int
	MinUnits   int
	MaxUnits   int
}

// shapeOfSubsystem is the shape of one subsystem, capped by the preset.
//
//	The preset still decides how big the biggest may be - tiny asks for two
//	components of one unit and gets them - so the table is what a subsystem
//	carries where there is room for it, not a size of its own.
//
// @implements SR_31@4.1.1
func shapeOfSubsystem(sizes storage.SyntheticSizeSet, subsystem int) subsystemShape {

	cuts := configured().Components
	i := subsystem - 1
	if i < 0 {
		i = 0
	}
	if i >= len(cuts) {
		i = len(cuts) - 1
	}
	shape := subsystemShape{Components: cuts[i].Components, MinUnits: cuts[i].UnitsMin, MaxUnits: cuts[i].UnitsMax}

	if sizes.ComponentsSwe3 > 0 && sizes.ComponentsSwe3 < shape.Components {
		shape.Components = sizes.ComponentsSwe3
	}
	if sizes.UnitsPerComponentSwe3 > 0 && sizes.UnitsPerComponentSwe3 < shape.MaxUnits {
		shape.MaxUnits = sizes.UnitsPerComponentSwe3
	}
	if shape.MinUnits > shape.MaxUnits {
		shape.MinUnits = shape.MaxUnits
	}

	return shape
}

// the name of a component: component-<rproject>-<subsystem>-<n>
//
// Every subsystem cuts its own design into its own components. They were all
// called component-1 to component-10, and only the name made them look like
// one thing: the components table joined component-1 of lp-1 with component-1
// of lp-2 into a single row, because the name was all it had to tell them
// apart. 200 components stood there as 10.
//
// A unit is named from its component, so it carries the same four numbers and
// its own: unit-<rproject>-<subsystem>-<component>-<n>. The component number
// stays last in the component name, which is what numberIn reads and what
// languageOf and unitsOfComponent go by.
// @implements SR_22@4.1.1
func componentNameFor(rproject, subsystem, n int) string {

	return "component-" + strconv.Itoa(max(1, rproject)) +
		"-" + strconv.Itoa(max(1, subsystem)) +
		"-" + strconv.Itoa(n)
}

// @implements SR_32@3.1.1
func componentFor(lvl Level, ctx buildContext, id int64) string {

	count := shapeOfSubsystem(ctx.sizes, ctx.lproject).Components
	if !lvl.PerUnit || lvl.Kind != KindRequirement || count < 1 {
		return ""
	}

	slots := int64(count * (count + 1) / 2)
	slot := ((id % slots) + slots) % slots

	var upTo int64
	for n := 1; n <= count; n++ {
		upTo += int64(n)
		if slot < upTo {
			return componentNameFor(ctx.rprojectNumber, ctx.lproject, n)
		}
	}

	return componentNameFor(ctx.rprojectNumber, ctx.lproject, count)
}

// how many units a component is cut into
//
//	Within the span of the subsystem's shape, so the components differ from
//	one another the way they do in size - in the first subsystem component-1
//	has six, component-3 eight, and it starts over from there.
//
//	maxCountUnitsPerComponentSwe3 caps it. The presets use that to keep the
//	small formats small: "tiny" asks for one unit per component and gets one,
//	which is what makes the tests of this package quick.
func unitsOfComponent(sizes storage.SyntheticSizeSet, subsystem int, component string) int {

	n := numberIn(component)
	if n < 1 {
		n = 1
	}

	return unitsOfNthComponent(shapeOfSubsystem(sizes, subsystem), n)
}

// unitsOfNthComponent is how many units the nth component of a shape has.
//
//	The one place the span is walked. unitsOfSubsystem sums the same numbers,
//	and a second formula saying it again would drift from this one the first
//	time either changed.
//
// @implements SR_31@4.1.1
func unitsOfNthComponent(shape subsystemShape, n int) int {

	span := shape.MaxUnits - shape.MinUnits + 1
	if span < 1 {
		span = 1
	}

	return shape.MinUnits + (n-1)%span
}

// countOfFeatureTrees is how many feature trees are built per release.
//
//	One per function and feature, the way synthetic.go walks them. The design
//	of a subsystem is shared out over these, so the count has to be the same
//	number in both places - walked here rather than multiplied, because the
//	functions do not all carry the same number of features.
//
// @implements SR_33@4.1.1
func countOfFeatureTrees(sizes storage.SyntheticSizeSet) int {

	total := TotalFeatures(sizes)
	if total < 1 {
		return 1
	}

	return total
}

// unitsOfSubsystem is how many units a subsystem is cut into altogether.
//
//	Walked rather than multiplied: the components do not all have the same
//	number of units, they step through the span.
func unitsOfSubsystem(sizes storage.SyntheticSizeSet, subsystem int) int {

	shape := shapeOfSubsystem(sizes, subsystem)

	total := 0
	for n := 1; n <= shape.Components; n++ {
		total += unitsOfNthComponent(shape, n)
	}

	return total
}

// the unit a SWE.3 requirement is written for, within its component
//
//	A unit belongs to one component and to no other, so it is named after both:
//	"unit-5-9" is the ninth unit of component-5. Numbering them within the
//	component alone made "unit-9" a name that two components could each answer
//	to, and nothing in the name said which one was meant.
//
//	Evenly over the units of that component - the weighting is between the
//	components, not inside one. The object id decides, for the same reason it
//	decides the component: a library is a snapshot that keeps the ids of the
//	one before it, and an index counted afresh would move a requirement from
//	one unit to another between two deliveries.
//
// @implements SR_32@3.1.1
func unitFor(sizes storage.SyntheticSizeSet, subsystem int, component string, id int64) string {

	units := int64(unitsOfComponent(sizes, subsystem, component))
	if units < 1 {
		return ""
	}

	//	which turn of the component pattern this is, not the id itself
	//
	//	The component is decided by id mod 15 - 15 being 1+2+3+4+5, the weights
	//	- so the ids inside one component are a few residue classes mod 15 and
	//	nothing else. Taking those mod the number of units reaches every unit
	//	only where the two are coprime: component-2 has nine units and got six
	//	of them, component-3 has ten and got six, and the seven left over never
	//	had a requirement written for them in any library.
	//
	//	Dividing instead of taking the remainder counts the turns: the ids of
	//	one component run 15 apart, so id/15 gives 0, 1, 2, 3 ... and every unit
	//	comes up in turn. Still the id, so a library still keeps what the one
	//	before it had.
	count := int64(shapeOfSubsystem(sizes, subsystem).Components)
	slots := count * (count + 1) / 2
	if slots < 1 {
		slots = 1
	}
	turn := id / slots

	return unitName(sizes, subsystem, component, int(((turn%units)+units)%units+1))
}

// the language a component is written in, as the extension its units carry
//
//	The first language of the configuration file for the first half of the
//	components, the second for the rest. An odd number rounds down for the
//	first, so five components are two and three. The extension is on the units
//	because that is what is written: a unit is one file of source, and the
//	component is the folder over them.
//
// @implements SR_22@4.1.1
func languageOf(sizes storage.SyntheticSizeSet, subsystem int, component string) string {

	languages := configured().Languages
	c := numberIn(component)
	if c >= 1 && c <= shapeOfSubsystem(sizes, subsystem).Components/2 {
		return languages[0].Unit
	}
	return languages[1].Unit
}

// the component an architecture requirement describes, or "" for the rest
//
//	SWE.2 holds the components and twenty more. The first N describe the N
//	components one by one - that is what PlusComponents counts - and each of
//	those is a module of its own under the component it describes. The twenty
//	beside them are the architecture at large and belong to no single one.
//
//	Given out once per object and remembered: the same object is built again
//	for every library it lives in, and a counter would hand it a different
//	component each time.
//
// @implements SR_32@3.1.1
func (b *levelBuilder) componentDescribedBy(lvl Level, ctx buildContext, key string) string {

	if !lvl.PlusComponents {
		return ""
	}
	if component, known := b.componentOfArchitecture[key]; known {
		return component
	}

	counter := lvl.Name + "|" + ctx.project + "|" + ctx.baseline
	b.architectureCounter[counter]++

	component := ""
	if n := b.architectureCounter[counter]; n <= shapeOfSubsystem(ctx.sizes, ctx.lproject).Components {
		component = componentNameFor(ctx.rprojectNumber, ctx.lproject, n)
	}

	b.componentOfArchitecture[key] = component
	return component
}

// pathOf is where an artifact of this level sits, as the configuration file
// says, its placeholders filled.
//
//	It was a place under the system or the subsystem until 2026-12-04, and ""
//	below SYS.3, where the path was built out of the architecture.
//
// @implements SR_19@5.1.1
func pathOf(lvl Level, ctx buildContext, component, unit string) string {
	return fillIn(lvl.Path, ctx, component, unit)
}

// whether a stream runs this object of a level
//
//	stream-1 runs the whole set and every stream after it half of what the one
//	before it did: the second platform lags the first, which is what a report
//	per platform is for. The object id decides which half, so a library keeps
//	what the one before it had rather than drawing the line afresh.
//
// @implements SR_35@4.1.1
func inStream(lvl Level, streams, stream int, id int64) bool {

	//	the only platform runs everything
	//
	//	Where a preset configures one stream, a level that names the second as
	//	the full one would otherwise run half of its work and the rest of it
	//	nowhere. The share is between platforms; with one there is nothing to
	//	share.
	if streamsOf(lvl, streams) <= 1 {
		return true
	}

	full := lvl.FullStream
	if full < 1 {
		full = 1
	}
	if stream == full {
		return true
	}

	//	half of what the full one runs, and half again for a third platform
	step := stream - full
	if step < 0 {
		step = -step
	}
	every := int64(1) << uint(step)
	return ((id%every)+every)%every == 0
}

// the name of the n-th unit of a component
// @implements SR_22@4.1.1
func unitName(sizes storage.SyntheticSizeSet, subsystem int, component string, n int) string {

	//	out of the component name, not out of its number: the component carries
	//	the rproject and the subsystem it belongs to, and a unit belongs to the
	//	same two. Building it from numberIn alone gave unit-3-5 for the third
	//	component of every subsystem there is.
	return "unit" + strings.TrimPrefix(component, "component") +
		"-" + strconv.Itoa(n) + languageOf(sizes, subsystem, component)
}

// requirement is one object of a requirement level.
//
//	The unit comes back beside the requirement for the levels under it, ""
//	for a level not written per unit.
//
// @implements SR_25@2.2.1, SR_26@2.2.1, SR_42@6.1.1, SR_56@1.1.1
func (b *levelBuilder) requirement(lvl Level, ctx buildContext,
	key string, id int64, library storage.Library, i, n int) (*storage.EdgedbRequirement, string) {

	stateOf := b.stateOf(lvl, ctx, b.runOfRequirements, library.Name, i, n, "approved")

	//	SWE.3 is written per unit, so the unit is the module and the artifact
	//	is one per unit, {unit}{unit_ext} in the file. The path says which component the
	//	unit belongs to.
	component := componentFor(lvl, ctx, id)
	unit := ""
	if component != "" {
		unit = unitFor(ctx.sizes, ctx.lproject, component, id)
	}
	module := b.moduleOf(lvl, ctx, component, unit)
	modulePath := pathOf(lvl, ctx, component, unit)

	//	which component an architecture requirement describes
	//
	//	Only the name, not a place in the tree: SWE.2 is kept in s-2 and stays
	//	in the module the level table gives it. What the name is for is the
	//	integration tests below it - they are in s-6 and do sit under the
	//	component, and they take it from here.
	if described := b.componentDescribedBy(lvl, ctx, key); described != "" {
		component = described
	}
	prefix := prefixOf(lvl, module, streamNameOf(lvl, ctx.stream))
	objectID := b.objectIDOf(ctx, prefix, key)
	r := &storage.EdgedbRequirement{
		Organization:    ctx.organization,
		Project:         ctx.project,
		System:          lvl.System,
		ModuleID:        module,
		Release:         ctx.baseline,
		Library:         library.Name,
		Revision:        b.revisionOf(lvl, ctx, module, library.Name),
		Version:         ctx.version,
		ObjectKey:       storage.ObjectKeyOf(prefix, objectID),
		ObjectText:      key,
		ObjectID:        objectID,
		Level:           lvl.Key(),
		Component:       component,
		MFunction:       ctx.function,
		MFeature:        ctx.feature,
		MPlatformLaunch: ctx.launch,
		Status:          "Status = " + stateOf,
		MStatus:         stateOf,
		//	how it is shown to be met, the same for every requirement, as
		//	the file gives it
		VerificationMethod: strings.Join(configured().VerificationMethod, ","),
	}

	//	the priority, drawn on a root and kept all the way down
	//
	//	Every level carries one, unlike the feature: what is urgent stays
	//	urgent in the design and in the tests written for it, and a view that
	//	asks for the high priority work wants the whole trace of it.
	//
	//	A root draws its own, there being nothing above it to take one from.
	//	An orphan has no root above it either and keeps none, which is why
	//	this field can be empty.
	r.MPriority = ctx.priority
	if r.MPriority == "" && lvl.Under == "" {
		r.MPriority = priorityOf(b.numbers[lvl.Name])
	}
	if r.MPriority != "" {
		r.Priority = "Priority = " + r.MPriority
	}

	//	the safety class, carried down from the parent
	//
	//	A root draws none since 2026-10-18: the safety comes from a hazard,
	//	whose measures raise it on the SYS.1 they control and on everything
	//	below - BuildHazards, which runs after the trees. Until then a root
	//	took the class of its function.
	r.MSafety = ctx.safety

	//	the originals, function and feature, on a root alone
	//
	//	The pair of the tree is set where the tree starts; every requirement
	//	below takes it from its parent, which makes it the mapped value and
	//	not one an author wrote - the original stays empty there, and the
	//	mapped value says what it belongs to. The safety has no original in
	//	the generated data: it comes from a hazard. Since 2026-12-03, the
	//	user's call: every object with feature, function and safety has
	//	mfeature, mfunction and msafety as well, the own value where there is
	//	one and the parents' where not.
	if lvl.Under == "" {
		r.Function, r.Feature = ctx.function, ctx.feature
	}

	b.register(lvl, ctx, r.System, r.ModuleID, modulePath, prefix)
	return r, unit
}

// @implements SR_25@2.2.1, SR_26@2.2.1, SR_42@6.1.1, SR_54@1.2.1, SR_56@1.1.1
func (b *levelBuilder) testcase(lvl Level, ctx buildContext,
	key string, id int64, library storage.Library, i, n int, parent *storage.EdgedbRequirement) *storage.EdgedbTest {

	stateOf := b.stateOf(lvl, ctx, b.runOfTestcases, library.Name, i, n, "approved")

	//	the tests of a unit sit beside it, those that integrate a component
	//	under it, those that qualify the subsystem at the top of it - each as
	//	the file says
	//
	//	The component and the unit are taken from the requirement rather than
	//	worked out again: the testcase hangs from it, and the two would drift
	//	apart the day either rule changed. The module and the path of SWE.4 were
	//	built here until 2026-12-04, with the extension of the test swapped in;
	//	{test_ext} in the file says that now.
	component, unit := "", ""
	if (lvl.PerUnit || lvl.PerComponent) && parent != nil && parent.Component != "" {
		component, unit = parent.Component, ctx.unit
	}
	module := b.moduleOf(lvl, ctx, component, unit)
	modulePath := pathOf(lvl, ctx, component, unit)
	prefix := prefixOf(lvl, module, streamNameOf(lvl, ctx.stream))
	objectID := b.objectIDOf(ctx, prefix, key)
	tc := &storage.EdgedbTest{
		Organization: ctx.organization,
		Project:      ctx.project,
		System:       lvl.System,
		ModuleID:     module,
		Release:      ctx.baseline,
		Library:      library.Name,
		Revision:     b.revisionOf(lvl, ctx, module, library.Name),
		Version:      ctx.version,
		ObjectKey:    storage.ObjectKeyOf(prefix, objectID),
		ObjectText:   key,
		ObjectID:     objectID,
		Level:        lvl.Key(),
		Component:    component,
		Stream:       streamOf(lvl, ctx),
		Status:       "Status = " + stateOf,
		MStatus:      stateOf,
	}
	//	how a test case was designed, as the file gives it; a test procedure
	//	carries a case out and has none
	if storage.KindOfKey(lvl.Key()) != storage.LevelTestprocedure {
		tc.DesignTechnique = configured().DesignTechnique
	}
	//	a test procedure is code, and its state is its change against its
	//	last revision. The draw above is still made, so the data
	//	after it stays what it was.
	if storage.KindOfKey(lvl.Key()) == storage.LevelTestprocedure {
		change := b.procedureChange(ctx, library.Name, lvl.Key()+"|"+key)
		tc.Status, tc.MStatus = "Status = "+change, change
	}
	//	the way back to the requirement, beside the way down to it
	//
	//	The real data has both: write.go sets testFor, and flat.go reads it to
	//	name the requirements of a testcase. Only the generator had the one
	//	direction, which left anything asking a testcase what it tests with no
	//	answer at all.
	if parent != nil {
		tc.TestFor = append(tc.TestFor, parent)

		//	the feature, the function and the priority of what it tests
		//
		//	The priority comes from the parent, the way the component above
		//	does: every requirement level carries one, so the requirement is
		//	where the value lives.
		//
		//	The feature and the function cannot only come from the parent.
		//	SWE.2 and SWE.3 carry neither - a unit design does not belong to a
		//	feature - and SWE.5 TC hangs from the first, SWE.4 TC from the
		//	second, so two of the six testcase levels would have an empty
		//	feature and no filter could ever select them. A testcase does
		//	belong to the feature it serves even where the design it tests does
		//	not, so the tree's own pair stands in: ctx is one function and one
		//	feature for the whole tree, which is what the parent would have
		//	said if its level said anything.
		//
		//	This is half of it - ShareSys2AcrossFunctions runs after every tree
		//	is built and can add a feature or raise a priority, and carryDown
		//	carries that onto these testcases as well.
		//
		//	A testcase without a parent carries none of them, because there is
		//	nothing it tests.
		//
		//	The mapped values only: a testcase has none of its own, so the
		//	originals stay empty.
		tc.MFeature = parent.MFeature
		if tc.MFeature == "" {
			tc.MFeature = ctx.feature
		}
		tc.MFunction = parent.MFunction
		if tc.MFunction == "" {
			tc.MFunction = ctx.function
		}
		tc.Priority = parent.Priority
		tc.MPriority = parent.MPriority
		tc.MSafety = parent.MSafety
	}
	b.register(lvl, ctx, tc.System, tc.ModuleID, modulePath, prefix)
	return tc
}

// @implements SR_18@3.2.1
func (b *levelBuilder) testresult(lvl Level, ctx buildContext,
	key string, id int64, library storage.Library, i, n int, parent *storage.EdgedbTest) *storage.EdgedbTestresult {

	//	which store this run is filed in
	//
	//	A level with one store answers the same for every platform; the system
	//	test results are written to SVN on the first and to a document
	//	management system on the second, and the store has to follow.
	system := lvl.System
	if stores := lvl.Systems(); len(stores) > 1 {
		if n := max(1, ctx.stream); n <= len(stores) {
			system = stores[n-1]
		}
	}

	//	the run of a unit's tests or of a component's on one platform,
	//	reported in one file beside them, as the file says
	//
	//	The component from the testcase, the unit from the design above it,
	//	the way the testcase takes both: the result hangs from it and the two
	//	would drift apart the day either rule changed. A level of the vehicle
	//	side has neither and fills only its numbers.
	component, unit := "", ""
	if parent != nil && parent.Component != "" {
		component, unit = parent.Component, ctx.unit
	}
	module := b.moduleOf(lvl, ctx, component, unit)
	modulePath := pathOf(lvl, ctx, component, unit)
	prefix := prefixOf(lvl, module, streamNameOf(lvl, ctx.stream))
	objectID := b.objectIDOf(ctx, prefix, key)
	tr := &storage.EdgedbTestresult{
		Organization: ctx.organization,
		Project:      ctx.project,
		System:       system,
		ModuleID:     module,
		Release:      ctx.baseline,
		Library:      library.Name,
		Revision:     b.revisionOf(lvl, ctx, module, library.Name),
		Version:      ctx.version,
		ObjectKey:    storage.ObjectKeyOf(prefix, objectID),
		ObjectText:   key,
		ObjectID:     objectID,
		Level:        lvl.Key(),
		Stream:       streamOf(lvl, ctx),
	}
	//	the verdict as a source writes it, and mapped from it
	tr.Status = b.outcome(ctx, library.Name, i, n)
	tr.MStatus = MappedVerdict(tr.Status)

	//	feature, function and priority are copied when the tree is finished and
	//	not here: see propagateToTestresults. Copying them from parent at this
	//	point took the value the testcase had before the propagation pass ran,
	//	which was 22,251 of 80,927 results carrying a feature their testcase
	//	does not.
	b.register(lvl, ctx, tr.System, tr.ModuleID, modulePath, prefix)
	return tr
}

// outcome is pass or fail, so that the revision's share comes out exactly.
//
//	The verdict as a source writes it - the action of go test -json - and
//	not the mapped one: that is MappedVerdict's. It wrote "passed" and
//	"failed" into mstatus and left the original empty until 2026-12-03.
//
//	Counted rather than drawn: with a share of 0.1 every tenth result fails,
//	not "about every tenth". A test that asserts a rate can then assert it.
//
// @implements SR_38@5.1.1
func (b *levelBuilder) outcome(ctx buildContext, library string, i, n int) string {

	//	the failure share moves from library to library the way the states do
	//
	//	The libraries of a release are the steps from this revision towards the
	//	next, so the early ones still fail at the old rate and the late ones
	//	have nearly reached the new one. Over all of them the testing catches
	//	up rather than jumping at the release boundary.
	//
	//	Computed exactly: in floating point the last library of a
	//	release failed at 0.0999... where the next revision asks for 0.1, and
	//	n times the share fell short of the whole number it should reach.
	share := shareBetween(ctx.shape.FailedShare, RevisionAt(ctx.revisionNr+1).FailedShare, i, n)

	if share.num <= 0 {
		return "pass"
	}

	//	counted per library and per run, and the runs are offset
	//
	//	Per library, because the share is the library's own: one run for all
	//	of them and the crossing rule reads a running number against a share
	//	that changed under it, and the first library came out at no failures
	//	at all where its share asks for half.
	//
	//	Per run, because each run of a testcase is its own population and has
	//	to carry the share on its own. One counter for both made the crossing
	//	alternate between them - the two runs of a testcase are consecutive
	//	calls - so at a share of one half every first run passed and every
	//	second failed, every time. Only the last run is in a baseline, so a
	//	library then held nothing but failures: l-7 read 2400 failed and 0
	//	passed where its share asks for half.
	//
	//	Offset by the run, because two counters walking the testcases in the
	//	same order fail on the same ones, and the second run came out an exact
	//	copy of the first - 17662 passed/passed and 7566 failed/failed, not
	//	one mixed pair. A constant offset does not change the share over a
	//	library; it moves which testcases a run fails on.
	//
	//	With RepeatRuns off there is one run and the key is the library plus a
	//	one, which is the old behaviour under a longer name.
	runKey := library + "|" + strconv.Itoa(max(1, ctx.run))
	b.failuresPerLibrary[runKey]++
	counter := b.failuresPerLibrary[runKey] + max(0, ctx.run-1)

	//	the n-th result fails when n times the share crosses the next whole one
	if floorOf(share, counter) > floorOf(share, counter-1) {
		return "fail"
	}
	return "pass"
}

// procedureChange is the change of a test procedure against its last
// revision: new where that does not hold it - known by its file and
// title, so another title is a new procedure - and else changed where its
// description differs, unchanged otherwise.
//
//	The description changes for no reason the data could give: a tester or
//	an AI reworks the procedure. So it changes at the share the revision of
//	the release gives, the n-th procedure of a library that its last
//	revision holds changing where n times the share passes a whole number,
//	the way a result fails. Counted among those the last revision
//	holds, as a new one has nothing to differ from (trace#123).
//
// @implements SR_42@6.1.1
func (b *levelBuilder) procedureChange(ctx buildContext, library, key string) string {
	if b.changeOf(ctx, library, key, nil) == storage.ChangeNew {
		return storage.ChangeNew
	}
	if b.data.proceduresCompared == nil {
		b.data.proceduresCompared = map[string]int{}
	}
	at := ctx.organization + "|" + ctx.project + "|" + library
	b.data.proceduresCompared[at]++
	n := b.data.proceduresCompared[at]
	share := shareBetween(ctx.shape.ChangedShare, ctx.shape.ChangedShare, 0, 1)
	if share.num > 0 && floorOf(share, n) > floorOf(share, n-1) {
		return storage.ChangeChanged
	}
	return storage.ChangeUnchanged
}

// MappedVerdict is the mapped status of a test result: passed, failed or
// skipped, from pass, fail or skip as a source writes them. Anything else is
// kept as it is.
// @implements SR_38@5.1.1
func MappedVerdict(verdict string) string {
	switch verdict {
	case "pass":
		return "passed"
	case "fail":
		return "failed"
	case "skip":
		return "skipped"
	}
	return verdict
}

// sharesFor is the shares a library carries, between this revision and the
// next.
//
//	Without a library - above SWE.3 - the revision's own shares, as before.
//
//	With one, the libraries of a release are the steps from this revision
//	towards the next: the first of them still stands where the release began
//	and the last has nearly reached where the next one starts. So the draft
//	share falls and the settled share rises from library to library, and over
//	all of them the work matures rather than jumping at the release boundary.
//
// @implements SR_40@4.1.1
func sharesFor(shape storage.Revision, revisionNr, i, n int) [3]fraction {
	next := RevisionAt(revisionNr + 1)
	return [3]fraction{
		shareBetween(shape.DraftShare, next.DraftShare, i, n),
		shareBetween(shape.ReviewShare, next.ReviewShare, i, n),
		shareBetween(shape.SettledShare, next.SettledShare, i, n),
	}
}

// fraction is a share as num/den in lowest terms, den above zero.
type fraction struct{ num, den int64 }

// shareBetween is the share of library i of n, exactly in proportion between
// the share of this revision and that of the next.
//
//	As fractions and not in floating point: a share between two revisions
//	came out a rounding error off, and where n times it should reach a whole
//	number, or two states tie, the error decided - another one in every way
//	of writing the same sum (trace#117). Without libraries, or with one, the
//	revision's own share.
//
//	Worked out once per value and kept: worked out for every object, the
//	fractions took the generator half as long again.
//
// @implements SR_38@5.1.1
func shareBetween(from, to float64, i, n int) fraction {
	if n < 2 {
		i, n = 0, 2
	}
	key := shareKey{from, to, i, n}
	if known, ok := sharesKnown.Load(key); ok {
		return known.(fraction)
	}
	share := exactShare(from)
	step := new(big.Rat).Sub(exactShare(to), share)
	step.Mul(step, big.NewRat(int64(i), int64(n-1)))
	step.Add(step, share)
	f := fraction{step.Num().Int64(), step.Denom().Int64()}
	sharesKnown.Store(key, f)
	return f
}

type shareKey struct {
	from, to float64
	i, n     int
}

var sharesKnown sync.Map //	shareKey -> fraction

// exactShare is a share of the configuration file as the fraction it is
// written as: 0.1 is one tenth, not the float nearest to it.
func exactShare(share float64) *big.Rat {
	r, ok := new(big.Rat).SetString(strconv.FormatFloat(share, 'f', -1, 64))
	if !ok {
		return new(big.Rat)
	}
	return r
}

// floorOf is n times the share, rounded down; n and the share not negative.
func floorOf(share fraction, n int) int64 {
	return int64(n) * share.num / share.den
}

// stateRun hands out draft, review and the settled state so that each
// share comes out exactly.
//
//	One per kind and release: the requirements of a release are counted apart
//	from its testcases, so each meets its share on its own.
type stateRun struct {
	//	how many have been handed out, and how many of each
	n       int
	counted [3]int
}

// next is the state of the next item, by largest shortfall.
//
//	After n items each state should have had share*n of them. Whichever is
//	furthest behind that gets the next one. The totals then land on the share
//	exactly - 40, 30 and 30 of a hundred are 40, 30 and 30, not 40, 32 and 28.
//
//	The obvious rule - hand out a draft whenever the running count of drafts
//	crosses the next whole number, otherwise a review when draft-plus-review
//	does - reads simpler and is wrong for three shares. The draft count can
//	cross where draft-plus-review does not, and that item is a draft without
//	using up a review, so review runs over and settled runs short. It showed
//	as 40/31.9/28.1 on a revision asking for 40/30/30.
//
//	Exactly, so that a tie is a tie and goes to the earlier state - draft
//	before review before approved - instead of to whichever rounding
//	error is the larger.
//
// @implements SR_40@4.1.1
func (z *stateRun) next(shares [3]fraction) int {
	z.n++
	//	the shortfall of state i is x_i / den_i, compared crosswise
	bestIndex := -1
	var bestX, bestDen int64
	for i, share := range shares {
		x := share.num*int64(z.n) - int64(z.counted[i])*share.den
		if bestIndex < 0 || x*bestDen > bestX*share.den {
			bestIndex, bestX, bestDen = i, x, share.den
		}
	}
	z.counted[bestIndex]++
	return bestIndex
}

// stateOf is draft, review or the settled state of one item.
//
//	The settled state is passed in, approved for both kinds since 2026-11-14:
//	a testcase was stable, and formats.md of specs-and-deploy-process names
//	draft, review and approved for a test case as for a requirement. Draft
//	and review they share, and so do the shares.
//
//	A level marked SettledAtTheEnd skips the shares in the last release: the
//	SYS requirements are all approved by then. Set aside and not counted, so
//	the levels that do follow the shares still meet them among themselves.
//
// @implements SR_40@4.1.1, SR_41@1.2.1
func (b *levelBuilder) stateOf(lvl Level, ctx buildContext, runs map[string]*stateRun,
	library string, i, n int, reif string) string {

	//	one run per kind and per library, so each meets its own share exactly
	run := runs[library]
	if run == nil {
		run = &stateRun{}
		runs[library] = run
	}

	shares := sharesFor(ctx.shape, ctx.revisionNr, i, n)
	if lvl.SettledAtTheEnd && ctx.releases > 0 && ctx.revisionNr >= ctx.releases {
		return reif
	}
	switch run.next(shares) {
	case 0:
		return "draft"
	case 1:
		return "review"
	}
	return reif
}

// RememberHeld records what this release ended with, so the next one knows
// what it inherits.
//
//	A release continues the one before it: the objects it already had keep
//	their key and stand in every library of the new release, and only what it
//	did not hold is new.
//
// @implements SR_30@4.1.1
func (b *levelBuilder) RememberHeld(rproject string) {
	if b.data.held == nil {
		b.data.held = map[string]map[string]bool{}
	}
	//	what the release ended with, not what it added
	//
	//	A release holds every object of the one before, so its own set
	//	is the whole of what the next one inherits.
	b.data.held[rproject] = b.holds
}

// NewLevelBuilder is one builder for one release.
//
//	One and not one per call, because the remainder of a fractional PerItem has
//	to carry across every tree of the release. With a builder per call, SWE.2 at
//	one per four of SWE.1 never reaches one and comes out empty.
func NewLevelBuilder(data *storage.SyntheticDataModel, objectID *int64) *levelBuilder {
	return newLevelBuilder(&generated{SyntheticDataModel: data}, objectID)
}

// BuildFromLevels adds roots trees to a release, from the table.
// @implements SR_28@1.2.1
func (b *levelBuilder) BuildFromLevels(release *storage.Release, ctx buildContext, roots int) {
	for _, lvl := range b.below[""] {
		//	a root is made because it was asked for, not because of PerItem
		b.emitN(lvl, nil, nil, ctx, release, roots)
	}
}

// BuildOrphans adds the requirements that hang from nothing.
//
//	Once per release, not once per tree: an orphan has no function and no
//	feature to belong to, so building it inside the function-and-feature loops
//	would multiply it by both.
//
//	It goes through emitN with no parent, which is the same path a root takes,
//	so it lands in release.Requirements rather than under a parent and carries
//	everything below it as usual. The only thing it lacks is the link upwards.
//
// @implements SR_4@2.2.1, SR_29@1.2.1
func (b *levelBuilder) BuildOrphans(release *storage.Release, ctx buildContext) {
	for _, lvl := range Levels {
		if lvl.Orphans <= 0 {
			continue
		}

		orphanCtx := ctx
		orphanCtx.parentKey = ""
		orphanCtx.function = ""
		orphanCtx.feature = ""

		//	a level inside an lproject gets its orphans in each of them, the
		//	way emit fans the first such level out
		if lvl.InLProject && len(orphanCtx.lprojects) > 0 {
			for i, name := range orphanCtx.lprojects {
				inner := orphanCtx
				inner.inLProject = true
				inner.lproject = i + 1
				inner.project = name
				b.emitN(lvl, nil, nil, inner, release, lvl.Orphans)
			}
			continue
		}
		b.emitN(lvl, nil, nil, orphanCtx, release, lvl.Orphans)
	}
}

// BuildFromLevels builds one release with its own builder.
func BuildFromLevels(data *storage.SyntheticDataModel, release *storage.Release, ctx buildContext,
	objectID *int64, roots int) {

	newLevelBuilder(&generated{SyntheticDataModel: data}, objectID).BuildFromLevels(release, ctx, roots)
}

// the priority of the n-th root, counted from one
//
//	The shares in ten of configuration.yaml, three high, five medium and two
//	low as delivered. Drawn and not random, so two runs of the
//	generator agree and a test can name a requirement and say what it should
//	carry.
//
//	From the running number of the level and not from the object id. The ids
//	count every object of every level, so the roots sit at the interval of a
//	whole subtree and their ids mod ten land on a few residues: the shares
//	came out 0.161 / 0.635 / 0.203 where they should be three, five and two in
//	ten. The level's own number is 1, 2, 3 and walks every residue.
//
// @implements SR_26@2.2.1
func priorityOf(nth int) string {
	shares := configured().Priorities
	switch n := nth % 10; {
	case n < shares.High:
		return "high"
	case n < shares.High+shares.Medium:
		return "medium"
	default:
		return "low"
	}
}

// ShareSys2AcrossFunctions gives three in ten SYS.2 requirements more parents.
//
//	Three in ten under two to four SYS.1 as delivered: shared_sys2 of
//	configuration.yaml. Measured against the real data, where 1823 of
//	5300 requirements in one baseline carry more than one feature - a third of
//	them.
//
//	A second pass, after every tree of the release is built. It cannot happen
//	while descending: a tree is built per function and feature, one after the
//	other, so when the SYS.2 of function-1 are made the SYS.1 of function-2 do
//	not exist yet.
//
//	What it does is assign, not create. An existing SYS.2 is appended to the
//	ParentOf of SYS.1 requirements of other functions, and the feature and the
//	function of each new parent are added to it and to everything below it -
//	the subtree is reachable through that feature now, so it carries it.
//
//	Why other functions: a requirement that serves two features of one function
//	is the ordinary case and says little. One that serves two functions is what
//	the real data is full of, and what the trace table has to show twice.
//
//	Deterministic, from the object id: the same requirement is shared in every
//	library it lives in, and two runs of the generator agree. A library is a
//	snapshot from an object's birth on, so an earlier library may not hold the
//	parent that was chosen - there the link is simply not made, which is the
//	truth about that snapshot.
//
// @implements SR_34@2.2.1
func (b *levelBuilder) ShareSys2AcrossFunctions(release *storage.Release) {

	shared := configured().SharedSys2

	//	the SYS.1 of this release, by library, in the order they were built
	sys1 := map[string][]*storage.EdgedbRequirement{}
	for _, r := range release.Requirements {
		if r.Level == LevelByName()["SYS.1"].Key() {
			sys1[r.Library] = append(sys1[r.Library], r)
		}
	}

	for library, candidates := range sys1 {

		//	the SYS.2 to share, collected before anything is appended
		//
		//	Appending to a parent's ParentOf while walking those same lists
		//	reaches the requirement again through the parent just given to it,
		//	and it gains parents on every pass: three in ten became six in ten,
		//	with five parents where four is the most asked for.
		var toShare []*storage.EdgedbRequirement
		for _, parent := range candidates {
			for _, s := range parent.ParentOf {
				if s.Level == LevelByName()["SYS.2"].Key() && s.Library == library &&
					b.serialOfRequirement(s)%10 < int64(shared.ShareInTen) {
					toShare = append(toShare, s)
				}
			}
		}

		for _, s := range toShare {

			//	one to three more as delivered, so two to four SYS.1 in all
			serial := b.serialOfRequirement(s)
			howMany := shared.ParentsMin - 1 + int(serial)%(shared.ParentsMax-shared.ParentsMin+1)
			offset := int(serial) % len(candidates)

			//	a function it does not have yet first, then any other SYS.1
			//
			//	Asking for a new function every time caps the parents at the
			//	number of functions: small has three, so a shared SYS.2 could
			//	never reach four parents. The spread across functions is what
			//	matters, not that every parent brings its own.
			for _, onlyNewFunction := range []bool{true, false} {
				for attempt := 0; attempt < len(candidates) && howMany > 0; attempt++ {

					another := candidates[(offset+attempt)%len(candidates)]
					if slices.Contains(another.ParentOf, s) {
						continue
					}
					if onlyNewFunction && storage.InList(s.MFunction, another.MFunction) {
						continue
					}

					another.ParentOf = append(another.ParentOf, s)
					b.carryDown(s, another.MFeature, another.MFunction, another.MPriority, another.MSafety, another.MPlatformLaunch)
					howMany--
				}
			}
		}
	}
}

// carryDown adds a feature and a function to a requirement and to its subtree,
// and raises its priority and its safety where the new parent asks for more.
//
//	Seen by pointer, because a shared requirement is reached more than once and
//	the walk would otherwise do its subtree again for every parent.
//
// @implements SR_34@2.2.1
func (b *levelBuilder) carryDown(r *storage.EdgedbRequirement, feature, function, priority, safety, launch string) {

	seen := map[*storage.EdgedbRequirement]bool{}

	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true

		//	on every level, with no level asked
		//
		//	SWE.2 and SWE.3 were left out of this, and the build left them out
		//	too, on the reading that a unit design is written once and belongs to
		//	no feature. That reading is defensible and it cost more than it was
		//	worth: the requirements tab offers both levels, so a feature or a
		//	function chosen there matched nothing and the table came back empty.
		//	A testcase of such a level had to be handed the tree's pair as a
		//	stand-in, which is this same propagation under another name, written
		//	in one more place.
		//
		//	So all three come down the whole tree. What the generated data says
		//	about a unit design is not a claim about the real data, where each of
		//	the three is set wherever it is set - and the filter lets an object
		//	through that carries none, so neither side has to be complete.
		//
		//	Into the mapped values: what a parent hands down is not what the
		//	author of this requirement wrote.
		r.MFeature = storage.AddedToList(r.MFeature, feature)
		r.MFunction = storage.AddedToList(r.MFunction, function)

		//	the priority is raised, not added
		//
		//	A feature is a list - a requirement can belong to several - but a
		//	priority is one value, so the two cannot be handled the same way.
		//	The higher of them wins: work that is urgent for one function does
		//	not become less urgent because another function can wait.
		if higher := HigherPriority(r.MPriority, priority); higher != r.MPriority {
			r.MPriority = higher
			r.Priority = "Priority = " + higher
		}
		//	and the safety the same way, by the ranking of the sizes
		r.MSafety = HigherSafety(r.MSafety, safety, b.data.Sizes.Safety)

		//	and launched wherever the new parent is launched as well
		r.MPlatformLaunch = storage.MergedPlatformLaunch(r.MPlatformLaunch, launch)

		//	and onto the testcases written for it
		//
		//	A testcase has no feature, function or priority of its own; it
		//	holds a copy taken when it was built. This runs afterwards, so
		//	without it a testcase under a shared SYS.2 subtree would keep the
		//	values of the first tree it was built under, and the tab would
		//	filter it out of the feature it had just gained.
		//
		//	Added, the same way as above, so the two cannot drift: reading
		//	r.MFeature here would work today and would be a second rule for the
		//	same thing.
		for _, tc := range r.TestedBy {
			if tc == nil {
				continue
			}
			tc.MFeature = storage.AddedToList(tc.MFeature, feature)
			tc.MFunction = storage.AddedToList(tc.MFunction, function)
			if higher := HigherPriority(tc.MPriority, priority); higher != tc.MPriority {
				tc.MPriority = higher
				tc.Priority = "Priority = " + higher
			}
			tc.MSafety = HigherSafety(tc.MSafety, safety, b.data.Sizes.Safety)
		}

		for _, k := range r.ParentOf {
			walk(k)
		}
	}
	walk(r)
}
