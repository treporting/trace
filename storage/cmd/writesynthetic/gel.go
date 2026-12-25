package main

import (
	"fmt"
	"io"
	"time"

	"github.com/geldata/gel-go/geltypes"

	"github.com/treporting/trace/storage"
)

// writeGel writes the data set whole into the gel branch, which has to hold
// no data yet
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

	requirements, tests, results, err := writeObjectsAndLinks(gelTarget{gel}, "branch "+branch, data)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "branch %s: %d requirements, %d tests, %d test results, in %v\n",
		branch, requirements, tests, results, time.Since(start).Round(time.Millisecond))
	return err
}

// gelTarget is a gel branch as a target: each link written as it comes, by
// the call of storage.Import its kind names
type gelTarget struct{ *storage.Storage }

func (g gelTarget) link(kind string, from, to geltypes.UUID) error {

	return storage.LinkKinds[kind](g.Storage, storage.Link{From: storage.End{ID: from}, To: storage.End{ID: to}})
}

func (g gelTarget) flush() error { return nil }
