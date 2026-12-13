package storage

import (
	"fmt"
	"sort"

	"github.com/geldata/gel-go/geltypes"
)

//
// Reading the whole body of data back out of a branch.
//
//	The counterpart of what the generator writes. It answers a
//	SyntheticDataModel - the same structure the generator fills and the same
//	one SyntheticDataModel.Read builds out of json - so everything downstream
//	works unchanged: the reporter's Get functions walk that tree and know
//	nothing about where it came from.
//
//	One read of everything and not a query per request. The schema carries no
//	index, so every filter is a full pass, and the reporter is written against
//	a tree in memory from end to end - cloneTree, walkFromRoots, the roots of
//	a release. A query per route is the shape for real volumes and a different
//	piece of work.
//
//	The shapes come from inserts_generated.go, so a property added to
//	default.gel is read without anyone editing this file - and a property that
//	is not declared cannot be asked for. That is what makes a hand-written
//	tree query go stale: it asks for properties the schema no longer has.
//

// the reads, one per type
//
//	The links are named beside the shape, because each one is a shape of its
//	own and how deep to follow it is this file's decision and not the
//	generator's.
//
//	A requirement is read with its parentOf as bare ids and its testcases in
//	full. The tree is then stitched in Go: a nested shape would need a fixed
//	depth written out, and the depth is a property of the level table, not of a query.
var (
	//	id, because the project tree is read as a pair of ids and the map that
	//	stitches it is keyed on them. Without it every project carries the zero
	//	uuid, the map holds one entry, and the subsystems hang on nothing -
	//	which is how Test_RoundTrip reported "the hierarchy differs" with the
	//	link sitting in the database.
	readProjects   = "select Project { id, " + shapeProject + " }"
	readSystems    = "select System { id, " + shapeSystem + " }"
	readBaselines  = "select Baseline { id, " + shapeBaseline + " }"
	readComponents = "select Component { id, " + shapeComponent + " }"
	readArtifacts  = "select Artifact { " + shapeArtifact + " }"

	readRequirements = "select Requirement { id, " + shapeRequirement + " } order by .object_id"
	readTestcases    = "select Test { id, " + shapeTestcase + " } order by .object_id"
	readTestresults  = "select Testresult { id, " + shapeTestresult + " } order by .object_id"

	//	the links, each as a pair of ids
	//
	//	Separately and not as a nested shape, for two reasons. The client reads
	//	into values and not into pointers - "expected
	//	edgedb.EdgedbRequirement.parentOf to be a Struct got ptr" - and the
	//	model's link fields are slices of pointers, because the reporter shares
	//	one requirement between the trees that reach it. And a nested shape
	//	needs its depth written out, while how deep the trace goes is a property of the
	//	level table.
	readParentOf = "select Requirement { id, targets := .parentOf { id } }"
	readTestedBy = "select Requirement { id, targets := .testedBy { id } }"
	readResultOf = "select Test { id, targets := .resultOf { id } }"
	//	a procedure to the cases it carries out, see ThroughProcedures
	readImplements = "select Testprocedure { id, targets := .implements { id } }"

	//	the project tree, which is how a subsystem says what it belongs to
	readSubsystems = "select Project { id, targets := .parentOf { id } }"

	//	the delivery, which is how a release says which libraries went into it
	readDelivered = "select Baseline { id, targets := .parentOf { id } }"

	//	and which projects have work under a baseline
	readAssignedTo = "select Baseline { id, targets := .assignedTo { id } }"

	//	the stores a project keeps its work in, and the baselines it hands out
	//
	//	Both are read because the projects tab answers them: without them its
	//	storedAt column came back empty and its baselines count 0, while every
	//	other field of the row matched the generated tree. Found by asking one
	//	route with source=file and source=edgedb and comparing the two answers
	//	field by field, which is what a second source is good for.
	//	the design tree, which is how a unit says which component it is part of
	readUnits = "select Component { id, targets := .parentOf { id } }"

	readStoredAt  = "select Project { id, targets := .storedAt { id } }"
	readConsistOf = "select Project { id, targets := .consistOf { id } }"
)

// one end of a link, read as an id
type linkedID struct {
	ID geltypes.UUID `gel:"id"`
}

// the links of one object, as ids
type linksOf struct {
	ID      geltypes.UUID `gel:"id"`
	Targets []linkedID    `gel:"targets"`
}

// ReadSyntheticData reads one branch into the structure the generator fills.
//
//	Everything in it, because that is what the reporter works on: it holds the
//	whole release in memory and narrows while it walks.
func (s *Storage) ReadSyntheticData() (data SyntheticDataModel, err error) {

	if s.client == nil {
		return data, fmt.Errorf("no connection; call InitDatabases first")
	}

	//	the objects
	//
	//	Into values and then pointed at, because the client reads values and
	//	the model holds pointers: a requirement is shared between every tree
	//	that reaches it, so the tree is pointers into one flat list.
	var projects []EdgedbProject
	var systems []EdgedbSystem
	var baselines []EdgedbBaseline
	var components []EdgedbComponent
	var artifacts []EdgedbArtifact
	var requirements []EdgedbRequirement
	var testcases []EdgedbTest
	var testresults []EdgedbTestresult

	for _, read := range []struct {
		what  string
		query string
		into  interface{}
	}{
		{"projects", readProjects, &projects},
		{"systems", readSystems, &systems},
		{"baselines", readBaselines, &baselines},
		{"components", readComponents, &components},
		{"artifacts", readArtifacts, &artifacts},
		{"requirements", readRequirements, &requirements},
		{"testcases", readTestcases, &testcases},
		{"testresults", readTestresults, &testresults},
	} {
		if err = s.client.Query(s.ctx, read.query, read.into); err != nil {
			return data, fmt.Errorf("reading the %s: %w", read.what, err)
		}
	}

	for i := range projects {
		data.Projects = append(data.Projects, &projects[i])
	}
	for i := range systems {
		data.Systems = append(data.Systems, &systems[i])
	}
	for i := range baselines {
		data.Baselines = append(data.Baselines, &baselines[i])
	}
	for i := range components {
		data.Components = append(data.Components, &components[i])
	}
	for i := range artifacts {
		data.Artifacts = append(data.Artifacts, &artifacts[i])
	}
	for i := range requirements {
		data.Requirements = append(data.Requirements, &requirements[i])
	}
	for i := range testcases {
		data.Testcases = append(data.Testcases, &testcases[i])
	}
	for i := range testresults {
		data.Testresults = append(data.Testresults, &testresults[i])
	}

	//	and the links
	if err = s.hangLinks(&data, testresults); err != nil {
		return data, err
	}

	data.Organizations = hierarchyOf(&data)

	if s.verbose {
		GetLogger().Info(fmt.Sprintf(". ReadSyntheticData .. %d requirements, %d baselines, %d artifacts, "+
			"%d components, %d systems, %d projects, %d organizations",
			len(data.Requirements), len(data.Baselines), len(data.Artifacts),
			len(data.Components), len(data.Systems), len(data.Projects),
			len(data.Organizations)))
	}

	return data, nil
}

// hangLinks reads the three link tables and hangs the objects on one another.
//
//	parentOf gives the requirement tree, testedBy the testcases of a
//	requirement, resultOf the runs of a testcase. The reverse of each -
//	childOf, testFor, resultFor - is written too and is not read: it is the
//	same relation said twice, and following both would not terminate.
//
//	A target whose id is in no row is dropped rather than hung as an empty
//	object. An empty requirement walks like a real one and carries no level,
//	so it would pass every filter and stand in every table. It cannot happen
//	while the reads are of a whole branch, and it stops being true the day one
//	of them is narrowed.
func (s *Storage) hangLinks(data *SyntheticDataModel, testresults []EdgedbTestresult) (err error) {

	requirementByID := make(map[geltypes.UUID]*EdgedbRequirement, len(data.Requirements))
	for _, requirement := range data.Requirements {
		requirementByID[requirement.ID] = requirement
	}
	testcaseByID := make(map[geltypes.UUID]*EdgedbTest, len(data.Testcases))
	for _, testcase := range data.Testcases {
		testcaseByID[testcase.ID] = testcase
	}
	testresultByID := make(map[geltypes.UUID]*EdgedbTestresult, len(testresults))
	for i := range testresults {
		testresultByID[testresults[i].ID] = &testresults[i]
	}

	projectByID := make(map[geltypes.UUID]*EdgedbProject, len(data.Projects))
	for _, project := range data.Projects {
		projectByID[project.ID] = project
	}

	baselineByID := make(map[geltypes.UUID]*EdgedbBaseline, len(data.Baselines))
	for _, baseline := range data.Baselines {
		baselineByID[baseline.ID] = baseline
	}

	systemByID := make(map[geltypes.UUID]*EdgedbSystem, len(data.Systems))
	for _, system := range data.Systems {
		systemByID[system.ID] = system
	}

	componentByID := make(map[geltypes.UUID]*EdgedbComponent, len(data.Components))
	for _, component := range data.Components {
		componentByID[component.ID] = component
	}

	var parentOf, testedBy, resultOf, implements, subsystems, delivered, assignedTo []linksOf
	var storedAt, consistOf, units []linksOf
	for _, read := range []struct {
		what  string
		query string
		into  *[]linksOf
	}{
		{"parentOf links", readParentOf, &parentOf},
		{"testedBy links", readTestedBy, &testedBy},
		{"resultOf links", readResultOf, &resultOf},
		{"implements links", readImplements, &implements},
		{"project tree", readSubsystems, &subsystems},
		{"delivery", readDelivered, &delivered},
		{"baseline to project", readAssignedTo, &assignedTo},
		{"project to store", readStoredAt, &storedAt},
		{"project to baseline", readConsistOf, &consistOf},
		{"design tree", readUnits, &units},
	} {
		if err = s.client.Query(s.ctx, read.query, read.into); err != nil {
			return fmt.Errorf("reading the %s: %w", read.what, err)
		}
	}

	for _, links := range parentOf {
		source, known := requirementByID[links.ID]
		if !known {
			continue
		}
		for _, target := range links.Targets {
			if found, there := requirementByID[target.ID]; there {
				source.ParentOf = append(source.ParentOf, found)
			}
		}
	}

	for _, links := range testedBy {
		source, known := requirementByID[links.ID]
		if !known {
			continue
		}
		for _, target := range links.Targets {
			if found, there := testcaseByID[target.ID]; there {
				source.TestedBy = append(source.TestedBy, found)
			}
		}
	}

	for _, links := range resultOf {
		source, known := testcaseByID[links.ID]
		if !known {
			continue
		}
		for _, target := range links.Targets {
			if found, there := testresultByID[target.ID]; there {
				source.ResultOf = append(source.ResultOf, found)
			}
		}
	}

	for _, links := range implements {
		source, known := testcaseByID[links.ID]
		if !known {
			continue
		}
		for _, target := range links.Targets {
			if found, there := testcaseByID[target.ID]; there {
				source.Implements = append(source.Implements, found)
				found.ImplementedBy = append(found.ImplementedBy, source)
			}
		}
	}
	ThroughProcedures(data.Requirements, data.Testcases)

	for _, links := range subsystems {
		source, known := projectByID[links.ID]
		if !known {
			continue
		}
		for _, target := range links.Targets {
			if found, there := projectByID[target.ID]; there {
				source.ParentOf = append(source.ParentOf, found)
			}
		}
	}

	for _, links := range delivered {
		source, known := baselineByID[links.ID]
		if !known {
			continue
		}
		for _, target := range links.Targets {
			if found, there := baselineByID[target.ID]; there {
				source.ParentOf = append(source.ParentOf, found)
			}
		}
	}

	for _, links := range assignedTo {
		source, known := baselineByID[links.ID]
		if !known {
			continue
		}
		for _, target := range links.Targets {
			if found, there := projectByID[target.ID]; there {
				source.AssignedTo = append(source.AssignedTo, found)
			}
		}
	}

	for _, links := range storedAt {
		source, known := projectByID[links.ID]
		if !known {
			continue
		}
		for _, target := range links.Targets {
			if found, there := systemByID[target.ID]; there {
				source.StoredAt = append(source.StoredAt, found)
			}
		}
	}

	for _, links := range consistOf {
		source, known := projectByID[links.ID]
		if !known {
			continue
		}
		for _, target := range links.Targets {
			if found, there := baselineByID[target.ID]; there {
				source.ConsistOf = append(source.ConsistOf, found)
			}
		}
	}

	for _, links := range units {
		source, known := componentByID[links.ID]
		if !known {
			continue
		}
		for _, target := range links.Targets {
			if found, there := componentByID[target.ID]; there {
				source.ParentOf = append(source.ParentOf, found)
			}
		}
	}

	//	every link list in one order, so that two reads of one branch answer
	//	the same
	//
	//	A link comes back unordered: the shapes ask for ".parentOf { id }" and
	//	gel makes no promise about the set. Without this, two reads of the same
	//	branch could present a requirement's children in different orders, and
	//	the maturity table assembles a cell in the order the states first
	//	appear in - so the text of a cell would depend on the read.
	//
	//	By object_id, which is the order readRequirements asks for the flat
	//	list in, and by name for the rest. It does not reproduce the order the
	//	generator created them in - nothing in the database records that - so
	//	a cell of the maturity table can still read "missingLink=38,
	//	missingTestcase=22" where the generated tree reads them the other way
	//	round. Same numbers, and the one difference left between the two
	//	sources on tiny.
	for _, requirement := range data.Requirements {
		sort.Slice(requirement.ParentOf, func(i, j int) bool {
			return requirement.ParentOf[i].ObjectID < requirement.ParentOf[j].ObjectID
		})
		sort.Slice(requirement.TestedBy, func(i, j int) bool {
			return requirement.TestedBy[i].ObjectID < requirement.TestedBy[j].ObjectID
		})
	}
	for _, testcase := range data.Testcases {
		sort.Slice(testcase.ResultOf, func(i, j int) bool {
			return testcase.ResultOf[i].ObjectID < testcase.ResultOf[j].ObjectID
		})
	}
	for _, project := range data.Projects {
		sort.Slice(project.ParentOf, func(i, j int) bool {
			return project.ParentOf[i].Name < project.ParentOf[j].Name
		})
		sort.Slice(project.StoredAt, func(i, j int) bool {
			return project.StoredAt[i].Name < project.StoredAt[j].Name
		})
		sort.Slice(project.ConsistOf, func(i, j int) bool {
			return project.ConsistOf[i].Name < project.ConsistOf[j].Name
		})
	}
	for _, baseline := range data.Baselines {
		sort.Slice(baseline.ParentOf, func(i, j int) bool {
			return baseline.ParentOf[i].Name < baseline.ParentOf[j].Name
		})
		sort.Slice(baseline.AssignedTo, func(i, j int) bool {
			return baseline.AssignedTo[i].Name < baseline.AssignedTo[j].Name
		})
	}
	for _, component := range data.Components {
		sort.Slice(component.ParentOf, func(i, j int) bool {
			return component.ParentOf[i].Name < component.ParentOf[j].Name
		})
	}

	return nil
}

// hierarchyOf rebuilds Organization -> RProject -> {Releases, LProjects}.
//
//	Out of the Project rows and the baselines, which is where it is: a project
//	says whether it is a vehicle project or a subsystem and which vehicle
//	project it belongs to, and a baseline says whether it is a release or a
//	library and what span it covers.
//
//	It was not there until 2026-10-12. The relation lived in the names - a
//	subsystem was "o-1.rp-1.lp-1" under "o-1.rp-1" - and when the names became
//	flat the only way left was over the baselines, which cannot answer it: a
//	library baseline names its release, a release baseline names its project,
//	and "R110" was then the first release of every vehicle project of an
//	organization. On medium all four subsystems came back as belonging to both.
//
//	The requirements of a release are its roots, the way the generator appends
//	them: a requirement with a parent hangs under it, one without is a root.
//	Read here as "no other requirement has it in its parentOf".
func hierarchyOf(data *SyntheticDataModel) []Organization {

	//	the roots, which is every requirement that is nobody's child
	child := map[geltypes.UUID]bool{}
	for _, requirement := range data.Requirements {
		for _, under := range requirement.ParentOf {
			child[under.ID] = true
		}
	}

	//	which vehicle project each project belongs to, and which are subsystems
	rprojectOf := map[string]string{}
	subsystems := map[string][]string{}
	var organizations []string
	seenOrganization := map[string]bool{}

	for _, project := range data.Projects {
		if !seenOrganization[project.Organization] {
			seenOrganization[project.Organization] = true
			organizations = append(organizations, project.Organization)
		}

		if project.Category != "rproject" {
			continue
		}

		//	a vehicle project belongs to itself, and names its subsystems
		rprojectOf[project.Organization+"|"+project.Name] = project.Name

		key := project.Organization + "|" + project.Name
		for _, subsystem := range project.ParentOf {
			rprojectOf[subsystem.Organization+"|"+subsystem.Name] = project.Name
			subsystems[key] = append(subsystems[key], subsystem.Name)
		}
	}
	sort.Strings(organizations)

	//	the span of every baseline, and which release each one is
	type span struct{ startAt, endAt string }
	releaseSpan := map[string]span{}
	librarySpan := map[string]span{}
	for _, baseline := range data.Baselines {
		key := baseline.Organization + "|" + baseline.Project + "|" + baseline.Name
		switch baseline.Category {
		case "release":
			releaseSpan[key] = span{baseline.StartAt, baseline.EndAt}
		case "library":
			librarySpan[key] = span{baseline.StartAt, baseline.EndAt}
		}
	}

	//	the roots of each release, under the vehicle project the requirement's
	//	own project belongs to
	rootsOf := map[string][]*EdgedbRequirement{}
	for _, requirement := range data.Requirements {
		if child[requirement.ID] {
			continue
		}
		rproject := rprojectOf[requirement.Organization+"|"+requirement.Project]
		if rproject == "" {
			continue
		}
		key := requirement.Organization + "|" + rproject + "|" + requirement.Release
		rootsOf[key] = append(rootsOf[key], requirement)
	}

	var result []Organization
	for _, organizationName := range organizations {

		organization := Organization{Name: organizationName}

		var rprojectNames []string
		for _, project := range data.Projects {
			if project.Organization == organizationName && project.Category == "rproject" {
				rprojectNames = append(rprojectNames, project.Name)
			}
		}
		sort.Strings(rprojectNames)

		for _, rprojectName := range rprojectNames {

			//	no head: the stored one is Source.Header's to answer, and
			//	a constant here would claim columns the data may not carry
			rproject := RProject{Name: rprojectName}

			//	the releases of this vehicle project, in the order they ran
			var releaseNames []string
			for key := range releaseSpan {
				if prefix := organizationName + "|" + rprojectName + "|"; len(key) > len(prefix) &&
					key[:len(prefix)] == prefix {
					releaseNames = append(releaseNames, key[len(prefix):])
				}
			}
			sort.Slice(releaseNames, func(i, j int) bool {
				return releaseSpan[organizationName+"|"+rprojectName+"|"+releaseNames[i]].startAt <
					releaseSpan[organizationName+"|"+rprojectName+"|"+releaseNames[j]].startAt
			})

			for _, releaseName := range releaseNames {
				key := organizationName + "|" + rprojectName + "|" + releaseName
				rproject.Releases = append(rproject.Releases, Release{
					Name:         releaseName,
					StartAt:      releaseSpan[key].startAt,
					EndAt:        releaseSpan[key].endAt,
					Requirements: rootsOf[key],
				})
			}

			//	and its subsystems, each with the libraries it delivered
			lprojectNames := subsystems[organizationName+"|"+rprojectName]
			sort.Strings(lprojectNames)

			for _, lprojectName := range lprojectNames {

				lproject := LProject{Name: lprojectName}

				var libraryNames []string
				for key := range librarySpan {
					if prefix := organizationName + "|" + lprojectName + "|"; len(key) > len(prefix) &&
						key[:len(prefix)] == prefix {
						libraryNames = append(libraryNames, key[len(prefix):])
					}
				}
				sort.Slice(libraryNames, func(i, j int) bool {
					return librarySpan[organizationName+"|"+lprojectName+"|"+libraryNames[i]].startAt <
						librarySpan[organizationName+"|"+lprojectName+"|"+libraryNames[j]].startAt
				})

				for _, libraryName := range libraryNames {
					key := organizationName + "|" + lprojectName + "|" + libraryName
					lproject.Libraries = append(lproject.Libraries, Library{
						Name:    libraryName,
						StartAt: librarySpan[key].startAt,
						EndAt:   librarySpan[key].endAt,
					})
				}

				rproject.LProjects = append(rproject.LProjects, lproject)
			}

			organization.RProjects = append(organization.RProjects, rproject)
		}

		result = append(result, organization)
	}

	return result
}

// HierarchyOf is hierarchyOf for a store outside this package, which reads
// the projects and the baselines the way a branch does - see
// sqlstore.
func HierarchyOf(data *SyntheticDataModel) []Organization { return hierarchyOf(data) }
