package extract

import (
	"fmt"

	storages "github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/rest"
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
//	Into sqlite and gel the extractor works them out itself. A running
//	reporter works them out of its own storage when asked, so that nothing
//	is read back over the API.
//
// @implements SR_45@1.1.1
func (e *extractor) summarize(storage storages.Import, releases []string) error {

	var source storages.Source
	switch store := storage.(type) {
	case *sqlstore.Store:
		source = sqlstore.Source{Store: store, Name: "sqlite"}
	case *storages.Storage:
		source = storages.NewBranch(store)
	case *rest.Reporter:
		return e.summarizeOver(store, releases)
	default:
		return fmt.Errorf("the storage writes no filter values of a baseline")
	}
	writer, ok := storage.(storages.FilterWriter)
	if !ok {
		return fmt.Errorf("the storage writes no filter values of a baseline")
	}

	written := 0
	for _, release := range releases {
		n, _, err := storages.WriteReleaseFilters(source, writer, e.organization, e.rproject, release)
		if err != nil {
			return fmt.Errorf("the filter values of %s: %w", release, err)
		}
		written += n
	}
	fmt.Printf("%s: the filter values of %d baselines\n", name, written)
	return nil
}

// summarizeOver has a running reporter write the filter values of each
// release.
//
// @implements SR_45@1.1.1
func (e *extractor) summarizeOver(reporter *rest.Reporter, releases []string) error {

	written := 0
	for _, release := range releases {
		n, err := reporter.WriteReleaseFilters(e.organization, e.rproject, release)
		if err != nil {
			return fmt.Errorf("the filter values of %s: %w", release, err)
		}
		written += n
	}
	fmt.Printf("%s: the filter values of %d baselines\n", name, written)
	return nil
}
