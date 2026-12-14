package routers

// What the service answers while its source is still being filled.
//
//	The data is generated in memory at startup - 188,303 objects for the small
//	preset - and until 2026-10-14 that happened before the port was opened. On
//	a machine where it takes two seconds nobody noticed; on an instance
//	woken from sleep it is long enough that the viewer loads, makes its one
//	call, fails, and shows its initial state. Which looks finished: the band
//	offers "*", the tables are empty, the spinner is off. A reload fixes it and
//	nothing says so.
//
//	So the port opens first and this says what is going on - see run() in
//	server.go.

import (
	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/trace/storage"
)

// PendingBody is what a refused request is told, and what the viewer reads.
//
//	A fixed string and not a sentence that may be reworded: the viewer tells
//	this apart from every other 503 by it, and shows the one state that says
//	"wait, do not reload" rather than "something is broken".
const PendingBody = "the data is still being prepared"

// RefuseWhileDataIsPending answers 503 for anything that would read the source.
//
//	Middleware and not a line in each of the fifteen routes, for two reasons.
//	One place can be read and changed; fifteen is where the sixteenth route
//	gets forgotten and reads a half-built tree.
//
//	And it has to be before the route, not inside it: the tree is assigned to
//	model.Data at the end of the filling, so a handler that touches Data at
//	all is in a race with that assignment. Here nothing touches it - the check
//	is an atomic load, and because it is, a request that gets through is
//	guaranteed to see everything the filling wrote.
//
//	health and version are let through. They are what a client asks when
//	nothing else answers, and neither reads the source - version says
//	"pending" for its data field while this is on, see GetVersion.
//
// @implements SR_64@1.2.1, SR_66@1.3.1
func RefuseWhileDataIsPending(c *fiber.Ctx) error {

	switch c.Path() {
	case "/api/v1/health", "/api/v1/version":
		return c.Next()
	}

	if model.DataIsPending() {
		return c.Status(503).SendString(PendingBody)
	}

	return c.Next()
}
