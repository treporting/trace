package extract

import (
	"fmt"
	"io"
	"os"
	"time"
)

// the errors and warnings of the package, each with the time it happened
// and its cause
//
// To stderr, as everything it prints: stdout is the protocol. The time as
// the run and the reporter write theirs, in UTC to the millisecond. A
// warning is what the package says and goes on past - a file it cannot
// parse, an object of a level the head has no column for; an error ends it.
// Both said only their cause until 2026-12-14, and a warning not even that
// it was one.
var (
	messages io.Writer = os.Stderr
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
	_, _ = fmt.Fprintln(messages, stamp(now())+" error: "+name+": "+cause)
}

// sayWarning says that something went wrong and the package went on
//
// @implements SR_22@1.3.1
func sayWarning(format string, args ...any) {
	_, _ = fmt.Fprintln(messages, stamp(now())+" warning: "+name+": "+fmt.Sprintf(format, args...))
}
