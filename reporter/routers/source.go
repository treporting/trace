package routers

import (
	"errors"

	model "github.com/treporting/trace/storage"

	"github.com/gofiber/fiber/v2"
)

// sourceGone answers a read that failed.
//
//	503 and not 500, and not 422.
//
//	422 would be wrong: every key of the request was right, and missingQuery
//	and the format check have already said so. 500 would say the service is
//	broken, and it is not - it is sound and the data behind it is out of
//	reach. 503 is "ask again", which is the truth while a gel instance is
//	restarting or a network is down.
//
//	The failure moved here on 2026-10-12. Until then a source that could not be
//	read kept the process from starting at all, because the whole branch was
//	read once before the server listened. Reading per request means a single
//	route can fail while the rest answer, so it needs a status of its own.
//
//	What the client is told is fixed, and what gel said goes to the log. A
//	client has no use for the error of a database it cannot reach, and the
//	message carries the host, the branch and sometimes the user the reporter
//	connected as.
//
//	The record holds the request it failed for, since 2026-12-11: it
//	held the error alone, and which request it was had to be guessed from the
//	time of the access line beside it.
//
// @implements SR_65@1.2.1, SR_67@1.2.1
func sourceGone(c *fiber.Ctx, route string, err error) error {

	model.GetLogger().Error(route+": cannot read the source",
		"request", c.Method()+" "+c.OriginalURL(), "error", err.Error())
	return c.Status(503).SendString("the data source cannot be read")
}

// readFailed answers the request if err is a failed read, and nil if it is not.
//
//	The three handlers that build a trace carry on past an error and log it,
//	which is right for the one they were written for: cloneTree reports a cycle
//	in the requirements, and a table built from what could be cloned is still
//	worth serving - see Test_GetRequirements_CloneError.
//
//	It is wrong for the other one. Since 2026-10-12 the same channel also
//	carries "the instance cannot be reached", and carrying on past that answers
//	an empty table with status 200 - which is exactly what a client cannot tell
//	from a release that holds nothing.
//
//	nil means "not a read error, go on" and is the reason this returns an error
//	rather than sending one: a helper that sent the 422 itself and returned what
//	SendString returns was tried on 2026-10-08 and returned nil on success, so
//	every caller read "no error" and wrote its table under the status. See
//	missingQuery.
//
// @implements SR_65@1.2.1
func readFailed(c *fiber.Ctx, route string, err error) error {

	var failed *model.ReadError
	if errors.As(err, &failed) {
		return sourceGone(c, route, err)
	}

	model.GetLogger().Info(route + ": " + err.Error())
	return nil
}
