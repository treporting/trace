package generator

import (
	"strconv"

	"github.com/treporting/trace/storage"
)

// The hazards of a release, h1, and the measures that control them, h2.
//
//	Built after every tree, the orphans and the shared SYS.2, the user's
//	design of 2026-10-18:
//
//	    function n         1 + n%2 hazards        function-1 two, -2 one, -3 two
//	    hazard h           1 + (n+h)%2 measures
//	    measure m          1 + (n+h+m)%2 SYS.1 of its function
//
//	Counted and not drawn, so every release has the same hazards over the
//	same requirements and a test can name one. A measure takes the next SYS.1
//	of its function that no other measure has taken; a function with fewer
//	SYS.1 than its measures ask for leaves the rest without.
//
//	No serial is taken from the running object id: the hazards come last and
//	are counted on their own, so not one number of the trees moves - their
//	components, their stream halves and their shared SYS.2 hang on it.
//
//	They are kept in one hazard log per vehicle project - one module, in
//	codebeamer (s-9) - which gains a revision in every release, the user's
//	call: an artifact a release, numbered on. Within the log the hazards
//	and measures are counted from one, HL:1, HL:2, the way a module counts
//	its objects.
//
//	The safety is drawn here, on the hazard, and nowhere else: each hazard
//	takes the next class of SyntheticSizeSet.SafetyOfHazards, its measures
//	carry it, and every requirement a measure controls takes the higher of
//	its own and the measure's, down the whole tree and onto the testcases -
//	raiseSafety. A SYS.1 no measure controls carries none, "", which the
//	filter offers as EMPTY - not classified, the user's call.

// hazardsOfFunction, measuresOfHazard and controlledByMeasure are the counts
// above, numbers counted from one.
// @implements SR_43@1.2.1
func hazardsOfFunction(function int) int { return 1 + function%2 }

// @implements SR_43@1.2.1
func measuresOfHazard(function, hazard int) int { return 1 + (function+hazard)%2 }

// @implements SR_43@1.2.1
func controlledByMeasure(function, hazard, measure int) int {
	return 1 + (function+hazard+measure)%2
}

// BuildHazards adds the hazards of a release and raises the safety of what
// their measures control.
// @implements SR_43@1.2.1, SR_44@1.2.1, SR_47@2.2.1
func (b *levelBuilder) BuildHazards(release *storage.Release, ctx buildContext) {

	//	the SYS.1 of each function, in the order the trees made them
	sys1 := map[string][]*storage.EdgedbRequirement{}
	for _, r := range release.Requirements {
		if r.Level == "r1" {
			sys1[r.MFunction] = append(sys1[r.MFunction], r)
		}
	}

	nth := 0
	number := int64(0)
	for function := 1; function <= ctx.sizes.Functions; function++ {
		name := "function-" + strconv.Itoa(function)
		taken := 0
		for hazard := 1; hazard <= hazardsOfFunction(function); hazard++ {

			number++
			h1 := b.hazard(ctx, "h1", name, function, hazard, 0, number)
			h1.Safety = classOf(ctx.sizes.SafetyOfHazards, nth)
			h1.MSafety = h1.Safety
			nth++

			for measure := 1; measure <= measuresOfHazard(function, hazard); measure++ {
				number++
				h2 := b.hazard(ctx, "h2", name, function, hazard, measure, number)
				//	a measure has no class of its own: its hazard's
				h2.MSafety = h1.MSafety

				for n := 0; n < controlledByMeasure(function, hazard, measure); n++ {
					if taken >= len(sys1[name]) {
						break
					}
					r := sys1[name][taken]
					taken++
					h2.Controls = append(h2.Controls, r)
					b.raiseSafety(r, h2.MSafety)
				}
				takeFromControlled(h2, h2.Controls)
				h1.ParentOf = append(h1.ParentOf, h2)
				b.data.Hazards = append(b.data.Hazards, h2)
			}
			takeFromHazards(h1, h1.ParentOf)
			release.Hazards = append(release.Hazards, h1)
			b.data.Hazards = append(b.data.Hazards, h1)
		}
	}

	//	the log's artifact of this release, a revision on from the last
	if number > 0 {
		log := configuredLevel("h1")
		b.registerOwn(ctx, log.Store, log.Module, log.Path,
			"h1", "Hazard", hazardPrefix, true)
	}
}

// the prefix of the hazard log: one module per vehicle project, in
// codebeamer, its store, module and path those the configuration file gives
// the hazards
const hazardPrefix = "HL"

// hazard is one hazard or measure, without its links.
//
//	In the hazard log, numbered on within it: HL:1, HL:2. The text says
//	which function, hazard and measure it is.
//
// @implements SR_20@2.2.1, SR_21@3.1.1, SR_42@6.1.1, SR_50@2.2.1
func (b *levelBuilder) hazard(ctx buildContext, level, function string, fn, hazard, measure int, number int64) *storage.EdgedbHazard {

	text := "Hazard F" + strconv.Itoa(fn) + "." + strconv.Itoa(hazard)
	if level == "h2" {
		text = "Measure F" + strconv.Itoa(fn) + "." + strconv.Itoa(hazard) + "." + strconv.Itoa(measure)
	}

	//	its own status, as a hazard log keeps it (attributes.md, Hazard,
	//	status: "its own state, not derived from below") - drawn as a
	//	requirement's is, in the shares of the revision
	state := b.stateOf(Level{}, ctx, b.runOfHazards, ctx.baseline, 0, 1, "approved")

	return &storage.EdgedbHazard{
		Status:       "Status = " + state,
		MStatus:      state,
		Organization: ctx.organization,
		Project:      ctx.rproject,
		System:       configuredLevel("h1").Store,
		ModuleID:     configuredLevel("h1").Module,
		Revision:     ctx.revision,
		Version:      ctx.version,
		Release:      ctx.baseline,
		ModulePrefix: hazardPrefix,
		ObjectID:     number,
		ObjectKey:    storage.ObjectKeyOf(hazardPrefix, number),
		ObjectText:   text,
		Category:     "Hazard",
		Level:        level,
		Function:     function,
		MFunction:    function,
	}
}

// registerOwn records the artifact of a module a builder of its own makes -
// the hazard log, a standard - under the release, in its store.
//
//	everyRelease: a revision on in every release, which is the hazard log;
//	otherwise once, at 0.1, in the first release the module appears in, and
//	never again - a standard does not change. The user's two rules of
//	2026-10-18.
//
// @implements SR_47@2.2.1
func (b *levelBuilder) registerOwn(ctx buildContext, store, module, path, key, category, prefix string, everyRelease bool) {

	if b.data.moduleRevision == nil {
		b.data.moduleRevision = map[string]int{}
	}
	at := ctx.rproject + "|" + module
	revision := b.data.moduleRevision[at]
	if revision > 0 && !everyRelease {
		return
	}
	revision++
	b.data.moduleRevision[at] = revision

	addProjectSystemBaselineArtifactFromObjects(b.data,
		ctx.organization, ctx.rproject, ctx.rproject, ctx.baseline, ctx.startAt, ctx.endAt,
		"release", ctx.baseline,
		store, module, "0."+strconv.Itoa(revision), storage.ArtifactName(category, key), path, "", "",
		key, category, prefix)
}

// classOf is the n-th class of the list, round, or "" for an empty list.
// @implements SR_44@1.2.1
func classOf(classes []string, n int) string {
	if len(classes) == 0 {
		return ""
	}
	return classes[n%len(classes)]
}

// takeFromControlled gives a measure the feature, priority and launch of the
// requirements it controls, as mapped values only - the filters ask a
// measure what they ask a requirement, and it answers for what it asks for.
// Its status is its own, see hazard.
func takeFromControlled(h2 *storage.EdgedbHazard, controlled []*storage.EdgedbRequirement) {
	for _, r := range controlled {
		h2.MFeature = storage.AddedToList(h2.MFeature, r.MFeature)
		h2.MPriority = HigherPriority(h2.MPriority, r.MPriority)
		h2.MPlatformLaunch = storage.MergedPlatformLaunch(h2.MPlatformLaunch, r.MPlatformLaunch)
	}
}

// takeFromHazards is takeFromControlled one level up: a hazard answers for
// its measures.
func takeFromHazards(h1 *storage.EdgedbHazard, measures []*storage.EdgedbHazard) {
	for _, h2 := range measures {
		h1.MFeature = storage.AddedToList(h1.MFeature, h2.MFeature)
		h1.MPriority = HigherPriority(h1.MPriority, h2.MPriority)
		h1.MPlatformLaunch = storage.MergedPlatformLaunch(h1.MPlatformLaunch, h2.MPlatformLaunch)
	}
}

// raiseSafety raises the safety of a requirement, its whole tree and the
// testcases written for it to at least this class.
//
//	The safety alone: carryDown adds a feature and a function as well, and
//	a hazard adds neither - it takes them from what it controls. The
//	testresults follow their testcase in propagateToTestresults, which runs
//	after this.
//
// @implements SR_44@1.2.1
func (b *levelBuilder) raiseSafety(r *storage.EdgedbRequirement, safety string) {

	seen := map[*storage.EdgedbRequirement]bool{}

	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if r == nil || seen[r] {
			return
		}
		seen[r] = true
		r.MSafety = HigherSafety(r.MSafety, safety, b.data.Sizes.Safety)
		for _, tc := range r.TestedBy {
			if tc != nil {
				tc.MSafety = HigherSafety(tc.MSafety, safety, b.data.Sizes.Safety)
			}
		}
		for _, below := range r.ParentOf {
			walk(below)
		}
	}
	walk(r)
}
