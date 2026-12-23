//go:build unit

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// the operations of a rest-api-trace.json, and the handlers held against them
func Test_AgainstAPI_EachOperationReadsWhatItNames(t *testing.T) {

	const api = `{"paths": {
  "/things": {"get": {"parameters": [
    {"name": "organization", "in": "query"}, {"name": "level", "in": "query"}]}},
  "/import/{kind}": {
    "parameters": [{"name": "kind", "in": "path", "schema": {"enum": ["a", "b"]}}],
    "get": {"parameters": [{"name": "organization", "in": "query"}, {"name": "name", "in": "query"}]}},
  "/unserved": {"get": {}}}}`
	file := filepath.Join(t.TempDir(), "rest-api-trace.json")
	if err := os.WriteFile(file, []byte(api), 0o600); err != nil {
		t.Fatal(err)
	}
	operations, err := operationsOf(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(operations) != 3 {
		t.Fatalf("%d operations, want 3: %v", len(operations), operations)
	}

	handlers := []handler{
		//	reads one key the operation names, and one it does not
		{name: "GetThings", swagger: true, method: "Get", path: "/things", reads: []string{"organization", "stream"}},
		//	two of a path variable; together they read both keys, and c is no value of it
		{name: "GetA", swagger: true, method: "Get", path: "/import/a", reads: []string{"organization"}},
		{name: "GetC", swagger: true, method: "Get", path: "/import/c", reads: []string{"name"}},
		//	an operation rest-api-trace.json does not name
		{name: "GetOther", swagger: true, method: "Get", path: "/other"},
	}
	api2 := map[string]bool{"GetThings": true, "GetA": true, "GetC": true, "GetOther": true}

	got := strings.Join(againstAPI(handlers, api2, operations), "\n")
	for _, want := range []string{
		"GetThings reads what rest-api-trace.json does not name for GET /things: stream",
		"rest-api-trace.json: GET /things names what GetThings does not read: level",
		"rest-api-trace.json: GET /import/{kind} names values no handler serves: b",
		"rest-api-trace.json: GET /import/{kind} does not name values a handler serves: c",
		"GetOther serves GET /other, which rest-api-trace.json does not name",
		"rest-api-trace.json: GET /unserved, which no handler serves",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "/import/{kind} names what") {
		t.Errorf("the keys of /import/{kind} are read by its handlers together:\n%s", got)
	}
}
