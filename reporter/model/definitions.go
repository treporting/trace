// Package contains the methods to access the model from the rest-api.
package model

import (
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"

	model "github.com/treporting/trace/storage"
)

// get configuration
//
//	The selection cannot fail - an unknown filter simply selects nothing - but
//	the reading can, which is why this answers an error since 2026-10-12. The
//	two are different things and the error says only the second.
//
// @improvement: the head is read on every scope change and needed on few of them
//
//	The viewer calls this route whenever anything in the scope changes and
//	adopts what comes back. The head hangs on the organization and the
//	rproject alone, so a change of release, subsystem, library, platform,
//	launch or stream - which is most of them - cannot have changed it, and it
//	is read again anyway.
//
//	What it costs is unmeasured. On mem it is a walk of the hierarchy this
//	function already holds; on a branch it is one query on the index
//	(organization, project), against the Hierarchy() and Baselines() reads
//	this route makes first. The comparable number that was measured is at
//	ConfigurationModel.Platforms: 41 microseconds of walking against 1.8
//	milliseconds the route already took.
//
//	Answering it from the request would mean the client saying which part of
//	the scope changed, and a client that says so wrongly gets a stale head
//	with nothing to say why. So this stays until the number says otherwise.
//
// @implements SR_25@1.2.1, SR_28@2.1.1, SR_108@2.2.1
func GetConfiguration(filterTrace model.FilterTrace) (model.ConfigurationModel, error) {

	var config model.ConfigurationModel

	//	the processes it can be read as, and the one this answer is - where
	//	the source holds generated data and nowhere else, see Switchable
	config.Processes = ProcessNames()
	if len(config.Processes) > 0 {
		config.Process = filterTrace.Process
		if config.Process == "" {
			config.Process = config.Processes[0]
		}
	}

	organizations, err := model.Data.Hierarchy()
	if err != nil {
		return config, err
	}

	//	every baseline and not the organization's: librariesOfRelease below
	//	reads a link - see the Source interface
	baselines, err := model.Data.Baselines()
	if err != nil {
		return config, err
	}

	//	whether the chosen release delivers a library of any subsystem; see
	//	"a release that delivers no library" below the loops
	delivers := false

	//	a star on the lproject or the library is a star on both - the user's
	//	call of 2026-11-25 - and these are the libraries it stands for: the
	//	newest each lproject of the chosen rproject delivered in the release,
	//	by lproject
	star := filterTrace.LProject == "*" || filterTrace.Library == "*"
	var starLibraries map[string]string

	for o := 0; o < len(organizations); o++ {

		// always add
		config.Organizations = append(config.Organizations, organizations[o].Name)

		if filterTrace.Organization == "*" || organizations[o].Name == filterTrace.Organization {

			if config.Organization == "" {
				config.Organization = organizations[o].Name
			}

			for vp := 0; vp < len(organizations[o].RProjects); vp++ {

				// allways add for first available organization
				if config.Organization == organizations[o].Name {
					config.RProjects = append(config.RProjects, organizations[o].RProjects[vp].Name)
				}

				if filterTrace.RProject == "*" || organizations[o].RProjects[vp].Name == filterTrace.RProject {

					if config.RProject == "" {
						config.RProject = organizations[o].RProjects[vp].Name
					}

					//	the head out of the one place it is kept
					//
					//	It read organizations[o].RProjects[vp].Header, which a
					//	branch fills with the constant whatever its Header
					//	table holds - so /configuration would have answered
					//	one head and the two trace routes another, and the
					//	viewer names its columns from this one while the rows
					//	come from those. See Source.Header.
					//
					//	Only for the project this answer chose, the way every
					//	other value in this loop is guarded - a single value
					//	with "if config.X == """ and a list with "if
					//	config.RProject == rp.Name". It was the one assignment
					//	here without a guard: rproject="*" matches every
					//	project of the organization, so the loop ran once per
					//	project and the last one's head stood beside the first
					//	one's name. The viewer sends "*" before anything is
					//	chosen and names its columns from this, so it drew the
					//	wrong columns for the project the same answer named -
					//	see Test_GetConfiguration_AnswersTheHeadOfTheProjectItChose.
					//
					//	It also makes this one read instead of one per project,
					//	which on a branch is one query instead of N.
					if config.RProject == organizations[o].RProjects[vp].Name {

						//	the process's head where the request names one
						columns, err := headsOf(filterTrace)(
							organizations[o].Name, organizations[o].RProjects[vp].Name)
						if err != nil {
							return config, err
						}
						config.HeaderColumns = columns

						//	the process a branch is read as, named where its head
						//	is one of the processes' - it cannot be changed there
						if !Switchable() {
							config.Process = ProcessOfHead(columns)
						}
						if config.Header, err = model.HeaderOfColumns(columns); err != nil {
							return config, err
						}
					}

					//	the releases of this rproject
					rp := &organizations[o].RProjects[vp]
					for r := 0; r < len(rp.Releases); r++ {

						// allways add for first available release
						if config.RProject == rp.Name {
							config.Releases = append(config.Releases, rp.Releases[r].Name)
						}
						//	the one asked for, or the newest of the rproject
						//
						//	"*" took the first release until 2026-10-18, which is
						//	the one nobody looks at first: the gui lists the newest
						//	first, and selected the oldest. The releases stand in
						//	the order they started, so the last one wins.
						if rp.Releases[r].Name == filterTrace.Release && config.Release == "" {
							config.Release = rp.Releases[r].Name
						}
						if filterTrace.Release == "*" && config.RProject == rp.Name {
							config.Release = rp.Releases[r].Name
						}
					}

					//	the subsystems of this rproject, and their libraries
					//
					//	Of the rproject and not of the release, which is the whole
					//	point of the shape: a subsystem is split off at SYS.3 and
					//	stays for the life of the rproject. Choosing another
					//	release used to give another set of lprojects.
					//
					//	The libraries are the ones that came out of the chosen
					//	release. A library names the release it continues, so the
					//	list stays answerable even though the two are separate
					//	branches now.
					for p := 0; p < len(rp.LProjects); p++ {

						// allways add for first available rproject
						if config.RProject == rp.Name {
							config.LProjects = append(config.LProjects, rp.LProjects[p].Name)
							if len(librariesOfRelease(baselines, config.Organization,
								rp.LProjects[p].Name, config.Release)) > 0 {
								delivers = true
							}
						}

						//	none asked for is the first; "*" is every one, each in
						//	the newest library it delivered - refused from
						//	2026-11-13 until 2026-11-25, see allLProjects
						if filterTrace.LProject == "" || star || rp.LProjects[p].Name == filterTrace.LProject {

							if config.LProject == "" {
								config.LProject = rp.LProjects[p].Name
								if star {
									config.LProject = "*"
								}
							}

							//	the libraries this release delivers, off the
							//	delivery list
							//
							//	The artifacts are the delivery list: a row below
							//	SYS.3 names the release it went into and the
							//	library it went into. Release and library are two
							//	spans of time and neither contains the other, so
							//	the rows are the only place that ties them.
							delivered := librariesOfRelease(baselines, config.Organization,
								rp.LProjects[p].Name, config.Release)

							//	the newest library the release delivered, for when
							//	none is asked for - see below
							newest := ""

							for l := 0; l < len(rp.LProjects[p].Libraries); l++ {

								if !delivered[rp.LProjects[p].Libraries[l].Name] {
									continue
								}

								// allways add for first available library
								if config.RProject == rp.Name && config.LProject == rp.LProjects[p].Name {
									config.Libraries = append(config.Libraries, rp.LProjects[p].Libraries[l].Name)
								}
								//	the one asked for, or the newest
								//
								//	It took the first whatever the filter said, so
								//	the answer overwrote the choice and the gui
								//	snapped back to it. Every other level of the
								//	filter is honoured here; this one was not. And
								//	where none is asked for, the newest since
								//	2026-10-18 rather than the first - the libraries
								//	stand in the order they started.
								if !star && filterTrace.Library != "" &&
									rp.LProjects[p].Libraries[l].Name == filterTrace.Library {
									config.Library = rp.LProjects[p].Libraries[l].Name
								}
								newest = rp.LProjects[p].Libraries[l].Name
							}
							if config.Library == "" && !star {
								config.Library = newest
							}
							if star && config.RProject == rp.Name && newest != "" {
								if starLibraries == nil {
									starLibraries = map[string]string{}
								}
								starLibraries[rp.LProjects[p].Name] = newest
							}
						}
					}
				}
			}
		}
	}

	//	every lproject, each in the newest library it delivered
	//
	//	One library for all of them stood here until 2026-11-25 - the one
	//	asked for, else the last of the union - and the lprojects of one
	//	rproject deliver under names of their own: on generated data
	//	lproject-1.2.1 in library-1.2.1.30, lproject-1.2.3 in library-1.2.3.30,
	//	and the components tab counted lproject-1.2.3 alone. So the star offers no library to choose, only itself.
	if config.LProject == "*" {
		config.Libraries = []string{"*"}
		config.Library = "*"
	}

	//	a release that delivers no library is offered as its own: the rproject
	//	as the lproject and the release as the library
	//
	//	The user's call of 2026-11-18. product has no subsystem yet, and T044
	//	and T045 of process & tools delivered none of tools, so neither was
	//	shown at all: every table asks for an lproject and a library. With
	//	these two the tree is the rproject's levels alone, as the api already
	//	answered it. Not the star, which stood here from 2026-11-12 until the
	//	user's rule of 2026-11-13, lifted on 2026-11-25 for a release that
	//	delivers - see allLProjects.
	if config.Release != "" && !delivers {
		config.LProjects = []string{config.RProject}
		config.LProject = config.RProject
		config.Libraries = []string{config.Release}
		config.Library = config.Release
	}
	config.LProjects = allLProjects(config.LProjects)

	//	and the star among the libraries of one lproject, which chooses every
	//	lproject with it - offered where the lprojects offer it
	if config.LProject != "*" && len(config.LProjects) > 0 && config.LProjects[0] == "*" {
		config.Libraries = append([]string{"*"}, config.Libraries...)
	}

	//	the five lists as lists, empty and not absent
	//
	//	A list nothing was appended to is nil, and nil is null on the wire.
	//	The viewer takes an answer as the configuration only where all five
	//	are arrays (isConfiguration), so a project without subsystems was
	//	dropped whole, and the band kept the empty one it starts with - no
	//	function, feature or safety to choose. Found the same day as the star
	//	above, which alone did not reach the page.
	for _, list := range []*[]string{&config.Organizations, &config.RProjects,
		&config.Releases, &config.LProjects, &config.Libraries} {
		if *list == nil {
			*list = []string{}
		}
	}

	//	the band's other three, for the scope this answer resolved to
	//
	//	After the loops and not inside them: they read config.Organization,
	//	config.RProject and config.Release, which is what the filter asked for
	//	or the first there is, and those are only settled here.
	resolved := filterTrace
	resolved.Organization = config.Organization
	resolved.RProject = config.RProject
	resolved.Release = config.Release
	resolved.Library = config.Library
	resolved.Libraries = starLibraries

	//	the platforms and the streams of what was resolved
	//
	//	Off the baselines read above since 2026-11-26, which carry them - see
	//	model.SummarizeBaselines. They read the roots of the release before,
	//	and on sqlite that was every testcase of it: 15 seconds a change.
	config.Platforms = platformsOfScope(baselines, resolved)
	config.Streams = streamsOfScope(baselines, resolved)

	//	data that names no platform and no stream: the star for all of them
	//
	//	The viewer sends the first launch, platform and stream it is offered,
	//	and with none offered it sent them empty; the maturity routes refuse
	//	an empty one as a missing one (422), so the requirements tab stood
	//	empty. A star is every value, the way it is for the lproject above.
	//	Found 2026-11-12 on a project whose YAML carries neither.
	if len(config.Platforms) == 0 {
		config.Platforms = []*model.PlatformLaunches{{Platform: "*", Launches: []string{"*"}}}
	}
	if len(config.Streams) == 0 {
		config.Streams = []string{"*"}
	}

	return config, nil
}

// GetRequirementsForTrace is GetRequirements plus the requirements that hang
// from nothing below the level asked for.
//
//	The two tabs mean different things by a level, and the difference is worth
//	a second entry point rather than a flag:
//
//	  requirements   everything at this level
//	  feature        everything belonging to a feature, starting at this level
//
//	The first is exact - a level names a level. The second walks down from
//	there, and a requirement written without a link upwards is its own start:
//	it is already deeper and has no ancestor at that level, so the walk goes
//	past it. Asking the feature tab for SYS, which means SYS.1, showed none of
//	them.
func GetRequirementsForTrace(filterTrace model.FilterTrace) ([]*model.EdgedbRequirement, error) {

	//	the release once, read twice
	//
	//	This asked GetRequirements twice until 2026-10-10, once with the level
	//	and once without, and each call copied and filtered the whole release.
	//	The two differ in the level alone, so the second copy was the first
	//	copy again: 2888 requirements and 3891 testcases, walked and allocated
	//	for a second time, to be read for one field.
	all, err := requirementsOfRelease(filterTrace)
	if err != nil {
		return nil, err
	}

	requirements := model.OnLevel(filterTrace.Header, filterTrace.Level, all)
	if filterTrace.Level == "" {
		return requirements, nil
	}

	//	the starts below the level, off the same list
	for i := range all {
		key := filterTrace.Header.KeyOf(all[i].Level)
		if key == filterTrace.Level {
			continue //	OnLevel has it
		}
		if model.KeyIsBelow(key, filterTrace.Level) {
			requirements = append(requirements, all[i])
		}
	}

	return requirements, nil
}

// @todo: sort by feature!
// @todo: use FilterTrace as parameter
func GetRequirements(filterTrace model.FilterTrace) ([]*model.EdgedbRequirement, error) {

	requirements, err := requirementsOfRelease(filterTrace)
	if err != nil {
		return nil, err
	}

	return model.OnLevel(filterTrace.Header, filterTrace.Level, requirements), nil
}

// LevelOfKey is the column, by key, that holds the requirement of this key in
// the baseline asked for; "" where none of the head holds it.
//
//	Read off the same tree the table is made of, so the level found is the
//	level the table then shows the row at. A walk with a guard: a requirement
//	is below more than one parent, and a tree that cannot be cloned may have
//	a cycle.
//
// @implements SR_119@1.1.1
func LevelOfKey(filterTrace model.FilterTrace, key string) (string, error) {

	requirements, err := requirementsOfRelease(filterTrace)
	if err != nil {
		return "", err
	}

	seen := map[*model.EdgedbRequirement]bool{}
	var walk func([]*model.EdgedbRequirement) string
	walk = func(requirements []*model.EdgedbRequirement) string {
		for _, requirement := range requirements {
			if seen[requirement] {
				continue
			}
			seen[requirement] = true
			if requirement.ObjectKey == key {
				if level := filterTrace.Header.KeyOf(requirement.Level); level != "" {
					return level
				}
			}
			if level := walk(requirement.ParentOf); level != "" {
				return level
			}
		}
		return ""
	}
	return walk(requirements), nil
}

// GetHazardTrace is what a trace that starts at a hazard is written from: the
// hazards of the release, and its SYS.1 the way the requirements table has
// them - copied, narrowed to the library, the function and the feature - by
// what names each within the release.
//
//	The hazards are their own type, and a measure names the SYS.1 it
//	controls; ProcessHazards finds each of them here. Since 2026-10-18.
func GetHazardTrace(filterTrace model.FilterTrace) ([]*model.EdgedbHazard, map[string]*model.EdgedbRequirement, error) {

	hazards, err := model.Data.Hazards(filterTrace)
	if err != nil {
		return nil, nil, err
	}
	requirements, err := requirementsOfRelease(filterTrace)
	if err != nil {
		return nil, nil, err
	}

	below := map[string]*model.EdgedbRequirement{}
	for _, requirement := range requirements {
		if filterTrace.Header.KeyOf(requirement.Level) == "r1" {
			below[model.RequirementIdentity(requirement)] = requirement
		}
	}
	return hazards, below, nil
}

// HazardsAbove is the measures and hazards above each SYS.1 of the release, for
// a table entered at a requirement to write upward - see FilterTrace.Above.
func HazardsAbove(filterTrace model.FilterTrace) (model.HazardsAbove, error) {

	hazards, err := model.Data.Hazards(filterTrace)
	if err != nil {
		return nil, err
	}
	return model.HazardsAboveOf(hazards), nil
}

// RequirementsAbove is the chain above each requirement of the release, for
// the requirements and the tests tab to write upward - see FilterTrace.Chain.
//
//	The tree requirementsOfRelease narrows, as the code tab reads it.
func RequirementsAbove(filterTrace model.FilterTrace) (model.RequirementsAbove, error) {

	requirements, err := requirementsOfRelease(filterTrace)
	if err != nil {
		return nil, err
	}
	return model.RequirementsAboveOf(requirements), nil
}

// GetCodeTrace is every function of the release and library at the code
// column asked for, each with the requirements it implements and the chain
// above them - the code tab.
//
//	The tree requirementsOfRelease narrows, so the code tab and the
//	requirements tab read the same requirements: the lproject, the function
//	and the feature are filtered the same way.
//
//	The column is filterTrace.Level, sc1 or oc1: a function stands at both
//	under the same key, the source code and the object code built of it, and
//	the tree reaches both. Taken from the tree regardless until 2026-12-19,
//	which mixed the two in one table once the object code was imported, and
//	dropped the object code of every function whose source code was reached.
func GetCodeTrace(filterTrace model.FilterTrace) ([]*model.CodeInTrace, error) {

	requirements, err := requirementsOfRelease(filterTrace)
	if err != nil {
		return nil, err
	}
	atColumn := func(code *model.EdgedbCode) bool {
		return filterTrace.Header.KeyOf(code.Level) == filterTrace.Level
	}

	//	every piece of code of the release and library, each a row with what
	//	its links reach - a function no requirement reaches with nothing
	//	above it: what implements nothing is what the tab has to show, the
	//	user's call of 2026-11-18
	data, err := model.Data.ScopedReduced(filterTrace, model.TypeCode)
	if err != nil {
		return nil, err
	}
	var inScope []*model.EdgedbCode
	for _, code := range data.Codes {
		if code.Release != filterTrace.Release || !filterTrace.HoldsLibraryOf(code.Project, code.Library) ||
			filterTrace.LProject != "*" && code.Project != filterTrace.LProject {
			continue
		}
		inScope = append(inScope, code)
	}
	codes := model.CodesInScope(requirements, inScope, atColumn)

	//	and beside each the same function on the other column of code
	model.JoinLevelsOfCode(codes, inScope)

	//	by name, file@function, so a function stands beside the others of its
	//	file whether a requirement reaches it or not - the user's call of
	//	2026-11-18; the order of the walk until then
	slices.SortStableFunc(codes, func(a, b *model.CodeInTrace) int {
		return strings.Compare(a.Code.ObjectKey, b.Code.ObjectKey)
	})
	return codes, nil
}

// requirementsOfRelease is the release, copied and filtered, without the level.
//
//	The level is the one filter that selects a starting point rather than
//	narrowing the tree, and it is the only part of this that two callers want
//	differently: GetRequirementsForTrace wants the starts at the level and the
//	starts below it, which is this list read twice and not built twice.
//
// @implements SR_19@1.1.2
func requirementsOfRelease(filterTrace model.FilterTrace) (requirements []*model.EdgedbRequirement, err error) {

	//	the tree of this release, narrowed to this library
	//
	//	Walking to the release and copying its tree was written out here until
	//	2026-10-12, four names deep, and it is the storage's work: a branch
	//	narrows in the query and a tree in memory narrows while it copies, and
	//	what comes back is the same shape either way. See Source.Tree.
	//
	//	Why a copy at all, for the memory one: the filtering below writes into
	//	what it is given - "...ParentOf = nil" and an append after it - and
	//	what it would otherwise write into is the process-wide tree. The
	//	narrowing and the copy are one walk since 2026-10-10, see cloneTree.
	requirements, err = model.Data.Tree(filterTrace)
	if err != nil {
		return nil, err
	}

	//	the rproject and the one lproject asked for, at any depth
	//
	//	By the project each object carries - see keptForLProject.
	requirements = keptForLProject(requirements, filterTrace.RProject, filterTrace.LProject)

	//
	// @todo: filter for baseline at level=SWE.3
	//

	//	function, feature, priority and safety act on the level chosen, and
	//	only there - the table asks them of the object a row starts at, see
	//	model.OpensRows, and the feature tree of the requirements at the level,
	//	see GetFeatureTree
	return requirements, nil
}

// ResolveLibraryStar makes a star on the lproject or the library a star on
// both, and names the libraries it stands for.
//
//	The user's call of 2026-11-25: every lproject, each in the newest library
//	it delivered in the release - and only the lprojects of the rproject
//	asked for, never those of another one. Every route that reads a library
//	asks this first, so each tab counts the same set; the configuration
//	answers the same set in its loops.
//
// @implements SR_20@2.1.1, SR_108@2.2.1
func ResolveLibraryStar(filterTrace model.FilterTrace) (model.FilterTrace, error) {

	if filterTrace.LProject != "*" && filterTrace.Library != "*" {
		return filterTrace, nil
	}
	filterTrace.LProject, filterTrace.Library = "*", "*"

	organizations, err := model.Data.Hierarchy()
	if err != nil {
		return filterTrace, err
	}
	baselines, err := model.Data.Baselines()
	if err != nil {
		return filterTrace, err
	}
	filterTrace.Libraries = newestLibraries(organizations, baselines,
		filterTrace.Organization, filterTrace.RProject, filterTrace.Release)
	return filterTrace, nil
}

// newestLibraries is the newest library each lproject of one rproject
// delivered in a release, by lproject.
//
//	The libraries of an lproject stand in the order they started, as in
//	GetConfiguration, so the last one delivered is the newest.
//
// @implements SR_20@2.1.1, SR_108@2.2.1
func newestLibraries(organizations []model.Organization, baselines []*model.EdgedbBaseline,
	organization, rproject, release string) map[string]string {

	var newest map[string]string
	for _, o := range organizations {
		if o.Name != organization {
			continue
		}
		for _, rp := range o.RProjects {
			if rp.Name != rproject {
				continue
			}
			for _, lp := range rp.LProjects {
				delivered := librariesOfRelease(baselines, organization, lp.Name, release)
				last := ""
				for _, library := range lp.Libraries {
					if delivered[library.Name] {
						last = library.Name
					}
				}
				if last != "" {
					if newest == nil {
						newest = map[string]string{}
					}
					newest[lp.Name] = last
				}
			}
		}
	}
	return newest
}

// allLProjects is the lprojects a release is offered with: "*" in front where
// there are two or more, so the band can ask for all of them at once.
//
//	The coverage of the whole release, r1 down to the r5 of every lproject in
//	one table - the user's call of 2026-11-25. Refused from 2026-11-13, when a
//	star mixed the two repositories of process & tools and the filter on the
//	lproject dropped everything three deep under a root; each object is
//	narrowed by its own project since - see keptForLProject - and a star is
//	what it reads: no lproject left out. Not where there is one, which the
//	star would only repeat.
func allLProjects(lprojects []string) []string {

	if len(lprojects) < 2 {
		return lprojects
	}
	return append([]string{"*"}, lprojects...)
}

// keptForLProject narrows a tree to the rproject and one lproject.
//
//	An object of the rproject stays, and its children are narrowed the same
//	way; an object of the lproject stays with everything below it; an object
//	of any other lproject goes, with everything below it. The project is the
//	one the object was imported under, read with the object.
//
//	It was a walk to the third step of the tree until 2026-11-25, written on
//	2025-01-17 for r1 -> r2 -> r3, where the lproject always began below r2.
//	With the head r1 -> r2 -> r3 -> r5 it begins on the fourth: the third step
//	held the r3 of the rproject, which did not match the lproject and went
//	with every r5 below it - one r5 of 18 for storage, and that one another
//	lproject's, hanging from an r3 with no r2 above.
//
//	A tree shares its nodes, so a node reached twice is narrowed once.
//
//	"*" keeps every lproject: the tree is read for the rproject and its
//	lprojects alone, so nothing of it goes - see allLProjects.
func keptForLProject(requirements []*model.EdgedbRequirement,
	rproject, lproject string) []*model.EdgedbRequirement {

	if lproject == "*" {
		return requirements
	}

	narrowed := map[*model.EdgedbRequirement]bool{}

	var kept func([]*model.EdgedbRequirement) []*model.EdgedbRequirement
	kept = func(in []*model.EdgedbRequirement) []*model.EdgedbRequirement {
		var out []*model.EdgedbRequirement
		for _, requirement := range in {
			switch requirement.Project {
			case lproject:
				out = append(out, requirement)
			case rproject:
				if !narrowed[requirement] {
					narrowed[requirement] = true
					requirement.ParentOf = kept(requirement.ParentOf)
				}
				out = append(out, requirement)
			}
		}
		return out
	}
	return kept(requirements)
}

// keptBy narrows a list of requirements by one of the fields that name them.
//
//	An unchosen filter keeps the list as it is, including its nil-ness: the
//	callers read the result as "the requirements", and an empty slice where
//	there was nothing is a different thing from nothing.
func keptBy(requirements []*model.EdgedbRequirement,
	wanted string, fieldOf func(*model.EdgedbRequirement) string) []*model.EdgedbRequirement {

	if !model.FilterChosen(wanted) {
		return requirements
	}

	var kept []*model.EdgedbRequirement
	for i := 0; i < len(requirements); i++ {
		if model.FilterWantedEntry(fieldOf(requirements[i]), wanted) {
			kept = append(kept, requirements[i])
		}
	}

	return kept
}

// GetFunctions is the functions a select can offer for one scope.
//
//	The functions of the objects the tab shows - see entriesOfScope.
func GetFunctions(filterTrace model.FilterTrace) ([]string, error) {
	return entriesOfScope(filterTrace, func(o model.Carried) []string { return model.EntriesOf(o.Function) })
}

// GetSafetyClasses is the safety classes the hazards of the release carry.
//
//	Off the hazards since 2026-10-18: a class is drawn on a hazard, carried to
//	its measures and raised on what they control, and a shared requirement
//	only ever takes one of those - so the hazards name every class there is.
//	It was off the roots before, when a root drew its own. In the order of the
//	project's ranking since 2026-12-10 - the configuration of the extractor
//	gives it, see rankingsOf; in the order they first appeared before, the
//	nearest thing to a rank the reporter knew then.
//
//	EntryEmpty where a root carries none - a SYS.1 no measure controls,
//	an orphan: an empty safety is "not classified", which the filter treats
//	as a choice of its own - see processFilterOnRequirements.
//
//	Off the release baseline since 2026-11-26, which carries them - see
//	model.SafetiesOf, where they are worked out when the data is written.
//
// @implements SR_25@1.2.1, SR_52@3.1.1
func GetSafetyClasses(filterTrace model.FilterTrace) ([]string, error) {

	baselines, err := model.Data.Baselines()
	if err != nil {
		return nil, err
	}

	classes := []string{}
	if release := releaseBaseline(baselines, filterTrace); release != nil {
		classes = append(classes, model.ListOf(release.Safeties)...)
	}

	//	in the order of the project, lowest first, since 2026-12-10
	_, ranking, err := rankingsOf(filterTrace)
	if err != nil {
		return nil, err
	}
	return model.InRanking(classes, ranking), nil
}

// GetFeatures is the features a select can offer for one scope, see
// GetFunctions.
func GetFeatures(filterTrace model.FilterTrace) ([]string, error) {
	return entriesOfScope(filterTrace, func(o model.Carried) []string { return model.EntriesOf(o.Feature) })
}

// GetPriorities is the priorities a select can offer for one scope, see
// GetFunctions.
//
//	The ones its objects carry, since 2026-12-09: the viewer offered a
//	fixed high, medium and low of its own until then. No EntryEmpty: an object
//	without a priority is kept whatever priority is asked for - see
//	processFilterOnRequirements - so "carries none" is no choice to offer.
//
//	In the order of the project, lowest first, since 2026-12-10: they
//	came in the order they were met. Spelt as the ranking spells them since
//	2026-12-30, where entriesOfScope made one of high and High.
//
// @implements SR_30@4.1.1, SR_52@3.1.1
func GetPriorities(filterTrace model.FilterTrace) ([]string, error) {
	priorities, err := entriesOfScope(filterTrace, func(o model.Carried) []string { return model.ListOf(o.Priority) })
	if err != nil {
		return nil, err
	}
	ranking, _, err := rankingsOf(filterTrace)
	if err != nil {
		return nil, err
	}
	return model.InRanking(spelledAsRanked(priorities, ranking), ranking), nil
}

// entriesOfScope is the entries of one field - the function, the feature or
// the priority - over the objects a tab shows, each once, sorted.
//
//	Without a level, the roots of the release narrowed to the library: the
//	feature tab filters on the first level it lists. With a level, every
//	object of that level in the same scope - a requirement, a testcase or a
//	function of the code, whichever the level's key names - because function
//	and feature are set on each level of its own, and a list of the roots
//	offered entries the requirements, tests and code tabs found nothing for.
//	Decided 2026-11-12.
//
//	The objects Tree holds and not Roots: Roots reads the release alone, so
//	the list did not follow a change of library. Read by Carried since
//	2026-12-28, which reads what they carry and not the tree - see Source.
//	A level the head does not name, or one whose objects hang on no
//	requirement, a result, lists nothing, as the walk of the tree found none.
//
//	Sorted, because a store answers Carried in no order: they were in the
//	order the walk met them, and the routes sort the functions and the
//	features and rank the priorities.
//
//	One entry per name, by equality: the field holds one per line, and
//	Contains over the joined names drops whichever of function-1 and
//	function-10 arrived second. EntryEmpty comes along for an object that
//	carries none, or the select cannot pick it.
//
//	Names that differ in upper and lower case alone are one entry since
//	2026-12-30, as the filter finds them alike - see storage InListAlike:
//	the user needs carry TRACE and the levels below them Trace, and the
//	select named both. The entry is the spelling first in sort order: Carried
//	answers each combination of function, feature and priority once, so how
//	many objects spell it which way is not known here. GetPriorities spells a
//	priority as the ranking does.
//
// @implements SR_25@1.2.1, SR_30@4.1.1
func entriesOfScope(filterTrace model.FilterTrace, field func(model.Carried) []string) ([]string, error) {

	var levels []string
	of := model.TypeNone
	if filterTrace.Level != "" {
		levels = filterTrace.Header.NamesOf(filterTrace.Level)
		of = model.TypesOfKey(filterTrace.Level)
		if len(levels) == 0 {
			return []string{}, nil
		}
	}

	carried, err := model.Data.Carried(filterTrace, levels, of)
	if err != nil {
		return nil, err
	}

	//	per name in lower case, the spelling first in sort order
	spelt := map[string]string{}
	for _, one := range carried {
		for _, name := range field(one) {
			alike := strings.ToLower(name)
			if first, there := spelt[alike]; !there || name < first {
				spelt[alike] = name
			}
		}
	}

	entries := []string{}
	for _, name := range spelt {
		entries = append(entries, name)
	}
	slices.Sort(entries)
	return entries, nil
}

// spelledAsRanked is the values, each spelt as the ranking spells it where
// it names the value in upper or lower case alike.
//
// @implements SR_30@4.1.1
func spelledAsRanked(values, ranking []string) []string {

	spelled := make([]string, 0, len(values))
	for _, value := range values {
		for _, rank := range ranking {
			if strings.EqualFold(rank, value) {
				value = rank
				break
			}
		}
		spelled = append(spelled, value)
	}
	return spelled
}

// librariesOfRelease is the libraries a release delivered of one subsystem.
//
//	Off the baselines, not off the artifacts. The release baseline names the
//	library baselines delivered into it, and that one relation is the whole
//	connection between the two: a release is a span of the product, a library
//	a span of a subsystem, and neither contains the other. The artifacts said
//	it once per row of a thing that is derived from exactly this.
//
//	Read along the link since 2026-10-12. It was a release name on every
//	library baseline before, which said the same thing once per library.
func librariesOfRelease(baselines []*model.EdgedbBaseline, organization, lproject, release string) map[string]bool {
	per := map[string]bool{}

	//	no release, nothing delivered
	//
	//	A library the subsystem made and no release took hangs from no release
	//	baseline, so an empty release would otherwise match every one of them.
	if release == "" {
		return per
	}

	for _, b := range baselines {
		if b.Organization != organization || b.Category != "release" || b.Name != release {
			continue
		}
		for _, delivered := range b.ParentOf {
			if delivered.Project == lproject {
				per[delivered.Name] = true
			}
		}
	}
	return per
}

// StatesPerLibrary is the states of one level in one library.
//
//	Flat rather than a map of counts, because that is what a chart reads: one
//	entry per library, one key per state.
//
// swagger:model
//
// @implements SR_26@3.2.1
type StatesPerLibrary struct {
	//	what the x axis reads: the library where the level is delivered in
	//	one, the release where it is not, and the day under every subsystem
	//
	//	Only SWE.3 and the levels below it belong to a library. The
	//	architecture and everything above it is the release's work, and asking
	//	for its states over libraries answered with nothing at all.
	//
	//	A day as yyyy-mm-dd, of kind "day", since 2026-12-29: under every
	//	subsystem an entry was a library name, and the subsystems that had
	//	not delivered one of that name were not counted in it.
	Name string `json:"name"`
	Kind string `json:"kind"`

	Library string `json:"library"`
	StartAt string `json:"start_at"`
	EndAt   string `json:"end_at"`
	Release string `json:"release"`

	Draft    int `json:"draft"`
	Review   int `json:"review"`
	Approved int `json:"approved"`
	Passed   int `json:"passed"`
	Failed   int `json:"failed"`

	//	the change of a function against the library before, the marks the
	//	code carries in place of a state - see changeOf of the storage
	New       int `json:"new"`
	Changed   int `json:"changed"`
	Unchanged int `json:"unchanged"`

	//	a requirement or a test no longer wanted, drawn beside the others so
	//	the total is what the bands add up to - the user's call of 2026-11-14
	Obsolete int `json:"obsolete"`

	Total int `json:"total"`

	//	the coverage of the code of the bar, counted: the functions whose
	//	coverage is measured, those the tests call, the statements of those
	//	functions and those the tests run. Left out, all four, where none is
	//	measured, so that a bar without a measurement never reads as 0 %.
	CoverageFunctions       *int `json:"coverage_functions,omitempty"`
	CoverageFunctionsCalled *int `json:"coverage_functions_called,omitempty"`
	CoverageStatements      *int `json:"coverage_statements,omitempty"`
	CoverageStatementsRun   *int `json:"coverage_statements_run,omitempty"`
}

// counts says whether a bar counts what a project holds: every project where
// no rproject narrows the bars, else the ones counted holds
func counts(counted map[string]bool, project string) bool {
	return counted == nil || counted[project]
}

// get the states of a level over the libraries it was delivered in
//
//	One entry per library, in the order the libraries were made, so a chart
//	can put them on an axis and show the work maturing: draft gives way to
//	review and then to approved, and failed to passed.
//
//	Everything of that level in that rproject, not of one release: the point
//	of the picture is the whole way through, which is what the viewers for
//	requirements and tests show over time.
//
// @implements SR_18@2.1.1, SR_24@1.3.1, SR_26@3.2.1, SR_120@2.1.1
func GetStates(filterTrace model.FilterTrace) ([]*StatesPerLibrary, error) {

	//	the types the table of this level is made of, flat and once
	//
	//	A requirement column reads Requirement alone. A testcase column reads
	//	the requirements as well, because the table asks of the requirement a
	//	testcase hangs from what it asks of any first column - its platform and
	//	launch among them - and a result column reads all three. The links
	//	between them come with the read; no tree is built - see statesOfBar.
	types := model.TypesOfKey(filterTrace.Level)
	switch model.KindOfColumn(filterTrace.Level) {
	case model.LevelTestprocedure, model.LevelTestcase:
		types |= model.TypeRequirement
	case model.LevelTestresult:
		types |= model.TypeRequirement | model.TypeTestcase
	case model.LevelImplementation:
		//	the unit of a function is the module of the SWE.3 it implements,
		//	and a branch stitches implements only where the requirements are
		//	read beside the code - without them the chart of one unit counted
		//	nothing from gel, and the table beside it five, 2026-11-11
		if model.FilterChosen(filterTrace.Unit) {
			types |= model.TypeRequirement
		}
	}
	data, err := model.Data.ScopedReduced(filterTrace, types)
	if err != nil {
		return nil, err
	}

	//	every baseline and not the organization's, because the two loops below
	//	read a link - see the Source interface
	baselines, err := model.Data.Baselines()
	if err != nil {
		return nil, err
	}

	var states []*StatesPerLibrary
	per := map[string]*StatesPerLibrary{}
	//	the libraries that hold anything of the level, by project and name
	delivered := map[[2]string]bool{}
	//	the hierarchy once, for both lookups below
	organizations, err := model.Data.Hierarchy()
	if err != nil {
		return nil, err
	}

	ofRProject := model.ProjectsOfRProject(organizations, filterTrace.RProject)
	//	the three the band narrows by come along
	//
	//	The tab that draws the chart carries all three selects, and a picture
	//	that ignores them says something about data the table beside it is not
	//	showing. A testresult has none of the three of its own, so it is counted
	//	under those of the testcase it came out of - the result belongs to
	//	whatever the test does.
	//	release and not baseline, which is what the row calls it
	//
	//	The rows carry .Baseline and this is handed r.Baseline at each of the
	//	three call sites below, so the provenance is in plain sight there.
	//	Inside here the value is only ever the release: the kind it is filed
	//	under is the string "release" and it lands in e.Release. A parameter
	//	that says baseline while its own body says release twice makes the
	//	reader work out that the two are one thing. The call site is where
	//	the storage's word becomes the domain's, and that is the right place
	//	for it - the definitions keep release and library apart.
	take := func(library, release, project, level string) {
		if filterTrace.Header.KeyOf(level) != filterTrace.Level {
			return
		}
		//	one rproject
		//
		//	Without this the three rprojects came out in one picture: their
		//	releases have the same dates, so fifteen entries where there are
		//	five.
		if ofRProject != nil && !ofRProject[project] {
			return
		}

		//	one subsystem, where one is asked for and the level belongs to one
		if library != "" && filterTrace.LProject != "" && filterTrace.LProject != "*" &&
			project != filterTrace.LProject {
			return
		}

		//	a run that is in no baseline is in no picture either
		//
		//	Its library is empty, and the line below would then count it under
		//	the release - so a level delivered per library would get a release
		//	bucket beside its libraries, made of the runs that were never
		//	delivered.
		if model.InNoBaseline(level, library) {
			return
		}

		//	the library, or the release where there is none
		name, kind := library, "library"
		if name == "" {
			name, kind = release, "release"
		}
		if name == "" {
			return
		}
		if kind == "library" {
			delivered[[2]string{project, library}] = true
		}

		//	which bars there are, and nothing more
		//
		//	A bar for every release or library that holds anything of the
		//	level. What is counted in it is the table of that release and
		//	library, below - so the band's choices decide what a bar holds and
		//	not whether it is drawn, the way they decide a table's rows and not
		//	whether it has a heading.
		if per[name] == nil {
			e := &StatesPerLibrary{Name: name, Kind: kind, Library: library}
			if kind == "release" {
				e.Release = name
			}
			per[name] = e
		}
	}

	//	one list, the one the level named
	//
	//	A testresult carries feature, function and priority itself since
	//	2026-10-13; it read them off its testcase before, which is the other
	//	reason the walk had to go through all three.
	for _, r := range data.Requirements {
		take(r.Library, r.Release, r.Project, r.Level)
	}
	for _, tc := range data.Testcases {
		take(tc.Library, tc.Release, tc.Project, tc.Level)
	}
	for _, h := range data.Hazards {
		take(h.Library, h.Release, h.Project, h.Level)
	}
	for _, tr := range data.Testresults {
		take(tr.Library, tr.Release, tr.Project, tr.Level)
	}
	for _, code := range data.Codes {
		take(code.Library, code.Release, code.Project, code.Level)
	}

	//	the projects a bar counts: the rproject and the one subsystem the band
	//	names, or every subsystem where it names a star
	//
	//	A library is known by its name, and subsystems deliver libraries of
	//	the same name - every subsystem tagged P051.0 delivered one called
	//	P051.0. Counted over the whole rproject, the bar of one subsystem held
	//	the libraries of all of them: 504 beside a table of 42 on 2026-12-18.
	counted := ofRProject
	if filterTrace.LProject != "" && filterTrace.LProject != "*" {
		counted = map[string]bool{filterTrace.RProject: true, filterTrace.LProject: true}
	}

	//	the span of each, off the baselines - a library baseline also says
	//	which release took it
	//	the span of each entry, and for a library the release it went into
	//
	//	The release is read from the other end: a release baseline names the
	//	libraries delivered into it. It was a property on the library baseline
	//	until 2026-10-12.
	//
	//	Only the baselines of the projects the bars count, and a library by
	//	its project and its name: every subsystem of product delivers a
	//	library called P052.0, and by its name alone the bar of trace/reporter
	//	took the span of whichever came last - one of connector that began
	//	four days earlier, so the chart put P052.0 second of four on
	//	2026-12-24.
	releaseOf := map[[2]string]string{}
	for _, b := range baselines {
		if b.Category != "release" || !counts(counted, b.Project) {
			continue
		}
		for _, delivered := range b.ParentOf {
			releaseOf[[2]string{delivered.Project, delivered.Name}] = b.Name
		}
	}

	for _, b := range baselines {
		e := per[b.Name]
		if e == nil || !counts(counted, b.Project) {
			continue
		}
		e.StartAt, e.EndAt = b.StartAt, b.EndAt
		if b.Category == "library" {
			e.Release = releaseOf[[2]string{b.Project, b.Name}]
		}
	}

	//	every subsystem: a day where a bar was a library
	if filterTrace.LProject == "*" && len(delivered) > 0 {
		return statesByDay(data, filterTrace, baselines, counted, delivered, releaseOf), nil
	}

	//	each bar is what the table of its release and library is made of
	//
	//	A release bar is a level not delivered per library, so no library
	//	narrows its table. See StatesOf of the storage, and Test_TheChartCounts
	//	WhatTheTableShows, which holds every bar against its table.
	for _, e := range per {
		c := &StatesPerLibrary{}
		for state, n := range model.StatesOf(data, filterTrace, counted, e.Release, e.Library) {
			for range n {
				c.add(state)
			}
		}
		if coverage := model.CoverageOf(data, filterTrace, counted, e.Release, e.Library); coverage.Functions > 0 {
			c.CoverageFunctions, c.CoverageFunctionsCalled = &coverage.Functions, &coverage.FunctionsCalled
			c.CoverageStatements, c.CoverageStatementsRun = &coverage.Statements, &coverage.StatementsRun
		}
		c.Name, c.Kind, c.Library = e.Name, e.Kind, e.Library
		c.Release, c.StartAt, c.EndAt = e.Release, e.StartAt, e.EndAt
		states = append(states, c)
	}
	//	in the order they were made, which is the order of their spans
	//
	//	The name breaks a tie, because sort.Slice is not stable and entries
	//	that start on the same day would otherwise come back in a different
	//	order every time - the chart then read differently on every press of
	//	the magnifier without the data having changed.
	sort.Slice(states, func(i, j int) bool {
		if states[i].StartAt != states[j].StartAt {
			return states[i].StartAt < states[j].StartAt
		}
		return states[i].Name < states[j].Name
	})

	return states, nil
}

// statesByDay is the view over time under every subsystem: one entry per day
// on which a library that holds the level ended, in the order of the days,
// each counting every subsystem in the newest library it had ended by the end
// of that day.
//
//	A library name was the entry until 2026-12-29, and it counted only the
//	subsystems that delivered a library of that name: connector delivered
//	P053.1 and trace did not, so the entry P053.1 held 206 requirements where
//	the table under every subsystem held 623 (#561). A name is no point in
//	time either - two subsystems end libraries of one name on days of their
//	own.
//
//	A day is the date of the end as the baseline holds it. A library not
//	ended yet ends no day.
//
// @implements SR_26@3.2.1
func statesByDay(data model.SyntheticDataModel, filterTrace model.FilterTrace, baselines []*model.EdgedbBaseline,
	counted map[string]bool, delivered map[[2]string]bool, releaseOf map[[2]string]string) []*StatesPerLibrary {

	var libraries []*model.EdgedbBaseline
	days := map[string]bool{}
	for _, b := range baselines {
		if b.Category != "library" || !counts(counted, b.Project) || !delivered[[2]string{b.Project, b.Name}] ||
			len(b.EndAt) < len("yyyy-mm-dd") {
			continue
		}
		libraries = append(libraries, b)
		days[b.EndAt[:len("yyyy-mm-dd")]] = true
	}
	//	by their end, so the last one a subsystem ended by a day is its newest
	sort.SliceStable(libraries, func(i, j int) bool { return libraries[i].EndAt < libraries[j].EndAt })

	var states []*StatesPerLibrary
	for _, day := range slices.Sorted(maps.Keys(days)) {
		newest := map[string]model.Delivered{}
		for _, b := range libraries {
			if b.EndAt[:len(day)] > day {
				break
			}
			newest[b.Project] = model.Delivered{Release: releaseOf[[2]string{b.Project, b.Name}], Library: b.Name}
		}
		e := &StatesPerLibrary{Name: day, Kind: "day", StartAt: day, EndAt: day}
		for state, n := range model.StatesOfNewest(data, filterTrace, newest) {
			for range n {
				e.add(state)
			}
		}
		if coverage := model.CoverageOfNewest(data, filterTrace, newest); coverage.Functions > 0 {
			e.CoverageFunctions, e.CoverageFunctionsCalled = &coverage.Functions, &coverage.FunctionsCalled
			e.CoverageStatements, e.CoverageStatementsRun = &coverage.Statements, &coverage.StatementsRun
		}
		states = append(states, e)
	}
	return states
}

// what was written or run for one component, and how far along it is
//
//	The requirements of its detailed design, or the tests written and run for
//	its units - whichever column the level asks for, see GetComponentStates.
//
// swagger:model
type ComponentState struct {
	//	the component as the model holds it
	Name     string `json:"name"`
	Category string `json:"category"`
	Level    string `json:"level"`
	Stream   string `json:"stream"`

	//	the subsystem the component was cut for, its lproject
	//
	//	Off the object, not off the name. The name carries the two numbers as
	//	well - component-1-2-3 is the third component of the second subsystem
	//	of the first rproject - but a number in a name is a convention,
	//	and the field is what the object says.
	Subsystem string `json:"subsystem"`

	//	the component a unit was cut from, empty on a component itself
	//
	//	Read off the link the generator writes, not worked out from the name:
	//	"unit-2-3.c" says its component by convention, and a convention is what
	//	nothing checks.
	Parent string `json:"parent,omitempty"`

	//	how many of what was counted stand in each of its states
	//
	//	The states of the level asked for, every one of them present: draft,
	//	review and approved for a requirement and a testcase - stable for a
	//	testcase until 2026-11-14 - failed and passed for a result. It was three fields named
	//	after the requirement's until 2026-10-17, which a testcase or a result
	//	could only have filled under the wrong names.
	States map[string]int `json:"states"`
	Total  int            `json:"total"`

	//	the column counted, as the head names it - "SWE.3", "SR", "SWE.4 TC"
	//
	//	The route chooses it off the kind asked for, and a caller titles its
	//	chart with it instead of working the column out of the head itself.
	Counted string `json:"counted"`

	//	the states as one line, on the component's own Text
	//
	//	"requirements: draft=0, review=2, approved=46" - the counts belong to
	//	what the component holds, and State beside them says how far along that
	//	puts it. Total stays in the data although the table does not show it:
	//	the chart measures the angle of a segment by it.
	Text string `json:"text"`

	//	left empty on purpose
	//
	//	A component has no state of its own yet - none is defined for it. What
	//	is known is how its requirements stand, and that is on Text, with
	//	MStatus beside it as the value the treemap colours by.
	Status string `json:"status"`

	//	how far along the component is, as a share of its requirements
	//
	//	The first rule was the worst state it holds: one requirement in draft
	//	and the whole component is draft. That is true of a design, but it read
	//	as nothing - over the thirty libraries of one subsystem it left one
	//	component amber and none green, because a single unfinished requirement
	//	out of forty-nine keeps a component red to the end. The shares below
	//	give 125 red, 20 amber and 5 green over the same data, which is the
	//	work maturing.
	MStatus string `json:"mstatus"`
}

// the thresholds a component is judged by
//
//	More than a twentieth still in draft and it is not being reviewed yet;
//	nineteen of twenty approved and it is done. What lies between is the
//	reviewing itself.
const (
	shareStillDraft = 0.05
	shareApproved   = 0.95
)

// what a level counts under a component, and the states it is counted in
//
//	The states in the order they are worked through, which is the order Text
//	names them in and the chart's tooltip lists them in.
type componentCount struct {
	noun   string
	states []string
}

// what a component or unit holds, by state, and in all
type stateCount struct {
	states map[string]int
	total  int
}

// countedStates are the counts per component and per unit
type countedStates map[string]*stateCount

// add counts one object of key in state, where state is a column of the level
//
//	A state the level shows no column for is not counted, neither in a column
//	nor in the total: the total is what the columns add up to. An obsolete
//	requirement of ci counted in its 20 and in none of its states, until
//	obsolete got a column of its own - the user's call of 2026-11-14.
//
// @implements SR_50@3.2.1
func (c countedStates) add(key, state string, columns []string) {

	if !slices.Contains(columns, state) {
		return
	}
	e := c[key]
	if e == nil {
		e = &stateCount{states: map[string]int{}}
		c[key] = e
	}
	e.total++
	e.states[state]++
}

// countOfKind is what a column's objects are called and the states they take.
func countOfKind(kind model.LevelKind) componentCount {

	switch kind {
	case model.LevelTestprocedure:
		//	code, and counted as code since 2026-11-16: its change
		return componentCount{"test procedures", []string{model.ChangeNew, model.ChangeChanged, model.ChangeUnchanged}}
	case model.LevelTestcase:
		return componentCount{"test cases", []string{"draft", "review", "approved", "obsolete"}}
	case model.LevelTestresult:
		return componentCount{"test results", []string{"failed", "passed"}}
	case model.LevelImplementation:
		return componentCount{"code", []string{model.ChangeNew, model.ChangeChanged, model.ChangeUnchanged}}
	}
	return componentCount{"requirements", []string{"draft", "review", "approved", "obsolete"}}
}

// stateOfComponent is how far along a component is, from what it holds.
//
//	A requirement and a testcase by the shares - see stateOfShares - of what
//	is still wanted: an obsolete one is shown and counted, but says nothing
//	about how far the rest has come. A result
//	by a stricter rule, the user's on 2026-10-17: one failed result and the
//	component has failed, and it has passed only when every result has.
func stateOfComponent(kind model.LevelKind, states map[string]int, total int) string {

	switch kind {
	case model.LevelTestresult:
		if total <= 0 {
			return ""
		}
		if states["failed"] > 0 {
			return "failed"
		}
		return "passed"
	case model.LevelTestcase:
		return stateOfShares(states["draft"], states["approved"], total-states["obsolete"])
	case model.LevelImplementation, model.LevelTestprocedure:
		//	the shares of the requirements, with the marks of the code: new
		//	where draft would be, unchanged where approved would, changed in
		//	between - the colours the code tab's chart gives them
		return map[string]string{"draft": model.ChangeNew, "review": model.ChangeChanged,
			"approved": model.ChangeUnchanged}[stateOfShares(states[model.ChangeNew], states[model.ChangeUnchanged], total)]
	}
	return stateOfShares(states["draft"], states["approved"], total-states["obsolete"])
}

// how far along a component is, from the shares of its requirements
func stateOfShares(draft, approved, total int) string {

	if total <= 0 {
		return ""
	}
	if float64(draft)/float64(total) > shareStillDraft {
		return "draft"
	}
	if float64(approved)/float64(total) > shareApproved {
		return "approved"
	}
	return "review"
}

// get the SWE.3 components and the state of what was written or run for them
//
//	The detailed design is cut per component, so this is the level that has
//	them. Narrowed the way the other views are: the rproject, the
//	subsystem, the release, the library - each one only where it is asked for.
//
//	filterTrace.Level says what is counted, as a key of the head: the last
//	requirement column, which carries the components - r7, SWE.3, in
//	generated data - its code, or a test column that verifies it - r7tp,
//	r7tc, r7tr. The route chooses it off the kind asked for. A test is counted under the
//	component and the unit of the requirement it was written for; the
//	component ring stays the sum of its units either way. The user's call on
//	2026-10-17, with the chart's R, TP, TC and TR.
//
// @implements SR_113@1.1.1
func GetComponentStates(filterTrace model.FilterTrace) ([]*ComponentState, error) {

	//	the requirement column, and what is counted against it
	kind := model.KindOfColumn(filterTrace.Level)
	designKey := filterTrace.Level
	switch kind {
	case model.LevelRequirement:
	case model.LevelImplementation:
		//	the code is counted where its design is, SWE.3
		designKey = model.UnderOfKey(filterTrace.Level)
	default:
		designKey = model.VerifiesOfKey(filterTrace.Level)
	}
	count := countOfKind(kind)

	//	the requirements, and the tests only where they are counted
	//
	//	R follows no testedBy and no resultOf - not one line - so the
	//	testcases, the testresults and two of the three link tables are not
	//	read. Measured: 601 ms against 3.313 s, because the two link tables it
	//	does not need cost 962 ms and 1.159 s on their own, each walking a link
	//	per row.
	types := model.TypeRequirement
	switch kind {
	case model.LevelTestprocedure, model.LevelTestcase:
		types |= model.TypeTestcase
	case model.LevelTestresult:
		types |= model.TypeTestcase | model.TypeTestresult
	case model.LevelImplementation:
		types |= model.TypeCode
	}
	data, err := model.Data.ScopedReduced(filterTrace, types)
	if err != nil {
		return nil, err
	}
	requirements := data.Requirements

	//	every baseline and every component, not the organization's: the loops
	//	below read links - see the Source interface
	baselines, err := model.Data.Baselines()
	if err != nil {
		return nil, err
	}

	all, err := model.Data.Components()
	if err != nil {
		return nil, err
	}

	//	the hierarchy once, for both lookups below
	organizations, err := model.Data.Hierarchy()
	if err != nil {
		return nil, err
	}

	ofRProject := model.ProjectsOfRProject(organizations, filterTrace.RProject)

	var components []*ComponentState

	//	does this object fall inside the filter
	inside := func(project, baseline, library string) bool {

		//	one rproject, as in GetStates
		if ofRProject != nil && !ofRProject[project] {
			return false
		}
		if filterTrace.LProject != "" && filterTrace.LProject != "*" && project != filterTrace.LProject {
			return false
		}
		if baseline != "" && filterTrace.Release != "" && filterTrace.Release != "*" && baseline != filterTrace.Release {
			return false
		}
		if library != "" && !filterTrace.HoldsLibraryOf(project, library) {
			return false
		}
		return true
	}

	//	what was written, counted per component and per unit
	//
	//	A SWE.3 requirement names both: its component and, as its module, the
	//	unit inside it. Counting them separately is what shows a unit nobody has
	//	written for.
	counted := countedStates{}
	add := func(key, state string) {
		counted.add(key, state, count.states)
	}

	//	what a requirement of the design carries of the level asked for
	//
	//	Itself for R. Its testcases of that column for TP and TC, and the
	//	results of its testcases for TR - the run in a baseline, not the
	//	earlier runs, which carry no library. The testcases of the
	//	requirement's own library: a library is a snapshot, and a test of
	//	another one is that snapshot's.
	statesOf := func(r *model.EdgedbRequirement) []string {

		switch kind {
		case model.LevelRequirement:
			return []string{r.MStatus}
		case model.LevelTestprocedure, model.LevelTestcase:
			var states []string
			for _, tc := range r.TestedBy {
				if tc.Library == r.Library && filterTrace.Header.KeyOf(tc.Level) == filterTrace.Level {
					states = append(states, tc.MStatus)
				}
			}
			return states
		case model.LevelTestresult:
			var states []string
			for _, tc := range r.TestedBy {
				if tc.Library != r.Library {
					continue
				}
				for _, tr := range tc.ResultOf {
					if tr.Library != "" && filterTrace.Header.KeyOf(tr.Level) == filterTrace.Level {
						states = append(states, tr.MStatus)
					}
				}
			}
			return states
		}
		return nil
	}

	//	the newest library of each subsystem, and only that one
	//
	//	Every library carries the whole design of its subsystem, so counting
	//	all of them put the same work on the pile thirty times over: 64583
	//	SWE.3 requirements for one subsystem, 21 per unit, where one delivery
	//	holds 2152 and 21 in all. The status was the average of every state
	//	the work has ever been in - 28 percent draft long after the last
	//	delivery had been approved, because the first libraries are counted
	//	beside the last.
	//
	//	What a component holds is what it holds now. Where the filter names a
	//	library the newest of what it allows is that one, so choosing an older
	//	delivery still answers about that delivery.
	//
	//	By the end of the baseline and not by the number in the name: the
	//	baseline is where the span is written down.
	endOfLibrary := map[string]string{}
	for _, b := range baselines {
		if b.Category == "library" {
			endOfLibrary[b.Name] = b.EndAt
		}
	}

	//
	//	Off what is counted: the code for the code, the design for the rest.
	//	The tools repo writes no SWE.3, and the code of its libraries was summed
	//	because the newest was looked for in a column it does not have.
	newestLibrary := map[string]string{}
	newestEnd := map[string]string{}
	newer := func(project, release, library string) {
		if library == "" || !inside(project, release, library) {
			return
		}
		if end := endOfLibrary[library]; end > newestEnd[project] {
			newestEnd[project] = end
			newestLibrary[project] = library
		}
	}
	if kind == model.LevelImplementation {
		for _, code := range data.Codes {
			if code.Component != "" && filterTrace.Header.KeyOf(code.Level) == filterTrace.Level {
				newer(code.Project, code.Release, code.Library)
			}
		}
	} else {
		for _, r := range requirements {
			if r.Component != "" && filterTrace.Header.KeyOf(r.Level) == designKey {
				newer(r.Project, r.Release, r.Library)
			}
		}
	}

	//	the functions, each once, in the unit of the design it implements
	//
	//	Counted off the code and not off its SWE.3: a function implements
	//	two of them, and counting it per requirement would count it twice.
	//	The unit is the code's own file where the design tree names that
	//	file a unit - the tools repo, where a unit is a source file - and
	//	else the module of that design: generated code stands in
	//	src/unit-1-1-4-2.c, which names no unit. See CodeInUnit.
	if kind == model.LevelImplementation {
		isUnit := map[string]bool{}
		for _, c := range all {
			if c.Category == "unit" {
				isUnit[c.Name] = true
			}
		}
		for _, code := range data.Codes {
			if code.Component == "" || filterTrace.Header.KeyOf(code.Level) != filterTrace.Level ||
				!inside(code.Project, code.Release, code.Library) {
				continue
			}
			if newest := newestLibrary[code.Project]; newest != "" && code.Library != newest {
				continue
			}
			add(code.Component, code.MStatus)
			if file := model.FileOfCode(code); isUnit[file] {
				add(file, code.MStatus)
			} else if len(code.Implements) > 0 && code.Implements[0].ModuleID != "" {
				add(code.Implements[0].ModuleID, code.MStatus)
			}
		}
	}

	for _, r := range requirements {
		if kind == model.LevelImplementation {
			break
		}
		if r.Component == "" || filterTrace.Header.KeyOf(r.Level) != designKey {
			continue
		}
		if !inside(r.Project, r.Release, r.Library) {
			continue
		}
		if newest := newestLibrary[r.Project]; newest != "" && r.Library != newest {
			continue
		}

		for _, state := range statesOf(r) {
			add(r.Component, state)
			for _, unit := range unitsOfRequirement(r) {
				add(unit, state)
			}
		}
	}

	//	a row per component and per unit, off the components the generator built
	//
	//	The rows come from the tree and the numbers from what was written, not
	//	the other way round: a unit nobody has written a requirement for is
	//	still a unit of that component, and a table built from the requirements
	//	alone would leave it out and say nothing.
	//	which component each unit was cut from, off the links
	parentOfUnit := map[string]string{}
	for _, c := range all {
		for _, unit := range c.ParentOf {
			parentOfUnit[unit.Name] = c.Name
		}
	}

	seen := map[string]bool{}
	for _, c := range all {
		if c.Organization != filterTrace.Organization || !inside(c.Project, c.Release, "") {
			continue
		}
		if seen[c.Name] {
			continue
		}
		seen[c.Name] = true

		//	the level as the head names it - a process's, for generated data
		componentLevel, _ := levelAs(filterTrace.Header, c.Level)

		e := &ComponentState{
			Name:      c.Name,
			Category:  c.Category,
			Level:     componentLevel,
			Stream:    c.Stream,
			Subsystem: c.Project,
			Parent:    parentOfUnit[c.Name],
		}
		//	every state of the level, the ones nothing stands in as 0
		e.States = map[string]int{}
		for _, state := range count.states {
			e.States[state] = 0
		}
		if n := counted[c.Name]; n != nil {
			for state, k := range n.states {
				e.States[state] = k
			}
			e.Total = n.total
		}

		parts := make([]string, 0, len(count.states))
		for _, state := range count.states {
			parts = append(parts, state+"="+strconv.Itoa(e.States[state]))
		}
		e.Text = count.noun + ": " + strings.Join(parts, ", ")
		e.MStatus = stateOfComponent(kind, e.States, e.Total)

		components = append(components, e)
	}

	//	each component followed by its own units
	//
	//	Sorted by the component either belongs to or is, so a unit stands under
	//	the component it was cut from rather than in one alphabetical run where
	//	component-10 would sit between component-1 and component-2.
	sort.Slice(components, func(i, j int) bool {
		return sortKeyOfComponent(components[i]) < sortKeyOfComponent(components[j])
	})

	return components, nil
}

// ComponentUnits is a component of the detailed design and its units, for
// the component and unit selects of the code tab.
type ComponentUnits struct {
	Name  string   `json:"name"`
	Units []string `json:"units"`
}

// GetComponentList is the components of a subsystem in a release, each with
// its units, sorted by name.
//
//	Off the components the generator built, as GetComponentStates reads them,
//	and not off the code: a unit nobody has written code for is still a unit
//	to choose, and then answers an empty table. "*" for the lproject or the
//	release is every one of them, each component once.
//
// @implements SR_46@1.3.1
func GetComponentList(filterTrace model.FilterTrace) ([]ComponentUnits, error) {

	all, err := model.Data.Components()
	if err != nil {
		return nil, err
	}
	organizations, err := model.Data.Hierarchy()
	if err != nil {
		return nil, err
	}
	ofRProject := model.ProjectsOfRProject(organizations, filterTrace.RProject)

	units := map[string]map[string]bool{}
	for _, c := range all {
		if c.Organization != filterTrace.Organization || c.Category == "unit" {
			continue
		}
		if ofRProject != nil && !ofRProject[c.Project] {
			continue
		}
		if model.FilterChosen(filterTrace.LProject) && c.Project != filterTrace.LProject {
			continue
		}
		if model.FilterChosen(filterTrace.Release) && c.Release != "" && c.Release != filterTrace.Release {
			continue
		}
		if units[c.Name] == nil {
			units[c.Name] = map[string]bool{}
		}
		for _, unit := range c.ParentOf {
			units[c.Name][unit.Name] = true
		}
	}

	list := make([]ComponentUnits, 0, len(units))
	for name, of := range units {
		entry := ComponentUnits{Name: name, Units: make([]string, 0, len(of))}
		for unit := range of {
			entry.Units = append(entry.Units, unit)
		}
		sort.Strings(entry.Units)
		list = append(list, entry)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })

	return list, nil
}

// unitsOfRequirement is the units a requirement counts under: its unit
// where the import derived one - the files its code stands in, the tools
// repo, every one of them - and else its module, the unit generated data
// writes a design in. Since 2026-11-14; a requirement of tools counted under
// software-requirements.yaml before, which names no unit.
func unitsOfRequirement(r *model.EdgedbRequirement) []string {

	if units := model.ListOf(r.Unit); len(units) > 0 {
		return units
	}
	if r.ModuleID != "" {
		return []string{r.ModuleID}
	}
	return nil
}

// sortKeyOfComponent puts a unit under the component it belongs to.
func sortKeyOfComponent(c *ComponentState) string {

	if c.Category != "unit" {
		return c.Name + " 0"
	}

	//	off Parent, not off the name
	//
	//	It used to cut "unit-2-3.c" at the first dash and call the rest the
	//	component. That was the convention the model warns about two fields
	//	up, and the numbering change broke it at once: a unit is
	//	unit-1-2-3-5.c now, and the first number is the rproject.
	//	Parent carries the component off the link the generator writes.
	if c.Parent != "" {
		return c.Parent + " 1 " + c.Name
	}

	return c.Name + " 1"
}

// one store and what it holds
// swagger:model
type SystemState struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Text     string `json:"text"`

	//	the same counts as Text, as numbers
	//
	//	Text reads "SYS.1=54, SYS.2=15" and a chart would have to parse it back
	//	apart - which is a format nothing checks. These are the numbers
	//	themselves, in the order the level table lists the levels.
	Levels []LevelCount `json:"levels"`
	Total  int          `json:"total"`

	//	the same artifacts counted by what they hold, the category of the
	//	artifact, by name: every artifact of the store once, whatever its level
	Categories []CategoryCount `json:"categories"`
}

// CategoryCount is how many artifacts of one category a store holds.
type CategoryCount struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

// categoriesPerStore is how many artifacts of each category each store
// holds, by the name of the store, each category in the order of its name.
//
//	An artifact with no category is counted as "", so that every artifact of
//	a store is counted once.
//
// @implements SR_114@2.1.1
func categoriesPerStore(artifacts []*model.EdgedbArtifact) map[string][]CategoryCount {

	counted := map[string]map[string]int{}
	for _, a := range artifacts {
		if a.System == "" {
			continue
		}
		if counted[a.System] == nil {
			counted[a.System] = map[string]int{}
		}
		counted[a.System][a.Category]++
	}
	perStore := map[string][]CategoryCount{}
	for store, categories := range counted {
		for _, category := range slices.Sorted(maps.Keys(categories)) {
			perStore[store] = append(perStore[store], CategoryCount{Category: category, Count: categories[category]})
		}
	}
	return perStore
}

// LevelCount is how many artifacts of one level a store holds.
type LevelCount struct {
	Level string `json:"level"`
	Count int    `json:"count"`
}

// get the stores of an organization
//
//	One entry per store, with what it holds. The stores are the seven places
//	the objects are kept apart in - which level lives in which of them is
//	decided by the level table, and the store carries that back.
//
//	Three fields and not the stored type: EdgedbSystem links every artifact
//	kept in it through consistOf, and answering with those turned six rows into
//	11.8 MB of json. Nothing in the table reads them.
//
// @implements SR_114@2.1.1
func GetSystems(filterTrace model.FilterTrace) ([]*SystemState, error) {

	artifacts, err := model.Data.Artifacts(filterTrace.Organization)
	if err != nil {
		return nil, err
	}

	ofOrganization, err := model.Data.Systems(filterTrace.Organization)
	if err != nil {
		return nil, err
	}

	//	how many artifacts of each level are kept in each store
	//
	//	Counted from the artifacts and not from the level table: the table says
	//	which levels belong in a store, the data says how much of each is
	//	actually there, and a store that should hold something and holds
	//	nothing is worth seeing.
	//	a level by its column where it has one, so the two sides meet
	//
	//	A store names its levels in the generator's words, SYS.1 and so on, and
	//	the artifacts of generated data carry keys since 2026-10-17: compared
	//	as written, every count was 0 and the chart had nothing to draw. The
	//	generator's head resolves a name and answers a key with itself; a level
	//	it knows neither way - a converted project's own - stays as written.
	columnOf := func(level string) string {
		if key := model.SyntheticHead().KeyOf(level); key != "" {
			return key
		}
		return level
	}

	counted := map[string]map[string]int{}
	for _, a := range artifacts {
		if a.System == "" {
			continue
		}
		if counted[a.System] == nil {
			counted[a.System] = map[string]int{}
		}
		counted[a.System][columnOf(a.Level)]++
	}

	//	the process's names where the request names one, and none of a level
	//	the process does not have - see levelAs
	var head model.Head
	if filterTrace.Process != "" && Switchable() {
		if head, err = HeadOf(filterTrace); err != nil {
			return nil, err
		}
	}

	categories := categoriesPerStore(artifacts)

	var systems []*SystemState
	for _, s := range ofOrganization {

		//	the levels this store holds, in the order the level table lists
		//	them, each with what was counted
		var text []string
		var levels []LevelCount
		total := 0
		for _, level := range strings.Split(s.Text, ", ") {
			if level == "" {
				continue
			}
			n := counted[s.Name][columnOf(level)]
			if head != nil {
				named, shown := levelAs(head, columnOf(level))
				if !shown {
					continue
				}
				level = named
			}
			text = append(text, level+"="+strconv.Itoa(n))
			levels = append(levels, LevelCount{Level: level, Count: n})
			total += n
		}

		systems = append(systems, &SystemState{
			Name: s.Name, Category: s.Category, Text: strings.Join(text, ", "),
			Levels: levels, Total: total, Categories: categories[s.Name],
		})
	}

	sort.Slice(systems, func(i, j int) bool {
		return systems[i].Name < systems[j].Name
	})

	return systems, nil
}

// get baselines
//
//	Every baseline of an rproject: the ones of the rproject itself,
//	category "release", and the ones of its subsystems, category "library".
//	An lproject name begins with its rproject, which is what gathers them.
//
//	No release in the filterTrace. A baseline is a span of time of one side or the
//	other and neither side contains the other, so narrowing these by a release
//	would only be answerable through the artifacts - and this is the list of
//	the labels themselves, not of what was delivered under them.
//
// one baseline: a label and the span it covers
// swagger:model
type BaselineState struct {
	Name     string `json:"name"`
	Project  string `json:"project"`
	Category string `json:"category"`

	//	the projects that have work under this baseline, by name
	//
	//	The link, read out: a baseline is assigned to every project whose
	//	artifacts carry it. One for a library baseline - the subsystem that
	//	made it - and several for a release, because SWE.1 and SWE.2 sit inside
	//	a subsystem and still carry release baselines. Measured on small: 20 of
	//	25 baselines have one project and the five releases have more.
	//
	//	It replaced release and library on 2026-10-12. Those two said what the
	//	row already held: library was the baseline's own name on every library
	//	baseline and empty on every release one, and release was the own name on
	//	a release baseline and the delivery relation on a library one, which is
	//	parentOf now.
	AssignedTo string `json:"assignedTo"`

	//	the release this library was delivered into, empty on a release
	//
	//	Named after the link, as on a project: Baseline declares parentOf
	//	beside childOf, a release baseline names the libraries delivered into
	//	it, and this is that relation read from the other end - the end that is
	//	not written.
	//
	//	It was a property called release until 2026-10-12, on every library
	//	baseline and on every release baseline as its own name.
	ChildOf string `json:"childOf"`

	StartAt string `json:"start_at"`
	EndAt   string `json:"end_at"`

	//	how many artifacts were labelled with it
	Artifacts int `json:"artifacts"`

	//	the filter values the baseline carries, as the band offers them
	//
	//	Shown since 2026-11-26, the day they were put on the baseline, so that
	//	what the select offers can be read beside the baseline it comes from.
	//	Joined with a comma like assignedTo; a platform reads
	//	"platform-1=1_branch-1,2_branch-1", its launches after the "=". Empty
	//	on a library except the streams - see model.SummarizeBaselines.
	Platforms string `json:"platforms"`
	Safeties  string `json:"safeties"`
	Streams   string `json:"streams"`
}

// listColumn is a newline-separated field of a baseline as one grid cell.
func listColumn(field string) string {
	return strings.Join(model.ListOf(field), ", ")
}

// assignedProjectsOf is the projects that have work under a baseline, by name.
//
//	Joined with a comma rather than answered as a list: the grid in the viewer
//	reads one value per column and sorts and filters it as text.
//
//	Sorted, so that two baselines with the same projects read the same. The
//	link is appended in the order the artifacts were labelled, which is the
//	order of the level table and not an order a reader expects.
func assignedProjectsOf(b *model.EdgedbBaseline) string {

	names := make([]string, 0, len(b.AssignedTo))
	for _, project := range b.AssignedTo {
		names = append(names, project.Name)
	}
	sort.Strings(names)

	return strings.Join(names, ", ")
}

// ProjectState is one row of the projects tab.
//
//	A project is either an rproject or one of the subsystems it is split
//	into, and childOf says which: empty on an rproject, and the
//	rproject's name on a subsystem.
//
// swagger:model
type ProjectState struct {
	Name     string `json:"name"`
	Category string `json:"category"`

	//	the rproject this subsystem was cut from, empty on an
	//	rproject
	//
	//	Named after the link it is: Project declares parentOf beside childOf,
	//	an rproject names its subsystems, and this is that relation read
	//	from the other end - the end that is not written, because a link
	//	written from both ends is the same link said twice.
	//
	//	The other direction was a column too for one afternoon, "subsystems",
	//	beside this one as "partOf". Two columns of which exactly one is ever
	//	filled, saying one relation; filtering this column on an
	//	rproject's name answers the same question.
	ChildOf string `json:"childOf"`

	//	the stores this project keeps its work in
	StoredAt string `json:"storedAt"`

	//	how many baselines it hands out and how many artifacts carry them
	Baselines int `json:"baselines"`
	Artifacts int `json:"artifacts"`
}

// GetProjects is the projects of one organization: the rprojects and
// the subsystems they are split into.
//
//	One row each, with childOf naming the rproject a subsystem was cut
//	from. That became a link on 2026-10-12 and had been in the name before - a
//	subsystem was "o-1.rp-1.lp-1" under "o-1.rp-1" - so until then there was
//	nothing for a tab like this to show that the name did not already say.
//
// @implements SR_46@1.3.1, SR_52@3.1.1, SR_115@1.1.1
func GetProjects(filterTrace model.FilterTrace) ([]*ProjectState, error) {

	ofOrganization, err := model.Data.Artifacts(filterTrace.Organization)
	if err != nil {
		return nil, err
	}

	//	every project and not the organization's, because the map below is
	//	built out of a link - see the Source interface
	all, err := model.Data.Projects()
	if err != nil {
		return nil, err
	}

	//	how many artifacts each project has, counted rather than carried
	//
	//	The same reason GetBaselines counts: a project links every artifact
	//	under it through its baselines, and answering with those turns a
	//	handful of rows into megabytes.
	artifacts := map[string]int{}
	for _, a := range ofOrganization {
		artifacts[a.Project]++
	}

	//	and which rproject each subsystem belongs to, from the other end
	childOf := map[string]string{}
	for _, p := range all {
		for _, subsystem := range p.ParentOf {
			childOf[subsystem.Organization+"|"+subsystem.Name] = p.Name
		}
	}

	var projects []*ProjectState
	for _, p := range all {

		if p.Organization != filterTrace.Organization {
			continue
		}

		projects = append(projects, &ProjectState{
			Name: p.Name, Category: p.Category,
			ChildOf:   childOf[p.Organization+"|"+p.Name],
			StoredAt:  namesOfSystems(p.StoredAt),
			Baselines: len(p.ConsistOf),
			Artifacts: artifacts[p.Name],
		})
	}

	//	the rprojects first and each with its subsystems after it, which
	//	is the order the tree has and not the order the rows were made in
	sort.Slice(projects, func(i, j int) bool {
		left, right := projects[i], projects[j]

		under := func(p *ProjectState) string {
			if p.Category == "rproject" {
				return p.Name
			}
			return p.ChildOf
		}
		if under(left) != under(right) {
			return under(left) < under(right)
		}
		if left.Category != right.Category {
			return left.Category == "rproject"
		}
		return left.Name < right.Name
	})

	return projects, nil
}

// namesOfSystems is the names of these stores, joined and sorted.
func namesOfSystems(systems []*model.EdgedbSystem) string {

	names := make([]string, 0, len(systems))
	for _, s := range systems {
		names = append(names, s.Name)
	}
	sort.Strings(names)

	return strings.Join(names, ", ")
}

// @implements SR_43@1.3.1, SR_45@2.1.1, SR_116@1.1.1
func GetBaselines(filterTrace model.FilterTrace) ([]*BaselineState, error) {

	artifacts, err := model.Data.Artifacts(filterTrace.Organization)
	if err != nil {
		return nil, err
	}

	//	every baseline and not the organization's, because the map below is
	//	built out of a link - see the Source interface
	all, err := model.Data.Baselines()
	if err != nil {
		return nil, err
	}

	//	the hierarchy once, for both lookups below
	organizations, err := model.Data.Hierarchy()
	if err != nil {
		return nil, err
	}

	ofRProject := model.ProjectsOfRProject(organizations, filterTrace.RProject)

	//	how many artifacts each baseline labels
	//
	//	Counted rather than carried: EdgedbBaseline links every artifact under
	//	it through consistOf, and answering with those turned 35 rows into
	//	4.3 MB of json - the same way the stores did.
	//
	//	The project is part of the key, because a baseline name need not
	//	identify one. From 2026-10-11 to 2026-12-03 two rprojects of one
	//	organization both had a release called "R110" - the name was the
	//	organization and the release and nothing else - and counting on the name
	//	alone gave each of them the sum of the two: 40 artifacts on both where
	//	one has 14 and the other 26. The generated names carry the rproject
	//	again since, release-1.2.1, but a store is free to name its baselines
	//	alike.
	//
	//	An artifact is counted under its own project and under the
	//	rproject it belongs to, because the baseline row carries whichever of
	//	the two hands its category out: a release is the rproject's, a
	//	library the subsystem's. The key that no row asks for is never read.
	rprojectOf := model.RProjectOfProject(organizations)

	counted := map[string]int{}
	for _, a := range artifacts {
		counted[a.Project+"|"+a.Baseline]++
		if rproject := rprojectOf[a.Project]; rproject != "" && rproject != a.Project {
			counted[rproject+"|"+a.Baseline]++
		}
	}

	//	which release each library was delivered into, from the other end
	childOf := map[string]string{}
	for _, b := range all {
		for _, delivered := range b.ParentOf {
			childOf[delivered.Organization+"|"+delivered.Project+"|"+delivered.Name] = b.Name
		}
	}

	var baselines []*BaselineState
	for _, b := range all {

		if b.Organization != filterTrace.Organization {
			continue
		}
		if ofRProject != nil && !ofRProject[b.Project] {
			continue
		}
		//	the one lproject asked for, where one is: the libraries of the
		//	others go, and the releases of the rproject stay, the lines its
		//	libraries are read against. Empty or * is every lproject.
		if one := filterTrace.LProject; one != "" && one != "*" && b.Category != "release" && b.Project != one {
			continue
		}

		baselines = append(baselines, &BaselineState{
			Name: b.Name, Project: b.Project,
			Category: b.Category, AssignedTo: assignedProjectsOf(b),
			ChildOf: childOf[b.Organization+"|"+b.Project+"|"+b.Name],
			StartAt: b.StartAt, EndAt: b.EndAt,
			Artifacts: counted[b.Project+"|"+b.Name],
			Platforms: listColumn(b.Platforms), Safeties: listColumn(b.Safeties),
			Streams: listColumn(b.Streams),
		})
	}

	//	in the order they were delivered in
	//
	//	The route's order and not the storage's, since 2026-10-12. It used to
	//	answer in whatever order the rows came in, which for a tree built by
	//	the generator is creation order - every release of a project, then
	//	every library of its subsystems - and a branch has no such order at
	//	all: no column holds it and the database does not record it.
	//
	//	The span is what a baseline is, so the span is the order: a release
	//	covers a stretch of time and the libraries of its subsystems tile it.
	//	release-1.1.1, then the libraries inside it, then release-1.1.2 - the delivery read
	//	downwards. A release and its first library share a startAt, so the
	//	category breaks the tie and a release opens the stretch it covers.
	sort.SliceStable(baselines, func(i, j int) bool {
		left, right := baselines[i], baselines[j]
		if left.StartAt != right.StartAt {
			return left.StartAt < right.StartAt
		}
		if left.Category != right.Category {
			return left.Category == "release"
		}
		if left.Project != right.Project {
			return left.Project < right.Project
		}
		return left.Name < right.Name
	})

	return baselines, nil

}

// get artifacts
//
//	the selection cannot fail, an unknown filter simply selects nothing
//
//	@todo: on selected release and library .. here baseline = baseline-1 is used
//
// @implements SR_42@3.1.1
func GetArtifacts(filterTrace model.FilterTrace) ([]*model.EdgedbArtifact, error) {

	ofOrganization, err := model.Data.Artifacts(filterTrace.Organization)
	if err != nil {
		return nil, err
	}

	//	the artifacts themselves, not the ones hanging under a baseline
	//
	//	It walked the baselines and collected their ConsistOf, which meant an
	//	artifact could only be found if some baseline held it - and a module
	//	revision that no release and no library labelled belongs to none. That
	//	forced a baseline with an empty name into the model just to carry them.
	//
	//	The organization is the source's to select, the two projects are not:
	//	the other three readers of Artifacts want the whole organization, see
	//	the Source interface.
	//	every artifact of the two projects, and no release or library
	//
	//	It narrowed to the release and the library of the band from
	//	2026-10-14 to 2026-10-17, and kept an artifact with no baseline in
	//	every one of those views - a module revision no release and no library
	//	labelled showed up as if each delivery held it. Dropping it there would
	//	have hidden it everywhere, because there is no view it belongs to. So
	//	the tab lists the projects' artifacts once, the unlabelled among them
	//	with an empty baseline, and a reader who wants one delivery narrows
	//	the table by its baseline column. The user's call on 2026-10-17.
	//
	//	Each with its level under the name its project's head gives it - a
	//	process's, where the request names one and the source holds generated
	//	data - and none at all where that head has no column for the level:
	//	the process does not have it. A copy where the name of the level
	//	changes, never the source's own artifact, which the next request reads
	//	as another process. The artifact's own name stays as it is kept.
	heads := headsOf(filterTrace)
	headOf := map[string]model.Head{}
	var artifacts []*model.EdgedbArtifact
	//	every lproject of the rproject where the star asks for all of them
	var ofRProject map[string]bool
	if filterTrace.LProject == "*" {
		organizations, err := model.Data.Hierarchy()
		if err != nil {
			return nil, err
		}
		ofRProject = model.ProjectsOfRProject(organizations, filterTrace.RProject)
	}
	for _, a := range ofOrganization {
		if a.Project != filterTrace.RProject && a.Project != filterTrace.LProject && !ofRProject[a.Project] {
			continue
		}
		head, read := headOf[a.Project]
		if !read {
			columns, err := heads(filterTrace.Organization, a.Project)
			if err != nil {
				return nil, err
			}
			head = columns
			headOf[a.Project] = head
		}
		name, shown := levelAs(head, a.Level)
		if !shown {
			continue
		}
		if name != a.Level {
			named := *a
			named.Level = name
			a = &named
		}
		artifacts = append(artifacts, a)
	}

	//	in the order the trace table reads, since 2026-10-12
	//
	//	The route's order and not the storage's. The generator writes SYS.1,
	//	VAL.1 TC, SYS.2, SYS.5 TC - a level paired with the level that
	//	verifies it - and no column holds that pairing, so a branch cannot
	//	answer in it. The level's place in HeaderASPICE can be read off the
	//	row, and it is the order the trace table puts its columns in.
	//
	//	Found by asking one route live and generated and comparing: the same
	//	7,885 rows with the same multiset hash in a different order.
	//	in the order the trace table reads them, per project
	//
	//	Was a sort of its own here, the same comparison branch.go had with one
	//	step fewer - this route has filtered to one organization already. One
	//	function now, and the order comes from each project's own head rather
	//	than from the global vocabulary: see SortArtifacts.
	if err := model.SortArtifacts(artifacts, heads); err != nil {
		return nil, err
	}

	//	no organization in the rows, since 2026-12-09: the request names it,
	//	and every row said the same one again. A copy, as for the level above
	//	- the source's own artifact keeps it.
	for i, a := range artifacts {
		row := *a
		row.Organization = ""
		artifacts[i] = &row
	}

	return artifacts, nil
}
