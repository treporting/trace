//go:build (unit || integration) && perf

// What a store hands back, compared with the same data set in memory: for
// the tests of each store, sqlite and gel.
package main

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/treporting/trace/storage"
)

// the data set of the size in memory, as the source the reporter answers from
// when it generates the data itself
func memoryOf(t *testing.T, format string) storage.Source {
	t.Helper()

	data, err := generated(format, "")
	if err != nil {
		t.Fatal(err)
	}
	was := storage.SyntheticData
	storage.SyntheticData = data
	t.Cleanup(func() { storage.SyntheticData = was })
	return storage.Memory{}
}

// sameAnswers compares what two sources hand back, every read of every scope,
// each as its json: the objects and the links they carry
//
//	One read at a time and compared at once, so that a large data set is not
//	held twice as text. With inAnyOrder every list is compared as a set: a
//	gel branch hands the objects back in an order of its own.
func sameAnswers(t *testing.T, want, got storage.Source, inAnyOrder bool) {
	t.Helper()

	compare := func(name string, read func(storage.Source) (any, error)) {
		t.Helper()
		text := func(source storage.Source) string {
			t.Helper()
			answer, err := read(source)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			data, err := json.Marshal(answer)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if inAnyOrder {
				return sortedJSON(t, data)
			}
			return string(data)
		}
		if w, g := text(want), text(got); w != g {
			t.Errorf("%s: %d bytes, from memory %d bytes, first apart at\n  %s\n  from memory\n  %s",
				name, len(g), len(w), around(g, apart(w, g)), around(w, apart(w, g)))
		}
	}

	compare("Counts", func(s storage.Source) (any, error) { return s.Counts() })
	compare("Hierarchy", func(s storage.Source) (any, error) { return s.Hierarchy() })
	compare("Projects", func(s storage.Source) (any, error) { return s.Projects() })
	compare("Baselines", func(s storage.Source) (any, error) { return s.Baselines() })
	compare("Components", func(s storage.Source) (any, error) { return s.Components() })

	organizations, err := want.Hierarchy()
	if err != nil {
		t.Fatal(err)
	}
	for _, organization := range organizations {
		o := organization.Name
		compare("Systems "+o, func(s storage.Source) (any, error) { return s.Systems(o) })
		compare("Artifacts "+o, func(s storage.Source) (any, error) { return s.Artifacts(o) })
		for _, rproject := range organization.RProjects {
			rp := rproject.Name
			compare("Header "+rp, func(s storage.Source) (any, error) { return s.Header(o, rp) })
			compare("LevelCounts "+rp, func(s storage.Source) (any, error) { return s.LevelCounts(o, rp) })
			for _, release := range rproject.Releases {
				scope := storage.FilterTrace{Organization: o, RProject: rp, Release: release.Name}
				at := rp + " " + release.Name
				compare("Roots "+at, func(s storage.Source) (any, error) { return s.Roots(scope) })
				compare("Tree "+at, func(s storage.Source) (any, error) { return s.Tree(scope) })
				compare("Hazards "+at, func(s storage.Source) (any, error) { return s.Hazards(scope) })
				compare("Normatives "+at, func(s storage.Source) (any, error) { return addressed(s.Normatives(scope)) })
			}
		}
	}
}

// addressedClause is a clause with the keys of the requirements addressing
// it: the json of a clause leaves that link out
//
//	The key alone: gel reads no more of a requirement a clause names, and the
//	key tells the requirements of a release apart.
type addressedClause struct {
	Clause      *storage.EdgedbNormative
	AddressedBy []string
}

// addressed are the clauses, each with the requirements addressing it
func addressed(clauses []*storage.EdgedbNormative, err error) (any, error) {

	all := make([]addressedClause, 0, len(clauses))
	for _, clause := range clauses {
		keys := []string{}
		for _, requirement := range clause.Requirements {
			keys = append(keys, requirement.ObjectKey)
		}
		all = append(all, addressedClause{Clause: clause, AddressedBy: keys})
	}
	return all, err
}

// apart is the first byte at which two texts differ
func apart(a, b string) int {
	at := 0
	for at < len(a) && at < len(b) && a[at] == b[at] {
		at++
	}
	return at
}

// around is the text near a byte, for a message
func around(text string, at int) string {
	from, to := max(at-120, 0), min(at+120, len(text))
	return text[from:to]
}

// sortedJSON is a json text with the elements of every list in the order of
// their own text, from the innermost list out
func sortedJSON(t *testing.T, data []byte) string {
	t.Helper()

	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	var sorted func(v any) any
	sorted = func(v any) any {
		switch v := v.(type) {
		case map[string]any:
			for key, inner := range v {
				v[key] = sorted(inner)
			}
		case []any:
			texts := make([]string, len(v))
			for i, inner := range v {
				text, _ := json.Marshal(sorted(inner))
				texts[i] = string(text)
			}
			slices.Sort(texts)
			out := make([]any, len(texts))
			for i, text := range texts {
				out[i] = json.RawMessage(text)
			}
			return out
		}
		return v
	}
	text, err := json.Marshal(sorted(value))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}
