package main

import (
	"fmt"

	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// summarize writes the filter values of the baselines of each release the run
// wrote - the platforms, launches, safety classes and streams the viewer
// offers to narrow by -, worked out of the objects the release then holds.
//
//	At the end of the run and not with the baseline: a baseline is written
//	before the objects under it, and the objects of a release come from one
//	run per repository. After the last run the values are those of the whole
//	release.
//
//	Into sqlite and gel. A running reporter has no route for them yet
//	(specs-and-deploy-product#227), so there it says that it writes none.
//
// @implements SR_45@1.1.1
func (e *extractor) summarize(storage storages.Import, releases []string) error {

	var source storages.Source
	switch store := storage.(type) {
	case *sqlstore.Store:
		source = sqlstore.Source{Store: store, Name: "sqlite"}
	case *storages.Storage:
		source = storages.NewBranch(store)
	default:
		sayWarning("the filter values of the baselines of %v are not written: the reporter has no route for them",
			releases)
		return nil
	}
	writer, ok := storage.(interface {
		WriteBaselineFilters(*storages.EdgedbBaseline) error
	})
	if !ok {
		return fmt.Errorf("the storage writes no filter values of a baseline")
	}

	written := 0
	for _, release := range releases {
		baselines, err := storages.SummarizeRelease(source, e.organization, e.rproject, release)
		if err != nil {
			return fmt.Errorf("the filter values of %s: %w", release, err)
		}
		for _, b := range baselines {
			if err := writer.WriteBaselineFilters(b); err != nil {
				return fmt.Errorf("the filter values of %s %s: %w", b.Project, b.Name, err)
			}
			written++
		}
	}
	fmt.Printf("%s: the filter values of %d baselines\n", name, written)
	return nil
}
