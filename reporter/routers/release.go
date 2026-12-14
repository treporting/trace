package routers

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// StarReleaseBody is what a request naming release "*" on a route that
// answers one release is told.
const StarReleaseBody = "release='*' is not allowed on this route: name one release"

// oneReleaseRoutes are the routes that answer from one release only.
//
//	They read the tree of the release named, and a star named none of them:
//	each answered 200 with nothing in it, which looks like a release without
//	data. The user's call of 2026-11-21: refused, not answered for every
//	release. GET /configuration/components does answer a star, and the
//	routes that read no release do not care what it says.
//
// @implements SR_111@1.1.1
var oneReleaseRoutes = map[string]bool{
	"/api/v1/configuration/functions":  true,
	"/api/v1/configuration/features":   true,
	"/api/v1/configuration/priorities": true,
	"/api/v1/configuration/safety":     true,
	"/api/v1/requirements/features":    true,
	"/api/v1/maturity/features":        true,
	"/api/v1/maturity/requirements":    true,
	"/api/v1/maturity/compliance":      true,
}

// RefuseAStarRelease answers 422 for a request whose release is "*" on a
// route that answers one release - see oneReleaseRoutes.
//
//	Middleware, as RefuseWhileDataIsPending is: one place to read which
//	routes take a star.
//
// @implements SR_63@2.1.1, SR_111@1.1.1
func RefuseAStarRelease(c *fiber.Ctx) error {

	if oneReleaseRoutes[c.Path()] && isStar(c.Query("release")) {
		return c.Status(422).SendString(StarReleaseBody)
	}
	return c.Next()
}

func isStar(value string) bool {
	return strings.TrimSpace(value) == "*"
}
