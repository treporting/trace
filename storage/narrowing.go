package storage

import (
	"fmt"
	"reflect"
	"slices"
)

// Narrowing is what a find of an import narrows the objects of a kind by:
// every key that is named, and no other.
//
//	Library is named or not: named empty, it is the objects of no library -
//	a release of the rproject -, and not named it narrows nothing. Every
//	other key narrows where it is not empty. Projects narrows to any of them.
type Narrowing struct {
	Organization string
	Projects     []string
	Release      string
	Library      *string
	Key          string
	Level        string
	Name         string
}

// Condition is one key of a narrowing: the property of the kind it narrows,
// and the values it may have - one, or several for the projects.
type Condition struct {
	Property string
	Values   []string
}

// ImportKind is a kind of object an import writes, finds and deletes, by the
// name rest-api-trace.json gives it, with gel's type of it and the model's.
type ImportKind struct {
	Name string
	Gel  string
	Type reflect.Type
}

// ImportKinds are the kinds of rest-api-trace.json's /import/{kind}.
//
//	testcases and testprocedures are one type of the model, EdgedbTest, and
//	two types of gel: the level of a test says which, see isProcedure.
var ImportKinds = []ImportKind{
	{"projects", "Project", reflect.TypeOf(EdgedbProject{})},
	{"systems", "System", reflect.TypeOf(EdgedbSystem{})},
	{"baselines", "Baseline", reflect.TypeOf(EdgedbBaseline{})},
	{"components", "Component", reflect.TypeOf(EdgedbComponent{})},
	{"artifacts", "Artifact", reflect.TypeOf(EdgedbArtifact{})},
	{"requirements", "Requirement", reflect.TypeOf(EdgedbRequirement{})},
	{"testcases", "Testcase", reflect.TypeOf(EdgedbTest{})},
	{"testprocedures", "Testprocedure", reflect.TypeOf(EdgedbTest{})},
	{"testresults", "Testresult", reflect.TypeOf(EdgedbTestresult{})},
	{"hazards", "Hazard", reflect.TypeOf(EdgedbHazard{})},
	{"normatives", "Normative", reflect.TypeOf(EdgedbNormative{})},
	{"code", "Code", reflect.TypeOf(EdgedbCode{})},
	{"head", "Header", reflect.TypeOf(EdgedbHeader{})},
}

// ImportKindNamed is the kind of that name, and whether there is one.
func ImportKindNamed(name string) (ImportKind, bool) {

	for _, kind := range ImportKinds {
		if kind.Name == name {
			return kind, true
		}
	}
	return ImportKind{}, false
}

// narrowingKeys are the keys of a narrowing, in the order of rest-api-trace.json,
// each with the property it narrows.
var narrowingKeys = []struct{ key, property string }{
	{"organization", "organization"},
	{"project", "project"},
	{"release", "release"},
	{"library", "library"},
	{"key", "object_key"},
	{"level", "level"},
	{"name", "name"},
}

// Narrows are the keys a kind is narrowed by: those whose property it has.
func (k ImportKind) Narrows() []string {

	var keys []string
	for _, each := range narrowingKeys {
		if k.has(each.property) {
			keys = append(keys, each.key)
		}
	}
	return keys
}

func (k ImportKind) has(property string) bool {

	for i := 0; i < k.Type.NumField(); i++ {
		field := k.Type.Field(i)
		if field.Tag.Get("gel") == property && field.Type.Kind() == reflect.String {
			return true
		}
	}
	return false
}

// Conditions are the keys of the narrowing that are named, each with the
// property of the kind it narrows; a key named that the kind does not have
// is an error.
func (n Narrowing) Conditions(k ImportKind) ([]Condition, error) {

	named := map[string][]string{}
	if n.Organization != "" {
		named["organization"] = []string{n.Organization}
	}
	if len(n.Projects) > 0 {
		named["project"] = n.Projects
	}
	if n.Release != "" {
		named["release"] = []string{n.Release}
	}
	if n.Library != nil {
		named["library"] = []string{*n.Library}
	}
	if n.Key != "" {
		named["key"] = []string{n.Key}
	}
	if n.Level != "" {
		named["level"] = []string{n.Level}
	}
	if n.Name != "" {
		named["name"] = []string{n.Name}
	}
	narrows := k.Narrows()
	var conditions []Condition
	for _, each := range narrowingKeys {
		values, there := named[each.key]
		if !there {
			continue
		}
		if !slices.Contains(narrows, each.key) {
			return nil, fmt.Errorf("%s are not narrowed by %s", k.Name, each.key)
		}
		conditions = append(conditions, Condition{Property: each.property, Values: values})
	}
	return conditions, nil
}

// sliceOf is the slice all points at, where it is one of the kind's type.
func sliceOf(k ImportKind, all any) (reflect.Value, error) {

	pointer := reflect.ValueOf(all)
	if pointer.Kind() != reflect.Pointer || pointer.Elem().Kind() != reflect.Slice ||
		pointer.Elem().Type().Elem() != k.Type {
		return reflect.Value{}, fmt.Errorf("%T is no pointer to a slice of %s", all, k.Type.Name())
	}
	return pointer.Elem(), nil
}
