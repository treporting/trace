package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

// the errors of a run, each with the time it happened and its cause
//
// The time as the reporter and the viewer write theirs, in UTC to the
// millisecond, so that a line here can be put next to a line there. The
// errors said ". error: " and their cause until 2026-12-14, with no time.
//
// messages and now are where the lines go and the clock they are stamped
// with, so that a test can read the one and set the other.
var (
	messages io.Writer = os.Stdout
	now                = time.Now
)

// stamp is the time a line is written
func stamp(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

// sayError says that something failed, and why
//
// @implements SR_22@1.3.1
func sayError(cause string) {
	_, _ = fmt.Fprintln(messages, stamp(now())+" error: "+cause)
}
