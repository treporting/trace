package main

import (
	"fmt"

	"github.com/geldata/gel-go/geltypes"

	"github.com/treporting/trace/storage"
)

// target is what a data set is written into object by object: a gel branch,
// or a running reporter-trace over the REST API
//
//	The batches of gel's Storage, which the REST client has as well, and a
//	link by the name rest-api-trace.json gives its kind, which each writes its
//	own way: gel one at a time, the REST client many in one request.
type target interface {
	WriteRequirementBatch(requirements []*storage.EdgedbRequirement) error
	WriteTestcaseBatch(tests []*storage.EdgedbTest) error
	WriteTestresultBatch(results []*storage.EdgedbTestresult) error
	WriteHazardBatch(hazards []*storage.EdgedbHazard) error
	WriteNormativeBatch(clauses []*storage.EdgedbNormative) error
	WriteCodeBatch(pieces []*storage.EdgedbCode) error
	WriteComponentBatch(components []*storage.EdgedbComponent) error
	WriteArtifactBatch(artifacts []*storage.EdgedbArtifact) error
	WriteBaseline(baseline *storage.EdgedbBaseline) error
	WriteSystem(system *storage.EdgedbSystem) error
	WriteProject(project *storage.EdgedbProject) error
	WriteHeader(organization, project string, columns []storage.EdgedbHeader) error

	link(kind string, from, to geltypes.UUID) error
	//	writes the links held back, at the end of every step of links
	flush() error
}

// writeObjectsAndLinks writes the data set whole into the target and says
// how many requirements, tests and test results it wrote
//
//	The objects first, in batches where there are thousands of them, then
//	every link between them, then the heads: a link names the ids of both
//	ends, and the store gives an object its id when it is written. A link is
//	written from one end, as an import writes it; nothing reads the other.
func writeObjectsAndLinks(into target, where string, data storage.SyntheticDataModel) (int, int, int, error) {

	requirements := withKey(data.Requirements)
	tests, results := testsOf(data.Requirements)
	links := func(each func(link) error) func() error {
		return func() error {
			if err := each(into.link); err != nil {
				return err
			}
			return into.flush()
		}
	}
	steps := []struct {
		what  string
		write func() error
	}{
		{"requirements", func() error { return into.WriteRequirementBatch(requirements) }},
		{"tests", func() error { return into.WriteTestcaseBatch(tests) }},
		{"test results", func() error { return into.WriteTestresultBatch(results) }},
		{"hazards", func() error { return into.WriteHazardBatch(data.Hazards) }},
		{"clauses", func() error { return into.WriteNormativeBatch(data.Normatives) }},
		{"code", func() error { return into.WriteCodeBatch(data.Codes) }},
		{"components", func() error { return into.WriteComponentBatch(data.Components) }},
		{"artifacts", func() error { return into.WriteArtifactBatch(data.Artifacts) }},
		{"baselines", func() error { return each(data.Baselines, into.WriteBaseline) }},
		{"systems", func() error { return each(data.Systems, into.WriteSystem) }},
		{"projects", func() error { return each(data.Projects, into.WriteProject) }},
		{"links of the requirements", links(func(l link) error { return linkRequirements(l, requirements) })},
		{"links of the tests", links(func(l link) error { return linkTests(l, tests) })},
		{"links of hazards, clauses and code", links(func(l link) error { return linkHazardsClausesCode(l, data) })},
		{"links of components, baselines, systems and projects", links(func(l link) error { return linkScopes(l, data) })},
		{"heads", func() error { return writeHeads(into, data.Organizations) }},
	}
	for _, step := range steps {
		if err := step.write(); err != nil {
			return 0, 0, 0, fmt.Errorf("cannot write the %s into %s: %w", step.what, where, err)
		}
	}
	return len(requirements), len(tests), len(results), nil
}

// link writes one link of a kind, from one end to the other
type link func(kind string, from, to geltypes.UUID) error

// each writes the objects of a list one by one, where there are tens of them
func each[T any](objects []*T, write func(*T) error) error {
	for _, object := range objects {
		if err := write(object); err != nil {
			return err
		}
	}
	return nil
}

// withKey are the requirements that carry a key: one without is no object of
// the data set and is written nowhere
func withKey(requirements []*storage.EdgedbRequirement) []*storage.EdgedbRequirement {

	var keyed []*storage.EdgedbRequirement
	for _, requirement := range requirements {
		if requirement.ObjectKey != "" {
			keyed = append(keyed, requirement)
		}
	}
	return keyed
}

// testsOf are the tests the requirements reach and the results of those
// tests, each once
//
//	A test hangs under every requirement it tests, so it is collected by
//	pointer: two writes of one test would leave the second id on it and the
//	links of the first row pointing at nothing. A test procedure reaches the
//	test cases it carries out, which are collected with it.
func testsOf(requirements []*storage.EdgedbRequirement) ([]*storage.EdgedbTest, []*storage.EdgedbTestresult) {

	var tests []*storage.EdgedbTest
	var results []*storage.EdgedbTestresult
	seenTest := map[*storage.EdgedbTest]bool{}
	seenResult := map[*storage.EdgedbTestresult]bool{}

	var add func(test *storage.EdgedbTest)
	add = func(test *storage.EdgedbTest) {
		if test == nil || seenTest[test] {
			return
		}
		seenTest[test] = true
		tests = append(tests, test)
		for _, result := range test.ResultOf {
			if result != nil && !seenResult[result] {
				seenResult[result] = true
				results = append(results, result)
			}
		}
		for _, implemented := range test.Implements {
			add(implemented)
		}
	}
	for _, requirement := range withKey(requirements) {
		for _, test := range requirement.TestedBy {
			add(test)
		}
	}
	return tests, results
}

// linkRequirements writes each requirement to the requirements under it, and
// to the tests that verify it
func linkRequirements(write link, requirements []*storage.EdgedbRequirement) error {

	for _, requirement := range requirements {
		for _, under := range requirement.ParentOf {
			if under.ObjectKey == "" {
				continue
			}
			if err := write("requirement-requirement", requirement.ID, under.ID); err != nil {
				return err
			}
		}
		for _, test := range requirement.TestedBy {
			if err := write("requirement-testcase", requirement.ID, test.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// linkTests writes a test procedure to the test cases it carries out, and a
// test to its results
//
//	A case's result by way of its procedure is the procedure's and written
//	there: the read makes it - see storage.ThroughProcedure.
func linkTests(write link, tests []*storage.EdgedbTest) error {

	for _, test := range tests {
		for _, implemented := range test.Implements {
			if err := write("testprocedure-testcase", test.ID, implemented.ID); err != nil {
				return err
			}
		}
		for _, result := range test.ResultOf {
			if storage.ThroughProcedure(test, result) {
				continue
			}
			if err := write("testcase-testresult", test.ID, result.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// linkHazardsClausesCode writes a hazard to its measures and a measure to the
// requirements it controls, a clause to the requirements addressing it, and
// a piece of code to the requirements it implements and the code it is
// built from
func linkHazardsClausesCode(write link, data storage.SyntheticDataModel) error {

	for _, hazard := range data.Hazards {
		for _, measure := range hazard.ParentOf {
			if err := write("hazard-hazard", hazard.ID, measure.ID); err != nil {
				return err
			}
		}
		for _, requirement := range hazard.Controls {
			if err := write("hazard-requirement", hazard.ID, requirement.ID); err != nil {
				return err
			}
		}
	}
	for _, clause := range data.Normatives {
		for _, requirement := range clause.Requirements {
			if err := write("normative-requirement", clause.ID, requirement.ID); err != nil {
				return err
			}
		}
	}
	for _, code := range data.Codes {
		for _, requirement := range code.Implements {
			if err := write("requirement-code", requirement.ID, code.ID); err != nil {
				return err
			}
		}
		for _, source := range code.BuiltFrom {
			if err := write("objectcode-sourcecode", code.ID, source.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// linkScopes writes the trees of components, baselines and projects, the
// requirements assigned to a component, what a baseline and a system consist
// of, and the baselines and systems of each project
func linkScopes(write link, data storage.SyntheticDataModel) error {

	for _, component := range data.Components {
		for _, unit := range component.ParentOf {
			if err := write("component-component", component.ID, unit.ID); err != nil {
				return err
			}
		}
		for _, requirement := range component.AssignedFrom {
			if err := write("component-requirement", component.ID, requirement.ID); err != nil {
				return err
			}
		}
	}
	for _, baseline := range data.Baselines {
		for _, library := range baseline.ParentOf {
			if err := write("baseline-baseline", baseline.ID, library.ID); err != nil {
				return err
			}
		}
		for _, artifact := range baseline.ConsistOf {
			if err := write("artifact-baseline", artifact.ID, baseline.ID); err != nil {
				return err
			}
		}
	}
	for _, system := range data.Systems {
		for _, artifact := range system.ConsistOf {
			if err := write("artifact-system", artifact.ID, system.ID); err != nil {
				return err
			}
		}
	}
	for _, project := range data.Projects {
		for _, subsystem := range project.ParentOf {
			if err := write("project-project", project.ID, subsystem.ID); err != nil {
				return err
			}
		}
		//	from the project, which writes the other end too, so that the
		//	project holds its baselines and systems in the order it has them
		for _, baseline := range project.ConsistOf {
			if err := write("baseline-project", baseline.ID, project.ID); err != nil {
				return err
			}
		}
		for _, system := range project.StoredAt {
			if err := write("system-project", system.ID, project.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// writeHeads writes the head of every rproject that has one, as
// Storage.WriteHeadersOfHierarchy does
func writeHeads(into target, organizations []storage.Organization) error {

	for _, organization := range organizations {
		for _, rproject := range organization.RProjects {
			if len(rproject.Header) == 0 {
				continue
			}
			columns, err := storage.ColumnsOfHeader(rproject.Header)
			if err != nil {
				return err
			}
			if err := into.WriteHeader(organization.Name, rproject.Name, columns); err != nil {
				return err
			}
		}
	}
	return nil
}
