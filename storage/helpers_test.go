//go:build unit || integration

// What the unit tests and the integration tests of the package share.

package storage

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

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

		//	a computed link, "link x := .y[is T]": ReviewResult reads the one
		//	work product it links, of four kinds, through one of these per kind
		if m := regexp.MustCompile(`^link (\w+)\s*:=`).FindStringSubmatch(line); m != nil {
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
	{"ReviewCriteria", EdgedbReviewCriteria{}},
	{"ReviewResult", EdgedbReviewResult{}},
}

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
