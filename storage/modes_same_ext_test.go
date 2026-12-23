//go:build unit

package storage_test

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"testing"

	"gorm.io/driver/sqlite"

	"github.com/treporting/trace/storage"
	"github.com/treporting/trace/storage/sqlstore"
)

// the answers of one source to every read of one scope, each as its json,
// links and all
func answersOf(t *testing.T, source storage.Source, scope storage.FilterTrace) map[string]string {
	t.Helper()

	answers := map[string]string{}
	put := func(name string, answer any, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		data, err := json.Marshal(answer)
		if err != nil {
			t.Fatal(err)
		}
		answers[name] = string(data)
	}

	organizations, err := source.Hierarchy()
	put("Hierarchy", organizations, err)
	projects, err := source.Projects()
	put("Projects", projects, err)
	baselines, err := source.Baselines()
	put("Baselines", baselines, err)
	systems, err := source.Systems(scope.Organization)
	put("Systems", systems, err)
	roots, err := source.Roots(scope)
	put("Roots", roots, err)
	components, err := source.Components()
	put("Components", components, err)
	artifacts, err := source.Artifacts(scope.Organization)
	put("Artifacts", artifacts, err)
	tree, err := source.Tree(scope)
	put("Tree", tree, err)
	hazards, err := source.Hazards(scope)
	put("Hazards", hazards, err)
	header, err := source.Header(scope.Organization, scope.RProject)
	put("Header", header, err)
	levels, err := source.LevelCounts(scope.Organization, scope.RProject)
	put("LevelCounts", levels, err)
	counts, err := source.Counts()
	put("Counts", counts, err)

	return answers
}

// the same content in memory, in a data file and in sqlite
//
//	gel is the fourth mode and needs a server; Test_RoundTrip holds what a
//	branch gives back.
func answersOfEachMode(t *testing.T) map[string]map[string]string {
	t.Helper()

	freshData(t, "tiny")
	generated := storage.SyntheticData
	scope := storage.FilterTrace{Organization: "organization-1", RProject: "rproject-1.1", Release: "release-1.1.1"}

	modes := map[string]map[string]string{}
	modes["memory"] = answersOf(t, storage.Memory{}, scope)

	path := filepath.Join(t.TempDir(), "data.json")
	if err := generated.Write(path); err != nil {
		t.Fatal(err)
	}
	storage.SyntheticData = storage.SyntheticDataModel{}
	if err := storage.SyntheticData.Read(path); err != nil {
		t.Fatal(err)
	}
	modes["file"] = answersOf(t, storage.Memory{From: "file=" + path}, scope)

	store, err := sqlstore.Open(sqlite.Open(filepath.Join(t.TempDir(), "trace.db")), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if _, err := store.Write(generated); err != nil {
		t.Fatal(err)
	}
	storage.SyntheticData = storage.SyntheticDataModel{}
	modes["sqlite"] = answersOf(t, sqlstore.Source{Store: store, Name: "sqlite"}, scope)

	return modes
}

// the shape of a json answer: its keys and the kind of each value, with the
// values themselves left out
func shapeOf(t *testing.T, answer string) string {
	t.Helper()

	var value any
	if err := json.Unmarshal([]byte(answer), &value); err != nil {
		t.Fatal(err)
	}
	var shape func(v any) any
	shape = func(v any) any {
		switch v := v.(type) {
		case map[string]any:
			out := map[string]any{}
			for key, inner := range v {
				out[key] = shape(inner)
			}
			return out
		case []any:
			//	the kinds of the elements, each kind once
			kinds := map[string]any{}
			for _, inner := range v {
				data, _ := json.Marshal(shape(inner))
				kinds[string(data)] = shape(inner)
			}
			names := make([]string, 0, len(kinds))
			for name := range kinds {
				names = append(names, name)
			}
			sort.Strings(names)
			out := []any{}
			for _, name := range names {
				out = append(out, kinds[name])
			}
			return out
		case string:
			return "string"
		case float64:
			return "number"
		case bool:
			return "bool"
		}
		return "null"
	}
	data, err := json.Marshal(shape(value))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// the same request to the storage in each mode, on the same content: the
// answers have the same form
//
// @implements TC_50@1.1.1
func Test_EachModeAnswersInTheSameForm(t *testing.T) {

	modes := answersOfEachMode(t)
	for name, answer := range modes["memory"] {
		want := shapeOf(t, answer)
		for _, mode := range []string{"file", "sqlite"} {
			if got := shapeOf(t, modes[mode][name]); got != want {
				t.Errorf("%s from %s has another form than from memory:\n%.300s\n%.300s", name, mode, got, want)
			}
		}
	}
}

// the same request to the storage in each mode, on the same content: the
// answers have the same rows
//
// @implements TC_51@1.1.1
func Test_EachModeAnswersTheSameRows(t *testing.T) {

	modes := answersOfEachMode(t)
	if len(modes["memory"]["Tree"]) < 1000 {
		t.Fatalf("the tree is %d bytes; the rest would pass on nothing", len(modes["memory"]["Tree"]))
	}
	for name, answer := range modes["memory"] {
		for _, mode := range []string{"file", "sqlite"} {
			if modes[mode][name] != answer {
				t.Errorf("%s from %s differs from memory: %d bytes against %d", name, mode, len(modes[mode][name]), len(answer))
			}
		}
	}
}
