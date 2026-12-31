package routers

import (
	"sync"

	model "github.com/treporting/trace/storage"

	"github.com/gofiber/fiber/v2"
)

// what the build stamped into this binary
//
//	Set at link time: go build -ldflags "-X github.com/treporting/trace/reporter/routers.revision=... -X ...built=..."
//	Both default to "unknown" rather than to the empty string, so a build that
//	forgot the flags says so instead of looking like an api that does not carry
//	the information - the viewer leaves an empty value out, and that is the one
//	thing this route exists to prevent.
//
//	revision is what the build was made of and not which commit was checked
//	out, so it carries a "-dirty" where the two differ - the build
//	passes what revision.sh says: the library of trace where the build is
//	made of one, the commit otherwise. A plain commit name for a build
//	taken from a modified tree is a number nobody can check anything against,
//	which is what the viewer's foot showed on 2026-10-10.
//
//	go stamps vcs.revision into a binary of its own accord since 1.18, and it
//	cannot where the build has no repository to read, e.g. a container that
//	is handed the sources alone.
var (
	revision = "unknown"
	built    = "unknown"
)

// the library of trace the build was made of, stamped like revision
//
//	-X github.com/treporting/trace/reporter/routers.tag=..., from tag.sh:
//	the library where the build is made of exactly one, and empty otherwise.
//	revision answers the same library in the one case and the commit in the
//	other, which a reader cannot tell apart; the tag can be.
//
//	Empty and not "unknown" where nothing is stamped, so it is not stamped()
//	as revision and built are: empty is the answer "no library", and a build
//	that forgot the flag shows what a build of a commit shows - the version
//	of the viewer with the revision.
//
// @implements SR_122@1.1.1
var tag = ""

// stamped is a value the build stamped, "unknown" where it stamped nothing
//
//	The defaults above hold only where the flag is left out: -X with an empty
//	value - a REVISION= or a --build-arg REVISION= - stamps the empty string
//	over them, and the version answered "" until 2026-12-09.
//
// @implements SR_48@2.2.1
func stamped(value string) string {
	if value == "" {
		return "unknown"
	}
	return value
}

// the build, as this service knows it
// swagger:model
type buildInfo struct {
	Service  string `json:"service"`
	Revision string `json:"revision"`
	//	the library the build was made of, empty where it was made of none -
	//	the key is there either way, so empty says "no library"
	Tag   string `json:"tag"`
	Built string `json:"built"`

	//	which data this process answers from
	//
	//	    mem=medium          generated, and which preset
	//	    file=/data/x.json   read from that json
	//	    db:testdata         read from that branch, per request
	//
	//	Here because it cannot be read off the running service any other way.
	//	A reporter on a branch and one on a generated tree answer the same
	//	nineteen routes with the same data - that is what they were held to on
	//	2026-10-12 - so nothing in an answer says which one is being asked, and
	//	the difference is four seconds a request against forty milliseconds.
	//
	//	It is asked of the source and not of the startup options, so it names
	//	what is actually being read. See Source.Describe.
	Data string `json:"data"`

	//	how many objects of each type the data holds, once it is there
	//
	//	Left out while the data is pending and where the source could not be
	//	counted. Since 2026-10-22, the user's wish.
	Counts *model.ObjectCounts `json:"counts,omitempty"`
}

// the counts, taken once
//
//	The data does not change while the process runs - a new live state is a
//	new process - so the first answer after the data is there counts, and
//	every later one reads what it counted. A count that failed is not kept:
//	the next request tries again.
var (
	countsMutex sync.Mutex
	countsTaken *model.ObjectCounts
)

func objectCounts() *model.ObjectCounts {

	countsMutex.Lock()
	defer countsMutex.Unlock()
	if countsTaken == nil {
		if counts, err := model.Data.Counts(); err == nil {
			countsTaken = &counts
		}
	}
	return countsTaken
}

// the name this service answers under, in the route and in the startup line
const service = "reporter-trace"

// BuildLine is what the service logs about itself when it starts.
//
//	The same two values the route answers, out of the same two variables, so
//	the log and the route cannot come to disagree. server.go carried
//	a "v1.4" of its own until 2026-10-10 - a third version of
//	the version, set by hand, and last touched whenever.
func BuildLine() string {

	return service + " " + stamped(revision) + ", built " + stamped(built)
}

// swagger:operation Get /version version getVersion
// Get the revision and the build time of this service.
// ---
// responses:
//
//	'200':
//	  description: the revision this binary was built from, when, which data it answers from and how many objects of each type it holds
//	  schema:
//	    "$ref": "#/definitions/buildInfo"
//
// @implements SR_48@2.2.1, SR_49@1.2.1, SR_97@2.1.1, SR_122@1.1.1
func GetVersion(c *fiber.Ctx) error {

	//	"pending" rather than what the source would say
	//
	//	This route is let through while the data is still being filled - it is
	//	what a client asks when nothing else answers - so it must not read
	//	model.Data: the filling assigns it at the end, and reading an interface
	//	value while it is assigned is a race. The word is the answer as well,
	//	because what this route is for is saying which data the process serves,
	//	and the honest answer during that time is "none yet".
	data := "pending"
	var counts *model.ObjectCounts
	if !model.DataIsPending() {
		data = model.Data.Describe()
		counts = objectCounts()
	}

	return c.Status(200).JSON(buildInfo{
		Service:  service,
		Data:     data,
		Counts:   counts,
		Revision: stamped(revision),
		Tag:      tag,
		Built:    stamped(built),
	})
}
