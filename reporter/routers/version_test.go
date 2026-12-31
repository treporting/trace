//go:build unit

package routers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	model "github.com/treporting/trace/storage"

	"github.com/gofiber/fiber/v2"
)

// the route answers the two the build stamped, and names itself
//
//	The defaults are "unknown" and not "", because the viewer leaves an empty
//	value out of the band: an unstamped build would then look exactly like an
//	api that does not carry the information, which is the one thing this route
//	exists to prevent.
//
//	And a build stamped with a revision and a time answers those two.
//
// @implements TC_87@1.2.1
func Test_GetVersion(t *testing.T) {

	router := fiber.New()
	router.Get("/version", GetVersion)

	resp, err := router.Test(httptest.NewRequest("GET", "/version", nil), -1)
	if err != nil {
		t.Fatalf("request error = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != 200 {
		t.Fatal("Assert: received response.code = ", resp.StatusCode, " <> 200")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	var answer buildInfo
	if err := json.Unmarshal(body, &answer); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if answer.Service != "reporter-trace" {
		t.Error("Assert: service = ", answer.Service, " <> reporter-trace")
	}
	for name, value := range map[string]string{"revision": answer.Revision, "built": answer.Built} {
		if value == "" {
			t.Error("Assert: ", name, " is empty; an unstamped build has to say so")
		}
	}

	savedRevision, savedBuilt := revision, built
	t.Cleanup(func() { revision, built = savedRevision, savedBuilt })
	revision, built = "library-1.1.1.2", "2026-12-13T21:30:00Z"
	status, stamped := get(t, "/api/v1/version", GetVersion, "")
	if status != http.StatusOK {
		t.Fatalf("stamped: status %d", status)
	}
	var stampedAnswer buildInfo
	if err := json.Unmarshal([]byte(stamped), &stampedAnswer); err != nil {
		t.Fatalf("stamped: %v", err)
	}
	if stampedAnswer.Revision != revision || stampedAnswer.Built != built {
		t.Errorf("stamped with %q and %q, answers %q and %q", revision, built, stampedAnswer.Revision, stampedAnswer.Built)
	}
}

// the json keys are the ones the viewer reads
//
//	urls.js asks for this route and app-trace reads json.revision,
//	json.built and json.data. A renamed key here is an empty value there, and
//	an empty value is left out of the band - silently.
func Test_GetVersion_KeysTheViewerReads(t *testing.T) {

	raw, err := json.Marshal(buildInfo{Service: "s", Revision: "r", Built: "b", Data: "d"})
	if err != nil {
		t.Fatal(err)
	}

	var keys map[string]string
	if err := json.Unmarshal(raw, &keys); err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{"service", "revision", "tag", "built", "data"} {
		if _, ok := keys[key]; !ok {
			t.Error("Assert: the answer carries no key ", key, "; got ", keys)
		}
	}
}

// the route answers the tag the build stamped, and an empty tag where it
// stamped none
//
//	Empty and not unknown: empty is the answer "made of no library", and the
//	key is in the answer either way, so the viewer reads an empty tag rather
//	than a missing one.
//
// @implements TC_239@1.1.1, TC_240@1.1.1
func Test_GetVersion_AnswersTheTag(t *testing.T) {

	savedTag := tag
	t.Cleanup(func() { tag = savedTag })

	for _, stamped := range []string{"P053.0", ""} {
		tag = stamped
		status, body := get(t, "/api/v1/version", GetVersion, "")
		if status != http.StatusOK {
			t.Fatalf("tag %q: status %d", stamped, status)
		}
		var keys map[string]any
		if err := json.Unmarshal([]byte(body), &keys); err != nil {
			t.Fatalf("tag %q: %v", stamped, err)
		}
		if got, ok := keys["tag"]; !ok || got != stamped {
			t.Errorf("stamped with tag %q, answers %v (present %v)", stamped, got, ok)
		}
	}
}

// a build stamped with nothing answers unknown, in the route and in the log
//
//	-X with an empty value stamps "" over the defaults, so the defaults alone
//	do not hold it; Test_GetVersion above sees only the defaults.
//
// @implements TC_88@2.2.1
func Test_AnEmptyStampIsAnsweredAsUnknown(t *testing.T) {

	savedRevision, savedBuilt := revision, built
	t.Cleanup(func() { revision, built = savedRevision, savedBuilt })
	revision, built = "", ""

	router := fiber.New()
	router.Get("/version", GetVersion)
	resp, err := router.Test(httptest.NewRequest("GET", "/version", nil), -1)
	if err != nil {
		t.Fatalf("request error = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var answer buildInfo
	if err := json.NewDecoder(resp.Body).Decode(&answer); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if answer.Revision != "unknown" || answer.Built != "unknown" {
		t.Errorf("revision %q, built %q - want both unknown", answer.Revision, answer.Built)
	}
	if line := BuildLine(); line != service+" unknown, built unknown" {
		t.Errorf("the startup line is %q", line)
	}
}

// the startup line and the route say the same thing
//
//	server.go had a "v1.4" of its own until 2026-10-10, raised
//	by hand and by then years out of step with anything. The line is built
//	from the two variables the route answers, so a stamped build says the same
//	in the log and over http - and an unstamped one says "unknown" in both.
func Test_BuildLine_SaysWhatTheRouteSays(t *testing.T) {

	line := BuildLine()

	for name, value := range map[string]string{
		"service":  service,
		"revision": revision,
		"built":    built,
	} {
		if !strings.Contains(line, value) {
			t.Errorf("the startup line %q does not carry the %s %q", line, name, value)
		}
	}
}

// the route says which data the process answers from
//
//	The one place on a running service that says it. Two reporters of the same
//	build answer the same nineteen routes from a generated tree and from a gel
//	branch - held to that on 2026-10-12 - so no answer says which is being
//	asked, and the difference is four seconds a request against forty
//	milliseconds.
//
//	It is asked of the source and not of the startup options, which is what
//	this holds: set the source and the route follows. A reporter started
//	against an instance and silently generating a tree instead would be the
//	fault that cost an hour on 2026-10-12, and it would say "gel:" here.
//
// @implements TC_89@1.1.1, TC_90@1.1.1
func Test_GetVersion_SaysWhichDataItAnswersFrom(t *testing.T) {

	was := model.Data
	t.Cleanup(func() { model.Data = was })

	for _, tt := range []struct {
		name string
		data model.Source
		want string
	}{
		{name: "generated", data: model.Memory{From: "mem=tiny"}, want: "mem=tiny"},
		{name: "from file", data: model.Memory{From: "file=/data/x.json"}, want: "file=/data/x.json"},
		{name: "nothing said", data: model.Memory{}, want: "mem"},
	} {
		t.Run(tt.name, func(t *testing.T) {

			model.Data = tt.data

			status, body := get(t, "/api/v1/version", GetVersion, "")
			if status != http.StatusOK {
				t.Fatalf("GetVersion() = status %d, want %d", status, http.StatusOK)
			}

			var answer buildInfo
			if err := json.Unmarshal([]byte(body), &answer); err != nil {
				t.Fatalf("response is not a buildInfo: %v", err)
			}
			if answer.Data != tt.want {
				t.Errorf("data = %q, want %q", answer.Data, tt.want)
			}
		})
	}
}
