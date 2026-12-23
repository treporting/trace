//go:build integration && roundtrip

// Does the data come back out the way it went in?
//
//	Behind the tags integration and roundtrip, so `go test` never compiles
//	it: it needs a reachable gel instance and it writes a branch. Run it with
//	the options file and the branch to use:
//
//	  go test -tags integration,roundtrip ./storage/ -run Test_RoundTrip -v \
//	    -gel-options options.json \
//	    -gel-branch testdata
//
//	It empties that branch first. Point it at a branch of its own and never at
//	one that holds anything - the default is no branch at all, so a run without
//	-gel-branch writes whatever the options file names, which is why both have
//	to be given.
package storage_test

import (
	"github.com/treporting/trace/generator"
	"github.com/treporting/trace/storage"
)

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// the flags of the gel tests, declared inside the package
var (
	gelOptions = storage.GelOptions
	gelBranch  = storage.GelBranch
)

// the data survives a write and a read
//
//	On tiny, because the point is whether every kind of object and every link
//	comes back, not how many. What it compares is the structure the reporter
//	works on: the organizations down to the libraries, the flat lists, and the
//	requirement tree walked from the roots.
//
// @implements TC_44@1.1.1
func Test_RoundTrip(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	gel := storage.New(false)
	if err := gel.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}

	//	what goes in
	var written storage.SyntheticDataModel
	generator.CreateSyntheticData("tiny", &written)

	//	an empty branch, so that what comes back is what this run wrote
	for _, remove := range []func() (int, error){
		func() (int, error) { return gel.DeleteRequirement("") },
		func() (int, error) { return gel.DeleteTestcase("") },
		func() (int, error) { return gel.DeleteTestprocedure("") },
		func() (int, error) { return gel.DeleteTestresult("") },
		func() (int, error) { return gel.DeleteArtifact() },
		func() (int, error) { return gel.DeleteBaseline() },
		func() (int, error) { return gel.DeleteComponent() },
		func() (int, error) { return gel.DeleteSystem() },
		func() (int, error) { return gel.DeleteProject() },
		func() (int, error) { return gel.DeleteHeader() },
	} {
		if _, err := remove(); err != nil {
			t.Fatalf("emptying the branch: %v", err)
		}
	}

	writeAll(t, gel, &written)

	read, err := gel.ReadSyntheticData()
	if err != nil {
		t.Fatalf("ReadSyntheticData: %v", err)
	}

	//	the flat lists
	for _, pair := range []struct {
		what       string
		sent, back int
	}{
		{"requirements", countRequirements(&written), len(read.Requirements)},
		{"baselines", len(written.Baselines), len(read.Baselines)},
		{"artifacts", len(written.Artifacts), len(read.Artifacts)},
		{"components", len(written.Components), len(read.Components)},
		{"systems", len(written.Systems), len(read.Systems)},
		{"projects", len(written.Projects), len(read.Projects)},
	} {
		if pair.sent != pair.back {
			t.Errorf("%s: %d written, %d read back", pair.what, pair.sent, pair.back)
			continue
		}
		t.Logf("%-14s %5d written and read back", pair.what, pair.sent)
	}

	//	the hierarchy, as a path per release and per library
	sentPaths, backPaths := pathsOf(&written), pathsOf(&read)
	if len(sentPaths) == 0 {
		t.Fatal("the written data has no hierarchy at all")
	}
	if fmt.Sprint(sentPaths) != fmt.Sprint(backPaths) {
		t.Errorf("the hierarchy differs.\nwritten: %v\nread:    %v", sentPaths, backPaths)
	} else {
		t.Logf("hierarchy      %5d paths, identical", len(sentPaths))
	}

	//	the delivery and the projects of each baseline, as a line each
	sentDelivery, backDelivery := deliveriesOf(&written), deliveriesOf(&read)
	if len(sentDelivery) == 0 {
		t.Fatal("the written data delivers no library into any release")
	}
	if fmt.Sprint(sentDelivery) != fmt.Sprint(backDelivery) {
		t.Errorf("the delivery differs.\nwritten: %v\nread:    %v", sentDelivery, backDelivery)
	} else {
		t.Logf("delivery       %5d lines, identical", len(sentDelivery))
	}

	//	and the tree, walked from the roots of every release
	sentTree, backTree := treeOf(&written), treeOf(&read)
	if len(sentTree) == 0 {
		t.Fatal("the written data has no requirement under any release")
	}
	if len(sentTree) != len(backTree) {
		t.Errorf("the tree holds %d requirements written and %d read back",
			len(sentTree), len(backTree))
	}
	for key, depth := range sentTree {
		if backTree[key] != depth {
			t.Errorf("%s sits at depth %d written and %d read back - %d of them differ",
				key, depth, backTree[key], differing(sentTree, backTree))
			break
		}
	}
	if len(sentTree) == len(backTree) && differing(sentTree, backTree) == 0 {
		t.Logf("tree           %5d requirements, every one at its depth", len(sentTree))
	}
}

// writeAll sends the objects and then the links, the way the generator's run does
func writeAll(t *testing.T, gel *storage.Storage, data *storage.SyntheticDataModel) {
	t.Helper()

	//	in batches, the way the generator's run does since 2026-10-13
	//
	//	The test writes what the generator writes, or it is not holding the
	//	write path to anything. A testcase hangs under every requirement tested
	//	by it, so it is collected by pointer and written once: two inserts of
	//	one testcase would leave the second id on it and the links of the first
	//	row pointing at nothing.
	var requirements []*storage.EdgedbRequirement
	var testcases []*storage.EdgedbTest
	var testresults []*storage.EdgedbTestresult
	seenTestcase := map[*storage.EdgedbTest]bool{}
	seenTestresult := map[*storage.EdgedbTestresult]bool{}

	for _, requirement := range data.Requirements {
		if requirement.ObjectKey == "" {
			continue
		}
		requirements = append(requirements, requirement)
		for _, testcase := range requirement.TestedBy {
			if seenTestcase[testcase] {
				continue
			}
			seenTestcase[testcase] = true
			testcases = append(testcases, testcase)
			for _, testresult := range testcase.ResultOf {
				if seenTestresult[testresult] {
					continue
				}
				seenTestresult[testresult] = true
				testresults = append(testresults, testresult)
			}
		}
	}

	if err := gel.WriteRequirementBatch(requirements); err != nil {
		t.Fatalf("WriteRequirementBatch: %v", err)
	}
	if err := gel.WriteTestcaseBatch(testcases); err != nil {
		t.Fatalf("WriteTestcaseBatch: %v", err)
	}
	if err := gel.WriteTestresultBatch(testresults); err != nil {
		t.Fatalf("WriteTestresultBatch: %v", err)
	}

	//	the links of the tests, between the objects written above
	//
	//	A requirement to the tests that verify it, a test procedure to the test
	//	cases it carries out, and a test to its results: what an import with
	//	extractyaml writes. Without them a branch holds tests and results that
	//	nothing reaches.
	for _, requirement := range requirements {
		for _, test := range requirement.TestedBy {
			if err := gel.InsertLinkRequirementTestcase(*requirement, *test); err != nil {
				t.Fatalf("InsertLinkRequirementTestcase: %v", err)
			}
		}
	}
	for _, test := range testcases {
		for _, implemented := range test.Implements {
			if !seenTestcase[implemented] {
				continue
			}
			if err := gel.InsertLinkTestprocedureTestcase(*test, *implemented); err != nil {
				t.Fatalf("InsertLinkTestprocedureTestcase: %v", err)
			}
		}
		for _, testresult := range test.ResultOf {
			if err := gel.InsertLinkTestcaseTestresult(*test, *testresult); err != nil {
				t.Fatalf("InsertLinkTestcaseTestresult: %v", err)
			}
		}
	}
	if err := gel.WriteComponentBatch(data.Components); err != nil {
		t.Fatalf("WriteComponentBatch: %v", err)
	}
	if err := gel.WriteArtifactBatch(data.Artifacts); err != nil {
		t.Fatalf("WriteArtifactBatch: %v", err)
	}
	for _, baseline := range data.Baselines {
		if err := gel.WriteBaseline(baseline); err != nil {
			t.Fatalf("WriteBaseline: %v", err)
		}
	}
	for _, system := range data.Systems {
		if err := gel.WriteSystem(system); err != nil {
			t.Fatalf("WriteSystem: %v", err)
		}
	}
	for _, project := range data.Projects {
		if err := gel.WriteProject(project); err != nil {
			t.Fatalf("WriteProject: %v", err)
		}
	}

	//	the project tree and the delivery, after every object exists
	for _, project := range data.Projects {
		for _, subsystem := range project.ParentOf {
			if err := gel.InsertLinkProjectProject(*project, *subsystem); err != nil {
				t.Fatalf("InsertLinkProjectProject: %v", err)
			}
		}
	}
	for _, baseline := range data.Baselines {
		for _, delivered := range baseline.ParentOf {
			if err := gel.InsertLinkBaselineBaseline(*baseline, *delivered); err != nil {
				t.Fatalf("InsertLinkBaselineBaseline: %v", err)
			}
		}
	}
	for _, baseline := range data.Baselines {
		for _, project := range baseline.AssignedTo {
			if err := gel.InsertLinkBaselineProject(*baseline, *project); err != nil {
				t.Fatalf("InsertLinkBaselineProject: %v", err)
			}
		}
	}

	//	the links of the tree, from the roots down
	for o := range data.Organizations {
		for p := range data.Organizations[o].RProjects {
			for r := range data.Organizations[o].RProjects[p].Releases {
				for _, root := range data.Organizations[o].RProjects[p].Releases[r].Requirements {
					linkDown(t, gel, root)
				}
			}
		}
	}
}

func linkDown(t *testing.T, gel *storage.Storage, requirement *storage.EdgedbRequirement) {
	t.Helper()

	for _, under := range requirement.ParentOf {
		if err := gel.InsertLinkRequirement(*requirement, *under); err != nil {
			t.Fatalf("InsertLinkRequirement: %v", err)
		}
		linkDown(t, gel, under)
	}
}

// countRequirements is the ones the write sends, which is the flat list without
// the ones that carry no object key
func countRequirements(data *storage.SyntheticDataModel) int {
	n := 0
	for _, requirement := range data.Requirements {
		if requirement.ObjectKey != "" {
			n++
		}
	}
	return n
}

// pathsOf is one line per release and per library, sorted
func pathsOf(data *storage.SyntheticDataModel) []string {
	var paths []string
	for _, organization := range data.Organizations {
		for _, rproject := range organization.RProjects {
			for _, release := range rproject.Releases {
				paths = append(paths, fmt.Sprintf("%s/%s/release:%s %s..%s",
					organization.Name, rproject.Name, release.Name,
					release.StartAt, release.EndAt))
			}
			for _, lproject := range rproject.LProjects {
				for _, library := range lproject.Libraries {
					paths = append(paths, fmt.Sprintf("%s/%s/%s/library:%s %s..%s",
						organization.Name, rproject.Name, lproject.Name,
						library.Name, library.StartAt, library.EndAt))
				}
			}
		}
	}
	sort.Strings(paths)
	return paths
}

// deliveriesOf is one line per baseline: which libraries it delivered and which
// projects have work under it
//
//	Both are links and both were properties on the row before - release and
//	library, which said what name and category already held.
func deliveriesOf(data *storage.SyntheticDataModel) []string {

	var lines []string
	for _, baseline := range data.Baselines {

		var delivered, projects []string
		for _, library := range baseline.ParentOf {
			delivered = append(delivered, library.Project+"/"+library.Name)
		}
		for _, project := range baseline.AssignedTo {
			projects = append(projects, project.Name)
		}
		sort.Strings(delivered)
		sort.Strings(projects)

		lines = append(lines, fmt.Sprintf("%s/%s/%s %s delivers[%s] assignedTo[%s]",
			baseline.Organization, baseline.Project, baseline.Name, baseline.Category,
			strings.Join(delivered, " "), strings.Join(projects, " ")))
	}
	sort.Strings(lines)
	return lines
}

// treeOf is the depth each requirement sits at, walked from the roots
//
//	Keyed by the identity the schema uses rather than by the pointer, because
//	the two sides are different objects.
func treeOf(data *storage.SyntheticDataModel) map[string]int {

	depth := map[string]int{}

	var walk func(requirement *storage.EdgedbRequirement, at int)
	walk = func(requirement *storage.EdgedbRequirement, at int) {
		key := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%d|%s",
			requirement.Organization, requirement.Project, requirement.System,
			requirement.ModuleID, requirement.Release, requirement.Library,
			requirement.ObjectID, requirement.Version)
		if known, seen := depth[key]; seen && known <= at {
			return
		}
		depth[key] = at
		for _, under := range requirement.ParentOf {
			walk(under, at+1)
		}
	}

	for _, organization := range data.Organizations {
		for _, rproject := range organization.RProjects {
			for _, release := range rproject.Releases {
				for _, root := range release.Requirements {
					walk(root, 0)
				}
			}
		}
	}
	return depth
}

func differing(a, b map[string]int) int {
	n := 0
	for key, value := range a {
		if b[key] != value {
			n++
		}
	}
	for key := range b {
		if _, known := a[key]; !known {
			n++
		}
	}
	return n
}
