//go:build unit

package routers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// routeKeys names, for each route, the query keys of its swagger block - no
// more, no fewer, and no route without a block.
//
//	tools/swaggerkeys holds the blocks to the keys the handlers read, so the
//	two together hold the map to the handlers.
func Test_RouteKeysAreTheSwaggerKeys(t *testing.T) {

	operation := regexp.MustCompile(`^// swagger:operation \w+ (\S+)`)
	name := regexp.MustCompile(`^//\s+- name: (\S+)`)
	in := regexp.MustCompile(`^//\s+in: (\S+)`)

	documented := map[string][]string{}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		file := entry.Name()
		if !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			continue
		}
		content, err := os.ReadFile(filepath.Clean(file))
		if err != nil {
			t.Fatal(err)
		}
		route, key := "", ""
		for _, line := range strings.Split(string(content), "\n") {
			if m := operation.FindStringSubmatch(line); m != nil {
				route = "/api/v1" + m[1]
				//	the keys of every method of a path together, as
				//	routeKeys holds them
				if _, there := documented[route]; !there {
					documented[route] = []string{}
				}
				continue
			}
			if route == "" {
				continue
			}
			if strings.HasPrefix(line, "func ") {
				route = ""
				continue
			}
			if m := name.FindStringSubmatch(line); m != nil {
				key = m[1]
			}
			if m := in.FindStringSubmatch(line); m != nil && m[1] == "query" && key != "" {
				if !slices.Contains(documented[route], key) {
					documented[route] = append(documented[route], key)
				}
				key = ""
			}
		}
	}
	if len(documented) == 0 {
		t.Fatal("no swagger block read; the comparison below says nothing")
	}

	for route, keys := range documented {
		mapped, ok := routeKeys[route]
		if !ok {
			t.Errorf("%s has a swagger block and no entry in routeKeys", route)
			continue
		}
		sort.Strings(keys)
		mapped = slices.Clone(mapped)
		sort.Strings(mapped)
		if !slices.Equal(keys, mapped) {
			t.Errorf("%s: routeKeys %v, swagger %v", route, mapped, keys)
		}
	}
	for route := range routeKeys {
		if _, ok := documented[route]; !ok {
			t.Errorf("%s is in routeKeys and has no swagger block", route)
		}
	}
}

// A key the route does not read is refused with its name, before the
// handler: nothing is read. The keys it reads pass.
//
// @implements TC_119@3.1.1
func Test_RefuseAnUnknownKey(t *testing.T) {

	for route, keys := range routeKeys {
		t.Run(route, func(t *testing.T) {

			called := false
			app := fiber.New()
			app.Use(RefuseAnUnknownKey)
			app.All(route, func(c *fiber.Ctx) error {
				called = true
				return c.SendString("read")
			})

			known := []string{}
			for _, key := range keys {
				known = append(known, key+"=x")
			}

			//	every key it reads: through to the handler
			target := route + "?" + strings.Join(known, "&")
			status, body := do(t, app, httptest.NewRequest(http.MethodGet, target, nil))
			if status != http.StatusOK || !called {
				t.Errorf("GET %s = %d (%q), want it read", target, status, body)
			}

			//	one more, which it does not read: refused, with its name
			for _, unknown := range []string{"does-not-exist", "source", "direction", "Format"} {
				called = false
				target := route + "?" + strings.Join(append(known, unknown+"=x"), "&")
				status, body := do(t, app, httptest.NewRequest(http.MethodGet, target, nil))
				if status != http.StatusUnprocessableEntity || body != "unknown parameter="+unknown {
					t.Errorf("GET %s = %d (%q), want 422 naming %s", target, status, body, unknown)
				}
				if called {
					t.Errorf("GET %s reached the handler", target)
				}
			}
		})
	}
}
