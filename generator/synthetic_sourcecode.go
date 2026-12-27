package generator

import (
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/treporting/trace/storage"
)

// BuildSourceCode adds the source code of a release: the functions of every
// unit's file, each under the SWE.3 requirements of the unit it implements.
//
//	A unit is one file of source, and the detailed design is written per unit
//	- see unitFor. The file is the module, the artifact; the source code
//	objects in it are functions, and a function implements one or more
//	requirements of its unit, every requirement being implemented by one of
//	them. The user's calls of 2026-11-10 and 2026-11-11, the first step of the
//	bottom of the V (sc1, function coverage; sc2 and the object code are later
//	steps).
//
//	A second pass and not a level the tree builds, for the reason
//	ShareSys2AcrossFunctions is one: the requirements of a unit come from
//	several SWE.1 parents across the feature trees, so the unit's functions
//	have all their parents only once every tree of the release stands. The
//	level table has a row for it with PerItem 0, which the tree passes by - the
//	row is there for the key, the store and the artifacts.
//
//	Carried as Code, its own type since 2026-11-11, and reached from a
//	requirement through implementedBy - not parentOf: a function is not
//	refined out of the requirement, it implements it.
//
// @implements SR_7@3.1.1, SR_48@3.1.1
func (b *levelBuilder) BuildSourceCode(release *storage.Release, ctx buildContext) {

	lvl := LevelByName()[sourceCodeLevel]
	design := LevelByName()["SWE.3"].Key()

	//	the SWE.3 of this release, unit by unit, in the order they were built
	type unitOf struct{ project, library, unit string }
	var order []unitOf
	byUnit := map[unitOf][]*storage.EdgedbRequirement{}

	seen := map[*storage.EdgedbRequirement]bool{}
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true
		if r.Level == design && r.Component != "" {
			at := unitOf{r.Project, r.Library, r.ModuleID}
			if _, known := byUnit[at]; !known {
				order = append(order, at)
			}
			byUnit[at] = append(byUnit[at], r)
		}
		for _, k := range r.ParentOf {
			walk(k)
		}
	}
	for _, r := range release.Requirements {
		walk(r)
	}

	//	the libraries in the order they were delivered
	//
	//	The change of a function is against the library before, so a
	//	library's functions are made after those of every library before it.
	//	The walk meets them in the order of the trees, not of the libraries.
	place := map[string]int{}
	for _, libraries := range ctx.libraries {
		for i, l := range libraries {
			place[l.Name] = i
		}
	}
	slices.SortStableFunc(order, func(a, b unitOf) int {
		return place[a.library] - place[b.library]
	})

	//	a missing implementation, once in each lproject
	//
	//	The SWE.3 with the highest running number is implemented by no
	//	function, in every library it stands in, and the function it would
	//	share implements the other one alone. SWE.3 is the last requirement
	//	level, so the trace finds a requirement there without code.
	unimplemented := map[string]*storage.EdgedbRequirement{} //	lproject
	for _, at := range order {
		for _, d := range byUnit[at] {
			if last := unimplemented[d.Project]; last == nil || b.serialOfRequirement(d) > b.serialOfRequirement(last) {
				unimplemented[d.Project] = d
			}
		}
	}

	for _, at := range order {
		designs := byUnit[at]
		first := designs[0]

		//	the subsystem the unit is in, as emit opens it
		inner := ctx
		inner.inLProject = true
		inner.lproject = slices.Index(ctx.lprojects, at.project) + 1
		inner.project = at.project
		if inner.lproject < 1 {
			continue
		}

		//	the file in git, which is a module of its own
		//
		//	Not the unit's name, which is the module of its design: an object
		//	is told apart by its module and its ObjectID, and both count from 1
		//	in each module, so a function would have been one of the design's
		//	requirements under a second level - and default.gel's exclusive
		//	constraint would refuse it.
		//
		//	The module as the file says: src/{unit}{source_ext}, so a
		//	unit in .m, whose C is generated from it, is src/unit-….c. The
		//	file is its last part, which a function's key is built on.
		module := b.moduleOf(lvl, inner, first.Component, at.unit)
		file := path.Base(module)
		prefix := prefixOf(lvl, at.unit, "")

		//	which function implements which requirement
		//
		//	Two requirements of the unit to a function, by the requirement's
		//	ObjectID - its number in the unit, the same in every library - so a
		//	function implements the same requirements wherever it stands, and
		//	a library that has only the first of the two still has the
		//	function. Eight requirements make four functions.
		var numbers []int64
		implements := map[int64][]*storage.EdgedbRequirement{}
		for _, d := range designs {
			if missing := unimplemented[d.Project]; missing != nil && d.ObjectText == missing.ObjectText {
				continue
			}
			n := (d.ObjectID + requirementsPerFunction - 1) / requirementsPerFunction
			if _, known := implements[n]; !known {
				numbers = append(numbers, n)
			}
			implements[n] = append(implements[n], d)
		}
		slices.Sort(numbers)

		for _, n := range numbers {
			b.function(lvl, inner, file, module, prefix, at.library, n, implements[n])
		}

		//	one artifact per file, beside the design of the same unit
		b.register(lvl, inner, lvl.System, module, pathOf(lvl, inner, first.Component, at.unit), prefix)
	}
}

// coverageOf is the coverage at sc1 of function n of a unit, as text and as
// numbers: 4 + n statements, none run and not called where n is divisible by
// 3, else called and all run but n mod 2 - so the data holds a function run in
// full, one run in part and one not called, the same in every library.
//
// @implements SR_57@1.1.1
func coverageOf(n int64) (text string, called bool, statements, run int64) {

	statements = 4 + n
	if n%3 != 0 {
		called = true
		run = statements - n%2
	}
	text = "not called"
	if called {
		text = "called"
	}
	return text + "; " + strconv.FormatInt(run, 10) + "/" + strconv.FormatInt(statements, 10), called, statements, run
}

// requirementsPerFunction is how many requirements of a unit a function
// implements.
const requirementsPerFunction = 2

// function is one function of a unit's file, under the requirements it
// implements.
// @implements SR_21@3.1.1, SR_42@6.1.1
func (b *levelBuilder) function(lvl Level, ctx buildContext, file, module, prefix, library string,
	n int64, designs []*storage.EdgedbRequirement) {

	first := designs[0]
	key := lvl.Label + file + "." + strconv.FormatInt(n, 10)
	b.serialOf(lvl, ctx, key)
	objectID := b.objectIDOf(ctx, prefix, key)

	change := b.changeOf(ctx, library, key, designs)
	sc := &storage.EdgedbCode{
		Organization: first.Organization,
		Project:      first.Project,
		System:       lvl.System,
		ModuleID:     module,
		ModulePrefix: prefix,
		Release:      first.Release,
		Library:      library,
		Revision:     b.revisionOf(lvl, ctx, module, library),
		Version:      first.Version,
		ObjectKey:    storage.ObjectKeyOf(prefix, objectID),
		ObjectText:   key,
		ObjectID:     objectID,
		Level:        lvl.Key(),
		Component:    first.Component,
		//	no Status: a source keeps no state of a function, so the
		//	original stays empty and the change is the mapped value alone
		MStatus: change,
	}
	sc.Coverage, sc.CoverageCalled, sc.CoverageStatements, sc.CoverageStatementsRun = coverageOf(n)

	//	what its requirements carry, all of them together
	//
	//	The way carryDown hands a new parent's values to a shared SYS.2:
	//	feature and function added, priority and safety the higher one,
	//	launched wherever any of them is.
	for _, d := range designs {
		for _, feature := range storage.ListOf(d.MFeature) {
			sc.MFeature = storage.AddedToList(sc.MFeature, feature)
		}
		for _, function := range storage.ListOf(d.MFunction) {
			sc.MFunction = storage.AddedToList(sc.MFunction, function)
		}
		sc.MPriority = HigherPriority(sc.MPriority, d.MPriority)
		sc.MSafety = HigherSafety(sc.MSafety, d.MSafety, b.data.Sizes.Safety)
		sc.MPlatformLaunch = storage.MergedPlatformLaunch(sc.MPlatformLaunch, d.MPlatformLaunch)

		//	both directions, as default.gel keeps them
		d.ImplementedBy = append(d.ImplementedBy, sc)
		sc.Implements = append(sc.Implements, d)
	}
	//	no Priority: code has none of its own, so the original stays empty
	//	and mpriority, taken from its requirements, is the only one - it was
	//	written as "Priority = " + mpriority until 2026-12-03

	b.data.Codes = append(b.data.Codes, sc)
}

// sourceCodeLevel is the row of the level table the source code is.
const sourceCodeLevel = "SC"

// the change of a function against its last revision
//
//	No state of review: source code is not reviewed and approved the way a
//	requirement is, and whether it is tested the trace shows beside it. What a
//	reader of the code tab asks is what moved - the user's call of 2026-11-11.
//	So a function is "new" the first time it is in its file and again where it
//	is back after it was deleted, "changed" where it implements other
//	requirements than in the last revision of its file, and "unchanged"
//	otherwise - in MStatus, where every other type keeps what its column shows.
//
//	The last revision is the one of the library before: a file of a level per
//	library is one revision on per library. Compared against wherever
//	the function last stood, a function missing from two releases came back
//	changed and not new (trace#119).
//
//	The generator changes a function in one way: it implements the second of
//	its two requirements from the library that requirement enters in.
//
// @implements SR_42@6.1.1
func (b *levelBuilder) changeOf(ctx buildContext, library, key string, designs []*storage.EdgedbRequirement) string {

	texts := make([]string, 0, len(designs))
	for _, d := range designs {
		texts = append(texts, d.ObjectText)
	}
	slices.Sort(texts)
	now := strings.Join(texts, "\n")

	if b.data.revisionBefore == nil {
		b.data.revisionBefore = map[string]string{}
	}
	at := ctx.organization + "|" + ctx.project + "|" + key + "|"
	b.data.revisionBefore[at+library] = now
	before, known := b.data.revisionBefore[at+b.libraryBefore(ctx, library)]

	switch {
	case !known:
		return storage.ChangeNew
	case before != now:
		return storage.ChangeChanged
	}
	return storage.ChangeUnchanged
}

// libraryBefore is the library delivered before this one in its lproject, the
// last of the release before for the first of a release, and "" for the
// first of all.
func (b *levelBuilder) libraryBefore(ctx buildContext, library string) string {
	if b.data.libraryOrder == nil {
		b.data.libraryOrder = map[string][]string{}
		b.data.libraryPlace = map[string]int{}
	}
	project := ctx.organization + "|" + ctx.project
	if _, known := b.data.libraryPlace[project+"|"+library]; !known &&
		ctx.lproject >= 1 && ctx.lproject <= len(ctx.libraries) {
		for _, l := range ctx.libraries[ctx.lproject-1] {
			if _, known := b.data.libraryPlace[project+"|"+l.Name]; !known {
				b.data.libraryPlace[project+"|"+l.Name] = len(b.data.libraryOrder[project])
				b.data.libraryOrder[project] = append(b.data.libraryOrder[project], l.Name)
			}
		}
	}
	place, known := b.data.libraryPlace[project+"|"+library]
	if !known || place == 0 {
		return ""
	}
	return b.data.libraryOrder[project][place-1]
}
