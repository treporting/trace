package main

import (
	"fmt"
	"io"
	"time"

	"github.com/geldata/gel-go/geltypes"

	"github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/rest"
)

// writeRest hands the data set whole to the running reporter-trace at base,
// which keeps it in the storage it answers from
//
//	Over the routes under /import an extractor hands what it read over: the
//	objects in lists of one kind, each answered with the id the reporter's
//	storage gave it, then the links by those ids.
//
// @implements SR_62@1.1.1
func writeRest(base string, data storage.SyntheticDataModel, out io.Writer) error {

	start := time.Now()
	where := "the reporter at " + base
	requirements, tests, results, err := writeObjectsAndLinks(&restTarget{Reporter: rest.NewReporter(base)},
		where, data)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s: %d requirements, %d tests, %d test results, in %v\n",
		where, requirements, tests, results, time.Since(start).Round(time.Millisecond))
	return err
}

// restTarget is a running reporter as a target: the links of one kind held
// back and sent many in one request, as rest.Reporter.Links splits them
type restTarget struct {
	*rest.Reporter
	kind    string
	pending []storage.Link
}

// linksHeldBack is how many links of one kind wait for a request at most
const linksHeldBack = 100000

func (r *restTarget) link(kind string, from, to geltypes.UUID) error {

	if kind != r.kind || len(r.pending) >= linksHeldBack {
		if err := r.flush(); err != nil {
			return err
		}
		r.kind = kind
	}
	r.pending = append(r.pending, storage.Link{From: storage.End{ID: from}, To: storage.End{ID: to}})
	return nil
}

func (r *restTarget) flush() error {

	if len(r.pending) == 0 {
		return nil
	}
	err := r.Links(r.kind, r.pending)
	r.pending = r.pending[:0]
	return err
}
