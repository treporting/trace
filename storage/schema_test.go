package storage

// Does the schema, the insert and the Go struct still say the same thing?
//
//	They drifted once: category, source and target were written by write.go
//	without being declared in default.gel, and it was found by reading the
//	live instance rather than by anything here.
//
//	Three places have to agree, and none of them can see the others:
//
//	  default.gel                 what the database declares
//	  write.go, insert Requirement  what is sent
//	  model.go, EdgedbRequirement   what is read back
//
//	Every property in the schema is required, so a property the insert does
//	not set is not a missing value - the insert fails. And a property the
//	insert sets that the schema does not have fails as well. The test states
//	the count as a number, so adding one has to be deliberate on all three
//	sides at once.

import (
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// the declaration of one type in default.gel, with what it inherits
//
//	From "type <name> {" to the brace that closes it. A type extending an
//	abstract one - Testcase and Testprocedure extend Test since 2026-11-10 -
//	declares what they share there, so the parent's block comes first: what
//	a type has is what gel gives it, not what its own braces hold.
func blockOf(t *testing.T, typeName string) string {
	t.Helper()

	content, err := os.ReadFile("default.gel")
	if err != nil {
		t.Fatalf("default.gel: %v", err)
	}

	head := regexp.MustCompile(`(?m)^\s*(?:abstract )?type (?:default::)?` + typeName +
		`(?: extending (?:default::)?(\w+))? \{`).FindStringSubmatchIndex(string(content))
	if head == nil {
		t.Fatalf("no type %s in default.gel", typeName)
	}
	//	the type ends at the brace that closes it, and the links inside it
	//	open braces of their own - so they are counted, not searched for
	rest := string(content)[head[1]:]
	depth := 1
	end := -1
	for i, r := range rest {
		if r == '{' {
			depth++
		} else if r == '}' {
			depth--
			if depth == 0 {
				end = i
				break
			}
		}
	}
	if end < 0 {
		t.Fatalf("type %s does not end in default.gel", typeName)
	}
	block := rest[:end]
	if head[2] >= 0 {
		block = blockOf(t, string(content)[head[2]:head[3]]) + "\n" + block
	}
	return block
}

// the properties and links of one type in default.gel
func schemaOf(t *testing.T, typeName string) (properties, links map[string]bool) {
	t.Helper()

	block := blockOf(t, typeName)

	properties = map[string]bool{}
	links = map[string]bool{}

	//	one declaration per line, required or not
	//
	//	It read `required (?:property )?(\w+)\s*:` and so saw only the required
	//	ones. An optional property - "text: str;" - was invisible, and the two
	//	that exist had to be carried in knownDrift as though they were faults.
	//	They are not: they are declared, and the test simply could not see them.
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") ||
			strings.HasPrefix(line, "constraint") || strings.HasPrefix(line, "index") ||
			strings.HasPrefix(line, "annotation") {
			continue
		}

		//	"multi link x: T" on Requirement and the short form "multi x: T" on
		//	the other seven - the same two spellings the properties have
		if m := regexp.MustCompile(`^multi (?:link )?(\w+)\s*:`).FindStringSubmatch(line); m != nil {
			links[m[1]] = true
			continue
		}

		//	"required property x: std::str;", "required x: str;", "x: str;"
		if m := regexp.MustCompile(`^(?:required )?(?:single )?(?:property )?(\w+)\s*:\s*\S`).FindStringSubmatch(line); m != nil {
			properties[m[1]] = true
		}
	}

	return properties, links
}

// the properties one insert in write.go sets
func insertOf(t *testing.T, typeName string) map[string]bool {
	t.Helper()

	//	inserts_generated.go since 2026-09-13, where the statements moved. They
	//	are generated from this very schema now, so this test can no longer fail
	//	the way it did when they were written by hand - it holds the generator
	//	honest instead, and would report a generated file that is out of date.
	content, err := os.ReadFile("inserts_generated.go")
	if err != nil {
		t.Fatalf("inserts_generated.go: %v", err)
	}

	start := strings.Index(string(content), "insert "+typeName+" {")
	if start < 0 {
		t.Fatalf("no insert %s in inserts_generated.go", typeName)
	}
	rest := string(content)[start:]
	end := strings.Index(rest, "}`")
	if end < 0 {
		t.Fatalf("insert %s does not end in inserts_generated.go", typeName)
	}
	block := rest[:end]

	set := map[string]bool{}
	for _, m := range regexp.MustCompile(`(\w+)\s*:=`).FindAllStringSubmatch(block, -1) {
		set[m[1]] = true
	}

	return set
}

// the gel tags of one struct
func tagsOf(v any) map[string]bool {
	tags := map[string]bool{}
	structType := reflect.TypeOf(v)

	for i := 0; i < structType.NumField(); i++ {
		tag := structType.Field(i).Tag.Get("gel")
		if tag != "" {
			tags[tag] = true
		}
	}

	return tags
}

func missing(from, in map[string]bool) []string {
	var names []string
	for name := range from {
		if !in[name] {
			names = append(names, name)
		}
	}
	return names
}

func Test_Requirement_SchemaAndInsertCoverEachOther(t *testing.T) {

	properties, _ := schemaOf(t, "Requirement")
	set := insertOf(t, "Requirement")

	if names := missing(properties, set); len(names) > 0 {
		t.Errorf("declared in default.gel, not set by the insert: %v\n"+
			"every property is required, so the insert fails for all of them", names)
	}
	if names := missing(set, properties); len(names) > 0 {
		t.Errorf("set by the insert, not declared in default.gel: %v", names)
	}
}

func Test_Requirement_TheStructCarriesTheSchema(t *testing.T) {

	properties, links := schemaOf(t, "Requirement")
	tags := tagsOf(EdgedbRequirement{})

	//	id is the implicit one every type has, and it is not declared
	delete(tags, "id")

	for name := range links {
		properties[name] = true
	}

	if names := missing(properties, tags); len(names) > 0 {
		t.Errorf("declared in default.gel, no gel tag in EdgedbRequirement: %v\n"+
			"the property exists in the database and nothing reads it", names)
	}
	if names := missing(tags, properties); len(names) > 0 {
		t.Errorf("gel tag in EdgedbRequirement, not declared in default.gel: %v\n"+
			"a read of it comes back empty, without saying so", names)
	}
}

// the number, so that growing it is deliberate
//
// When this fails, that is the change - say so in the commit and move the number.
//
// 38 until 2026-09-10, when baselines was deleted. It was the comma separated
// membership beside the identity, nothing ever wrote it, and L holds the same
// statement in Revision. That leaves 37.
//
// 38 again since 2026-09-12: object_key joined object_id, which became an
// int64 to say the same thing as the L side. The designation that was in
// object_id - "SYS 1.3" out of the generator, a testcase key built from its
// requirement - is in object_key.
//
// 37 again since 2026-09-13: name went, on these three types only. It was
// never part of their exclusive constraint - the object identity is - and it
// held two things that never meet in one row: "SYS 1.3" out of the generator
// and ModulePrefix_ObjectID out of the converter. object_key holds both now.
// Component, Artifact, Baseline, Storage and Project keep their name, where
// it is the identity and write.go filters on it.
func Test_Requirement_TheNumberOfProperties(t *testing.T) {

	properties, links := schemaOf(t, "Requirement")

	//	37 since is_root came in the same day: a requirement nothing else has
	//	in its parentOf, written as a property because the question cannot be
	//	indexed as a link. It was 36 when issue_states and issue_components
	//	went out, and 38 when library came in.
	//
	//	38 since 2026-10-17: safety, carried down the trace like the priority.
	//	39 since 2026-11-16: verification_method, as the source names it.
	//	42 since 2026-12-03: mfeature, mfunction and msafety beside the
	//	originals - the own value, or the parents' where there is none.
	//	43 since 2026-12-20: object_title, as the extractor wrote it.
	const expectedProperties = 43
	//	5 since 2026-11-11: implementedBy, to the code that implements it
	const expectedLinks = 5

	if len(properties) != expectedProperties {
		t.Errorf("default.gel declares %d required properties on Requirement, expected %d",
			len(properties), expectedProperties)
	}
	if len(links) != expectedLinks {
		t.Errorf("default.gel declares %d links on Requirement, expected %d",
			len(links), expectedLinks)
	}
}

// what is out of step today: nothing, since 2026-10-12
//
// Every name that stood here was a fault of
// Requirement: write.go sends it and model.go reads it, and default.gel does
// not declare it. They were named rather than fixed because the fix is a
// schema change and because which of the three sides is right could only be
// settled against a live instance.
//
//	category      Testcase, Testresult, Component, Artifact, System, Project
//	text          Artifact and Project
//	source_ids    Testcase and Testresult, declared only on Requirement
//	target_ids    the same
//	assignedTo    declared on Testcase, no gel tag read it
//
// Settled on 2026-10-12, against the branch testdata of the instance in the
// Debian guest. text became required where the insert always set it anyway;
// Project got category and the project tree; the rest were declared because a
// round trip loses whatever the schema does not have - every component came
// back with an empty category, which also reordered the rows, because
// sortKeyOfComponent asks whether a row is a unit. assignedTo on Testcase is
// declared and read now.
//
// The map stays, empty. A name added here is a fault waved through, and the
// test exists because nothing else looks - so the empty map is the statement,
// and Test_NothingIsWavedThrough holds it at zero.
var knownDrift = map[string][]string{}

func without(names map[string]bool, drift []string) map[string]bool {
	for _, name := range drift {
		delete(names, name)
	}
	return names
}

// the same three-way agreement for the seven types beside Requirement
//
// The rename of organization_id to organization on 2026-09-08 touched all
// eight types, and only one of them was guarded. The helpers above never
// needed Requirement - they take a type name - so the other seven cost a
// table.
//
// It found five faults on the day it was written: EdgedbProject carried
// the tag gel:"categoryAYa<", and MStatus read gel:"status" - the tag of a
// different field - in Artifact, Baseline, Storage and Project. All four
// would have returned the state where the maturity state was asked for.
// otherTypes is every type in default.gel but Requirement, which has three
// tests of its own above.
//
//	A package variable and not a table inside the test, so
//	Test_EveryTypeInTheSchemaIsHeldAgainstIt can hold it against default.gel.
//	It was a local table until 2026-10-14 and the list of names in
//	Test_NothingIsWavedThrough a second copy of it: adding a ninth type meant
//	remembering two places, and a type nobody remembered was simply not
//	checked.
var otherTypes = []struct {
	name  string
	value any
}{
	{"Testcase", EdgedbTest{}},
	//	a test case and a test procedure are both carried by EdgedbTest, told
	//	apart by their level - see structOf in cmd/gelinserts
	{"Testprocedure", EdgedbTest{}},
	{"Testresult", EdgedbTestresult{}},
	{"Code", EdgedbCode{}},
	{"Component", EdgedbComponent{}},
	{"Artifact", EdgedbArtifact{}},
	{"Baseline", EdgedbBaseline{}},
	{"System", EdgedbSystem{}},
	{"Project", EdgedbProject{}},
	{"Header", EdgedbHeader{}},
	{"Hazard", EdgedbHazard{}},
	{"Normative", EdgedbNormative{}},
}

// Every type default.gel declares is held against its insert and its struct.
//
//	The tables above name the types by hand and nothing counted them against
//	the schema. Header was the ninth, on 2026-10-14, and until this test was
//	here a type left out of the table passed every check in this file by not
//	being in it.
func Test_EveryTypeInTheSchemaIsHeldAgainstIt(t *testing.T) {

	content, err := os.ReadFile("default.gel")
	if err != nil {
		t.Fatalf("default.gel: %v", err)
	}

	held := map[string]bool{"Requirement": true}
	for _, typeUnderTest := range otherTypes {
		held[typeUnderTest.name] = true
	}

	declared := regexp.MustCompile(`(?m)^\s*type (?:default::)?(\w+)(?: extending \w+)? \{`).
		FindAllStringSubmatch(string(content), -1)
	if len(declared) == 0 {
		t.Fatal("no type at all found in default.gel")
	}

	for _, match := range declared {
		if !held[match[1]] {
			t.Errorf("default.gel declares type %s and no test in this file holds it "+
				"against its insert and its struct - add it to otherTypes", match[1])
		}
		delete(held, match[1])
	}
	for name := range held {
		t.Errorf("a test holds type %s, which default.gel does not declare", name)
	}
}

func Test_TheOtherTypes_SchemaInsertAndStructAgree(t *testing.T) {

	for _, typeUnderTest := range otherTypes {
		t.Run(typeUnderTest.name, func(t *testing.T) {

			drift := knownDrift[typeUnderTest.name]

			properties, links := schemaOf(t, typeUnderTest.name)
			set := without(insertOf(t, typeUnderTest.name), drift)
			tags := without(tagsOf(typeUnderTest.value), drift)

			//	id is implicit on every type and is not declared
			delete(tags, "id")

			if names := missing(properties, set); len(names) > 0 {
				t.Errorf("declared in default.gel, not set by the insert: %v\n"+
					"every property is required, so the insert fails for all of them", names)
			}
			if names := missing(set, properties); len(names) > 0 {
				t.Errorf("set by the insert, not declared in default.gel: %v", names)
			}

			//	a link is read back through a gel tag as well
			for name := range links {
				properties[name] = true
			}
			properties = without(properties, drift)

			if names := missing(properties, tags); len(names) > 0 {
				t.Errorf("declared in default.gel, no gel tag in the struct: %v\n"+
					"the property exists in the database and nothing reads it", names)
			}
			//	a struct that carries two types carries what either declares:
			//	EdgedbTest is a Testcase and a Testprocedure, and has
			//	implementedBy of the one and implements of the other
			declaredByAny := map[string]bool{}
			for _, other := range otherTypes {
				if reflect.TypeOf(other.value) != reflect.TypeOf(typeUnderTest.value) {
					continue
				}
				otherProperties, otherLinks := schemaOf(t, other.name)
				for name := range otherProperties {
					declaredByAny[name] = true
				}
				for name := range otherLinks {
					declaredByAny[name] = true
				}
			}
			if names := missing(tags, declaredByAny); len(names) > 0 {
				t.Errorf("gel tag in the struct, not declared in default.gel: %v\n"+
					"a read of it comes back empty, without saying so", names)
			}
		})
	}
}

// shapeOf is the set of properties the select shape in read.go asks for.
func shapeOf(t *testing.T, typeName string) map[string]bool {
	t.Helper()

	content, err := os.ReadFile("read.go")
	if err != nil {
		t.Fatalf("read.go: %v", err)
	}

	found := regexp.MustCompile(`select ` + typeName + ` \{([^}]*)\}`).FindStringSubmatch(string(content))
	if found == nil {
		t.Fatalf("no select shape for %s in read.go", typeName)
	}

	names := make(map[string]bool)
	for _, name := range strings.Split(found[1], ",") {
		if name = strings.TrimSpace(name); name != "" {
			names[name] = true
		}
	}
	return names
}

// Test_TheReadShapesAskOnlyForDeclaredProperties holds read.go against the schema.
//
//	The inserts have been held against default.gel since 2026-09-13, the reads
//	were not, and they drifted: both shapes asked for name and text months
//	after those properties became object_key and object_text. Nothing said so,
//	because a shape is text until a query runs.
//
//	It is one-sided on purpose. A read may ask for less than the type declares
//	- these two do, deliberately - but never for something that is not there.
func Test_TheReadShapesAskOnlyForDeclaredProperties(t *testing.T) {

	//	Test and not Testcase: read.go reads a test of either kind, since
	//	2026-11-10
	for _, typeName := range []string{"Requirement", "Test"} {

		properties, links := schemaOf(t, typeName)
		for link := range links {
			properties[link] = true
		}

		if names := missing(shapeOf(t, typeName), properties); len(names) > 0 {
			t.Errorf("read.go asks %s for what default.gel does not declare: %v", typeName, names)
		}
	}
}

// nothing is waved through
//
//	knownDrift was five names over six types from 2026-09-08 to 2026-10-12, and
//	every one of them was a field the struct carried, the insert sent and the
//	schema did not declare - so a round trip lost it. The comment above the map
//	asked for it to be shrunk and not grown, and it is empty now.
//
//	Held at zero rather than left to the comment: a name added back is a fault
//	waved through, and the three tests above pass again the moment one is.
func Test_NothingIsWavedThrough(t *testing.T) {

	if len(knownDrift) == 0 {
		return
	}

	//	off otherTypes rather than a list of its own, so a type can be waved
	//	through only on purpose - see otherTypes
	names := []string{"Requirement"}
	for _, typeUnderTest := range otherTypes {
		names = append(names, typeUnderTest.name)
	}

	for _, typeName := range names {
		if waved := knownDrift[typeName]; len(waved) > 0 {
			t.Errorf("%s waves through %v - the schema, the insert and the struct "+
				"have to say the same thing, and a name here says they do not",
				typeName, waved)
		}
	}
}

// the reduced shapes name properties the schema has, and only those
//
//	A shape that names a property default.gel does not declare fails the query
//	at once, which is loud. The other direction is the quiet one: the reduced
//	read fills part of an EdgedbRequirement and leaves the rest at zero, so a
//	route that reads a field outside the list gets "" and says nothing - the
//	shape of the four write-side faults that hid for months.
//
//	So the lists are written down twice on purpose: in words at
//	ReadScopedReduced, and here as names this test holds against the schema.
//	Adding a field means adding it in both, which is the point.
func Test_ReducedShapes_AreWhatTheRoutesRead(t *testing.T) {

	for _, tt := range []struct {
		typeName string
		shape    string
		want     []string
	}{
		{"Requirement", shapeRequirementReduced, []string{
			"library", "release", "project", "level", "mstatus",
			"mfeature", "mfunction", "mpriority", "msafety", "component", "module_id",
			"object_id", "object_key", "version", "mplatform_launch", "coverage", "unit"}},
		{"Testcase", shapeTestcaseReduced, []string{
			"library", "release", "project", "level", "mstatus",
			"mfeature", "mfunction", "mpriority", "msafety", "stream"}},
		{"Testresult", shapeTestresultReduced, []string{
			"library", "release", "project", "level", "mstatus", "stream"}},
	} {
		t.Run(tt.typeName, func(t *testing.T) {

			declared, _ := schemaOf(t, tt.typeName)

			var named []string
			for _, field := range strings.Split(tt.shape, ",") {
				named = append(named, strings.TrimSpace(field))
			}

			//	every name is a property the schema declares
			for _, name := range named {
				if _, there := declared[name]; !there {
					t.Errorf("the reduced shape names %q, which default.gel does not declare on %s",
						name, tt.typeName)
				}
			}

			//	and the shape is the list this test was written for, so a field
			//	added to one without the other says so
			if len(named) != len(tt.want) {
				t.Fatalf("the reduced shape names %d properties, this test was written for %d: %v",
					len(named), len(tt.want), named)
			}
			for at, name := range tt.want {
				if named[at] != name {
					t.Errorf("property %d is %q, this test was written for %q",
						at, named[at], name)
				}
			}
		})
	}
}

// a level names one type, which is what TypesOfLevel rests on
//
//	GetStates reads the one type the chosen level belongs to and no other. That
//	is only right because the three sets do not overlap: seven levels are
//	carried by Requirement, seven by Testcase, six by Testresult, two by
//	Hazard, one by Normative, one by Code, and 7+7+6+2+1+1 is the
//	twenty-four of HeaderASPICE. A level carried by two types would make the
//	route answer half a table and say nothing.
//
//	Held against the level table and not against a branch, so it runs in the
//	normal gate: the branch is written from this table.
func Test_ALevelNamesOneType(t *testing.T) {

	carriedBy := map[string][]string{}
	for _, column := range HeaderASPICE {
		level := column.Name
		switch TypesOfKey(column.Key) {
		case TypeRequirement:
			carriedBy["Requirement"] = append(carriedBy["Requirement"], level)
		case TypeTestcase:
			carriedBy["Testcase"] = append(carriedBy["Testcase"], level)
		case TypeTestresult:
			carriedBy["Testresult"] = append(carriedBy["Testresult"], level)
		case TypeHazard:
			carriedBy["Hazard"] = append(carriedBy["Hazard"], level)
		case TypeNormative:
			carriedBy["Normative"] = append(carriedBy["Normative"], level)
		case TypeCode:
			carriedBy["Code"] = append(carriedBy["Code"], level)
		default:
			t.Errorf("level %q is answered by more than one type", level)
		}
	}

	//	the seventh testcase level is SWE.6 TP, the specification beside its
	//	implementation, since 2026-10-15; the hazard and its measure since
	//	2026-10-18
	//	and the source code, SC, by Code since 2026-11-11 - it was the eighth
	//	requirement level for a day; since 2026-12-13 the object code beside
	//	it and a test procedure at every test level, the longest chain
	want := map[string]int{"Code": 2, "Requirement": 7, "Testcase": 12, "Testresult": 6, "Hazard": 2, "Normative": 1}
	total := 0
	for typeName, levels := range carriedBy {
		t.Logf("%-12s %d: %v", typeName, len(levels), levels)
		if len(levels) != want[typeName] {
			t.Errorf("%s carries %d levels, this test was written for %d",
				typeName, len(levels), want[typeName])
		}
		total += len(levels)
	}
	if total != len(HeaderASPICE) {
		t.Errorf("%d levels are assigned, HeaderASPICE names %d",
			total, len(HeaderASPICE))
	}

	//	and an empty or unknown key reads no table
	for _, key := range []string{"", "does-not-exist"} {
		if got := TypesOfKey(key); got != TypeNone {
			t.Errorf("TypesOfKey(%q) = %d, want none", key, got)
		}
	}
}
