package storage_test

import (
	"fmt"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

//
// Does the generated data fit the identity the schema declares?
//
//	Each of the nine types in default.gel carries one exclusive constraint,
//	and that constraint is the object's identity: two objects agreeing on it
//	are one object to the database, and the second insert is rejected with a
//	ConstraintViolationError, and the run that writes the data stops there - so
//	a collision is not a warning, it is the end of the run.
//
//	Nothing held this until 2026-10-12, and the constraint of Requirement,
//	Testcase and Testresult was missing .library. One requirement delivered in
//	several libraries is several objects - same module, same revision, same
//	release, same object_id, and a status that matured between the deliveries -
//	so 3600 of 23510 requirement keys on small stood for more than one object.
//	Measured by reading the constraint out of the schema, as this does, and not
//	by writing the fields out here: a field added to the constraint has to be
//	picked up without anyone remembering this file.
//

// exclusiveOf is the properties the exclusive constraint of a type names, in
// the order default.gel writes them.
//
//	The type's own braces are counted, because the links inside it open braces
//	of their own - the same walk schemaOf does.
func exclusiveOf(t *testing.T, typeName string) []string {
	t.Helper()

	found := regexp.MustCompile(`constraint (?:std::)?exclusive on \(\((.+?)\)\)`).
		FindStringSubmatch(storage.BlockOf(t, typeName))
	if found == nil {
		t.Fatalf("type %s declares no exclusive constraint", typeName)
	}

	var names []string
	for _, part := range strings.Split(found[1], ",") {
		names = append(names, strings.TrimPrefix(strings.TrimSpace(part), "."))
	}
	return names
}

// keyOf is the value of those properties on one object, read through the gel
// tags so that the schema's names are the only names written down.
func keyOf(t *testing.T, object any, properties []string) string {
	t.Helper()

	value := reflect.ValueOf(object)
	if value.Kind() == reflect.Pointer {
		value = value.Elem()
	}

	byTag := map[string]reflect.Value{}
	for i := 0; i < value.NumField(); i++ {
		if tag := value.Type().Field(i).Tag.Get("gel"); tag != "" {
			byTag[tag] = value.Field(i)
		}
	}

	parts := make([]string, 0, len(properties))
	for _, name := range properties {
		field, known := byTag[name]
		if !known {
			t.Fatalf("the constraint names %q and %T has no gel tag for it",
				name, object)
		}
		parts = append(parts, fmt.Sprintf("%v", field.Interface()))
	}
	return strings.Join(parts, "|")
}

// every object the generator sends is its own object to the database
//
//	On "small" and not on "tiny": tiny collided too, on 1 requirement key and
//	74 testcase keys, but small is where a library carries several deliveries
//	of one requirement and the count is worth reading.
func Test_TheGeneratedDataFitsTheExclusiveConstraints(t *testing.T) {

	freshData(t, "small")

	//	exactly what the generator's run sends
	//
	//	insertObjectsForRequirementsTestcasesTestresults walks the flat list
	//	SyntheticData.Requirements, skips the ones with no object key, and
	//	sends each requirement's TestedBy and their ResultOf below it. A
	//	testcase reachable from two requirements is sent once, so it is
	//	counted once here.
	requirementProperties := exclusiveOf(t, "Requirement")
	testcaseProperties := exclusiveOf(t, "Testcase")
	testresultProperties := exclusiveOf(t, "Testresult")

	t.Logf("Requirement identity: %s", strings.Join(requirementProperties, ", "))

	perKind := map[string]map[string]int{
		"Requirement": {}, "Testcase": {}, "Testresult": {},
		"Component": {}, "Artifact": {}, "Baseline": {}, "System": {}, "Project": {},
	}
	seenTestcase := map[*storage.EdgedbTest]bool{}
	seenTestresult := map[*storage.EdgedbTestresult]bool{}

	for _, requirement := range storage.SyntheticData.Requirements {
		if requirement.ObjectKey == "" {
			continue
		}
		perKind["Requirement"][keyOf(t, requirement, requirementProperties)]++

		for _, testcase := range requirement.TestedBy {
			if seenTestcase[testcase] {
				continue
			}
			seenTestcase[testcase] = true
			perKind["Testcase"][keyOf(t, testcase, testcaseProperties)]++

			for _, testresult := range testcase.ResultOf {
				if seenTestresult[testresult] {
					continue
				}
				seenTestresult[testresult] = true
				perKind["Testresult"][keyOf(t, testresult, testresultProperties)]++
			}
		}
	}

	//	and the five insertObjectsAndLinks sends
	for _, component := range storage.SyntheticData.Components {
		perKind["Component"][keyOf(t, component, exclusiveOf(t, "Component"))]++
	}
	for _, artifact := range storage.SyntheticData.Artifacts {
		perKind["Artifact"][keyOf(t, artifact, exclusiveOf(t, "Artifact"))]++
	}
	for _, baseline := range storage.SyntheticData.Baselines {
		perKind["Baseline"][keyOf(t, baseline, exclusiveOf(t, "Baseline"))]++
	}
	for _, system := range storage.SyntheticData.Systems {
		perKind["System"][keyOf(t, system, exclusiveOf(t, "System"))]++
	}
	for _, project := range storage.SyntheticData.Projects {
		perKind["Project"][keyOf(t, project, exclusiveOf(t, "Project"))]++
	}

	for _, kind := range []string{"Requirement", "Testcase", "Testresult",
		"Component", "Artifact", "Baseline", "System", "Project"} {

		keys := perKind[kind]
		if len(keys) == 0 {
			t.Errorf("no %s is sent at all, so this says nothing about it", kind)
			continue
		}

		objects, collisions, worst, example := 0, 0, 0, ""
		for key, count := range keys {
			objects += count
			if count > 1 {
				collisions++
				if count > worst {
					worst, example = count, key
				}
			}
		}
		if collisions > 0 {
			t.Errorf("%s: %d of %d keys stand for more than one object, worst %d times - %s\n"+
				"the second insert of each is rejected and the run stops there",
				kind, collisions, len(keys), worst, example)
			continue
		}
		t.Logf("%-12s %7d objects, every one its own key", kind, objects)
	}
}

// a type is declared with a bare name
//
//	Inside "module default { ... }" the declaration is "type Requirement", and
//	the server refuses "type default::Requirement" with "EdgeQLSyntaxError:
//	fully-qualified name is not allowed in a module declaration".
//
//	Requirement carried the qualified form from the day the file was written
//	and nothing noticed, because nothing applied it: schemaOf tolerates both
//	with an optional group, tools/gelinserts likewise, and both gates were
//	green. It was found on 2026-10-12, the first time the schema reached a
//	server, and it was the only line in 307 the server would not take.
//
//	A reference may be qualified - "multi link testedBy: default::Testcase" is
//	fine - so this looks at declarations alone.
func Test_TheSchemaDeclaresBareNames(t *testing.T) {

	content, err := os.ReadFile("default.gel")
	if err != nil {
		t.Fatalf("default.gel: %v", err)
	}

	declarations := regexp.MustCompile(`(?m)^\s*type\s+(\S+)\s*\{`).
		FindAllStringSubmatch(string(content), -1)
	if len(declarations) == 0 {
		t.Fatal("no type declaration found in default.gel, so this proves nothing")
	}

	for _, found := range declarations {
		if strings.Contains(found[1], "::") {
			t.Errorf("default.gel declares %q; inside a module the name is bare, "+
				"and the server answers EdgeQLSyntaxError on the qualified form", found[1])
		}
	}
	t.Logf("%d type declarations, all bare", len(declarations))
}

// every project says what kind it is and which subsystems it has
//
//	The reporter works on Organization -> RProject -> {Releases, LProjects},
//	and a reader of the database has to rebuild that shape. Nothing else in the
//	schema carries it: a Project row was a name and an organization, the names
//	are flat since 2026-10-11, and working it out over the baselines is
//	ambiguous - a library baseline names its release, a release baseline names
//	its project, and until 2026-12-03 "R110" was the first release of every
//	vehicle project of an organization. Measured on medium before this went
//	in: all four subsystems came back as belonging to both PAA and PAB.
//
//	So category is a property and the tree is parentOf, declared both ways and
//	written one way, as on Component. This holds both against the tree the
//	generator built - the only other place that knows, and the place they are
//	read off.
func Test_EveryProjectSaysItsKindAndItsSubsystems(t *testing.T) {

	sharedHeavyData(t)

	//	what the tree says
	kind := map[string]string{}
	subsystemsOf := map[string][]string{}
	for _, organization := range storage.SyntheticData.Organizations {
		for _, rproject := range organization.RProjects {
			kind[organization.Name+"|"+rproject.Name] = "rproject"

			for _, lproject := range rproject.LProjects {
				kind[organization.Name+"|"+lproject.Name] = "lproject"
				subsystemsOf[organization.Name+"|"+rproject.Name] =
					append(subsystemsOf[organization.Name+"|"+rproject.Name], lproject.Name)
			}
		}
	}
	if len(kind) == 0 {
		t.Fatal("no project in the tree at all")
	}
	if len(storage.SyntheticData.Projects) == 0 {
		t.Fatal("no project object at all")
	}

	for _, project := range storage.SyntheticData.Projects {
		key := project.Organization + "|" + project.Name

		wantKind, known := kind[key]
		if !known {
			t.Errorf("project %s of %s is in no tree", project.Name, project.Organization)
			continue
		}
		if project.Category != wantKind {
			t.Errorf("project %s is category %q, the tree says %q",
				project.Name, project.Category, wantKind)
		}

		var named []string
		for _, subsystem := range project.ParentOf {
			named = append(named, subsystem.Name)
		}
		sort.Strings(named)

		wanted := append([]string(nil), subsystemsOf[key]...)
		sort.Strings(wanted)

		if strings.Join(named, ",") != strings.Join(wanted, ",") {
			t.Errorf("project %s names the subsystems %v, the tree says %v",
				project.Name, named, wanted)
		}
	}

	//	and the other way round, so a project the tree has and nothing made
	//	is not passed over in silence
	made := map[string]bool{}
	for _, project := range storage.SyntheticData.Projects {
		made[project.Organization+"|"+project.Name] = true
	}
	for key := range kind {
		if !made[key] {
			t.Errorf("the tree has project %s and no object was made for it", key)
		}
	}

	//	the link is written one way only, as the schema says
	for _, project := range storage.SyntheticData.Projects {
		if len(project.ChildOf) > 0 {
			t.Errorf("project %s carries childOf, which is the same link said twice",
				project.Name)
		}
		if project.Category == "lproject" && len(project.ParentOf) > 0 {
			t.Errorf("subsystem %s names subsystems of its own", project.Name)
		}
	}

	//	and every subsystem is named by exactly one vehicle project - the
	//	question the baselines could not answer
	namedBy := map[string][]string{}
	for _, project := range storage.SyntheticData.Projects {
		for _, subsystem := range project.ParentOf {
			key := subsystem.Organization + "|" + subsystem.Name
			namedBy[key] = append(namedBy[key], project.Name)
		}
	}
	for key, want := range kind {
		if want != "lproject" {
			continue
		}
		if len(namedBy[key]) != 1 {
			t.Errorf("subsystem %s is named by %v, want exactly one vehicle project",
				key, namedBy[key])
		}
	}
	t.Logf("%d projects, every one with its kind and its subsystems",
		len(storage.SyntheticData.Projects))
}
