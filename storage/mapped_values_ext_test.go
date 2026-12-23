//go:build unit

package storage_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// the json names of a type's fields
func jsonNames(t reflect.Type) map[string]bool {
	names := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			names[name] = true
		}
	}
	return names
}

// a requirement of the generated tree as the storage hands it, as json
func aRequirementAsHanded(t *testing.T) (*storage.EdgedbRequirement, map[string]any) {
	t.Helper()

	freshData(t, "tiny")
	roots, err := storage.Data.Tree(storage.FilterTrace{Organization: "organization-1", RProject: "rproject-1.1", Release: "release-1.1.1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range roots {
		if r.Status != "" && r.MStatus != "" && r.Status != r.MStatus {
			data, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			var handed map[string]any
			if err := json.Unmarshal(data, &handed); err != nil {
				t.Fatal(err)
			}
			return r, handed
		}
	}
	t.Fatal("no requirement whose status as read differs from its mapped one")
	return nil, nil
}

// an object handed whole: its value as read stands under its own name, e.g.
// status
//
// @implements TC_56@1.1.1
func Test_AnObjectHandsItsValueAsReadUnderItsName(t *testing.T) {

	r, handed := aRequirementAsHanded(t)
	if handed["status"] != r.Status {
		t.Errorf("%s hands status %v, the value as read is %q", r.ObjectKey, handed["status"], r.Status)
	}
	if handed["object_key"] != r.ObjectKey || handed["level"] != r.Level {
		t.Errorf("%s is not handed whole: %v", r.ObjectKey, handed)
	}
}

// an object handed whole: its mapped value stands beside it under the name
// with an m in front, e.g. mstatus
//
//	For one object as handed, and for every type the storage hands with
//	mapped values: no m-name without the name it maps.
//
// @implements TC_57@1.1.1
func Test_AnObjectHandsItsMappedValueBesideIt(t *testing.T) {

	r, handed := aRequirementAsHanded(t)
	if handed["mstatus"] != r.MStatus {
		t.Errorf("%s hands mstatus %v, the mapped value is %q", r.ObjectKey, handed["mstatus"], r.MStatus)
	}

	mapped := 0
	for _, of := range []any{storage.EdgedbRequirement{}, storage.EdgedbTest{}, storage.EdgedbTestresult{}} {
		typ := reflect.TypeOf(of)
		names := jsonNames(typ)
		for name := range names {
			read, isMapped := strings.CutPrefix(name, "m")
			if !isMapped || !names[read] {
				continue
			}
			mapped++
		}
		for _, value := range []string{"status", "function", "feature", "priority", "safety", "platform_launch"} {
			if names["m"+value] && !names[value] {
				t.Errorf("%s hands m%s without %s", typ.Name(), value, value)
			}
			if names[value] && !names["m"+value] {
				t.Errorf("%s hands %s without m%s beside it", typ.Name(), value, value)
			}
		}
	}
	if mapped == 0 {
		t.Fatal("no mapped value in any type; the rest would pass on nothing")
	}
}
