package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// an operation of the REST API as rest-api-trace.json names it: its method, its path,
// the query keys it names, and, where its path has a variable, the values the
// variable takes
type apiOperation struct {
	method string
	path   string
	keys   []string
	kinds  []string
}

// operationsOf is every operation rest-api-trace.json names, in the order of its
// paths and methods.
//
//	A path with a variable - /import/{kind} - is one operation of the API and
//	several handlers of the reporter, one per kind; the values of the
//	variable are its enum.
func operationsOf(file string) ([]apiOperation, error) {

	data, err := os.ReadFile(filepath.Clean(file))
	if err != nil {
		return nil, err
	}

	type parameter struct {
		Name   string `json:"name"`
		In     string `json:"in"`
		Schema struct {
			Enum []string `json:"enum"`
		} `json:"schema"`
	}
	var api struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(data, &api); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}

	var operations []apiOperation
	for _, path := range sortedKeys(api.Paths) {
		item := api.Paths[path]

		var kinds []string
		if raw, ok := item["parameters"]; ok {
			var shared []parameter
			if err := json.Unmarshal(raw, &shared); err != nil {
				return nil, fmt.Errorf("%s: parameters of %s: %w", file, path, err)
			}
			for _, p := range shared {
				if p.In == "path" {
					kinds = append(kinds, p.Schema.Enum...)
				}
			}
		}

		for _, method := range []string{"get", "put", "post", "delete", "patch"} {
			raw, ok := item[method]
			if !ok {
				continue
			}
			var operation struct {
				Parameters []parameter `json:"parameters"`
			}
			if err := json.Unmarshal(raw, &operation); err != nil {
				return nil, fmt.Errorf("%s: %s %s: %w", file, method, path, err)
			}
			keys := []string{}
			for _, p := range operation.Parameters {
				if p.In == "query" {
					keys = append(keys, p.Name)
				}
			}
			sort.Strings(keys)
			operations = append(operations, apiOperation{method, path, keys, kinds})
		}
	}
	return operations, nil
}

// pathVariable is a variable of a path, {kind}.
var pathVariable = regexp.MustCompile(`\{[^}/]+\}`)

// againstAPI holds the handlers of the API against the operations of
// rest-api-trace.json, and answers what does not agree, one line each.
//
//	Each operation is served, each handler serves one, and the query keys
//	an operation reads are exactly those rest-api-trace.json names for it. Where
//	one operation has several handlers - one per value of its path variable
//	- their keys together are the operation's, the values they serve are
//	those of the variable, and no handler reads a key the operation does not
//	name. The keys a handler reads are its documented ones, which main holds
//	it to.
func againstAPI(handlers []handler, apiHandlers map[string]bool, operations []apiOperation) []string {

	type served struct {
		reads  map[string]bool
		values map[string]bool
		by     []string
	}
	serving := map[int]*served{}
	var faults []string

	for _, h := range handlers {
		if !apiHandlers[h.name] || !h.swagger {
			continue
		}
		method := strings.ToLower(h.method)

		found := -1
		value := ""
		for i, op := range operations {
			if op.method != method {
				continue
			}
			if op.path == h.path {
				found = i
				break
			}
			if !pathVariable.MatchString(op.path) {
				continue
			}
			if m := regexp.MustCompile(pathPattern(op.path)).FindStringSubmatch(h.path); m != nil {
				found, value = i, m[1]
				break
			}
		}
		if found < 0 {
			faults = append(faults, fmt.Sprintf("%s:%d: %s serves %s %s, which rest-api-trace.json does not name",
				h.file, h.line, h.name, strings.ToUpper(method), h.path))
			continue
		}

		s := serving[found]
		if s == nil {
			s = &served{reads: map[string]bool{}, values: map[string]bool{}}
			serving[found] = s
		}
		s.by = append(s.by, h.name)
		for _, key := range h.reads {
			s.reads[key] = true
		}
		if value != "" {
			s.values[value] = true
		}

		op := operations[found]
		if extra := missingFrom(h.reads, op.keys); len(extra) > 0 {
			faults = append(faults, fmt.Sprintf("%s:%d: %s reads what rest-api-trace.json does not name for %s %s: %s",
				h.file, h.line, h.name, strings.ToUpper(op.method), op.path, strings.Join(extra, ", ")))
		}
	}

	for i, op := range operations {
		name := strings.ToUpper(op.method) + " " + op.path
		s := serving[i]
		if s == nil {
			faults = append(faults, fmt.Sprintf("rest-api-trace.json: %s, which no handler serves", name))
			continue
		}
		if unread := missingFrom(op.keys, sortedKeys(s.reads)); len(unread) > 0 {
			faults = append(faults, fmt.Sprintf("rest-api-trace.json: %s names what %s does not read: %s",
				name, strings.Join(s.by, ", "), strings.Join(unread, ", ")))
		}
		if len(op.kinds) > 0 {
			if unserved := missingFrom(op.kinds, sortedKeys(s.values)); len(unserved) > 0 {
				faults = append(faults, fmt.Sprintf("rest-api-trace.json: %s names values no handler serves: %s",
					name, strings.Join(unserved, ", ")))
			}
			if unnamed := missingFrom(sortedKeys(s.values), op.kinds); len(unnamed) > 0 {
				faults = append(faults, fmt.Sprintf("rest-api-trace.json: %s does not name values a handler serves: %s",
					name, strings.Join(unnamed, ", ")))
			}
		}
	}
	return faults
}

// pathPattern is the pattern a path with variables matches: the path itself,
// each variable one segment.
func pathPattern(path string) string {

	parts := pathVariable.Split(path, -1)
	for i := range parts {
		parts[i] = regexp.QuoteMeta(parts[i])
	}
	return "^" + strings.Join(parts, `([^/]+)`) + "$"
}
