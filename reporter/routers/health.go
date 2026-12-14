package routers

import (
	"github.com/gofiber/fiber/v2"
)

// swagger:operation Get /health health getHealth
// Check if the service is running.
// Answers 200 with the body "ok".
// ---
// responses:
//
//	'200':
//	  description: the service answers, with the body "ok"
//
// @implements SR_66@1.3.1
func GetHealth(c *fiber.Ctx) error {
	c.Status(200)
	return c.SendString("ok")
}
