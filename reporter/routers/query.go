package routers

import (
	"github.com/gofiber/fiber/v2"
)

// missingQuery is the first of these keys the request leaves empty, or "".
//
//	The keys a route cannot answer without, as against the filters it can. The
//	difference was written in the swagger blocks and nowhere else: fifty-nine
//	parameters said "required: true" and two of them were checked, format and
//	source. Everything else came back as a silent empty answer - five of six
//	configuration routes answer null without an organization, and the maturity
//	routes answer a header with no rows.
//
//	"*" counts as present, and that is the point of it. The five scope keys are
//	how the viewer bootstraps: it starts them all at "*", asks /configuration,
//	and adopts the names that come back. So "every one of them" is said with a
//	star and never by leaving the key out - one meaning, one spelling, and the
//	required check and the filter rule do not have to agree about empty.
//
//	It answers the key and does not answer the request. A first version sent
//	the 422 itself and returned what SendString returns, which is nil when it
//	succeeds - so `if err != nil` was false at every call site, the handler
//	carried on, and the table was written under a 422 status. The caller sends
//	the answer, so there is no nil to misread.
//
//	tools/swaggerkeys reads these calls and holds each swagger block to them: a
//	key marked required and not named here, or named here and not marked, fails
//	the gate.
//
// @implements SR_62@1.2.1, SR_109@2.1.1
func missingQuery(c *fiber.Ctx, keys ...string) string {

	for _, key := range keys {
		if c.Query(key) == "" {
			return key
		}
	}

	return ""
}
