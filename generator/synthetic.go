package generator

import "github.com/treporting/trace/storage"

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

// the form a date is written in
//
// The start, the days of a release and of a library and the libraries of the
// other lprojects are configuration.yaml's since 2026-12-04.
const constDatumsform = "2006-01-02"

// the platforms a SYS.1 names in its platform/launch field
const constPlatforms = 2

// The launches the SYS.1 of a release carry and the features a function gains
// in a later release are configuration.yaml's since 2026-12-04:
// the user's rules of 2026-10-17, which stood here as two tables.

// versionOf is the version the objects of a release are in, counted from 1.
//
//	A new version where the launches change and not with every release - the
//	user's rule of 2026-10-17: releases 1 and 2 are version-1, 3 and 4
//	version-2, 5 version-3. Counted off the launches, so the two cannot
//	drift apart. It was the release number until then, a version per release,
//	so no two releases ever held an object in the same version.
//
// @implements SR_24@1.2.1
func versionOf(release int) int {
	version := 1
	for r := 2; r <= release; r++ {
		if !slices.Equal(launchesOf(r), launchesOf(r-1)) {
			version++
		}
	}
	return version
}

// launchesOf is the launches of a release, counted from 1.
//
//	The launches of configuration.yaml, the last entry for every release past
//	the list.
//
// @implements SR_23@3.2.1
func launchesOf(release int) []int {
	launches := configured().Launches
	i := min(max(release, 1), len(launches)) - 1
	return launches[i]
}

// platformLaunchOf is the platform/launch field for these launches.
//
//	One line per platform, the platform left of the "=" and its launches right
//	of it - "platform-1=1_branch-1,2_branch-1". Both halves said "stream-1"
//	once, which is what a SWE test is named by, and the trace compares the
//	left half against filterTrace.Platform - two namespaces under one word, as
//	in the project: a SYS test is written against project-b, a SWE test against P5.
//
// @implements SR_23@3.2.1
func platformLaunchOf(launches []int) string {

	lines := make([]string, 0, constPlatforms)
	for p := 1; p <= constPlatforms; p++ {
		names := make([]string, 0, len(launches))
		for _, n := range launches {
			names = append(names, strconv.Itoa(n)+"_branch-"+strconv.Itoa(p))
		}
		lines = append(lines, "platform-"+strconv.Itoa(p)+"="+strings.Join(names, ","))
	}
	return strings.Join(lines, "\n")
}

// CreateSyntheticData generates the data of a preset into syntheticData.
//
//	An unknown preset is tiny, said on the console. See PresetSizes.
//
// @implements SR_1@2.1.1
func CreateSyntheticData(formatSyntheticData string, syntheticData *storage.SyntheticDataModel) {
	storage.GetLogger().Info(". CreateSyntheticData .. format = " + formatSyntheticData)
	sizes, known := PresetSizes(formatSyntheticData)
	if !known {
		storage.GetLogger().Warn("no preset is called " + formatSyntheticData + ", generating tiny")
	}
	CreateSyntheticDataWith(sizes, syntheticData)
}

// CreateSyntheticDataWith generates data of these sizes into syntheticData.
//
//	The sizes are handed down and read nowhere else, so two runs cannot leak
//	into one another. A test that scales one dimension takes a preset's sizes,
//	changes the one, and passes the set here.
func CreateSyntheticDataWith(sizes storage.SyntheticSizeSet, into *storage.SyntheticDataModel) {
	generate(sizes, into)
}

// generate fills into and answers what the generator looked things up by
// while it built - its running numbers among them, which a test of where an
// object landed asks for.
// @implements SR_2@1.2.1, SR_9@1.3.1, SR_11@1.1.1, SR_12@1.1.1, SR_14@1.1.1, SR_16@1.2.1, SR_23@3.2.1, SR_27@3.1.1, SR_31@4.1.1, SR_49@1.2.1
func generate(sizes storage.SyntheticSizeSet, into *storage.SyntheticDataModel) *generated {

	//	the tree it fills, with what the generator looks things up by beside
	//	it - see generated
	syntheticData := &generated{SyntheticDataModel: into}

	//	a copy of the slice, so the data does not share an array with the
	//	caller's set
	sizes.LibrariesPerRelease = append([]int(nil), sizes.LibrariesPerRelease...)
	syntheticData.Sizes = sizes

	var countRevision int

	//	the counter the running number once was, one over every object
	//
	//	The running number counts per level in a project since trace#105 -
	//	see levelBuilder.serialOf - and nothing reads this any longer; it is
	//	still handed to the builder, whose signature the tests use.
	var countObject int64

	for countOrganizations := 0; countOrganizations < sizes.Organizations; countOrganizations++ {
		countRevision++
		var organization storage.Organization
		organization.Name = organizationName(countOrganizations + 1)
		storage.GetLogger().Info("- organization = " + organization.Name)
		for countRProjects := 0; countRProjects < sizes.RProjects; countRProjects++ {
			countRevision++
			var rproject storage.RProject

			//	the head of what it generates
			rproject.Header = Header()

			rproject.Name = rprojectName(countOrganizations+1, countRProjects+1)
			storage.GetLogger().Info("-- rproject = " + rproject.Name)
			//	the subsystems of this rproject
			//
			//	Of the rproject, not of the release: a control unit is split off
			//	at SYS.3 and stays for the life of the project. Built before the
			//	releases, because every release adds a library to each of them.
			lprojects := sizes.LProjects
			if countRProjects == 0 {
				lprojects = 1
			}
			for countLProjects := 0; countLProjects < lprojects; countLProjects++ {
				var lproject storage.LProject
				numbers := lprojectNumbers(countOrganizations+1, countRProjects+1, countLProjects+1)
				lproject.Name = "lproject-" + numbers

				//	the libraries of this subsystem
				//
				//	Two shapes, so that the data holds both. The first subsystem
				//	of the first rproject delivers more often as the
				//	project goes on - two libraries in the first release and ten
				//	in the fifth; every other one delivers the same number in
				//	every release.
				//
				//	Both fit inside their release. A third shape ran at a cadence
				//	of its own and crossed the release boundaries, which made a
				//	library belong to two releases and belong properly to
				//	neither.
				if countRProjects == 0 && countLProjects == 0 {
					lproject.Libraries = librariesPerRelease(sizes, numbers)
				} else {
					lproject.Libraries = librariesEvenlyPerRelease(sizes.Releases, numbers, configured().OtherLProjectLibraries)
				}

				rproject.LProjects = append(rproject.LProjects, lproject)
			}

			//	every release and every library is a baseline of its own
			//
			//	Before anything is labelled with it: a library the subsystem
			//	made and no release took is still a state of that subsystem,
			//	and both release and library form
			//	baselines. Which release took a library is filled in below,
			//	where the delivery is decided.
			for r := 0; r < sizes.Releases; r++ {
				name := releaseName(countOrganizations+1, countRProjects+1, r+1)
				from, to := timeSpan(r, configured().ReleaseDays)
				addBaseline(syntheticData, organization.Name, rproject.Name,
					name, from, to, "release")
			}
			for i := range rproject.LProjects {
				for _, library := range rproject.LProjects[i].Libraries {
					b := addBaseline(syntheticData, organization.Name,
						rproject.LProjects[i].Name,
						library.Name, library.StartAt, library.EndAt, "library")

					deliverInto(syntheticData, organization.Name, rproject.Name,
						releaseOfDate(sizes.Releases, countOrganizations+1, countRProjects+1, library.StartAt), b)
				}
			}

			for countReleases := 0; countReleases < sizes.Releases; countReleases++ {
				countRevision++
				var release storage.Release
				release.Name = releaseName(countOrganizations+1, countRProjects+1, countReleases+1)
				release.StartAt, release.EndAt = timeSpan(countReleases, configured().ReleaseDays)
				storage.GetLogger().Info("--- release = " + release.Name)
				//	the library of each subsystem that was current at this
				//	release, which is what goes on the delivery list
				//
				//	The generator decides it, because it is the one that knows:
				//	it is writing the delivery list. Nothing downstream works it
				//	out from the dates - the artifacts say it row by row.
				libraries := make([][]storage.Library, len(rproject.LProjects))
				for i := range rproject.LProjects {
					libraries[i] = librariesOfRelease(rproject.LProjects[i], release)
				}

				//	the label counters are in levelBuilder now
				//
				//	There were eleven of them here, one per level and some two
				//	dimensional, because each nesting counted its own. The builder keeps
				//	one map by level name.

				//	the trace, from the level table
				//
				//	This was 535 lines, one loop nesting per level, with the level name
				//	written out eighteen times. It is levels.go now: a level is a row,
				//	and how many trees there are is one number.
				//	one builder per release, so a fractional PerItem carries across
				//	the trees of that release rather than starting over
				bauer := newLevelBuilder(syntheticData, &countObject)

				//	the shape of this revision
				//
				//	revisions of configuration.yaml say how many requirements a feature has at
				//	this point and how far testing has got. Before this every
				//	release was identical, which is the one thing a report about
				//	baselines cannot show.
				shape := RevisionAt(countReleases + 1)
				shape.RepeatRuns = sizes.RepeatRuns
				var failuresPerLibrary int

				//	everything of this release that a tree does not choose
				//
				//	Held outside the loops because the orphans need it too, and
				//	they are built once for the release rather than once per
				//	function and feature.
				grundlage := buildContext{
					organization: organization.Name,

					//	the rproject, until something below opens a
					//	subsystem and puts its name here instead
					//
					//	It was release.Name, so the 4530 SYS.1 and SYS.2
					//	requirements - every level that sits outside a
					//	subsystem - carried a release in the field that names
					//	a project. Nothing showed it while a release was
					//	called "o-1.rp-1.r-1": the reporter's filter asked
					//	HasPrefix(project, rproject+".") and a release name
					//	began with its rproject, and the test that
					//	wanted the rproject cut the name at ".r-". Two
					//	pieces of string handling were repairing one wrong
					//	field, each of them on its own, and the field read
					//	right either way.
					project: rproject.Name,
					//	the baseline is the release
					//
					//	A baseline is what a release and a library form, and every
					//	release here has one library, so they are one to one. It
					//	read "baseline-1", "baseline-2" and so on, which said the
					//	same thing under a name that pointed at nothing - the
					//	@todo on GetArtifacts had been asking for this.
					baseline:           release.Name,
					revision:           "revision-" + strconv.Itoa(countReleases+1),
					version:            "version-" + strconv.Itoa(versionOf(countReleases+1)),
					stream:             1,
					lproject:           1,
					lprojects:          lprojectNames(&rproject),
					libraries:          libraries,
					startAt:            release.StartAt,
					endAt:              release.EndAt,
					rproject:           rproject.Name,
					rprojectNumber:     countRProjects + 1,
					revisionNr:         countReleases + 1,
					launch:             platformLaunchOf(launchesOf(countReleases + 1)),
					releases:           sizes.Releases,
					sizes:              sizes,
					shape:              shape,
					failuresPerLibrary: &failuresPerLibrary,
				}

				for countFunctions := 0; countFunctions < sizes.Functions; countFunctions++ {
					for countFeatures := 0; countFeatures < featuresForFunction(sizes.Features, countFunctions+1); countFeatures++ {
						ctx := grundlage
						ctx.function = "function-" + strconv.Itoa(countFunctions+1)
						ctx.feature = "feature-" + strconv.Itoa(countFunctions+1) + "." + strconv.Itoa(countFeatures+1)
						bauer.BuildFromLevels(&release, ctx, shape.Roots)
					}
				}

				//	the requirements that hang from nothing, once for the release
				bauer.BuildOrphans(&release, grundlage)

				//	the features a function gains in a later release
				//
				//	After every other tree and the orphans, so the paths of
				//	those - a root is numbered across the trees of a release -
				//	stay what they were in the releases before.
				gained := map[int]int{}
				for _, later := range configured().LaterFeatures {
					if countReleases+1 < later.FromRelease || later.Function > sizes.Functions {
						continue
					}
					gained[later.Function]++
					ctx := grundlage
					ctx.function = "function-" + strconv.Itoa(later.Function)
					ctx.feature = "feature-" + strconv.Itoa(later.Function) + "." +
						strconv.Itoa(featuresForFunction(sizes.Features, later.Function)+gained[later.Function])
					ctx.launch = platformLaunchOf(later.Launches)
					bauer.BuildFromLevels(&release, ctx, shape.Roots)
				}

				//	and the second pass, which assigns rather than creates
				//
				//	Three in ten SYS.2 get more parents, from other functions.
				//	It has to be here and not inside the loops above: a tree is
				//	built per function and feature, one after the other, so the
				//	SYS.1 to assign to do not exist yet while the SYS.2 of the
				//	first function are being made.
				bauer.ShareSys2AcrossFunctions(&release)

				//	and the hazards, last: they ask for SYS.1 that exist, and
				//	their measures raise the safety of what they control,
				//	shared SYS.2 included - see BuildHazards
				bauer.BuildHazards(&release, grundlage)

				//	and the faults that sit on objects the trees hold: a
				//	spelling that differs and a key given twice - see
				//	BuildFaults
				bauer.BuildFaults(&release)

				//	and the code, the functions of every unit's file, once
				//	every SWE.3 of the unit stands and the hazards have
				//	raised its safety - see BuildSourceCode
				bauer.BuildSourceCode(&release, grundlage)

				//	and the clauses of the norms, which name requirements of
				//	every level - see BuildNormatives
				bauer.BuildNormatives(&release, grundlage)

				//	what this release ends with, for the next one to continue
				bauer.RememberHeld(rproject.Name)

				rproject.Releases = append(rproject.Releases, release)
			}
			organization.RProjects = append(organization.RProjects, rproject)
		}
		syntheticData.Organizations = append(syntheticData.Organizations, organization)
	}

	//	which kind each project is, and what a subsystem was cut from
	//
	//	Read off the tree, which is the one place that knows. The projects
	//	themselves are made further down, as a side effect of labelling an
	//	artifact, and there the only thing in hand is a name - which says
	//	nothing since the names became flat on 2026-10-11.
	//
	//	A reader of the database needs exactly this: Organization, RProject
	//	and the LProjects under it is the shape every Get in the reporter
	//	works on, and nothing else in the schema carries it. See default.gel,
	//	type Project.
	for o := range syntheticData.Organizations {
		organization := &syntheticData.Organizations[o]

		for r := range organization.RProjects {
			rproject := &organization.RProjects[r]

			rprojectObject := projectObject(syntheticData, organization.Name, rproject.Name)
			if rprojectObject == nil {
				continue
			}
			rprojectObject.Category = "rproject"

			for l := range rproject.LProjects {
				subsystem := projectObject(syntheticData, organization.Name,
					rproject.LProjects[l].Name)
				if subsystem == nil {
					continue
				}
				subsystem.Category = "lproject"

				//	only parentOf, as on Component: the rproject names
				//	its subsystems and not the other way round
				rprojectObject.ParentOf = append(rprojectObject.ParentOf, subsystem)
			}
		}
	}

	//	the components and the units they are cut into
	//
	//	Read off the tree that was just built, not counted out again. Counting
	//	again is what put every component under a project that does not exist:
	//	the name was made of the release - "o-1.rp-1.r-1.lp-1" where an
	//	lproject is "o-1.rp-1.lp-1", in the names of the time - and the loop
	//	read maxCountLProjects after the loop
	//	that sets it per rproject had left the last value behind, so the
	//	first project, which has one subsystem, got components for three.
	//
	//	Nothing said so, because nothing looks a component up by its project.
	for o := range syntheticData.Organizations {
		organization := &syntheticData.Organizations[o]

		for r := range organization.RProjects {
			rproject := &organization.RProjects[r]

			for l := range rproject.LProjects {
				lproject := &rproject.LProjects[l]

				subsystem := l + 1
				shape := shapeOfSubsystem(sizes, subsystem)

				for _, release := range rproject.Releases {
					for n := 1; n <= shape.Components; n++ {

						component := storage.EdgedbComponent{
							Organization: organization.Name,
							Project:      lproject.Name,
							Release:      release.Name,
							Name:         componentNameFor(r+1, subsystem, n),
							Level:        LevelByName()["SWE.3"].Key(),

							//	what the object is in the design tree
							//
							//	The architecture cuts the subsystem into components
							//	and each of those into units, so the level below
							//	says "unit" here.
							Category: "component",

							//	no stream on a component
							//
							//	A stream separates platforms, and the design of a
							//	unit is not cut along that line - the same reason
							//	the SWE.3 and SWE.4 levels leave it empty, see
							//	PerUnit in the level table.
							MStatus: "in use",
						}
						syntheticData.Components = append(syntheticData.Components, &component)

						//	the units the component is cut into
						//
						//	They sit in the same list, told apart by category: a unit
						//	is the level below a component, and the design - SWE.3 -
						//	is written per unit. Its name carries the component, so
						//	it is unique across them, and Text is the pair.
						//	the component was appended just above, so this is it
						held := syntheticData.Components[len(syntheticData.Components)-1]

						for u := 1; u <= unitsOfComponent(sizes, subsystem, component.Name); u++ {
							unit := component
							unit.Name = unitName(sizes, subsystem, component.Name, u)
							unit.Category = "unit"
							unit.Text = component.Name + "/" + unit.Name

							//	a unit holds nothing of its own
							//
							//	The copy above is of the component as it stands, and
							//	the component is being filled with units as we go, so
							//	each unit would inherit the ones made before it.
							unit.ParentOf = nil

							syntheticData.Components = append(syntheticData.Components, &unit)

							//	the design tree, written from the component down
							//
							//	Only this direction. The link written from both ends
							//	is the same link said twice, and the json of the pair
							//	would not terminate - the same reason Requirement
							//	fills parentOf and leaves childOf to the reader.
							held.ParentOf = append(held.ParentOf,
								syntheticData.Components[len(syntheticData.Components)-1])
						}
					}
				}
			}
		}
	}

	//	and which requirements are roots, over the finished tree
	//
	//	A root is a requirement nothing else has in its parentOf. Set here and
	//	not while the tree is built, because a requirement becomes somebody's
	//	child after it was created - the generator appends downwards.
	//
	//	It is set on the tree in memory so that a reporter on a branch and one
	//	on generated data agree on the field. A branch reads it back; this is
	//	where it comes from.
	markRoots(syntheticData)

	//	and each test procedure to the cases it carries out, with their
	//	results - see implementCases
	implementCases(syntheticData)

	//	and the three a testresult carries from its testcase
	//
	//	After the propagation pass, not during the build: a testcase gains
	//	features and functions from every requirement that reaches it, and a
	//	copy taken while the tree was being built took the value from before
	//	that.
	propagateToTestresults(syntheticData)

	//	and the tree as a read gives it back: each case with the results of
	//	its procedures. The data in memory is what a reporter on mem reads, so
	//	it is the read's shape; the writers leave these links out again, see
	//	ThroughProcedure.
	storage.ThroughProcedures(syntheticData.Requirements, testsOf(syntheticData))

	//	and what the filter can offer for each baseline, over the finished
	//	data - see SummarizeBaselines
	storage.SummarizeBaselines(syntheticData.SyntheticDataModel)

	return syntheticData
}

// Register the project, storage, baseline and artifact an object belongs to.
//
// It searched the four slices linearly on every call, and the artifact search
// compares seven fields of which one is the object key - so it never found
// anything and always walked the whole list. That is quadratic in the number
// of objects: medium took 5 m 21 s for 49750 requirements. The four maps make
// it a lookup, and they are built once from whatever the slices already hold,
// so a second call to CreateSyntheticData still appends rather than doubling.
// buildIndexes builds the lookup maps, once.
//
//	Once and not per call: it walks everything already stored, and this runs
//	before every artifact.
func buildIndexes(syntheticData *generated) {
	if syntheticData.projectIndex != nil {
		return
	}

	syntheticData.projectIndex = make(map[string]*storage.EdgedbProject, len(syntheticData.Projects))
	syntheticData.systemIndex = make(map[string]*storage.EdgedbSystem, len(syntheticData.Systems))
	syntheticData.baselineIndex = make(map[string]*storage.EdgedbBaseline, len(syntheticData.Baselines))
	syntheticData.artifactIndex = make(map[string]*storage.EdgedbArtifact, len(syntheticData.Artifacts))
	syntheticData.storedAt = map[string]bool{}
	syntheticData.baselineOf = map[string]bool{}

	for _, x := range syntheticData.Projects {
		syntheticData.projectIndex[x.Organization+"|"+x.Name] = x
	}
	for _, x := range syntheticData.Systems {
		syntheticData.systemIndex[x.Organization+"|"+x.Name] = x
	}
	for _, x := range syntheticData.Baselines {
		syntheticData.baselineIndex[x.Organization+"|"+x.Project+"|"+x.Name] = x
	}
	for _, x := range syntheticData.Artifacts {
		syntheticData.artifactIndex[x.Organization+"|"+x.Project+"|"+x.Baseline+"|"+
			x.Baseline+"|"+x.System+"|"+x.ModuleID+"|"+x.Revision+"|"+x.Name] = x
	}

}

// addBaseline is a baseline of its own, whether or not anything was labelled
// with it yet.
//
//	Every release is one and every library is one - both form
//	baselines. They used to come into being only where an
//	artifact was put under them, so a library the subsystem made and no
//	release took never appeared at all: 30 libraries, 5 baselines.
//
//	The release field says which release took it. Empty where none did.
//
// @implements SR_51@1.2.1
func addBaseline(syntheticData *generated,
	organizationID, projectID, name, startAt, endAt, category string) *storage.EdgedbBaseline {

	buildIndexes(syntheticData)

	key := organizationID + "|" + projectID + "|" + name
	if b, found := syntheticData.baselineIndex[key]; found {
		return b
	}

	b := &storage.EdgedbBaseline{Organization: organizationID, Project: projectID, Name: name,
		StartAt: startAt, EndAt: endAt, Category: category}
	syntheticData.Baselines = append(syntheticData.Baselines, b)
	syntheticData.baselineIndex[key] = b
	return b
}

// deliverInto hangs a library baseline under the release baseline it went into.
//
//	The release baselines of an rproject are made before its libraries
//	are labelled, so the one to hang from is already there. Silent where it is
//	not: a library whose span falls outside every release went into none, which
//	releaseOfDate answers with an empty name.
//
//	parentOf only, as on Component and Project: the release names its
//	libraries, and the reverse is the same link said twice.
//
// @implements SR_49@1.2.1
func deliverInto(syntheticData *generated,
	organizationID, rprojectID, releaseName string, library *storage.EdgedbBaseline) {

	if releaseName == "" || library == nil {
		return
	}

	buildIndexes(syntheticData)

	release, found := syntheticData.baselineIndex[organizationID+"|"+rprojectID+"|"+releaseName]
	if !found {
		return
	}
	release.ParentOf = append(release.ParentOf, library)
}

// projectObject is the Project row of this name, or nil where there is none.
//
//	nil rather than one made on the spot: an rproject with no artifact
//	under it was never written, and inventing one here would put a project in
//	the data that nothing else knows.
//	Test_EveryProjectSaysItsKindAndItsSubsystems counts instead.
func projectObject(syntheticData *generated, organization, project string) *storage.EdgedbProject {

	buildIndexes(syntheticData)

	return syntheticData.projectIndex[organization+"|"+project]
}

// libraryID is gone from this list since 2026-10-12
//
//	It was handed to addBaseline, which put it in Baseline.Library - a property
//	that held the baseline's own name on every library baseline and nothing on
//	every release one, so name and category already said it. The delivery is a
//	link now and the property went with it. ci/check.sh dead named the leftover
//	parameter the same hour, "libraryID is unused (unparam)", which is the
//	report that went unread about Name for 25 days.
//
// @implements SR_18@3.2.1, SR_51@1.2.1
func addProjectSystemBaselineArtifactFromObjects(syntheticData *generated, organizationID, projectID, baselineProjectID, baselineID, startAt, endAt, category, releaseID, systemID, moduleID, revisionID, Name, modulePath, platform, stream, level, artifactCategory, prefix string) {

	buildIndexes(syntheticData)

	//	project
	keyProject := organizationID + "|" + projectID
	p, foundProject := syntheticData.projectIndex[keyProject]
	if !foundProject {
		p = &storage.EdgedbProject{Organization: organizationID, Name: projectID}
		syntheticData.Projects = append(syntheticData.Projects, p)
		syntheticData.projectIndex[keyProject] = p
	}

	//	storage
	keyStorage := organizationID + "|" + systemID
	s, foundStorage := syntheticData.systemIndex[keyStorage]
	if !foundStorage {
		//	what this store holds, off the level table
		//
		//	The store was a name and nothing else, so a table of them had
		//	nothing to show. Category and Text are not written down here: the
		//	level table decides which store a level lives in, and this reads
		//	that back.
		s = &storage.EdgedbSystem{Organization: organizationID, Name: systemID}
		for _, store := range Stores() {
			if store.Name == systemID {
				s.Category, s.Text = store.Category, store.Text
				break
			}
		}
		syntheticData.Systems = append(syntheticData.Systems, s)
		syntheticData.systemIndex[keyStorage] = s
	}

	//	baseline
	//
	//	Only where there is one. An artifact whose module revision no release
	//	and no library labelled belongs to no baseline, and a baseline with an
	//	empty name only ever existed because GetArtifacts found the artifacts
	//	through their baseline. It reads the artifacts directly now.
	var b *storage.EdgedbBaseline
	if baselineID != "" {
		//	the baseline belongs to the project that hands it out, which is not
		//	always the project of the artifact - see register
		b = addBaseline(syntheticData, organizationID, baselineProjectID, baselineID,
			startAt, endAt, category)

		//	the release a baseline belongs to is set where it is made, from the
		//	span its date falls in - nothing to fill in here
	}

	//	artifact
	//	the release is in the key, though the artifact no longer carries it: an
	//	artifact with no baseline would otherwise be found again under a later
	//	release and keep the first one's place
	//	the key is the level and not the name
	//
	//	What tells two artifacts of the same module and revision apart is the
	//	level that made them, so that is what goes in the key. The name says
	//	the same thing in the words a reader uses and would do as well, but a
	//	key is better off holding the value nothing is free to reword.
	keyArtifact := organizationID + "|" + projectID + "|" + baselineID + "|" +
		releaseID + "|" + systemID + "|" + moduleID + "|" + revisionID + "|" + level
	a, foundArtifact := syntheticData.artifactIndex[keyArtifact]
	if !foundArtifact {

		//	Name is the level table's Artifact - "Requirements SYS.1",
		//	"Testresults SYS.4 HiL" - which is what a document of that level is
		//	called.
		//
		//	It was dropped on 2026-09-17, when the same string the name had
		//	held was split into category and level and the field was left to
		//	the customer. Nothing said so except two comments: the column
		//	stayed in the artifacts table 200px wide and empty, the parameter
		//	stayed in this signature, and ci/check.sh dead reported it as
		//	"Name is unused" from 2026-10-10 on, among 229 findings. The user
		//	found the empty column in the gui on 2026-10-11.
		a = &storage.EdgedbArtifact{
			Organization: organizationID, Project: projectID, Baseline: baselineID,
			System: systemID, ModuleID: moduleID, Revision: revisionID, Name: Name,
			ModulePath: modulePath, Platform: platform, Stream: stream, Level: level, Category: artifactCategory,
			ModulePrefix: prefix,
		}
		syntheticData.Artifacts = append(syntheticData.Artifacts, a)
		syntheticData.artifactIndex[keyArtifact] = a
	}

	//	the links, each made once
	//
	//	storedAt carries the project-to-storage pair, which the old code looked
	//	for by walking s.AssignedTo - the one search that could not be replaced
	//	by a key of the four above.
	keyStoredAt := keyStorage + "|" + projectID
	if !syntheticData.storedAt[keyStoredAt] {
		syntheticData.storedAt[keyStoredAt] = true
		p.StoredAt = append(p.StoredAt, s)
		s.AssignedTo = append(s.AssignedTo, p)
	}
	//	the project and its baseline, each pair once
	if b != nil {
		keyPair := organizationID + "|" + projectID + "|" + baselineID
		if !syntheticData.baselineOf[keyPair] {
			syntheticData.baselineOf[keyPair] = true
			p.ConsistOf = append(p.ConsistOf, b)
			b.AssignedTo = append(b.AssignedTo, p)
		}
	}
	if !foundArtifact {
		s.ConsistOf = append(s.ConsistOf, a)
		if b != nil {
			b.ConsistOf = append(b.ConsistOf, a)
		}
	}
}

// timeSpan is the n-th span of the given length, from the project's start.
//
//	The releases and the libraries run over the same stretch at their own
//	cadences - three months against two weeks - so the two sequences of dates
//	cross rather than line up, which is what makes "which library belongs to
//	which release" a question at all.
//
// @implements SR_2@1.2.1, SR_10@1.1.1
func timeSpan(n, days int) (start, end string) {
	if days < 1 {
		days = 1
	}
	begins := configured().StartDate.AddDate(0, 0, n*days)
	ends := begins.AddDate(0, 0, days-1)
	return begins.Format(constDatumsform), ends.Format(constDatumsform)
}

// librariesPerRelease is the libraries of a subsystem that delivers per
// release, dividing each release's span by the count that release asks for.
// @implements SR_12@1.1.1
func librariesPerRelease(sizes storage.SyntheticSizeSet, lproject string) []storage.Library {

	return librariesInEachRelease(sizes.Releases, lproject, func(r int) int {
		if len(sizes.LibrariesPerRelease) == 0 {
			return 1
		}
		if r < len(sizes.LibrariesPerRelease) {
			return sizes.LibrariesPerRelease[r]
		}
		return sizes.LibrariesPerRelease[len(sizes.LibrariesPerRelease)-1]
	})
}

// librariesEvenlyPerRelease is the libraries of a subsystem that delivers the
// same number in every release.
//
//	Six of them: at two weeks each that is 84 days of a 90-day release, so they
//	fit inside it and the last one still ends before the release does. A
//	subsystem whose libraries run past the end of a release would be delivering
//	into the next one, which is a different thing from what this models.
func librariesEvenlyPerRelease(releases int, lproject string, count int) []storage.Library {

	return librariesInEachRelease(releases, lproject, func(int) int { return count })
}

// librariesInEachRelease cuts each release into as many libraries as countFor
// asks for.
//
//	lproject is the numbers of the subsystem, 1.1.1 for lproject-1.1.1, which
//	the library is named after.
//
// @implements SR_10@1.1.1
func librariesInEachRelease(releases int, lproject string, countFor func(release int) int) []storage.Library {
	var libraries []storage.Library

	for r := 0; r < releases; r++ {
		count := countFor(r)
		if count < 1 {
			count = 1
		}

		//	a library keeps its own length, and is cut short only where it
		//	has to be
		//
		//	Two weeks, like every other subsystem. Falling short of the end of
		//	the release is fine - the subsystem was simply done early. Running
		//	past it is not, so where the count no longer fits they share the
		//	release out between them: eight of them in ninety days is eleven
		//	days each, not two weeks and over the edge.
		//
		//	A short library is nothing artificial. Bugfixing takes two days and
		//	the result is a library like any other.
		c := configured()
		days := c.LibraryDays
		if count*c.LibraryDays > c.ReleaseDays {
			days = c.ReleaseDays / count
		}
		if days < 1 {
			days = 1
		}

		for i := 0; i < count; i++ {
			var library storage.Library

			start := c.StartDate.AddDate(0, 0, r*c.ReleaseDays+i*days)
			ende := start.AddDate(0, 0, days-1)
			library.StartAt = start.Format(constDatumsform)
			library.EndAt = ende.Format(constDatumsform)
			library.Name = libraryName(lproject, len(libraries)+1)

			libraries = append(libraries, library)
		}
	}
	return libraries
}

// The names of the hierarchy - table names of the generator's software
// requirements.
//
//	A name carries the numbers of its parents and its own, so it is unique
//	where the storage asks for it: rprojects and lprojects are projects of one
//	organization, releases and libraries baselines of one project.

// organizationName is organization-n.
// @implements SR_15@1.2.1
func organizationName(organization int) string {
	return "organization-" + strconv.Itoa(organization)
}

// rprojectName is rproject-n.m, m counted within the organization.
// @implements SR_15@1.2.1
func rprojectName(organization, rproject int) string {
	return "rproject-" + strconv.Itoa(organization) + "." + strconv.Itoa(rproject)
}

// lprojectNumbers is n.m.o, which lproject-n.m.o and its libraries are
// named after.
// @implements SR_15@1.2.1
func lprojectNumbers(organization, rproject, lproject int) string {
	return strconv.Itoa(organization) + "." + strconv.Itoa(rproject) + "." + strconv.Itoa(lproject)
}

// releaseName is release-n.m.r, r counted within the rproject.
// @implements SR_15@1.2.1
func releaseName(organization, rproject, release int) string {
	return "release-" + strconv.Itoa(organization) + "." + strconv.Itoa(rproject) + "." + strconv.Itoa(release)
}

// libraryName is library-n.m.o.l, l counted over all releases of the
// lproject, so it also says the order the libraries were delivered in.
// @implements SR_15@1.2.1
func libraryName(lproject string, library int) string {
	return "library-" + lproject + "." + strconv.Itoa(library)
}

// releaseOfDate is the release whose span a date falls in.
//
//	The libraries tile the release they belong to: a release and its first
//	library start together, one library ends and the next begins, and when the
//	last of them is over the next release starts. So a library belongs to the
//	release its start falls in, and all of them belong to one - not only the
//	one that was current when the release closed.
//
//	Empty where the date falls outside every release, which a subsystem on its
//	own cadence can reach at the end of the project.
func releaseOfDate(releases, organization, rproject int, datum string) string {
	tag, err := time.Parse(constDatumsform, datum)
	if err != nil {
		return ""
	}

	//	worked out rather than looked up: the releases of this rproject are
	//	built after its subsystems, so there is nothing to look in yet
	days := int(tag.Sub(configured().StartDate).Hours() / 24)
	if days < 0 {
		return ""
	}
	n := days / configured().ReleaseDays
	if n >= releases {
		return ""
	}
	return releaseName(organization, rproject, n+1)
}

// librariesOfRelease is the libraries of a subsystem that belong to a release.
//
//	In order, so the last of them is the one that was current when the release
//	closed. They tile the release or fall short of its end, and the whole list
//	is what a level redone in every library is labelled with.
func librariesOfRelease(lproject storage.LProject, release storage.Release) []storage.Library {
	var found []storage.Library
	for i := range lproject.Libraries {
		if lproject.Libraries[i].StartAt >= release.StartAt &&
			lproject.Libraries[i].StartAt <= release.EndAt {
			found = append(found, lproject.Libraries[i])
		}
	}
	return found
}

// lprojectNames is the names of an rproject's lprojects, in order.
//
//	Of the rproject and not of the release: a subsystem belongs to the
//	rproject and outlives its releases.
func lprojectNames(rproject *storage.RProject) []string {
	names := make([]string, 0, len(rproject.LProjects))
	for i := range rproject.LProjects {
		names = append(names, rproject.LProjects[i].Name)
	}
	return names
}

// markRoots sets IsRoot on every requirement nothing else is the parent of.
//
//	The definition hierarchyOf reads and Branch.Tree keeps a map for: a
//	requirement no other requirement names in its parentOf. Written as a
//	property because the question cannot be indexed as a link - see
//	default.gel - and derived from the tree rather than from source_ids, which
//	the generator writes empty.
//
// @implements SR_55@1.2.1
func markRoots(syntheticData *generated) {

	child := map[*storage.EdgedbRequirement]bool{}
	for _, requirement := range syntheticData.Requirements {
		for _, under := range requirement.ParentOf {
			child[under] = true
		}
	}
	for _, requirement := range syntheticData.Requirements {
		requirement.IsRoot = !child[requirement]
	}
}

// propagateToTestresults copies feature, function, priority and safety from a
// testcase onto the results of it.
//
//	A testresult is a run of a testcase and has none of the three of its own.
//	GetStates read them off the testcase until 2026-10-13 - tc.Feature beside
//	tr.Level - which meant a TR level could only be answered by reading the
//	testcases as well. With them on the result, a TR level is answered from the
//	testresults alone, and six of the nineteen levels are TR levels.
//
//	Called at the end of CreateSyntheticData, after the pass that gives a
//	testcase the features and functions of every requirement that reaches it.
//	Copying at creation time took the value from before that pass: 22,251 of
//	80,927 results carried a feature their testcase did not, which
//	Test_TestresultsCarryTheTestcasesFields found, now
//	Test_TestresultsCarryTheirTestproceduresFields - on its third form, because
//	the first two asked a testresult about .resultFor, and that link is only
//	written with -back-reference.
//
// @implements SR_25@2.2.1, SR_26@2.2.1
func propagateToTestresults(syntheticData *generated) {

	seen := map[*storage.EdgedbTest]bool{}
	for _, requirement := range syntheticData.Requirements {
		for _, testcase := range requirement.TestedBy {
			if testcase == nil || seen[testcase] {
				continue
			}
			seen[testcase] = true
			for _, testresult := range testcase.ResultOf {
				if testresult == nil {
					continue
				}
				testresult.MFeature = testcase.MFeature
				testresult.MFunction = testcase.MFunction
				//	no Priority: a result has none of its own, so the
				//	original stays empty and mpriority is the testcase's
				testresult.MPriority = testcase.MPriority
				testresult.MSafety = testcase.MSafety
			}
		}
	}
}
