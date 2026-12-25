//go:build integration && roundtrip && perf

// The data set of each size written into a gel branch, and compared with the
// same data set in memory.
//
//	Behind the tags integration, roundtrip and perf: it needs the gel
//	instance, and no run of the CI sets perf. It is run by hand, with an
//	options file without a password and a branch of its own, which each test
//	empties first - see deploy/devops.md, "storage=gel":
//
//	  go test -tags integration,roundtrip,perf -count=1 -timeout 0 \
//	    ./storage/cmd/writesynthetic -args \
//	    -gel-options <dir>/gel-test.json -gel-branch writesynthetic
package main

import (
	"flag"
	"io"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

var (
	gelOptions = flag.String("gel-options", "", "the options file of the gel instance")
	gelBranch  = flag.String("gel-branch", "", "the branch to write and read, emptied first")
)

// the branch the flags name, emptied, and a source over it
func emptyBranch(t *testing.T) (*storage.Storage, storage.Source) {
	t.Helper()

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}
	gel := storage.New(false)
	if err := gel.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}
	for _, remove := range []func() (int, error){
		func() (int, error) { return gel.DeleteRequirement("") },
		func() (int, error) { return gel.DeleteTestcase("") },
		func() (int, error) { return gel.DeleteTestprocedure("") },
		func() (int, error) { return gel.DeleteTestresult("") },
		func() (int, error) { return gel.DeleteHazard("") },
		gel.DeleteNormative,
		gel.DeleteCode,
		gel.DeleteComponent,
		gel.DeleteArtifact,
		gel.DeleteBaseline,
		gel.DeleteSystem,
		gel.DeleteProject,
		gel.DeleteHeader,
	} {
		if _, err := remove(); err != nil {
			t.Fatalf("emptying branch %s: %v", *gelBranch, err)
		}
	}
	if held, err := gel.CountObjects(); err != nil || held > 0 {
		t.Fatalf("branch %s holds %d objects after emptying it: %v", *gelBranch, held, err)
	}
	return gel, storage.NewBranch(gel)
}

// a run of the command into the branch the flags name
func runIntoBranch(format string) error {
	return run([]string{"-format", format, "-fo", *gelOptions, "-branch", *gelBranch}, io.Discard)
}

// a data set of each size, e.g. small, medium, large, written into an empty
// branch of gel: the branch hands back every object and every link of it,
// the same as the data set in memory
//
// @implements TC_81@1.1.1
func Test_WritesEachSizeIntoAnEmptyGelBranch(t *testing.T) {

	for _, format := range []string{"small", "medium", "large"} {
		t.Run(format, func(t *testing.T) {
			_, branch := emptyBranch(t)
			if err := runIntoBranch(format); err != nil {
				t.Fatalf("run: %v", err)
			}
			sameAnswers(t, memoryOf(t, format), branch, true)
		})
	}
}

// a data set written into a branch of gel that holds a data set already: the
// write is refused, and the branch hands back the first data set unchanged
//
//	The second data set is of another size, so that a write of it into the
//	branch would show in every count.
//
// @implements TC_82@1.1.1
func Test_RefusesAGelBranchThatHoldsData(t *testing.T) {

	_, branch := emptyBranch(t)
	if err := runIntoBranch("tiny"); err != nil {
		t.Fatalf("first run: %v", err)
	}

	err := runIntoBranch("small")
	if err == nil {
		t.Fatal("a second data set is written into a branch that holds one")
	}
	if !strings.Contains(err.Error(), "already") {
		t.Errorf("refused with %q, which does not say the branch holds data already", err)
	}

	sameAnswers(t, memoryOf(t, "tiny"), branch, true)
}
