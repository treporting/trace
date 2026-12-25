package storage

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/geldata/gel-go/geltypes"
)

// The objects of an import as they go over the REST API, a list per type:
// every field a store keeps, by its gel name, and the id.
//
//	Not the json of the types. That is what the reporter answers its clients,
//	and it leaves out what no client reads: the id, the digest of a test or a
//	piece of code, is_root. An import that went by it would arrive without
//	them, and the next run would find no digest to compare with.
//
//	A link is no field here - a slice of objects of the model is sent as
//	pairs of objects by their ids, see Link.

// Link is a link of an import: its two ends, each by its id.
type Link struct {
	From End `json:"from"`
	To   End `json:"to"`
}

// ImportCount is how many objects or links a call of an import wrote or
// deleted.
type ImportCount struct {
	Count int `json:"count"`
}

// End is an end of a link: an object, of which the id is all a link needs.
type End struct {
	ID geltypes.UUID `json:"id"`
}

// MarshalStored is a list of objects as the REST API carries it.
func MarshalStored[T any](objects []T) ([]byte, error) {

	all := make([]map[string]any, 0, len(objects))
	for _, object := range objects {
		value := reflect.Indirect(reflect.ValueOf(object))
		if value.Kind() != reflect.Struct {
			return nil, fmt.Errorf("%T is no object of the model", object)
		}
		fields := map[string]any{}
		for i := 0; i < value.NumField(); i++ {
			if name, stored := storedName(value.Type().Field(i)); stored {
				fields[name] = value.Field(i).Interface()
			}
		}
		if baseline, ok := value.Interface().(EdgedbBaseline); ok && len(baseline.ChildOf) > 0 {
			fields["childOf"] = releasesOnTheWire(baseline.ChildOf)
		}
		all = append(all, fields)
	}
	return json.Marshal(all)
}

// UnmarshalStored is the list of objects the REST API carried.
//
//	A field it names that the type does not have is refused: a client of
//	another version would otherwise lose it without a word.
func UnmarshalStored[T any](data []byte) ([]T, error) {

	var objects []T
	if err := UnmarshalStoredInto(data, &objects); err != nil {
		return nil, err
	}
	return objects, nil
}

// UnmarshalStoredInto reads the list of objects the REST API carried into
// all, a pointer to a slice of objects of the model or of pointers to them.
func UnmarshalStoredInto(data []byte, all any) error {

	slice := reflect.ValueOf(all)
	if slice.Kind() != reflect.Pointer || slice.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("%T is no pointer to a slice", all)
	}
	var list []map[string]json.RawMessage
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	objects := reflect.MakeSlice(slice.Elem().Type(), len(list), len(list))
	for n, fields := range list {
		value := objects.Index(n)
		if value.Kind() == reflect.Pointer {
			value.Set(reflect.New(value.Type().Elem()))
			value = value.Elem()
		}
		if value.Kind() != reflect.Struct {
			return fmt.Errorf("%s is no object of the model", value.Type())
		}
		known := 0
		if raw, there := fields["childOf"]; there && value.Type() == reflect.TypeOf(EdgedbBaseline{}) {
			releases, err := releasesOffTheWire(raw)
			if err != nil {
				return fmt.Errorf("EdgedbBaseline.childOf: %w", err)
			}
			value.FieldByName("ChildOf").Set(reflect.ValueOf(releases))
			known++
		}
		for i := 0; i < value.NumField(); i++ {
			name, stored := storedName(value.Type().Field(i))
			raw, there := fields[name]
			if !stored || !there {
				continue
			}
			known++
			if err := json.Unmarshal(raw, value.Field(i).Addr().Interface()); err != nil {
				return fmt.Errorf("%s.%s: %w", value.Type().Name(), name, err)
			}
		}
		if known != len(fields) {
			return fmt.Errorf("%s: %d fields not known", value.Type().Name(), len(fields)-known)
		}
	}
	slice.Elem().Set(objects)
	return nil
}

// releaseOnTheWire is a release a library is delivered into, as the REST
// API carries it in the childOf of the library: by its name.
type releaseOnTheWire struct {
	Name string `json:"name"`
}

// releasesOnTheWire are the releases of a library found, by their names.
//
//	The one link a baseline carries over the REST API, and only as found:
//	the extractor asks whether a library is kept in the release it reads it
//	for. Written, a link goes as a pair of ids, see Link.
//
// @implements SR_56@1.1.1
func releasesOnTheWire(releases []*EdgedbBaseline) []releaseOnTheWire {

	names := make([]releaseOnTheWire, 0, len(releases))
	for _, release := range releases {
		names = append(names, releaseOnTheWire{Name: release.Name})
	}
	return names
}

// releasesOffTheWire are the releases of a library as the REST API carried
// them.
//
// @implements SR_56@1.1.1
func releasesOffTheWire(raw json.RawMessage) ([]*EdgedbBaseline, error) {

	var names []releaseOnTheWire
	if err := json.Unmarshal(raw, &names); err != nil {
		return nil, err
	}
	releases := make([]*EdgedbBaseline, 0, len(names))
	for _, name := range names {
		releases = append(releases, &EdgedbBaseline{Name: name.Name, Category: "release"})
	}
	return releases, nil
}

// storedName is the gel name of a field, and whether a store keeps it as a
// value: not the type's name, and not a link.
func storedName(field reflect.StructField) (string, bool) {

	name := field.Tag.Get("gel")
	if name == "" || !field.IsExported() {
		return "", false
	}
	kind := field.Type.Kind()
	if kind == reflect.Pointer || kind == reflect.Slice && field.Type.Elem().Kind() == reflect.Pointer {
		return "", false
	}
	return name, true
}

// LinkKinds are the links an import writes, by the name the REST API gives
// each, and the call of Import that writes one.
var LinkKinds = map[string]func(Import, Link) error{
	"project-project": func(s Import, l Link) error {
		return s.InsertLinkProjectProject(EdgedbProject{ID: l.From.ID}, EdgedbProject{ID: l.To.ID})
	},
	"system-project": func(s Import, l Link) error {
		return s.InsertLinkSystemProject(EdgedbSystem{ID: l.From.ID}, EdgedbProject{ID: l.To.ID})
	},
	"baseline-project": func(s Import, l Link) error {
		return s.InsertLinkBaselineProject(EdgedbBaseline{ID: l.From.ID}, EdgedbProject{ID: l.To.ID})
	},
	"baseline-baseline": func(s Import, l Link) error {
		return s.InsertLinkBaselineBaseline(EdgedbBaseline{ID: l.From.ID}, EdgedbBaseline{ID: l.To.ID})
	},
	"component-component": func(s Import, l Link) error {
		return s.InsertLinkComponentComponent(EdgedbComponent{ID: l.From.ID}, EdgedbComponent{ID: l.To.ID})
	},
	"component-requirement": func(s Import, l Link) error {
		return s.InsertLinkComponentRequirement(EdgedbComponent{ID: l.From.ID}, EdgedbRequirement{ID: l.To.ID})
	},
	"artifact-baseline": func(s Import, l Link) error {
		return s.InsertLinkArtifactBaseline(EdgedbArtifact{ID: l.From.ID}, EdgedbBaseline{ID: l.To.ID})
	},
	"artifact-system": func(s Import, l Link) error {
		return s.InsertLinkArtifactSystem(EdgedbArtifact{ID: l.From.ID}, EdgedbSystem{ID: l.To.ID})
	},
	"requirement-requirement": func(s Import, l Link) error {
		return s.InsertLinkRequirement(EdgedbRequirement{ID: l.From.ID}, EdgedbRequirement{ID: l.To.ID})
	},
	"requirement-testcase": func(s Import, l Link) error {
		return s.InsertLinkRequirementTestcase(EdgedbRequirement{ID: l.From.ID}, EdgedbTest{ID: l.To.ID})
	},
	"testprocedure-testcase": func(s Import, l Link) error {
		return s.InsertLinkTestprocedureTestcase(EdgedbTest{ID: l.From.ID}, EdgedbTest{ID: l.To.ID})
	},
	"testcase-testresult": func(s Import, l Link) error {
		return s.InsertLinkTestcaseTestresult(EdgedbTest{ID: l.From.ID}, EdgedbTestresult{ID: l.To.ID})
	},
	"requirement-code": func(s Import, l Link) error {
		return s.InsertLinkRequirementCode(EdgedbRequirement{ID: l.From.ID}, EdgedbCode{ID: l.To.ID})
	},
	"objectcode-sourcecode": func(s Import, l Link) error {
		return s.InsertLinkObjectCodeSourceCode(EdgedbCode{ID: l.From.ID}, EdgedbCode{ID: l.To.ID})
	},
	"hazard-hazard": func(s Import, l Link) error {
		return s.InsertLinkHazardHazard(EdgedbHazard{ID: l.From.ID}, EdgedbHazard{ID: l.To.ID})
	},
	"hazard-requirement": func(s Import, l Link) error {
		return s.InsertLinkHazardRequirement(EdgedbHazard{ID: l.From.ID}, EdgedbRequirement{ID: l.To.ID})
	},
	"normative-requirement": func(s Import, l Link) error {
		return s.InsertLinkNormativeRequirement(EdgedbNormative{ID: l.From.ID}, EdgedbRequirement{ID: l.To.ID})
	},
}
