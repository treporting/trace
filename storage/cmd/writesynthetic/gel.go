package main

import (
	"fmt"
	"io"
	"time"

	"github.com/treporting/trace/storage"
)

// writeGel writes the data set whole into the gel branch, which has to hold
// no data yet
//
//	The objects first, in batches where there are thousands of them, then
//	every link between them, then the heads: a link names the ids of both
//	ends, and gel gives an object its id when it is written. A link is
//	written from one end, as an import writes it; nothing reads the other.
//
//	A branch that holds an object is refused before anything is written, as
//	Store.Write refuses a sqlite file: the links of a second data set would
//	find the objects of the first by nothing, and the counts would add up.
//
// @implements SR_61@1.1.1
func writeGel(gel *storage.Storage, branch string, data storage.SyntheticDataModel, out io.Writer) error {

	start := time.Now()
	held, err := gel.CountObjects()
	if err != nil {
		return fmt.Errorf("cannot count the objects of branch %s: %w", branch, err)
	}
	if held > 0 {
		return fmt.Errorf("branch %s holds %d objects already: write into an empty one", branch, held)
	}

	tests, results := testsOf(data.Requirements)
	steps := []struct {
		what  string
		write func() error
	}{
		{"requirements", func() error { return gel.WriteRequirementBatch(withKey(data.Requirements)) }},
		{"tests", func() error { return gel.WriteTestcaseBatch(tests) }},
		{"test results", func() error { return gel.WriteTestresultBatch(results) }},
		{"hazards", func() error { return gel.WriteHazardBatch(data.Hazards) }},
		{"clauses", func() error { return gel.WriteNormativeBatch(data.Normatives) }},
		{"code", func() error { return gel.WriteCodeBatch(data.Codes) }},
		{"components", func() error { return gel.WriteComponentBatch(data.Components) }},
		{"artifacts", func() error { return gel.WriteArtifactBatch(data.Artifacts) }},
		{"baselines", func() error { return each(data.Baselines, gel.WriteBaseline) }},
		{"systems", func() error { return each(data.Systems, gel.WriteSystem) }},
		{"projects", func() error { return each(data.Projects, gel.WriteProject) }},
		{"links of the requirements", func() error { return linkRequirements(gel, data) }},
		{"links of the tests", func() error { return linkTests(gel, tests) }},
		{"links of hazards, clauses and code", func() error { return linkHazardsClausesCode(gel, data) }},
		{"links of components, baselines, systems and projects", func() error { return linkScopes(gel, data) }},
		{"heads", func() error { _, err := gel.WriteHeadersOfHierarchy(data.Organizations); return err }},
	}
	for _, step := range steps {
		if err := step.write(); err != nil {
			return fmt.Errorf("cannot write the %s into branch %s: %w", step.what, branch, err)
		}
	}

	_, err = fmt.Fprintf(out, "branch %s: %d requirements, %d tests, %d test results, in %v\n",
		branch, len(withKey(data.Requirements)), len(tests), len(results),
		time.Since(start).Round(time.Millisecond))
	return err
}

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
func linkRequirements(gel *storage.Storage, data storage.SyntheticDataModel) error {

	for _, requirement := range withKey(data.Requirements) {
		for _, under := range requirement.ParentOf {
			if under.ObjectKey == "" {
				continue
			}
			if err := gel.InsertLinkRequirement(*requirement, *under); err != nil {
				return err
			}
		}
		for _, test := range requirement.TestedBy {
			if err := gel.InsertLinkRequirementTestcase(*requirement, *test); err != nil {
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
func linkTests(gel *storage.Storage, tests []*storage.EdgedbTest) error {

	for _, test := range tests {
		for _, implemented := range test.Implements {
			if err := gel.InsertLinkTestprocedureTestcase(*test, *implemented); err != nil {
				return err
			}
		}
		for _, result := range test.ResultOf {
			if storage.ThroughProcedure(test, result) {
				continue
			}
			if err := gel.InsertLinkTestcaseTestresult(*test, *result); err != nil {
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
func linkHazardsClausesCode(gel *storage.Storage, data storage.SyntheticDataModel) error {

	for _, hazard := range data.Hazards {
		for _, measure := range hazard.ParentOf {
			if err := gel.InsertLinkHazardHazard(*hazard, *measure); err != nil {
				return err
			}
		}
		for _, requirement := range hazard.Controls {
			if err := gel.InsertLinkHazardRequirement(*hazard, *requirement); err != nil {
				return err
			}
		}
	}
	for _, clause := range data.Normatives {
		if err := gel.InsertLinkNormative(*clause); err != nil {
			return err
		}
	}
	for _, code := range data.Codes {
		for _, requirement := range code.Implements {
			if err := gel.InsertLinkRequirementCode(*requirement, *code); err != nil {
				return err
			}
		}
		for _, source := range code.BuiltFrom {
			if err := gel.InsertLinkObjectCodeSourceCode(*code, *source); err != nil {
				return err
			}
		}
	}
	return nil
}

// linkScopes writes the trees of components, baselines and projects, the
// requirements assigned to a component, what a baseline and a system consist
// of, and the projects each is assigned to
func linkScopes(gel *storage.Storage, data storage.SyntheticDataModel) error {

	for _, component := range data.Components {
		for _, unit := range component.ParentOf {
			if err := gel.InsertLinkComponentComponent(*component, *unit); err != nil {
				return err
			}
		}
		for _, requirement := range component.AssignedFrom {
			if err := gel.InsertLinkComponentRequirement(*component, *requirement); err != nil {
				return err
			}
		}
	}
	for _, baseline := range data.Baselines {
		for _, library := range baseline.ParentOf {
			if err := gel.InsertLinkBaselineBaseline(*baseline, *library); err != nil {
				return err
			}
		}
		for _, project := range baseline.AssignedTo {
			if err := gel.InsertLinkBaselineProject(*baseline, *project); err != nil {
				return err
			}
		}
		for _, artifact := range baseline.ConsistOf {
			if err := gel.InsertLinkArtifactBaseline(*artifact, *baseline); err != nil {
				return err
			}
		}
	}
	for _, system := range data.Systems {
		for _, project := range system.AssignedTo {
			if err := gel.InsertLinkSystemProject(*system, *project); err != nil {
				return err
			}
		}
		for _, artifact := range system.ConsistOf {
			if err := gel.InsertLinkArtifactSystem(*artifact, *system); err != nil {
				return err
			}
		}
	}
	for _, project := range data.Projects {
		for _, subsystem := range project.ParentOf {
			if err := gel.InsertLinkProjectProject(*project, *subsystem); err != nil {
				return err
			}
		}
	}
	return nil
}
