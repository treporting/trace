package routers

import (
	"github.com/gofiber/fiber/v2"

	model "github.com/treporting/trace/storage"
)

// LogRefusals records every request answered 422, with the request and the
// reason it was given.
//
//	Middleware, before the ones that refuse, so that it sees their answers
//	too. The access line of the request says 422 and the query, and nothing
//	of why: the reason is the body, which it does not log. Until 2026-12-11
//	a refusal could be read from the log only as "Unprocessable Entity".
//
// @implements SR_67@1.2.1
func LogRefusals(c *fiber.Ctx) error {

	err := c.Next()
	if c.Response().StatusCode() == fiber.StatusUnprocessableEntity {
		model.GetLogger().Warn("refused",
			"request", c.Method()+" "+c.OriginalURL(), "reason", string(c.Response().Body()))
	}
	return err
}
