package storage

// A flat view of the requirement graph: every node once, the links as keys.
//
//	The report query asks for the graph as a tree, with parentOf written out
//	five times and a testedBy at every level. A requirement reachable by more
//	than one path arrives once per path, with everything hanging off it, and a
//	chain deeper than five levels is silently cut off.
//
//	The flat form asks for each node once and carries the links as keys. The
//	graph is then put together here. That makes the amount of data linear in
//	the number of nodes rather than growing with the paths, and it turns the
//	depth from something written out in a string into a number.
//
//	Nest builds the nested shape back, so ProcessRequirements can stay as it
//	is. Moving the trace itself onto pointers is a later step; this one only
//	changes how the data is read.
//
//	The key is the identity the schema enforces: organization, project,
//	system, module, baseline, revision, object and version. Flatten reports
//	when two nodes share a key but not their content - then something upstream
//	is wrong.

import (
	"reflect"
	"sort"
	"strconv"
	"strings"

	geltypes "github.com/geldata/gel-go/geltypes"
)

// FlatRequirement is a requirement with its links as keys instead of as nodes.
type FlatRequirement struct {
	// the scalars; ParentOf, ChildOf and TestedBy are left empty
	Requirement  EdgedbRequirement
	ParentKeys   []string
	ChildKeys    []string
	TestcaseKeys []string
}

// FlatTestcase is a testcase with its results as keys.
type FlatTestcase struct {
	// the scalars; TestFor and ResultOf are left empty
	Testcase        EdgedbTest
	TestresultKeys  []string
	RequirementKeys []string
}

// FlatTestresult is a testresult. It has nothing below it.
type FlatTestresult struct {
	Testresult EdgedbTestresult
}

// FlatGraph holds every node once.
type FlatGraph struct {
	Requirements []FlatRequirement
	Testcases    []FlatTestcase
	Testresults  []FlatTestresult
}

// IdentityFields are the properties a key is made of, in order.
//
//	Not chosen here. They are what default.gel declares for Requirement,
//	Testcase and Testresult alike:
//
//		constraint exclusive on ((.organization, .project, .system,
//		  .module_id, .release, .revision, .object_id, .version));
//
//	so the database enforces exactly this. Anything shorter may happen to
//	separate one set of data and merge the next, silently.
//
//	Whatever reads the flat form has to ask for all of them, on the node and on
//	the links, or the graph cannot be put together.
var IdentityFields = []string{
	"organization", "project", "system", "module_id",
	"release", "revision", "object_id", "version",
}

// object is an int64 since 2026-09-12, so it is formatted here rather than
// by each of the three callers.
//
//	The library is in the key since an object stands in every snapshot from
//	its birth on: the same object_id and the same object_key in each, with
//	the state it had reached there. Without it two snapshots of one object
//	are one node, and the graph merges rows that differ.
func identityKey(organization, project, system, module, release, library, revision string,
	object int64, version string) string {
	return organization + "|" + project + "|" + system + "|" + module + "|" +
		release + "|" + library + "|" + revision + "|" +
		strconv.FormatInt(object, 10) + "|" + version
}

// the id the instance itself gives a node, where there is one
//
//	It is unique within the instance, so it is both a shorter key and a much
//	shorter link: a query can ask for "parentOf: {id}" instead of the eight
//	properties above. Measured on 1800 requirements that is 6042 field values
//	instead of 48336.
//
//	Which of the two is used is decided per graph, not per node: everything
//	read from one instance has an id, and nothing built in memory - the
//	synthetic data, anything a test puts together - has one. So the keys within
//	one graph are always of the same kind.
var noID geltypes.UUID

func idKey(id geltypes.UUID) (string, bool) {
	if id == noID {
		return "", false
	}
	return id.String(), true
}

// a key whose parts are all empty identifies nothing
func isEmptyKey(key string) bool {
	return strings.Trim(key, "|") == ""
}

// KeyOfRequirement is the identity used to link the graph together.
//
//	Not the name. Measured on the "small" preset, 1800 requirements, offline
//	and against a real instance alike:
//
//		name                   1480 distinct, 320 short
//		object_id              1750 distinct,  50 short
//		the identity           1800 distinct,   0 short
//
//	The name repeats by construction - SWE.3.10.1 sits below SWE.1.14 and below
//	SWE.1.26, with a different component each time. So it is a label.
//
//	Worth knowing elsewhere: the converters link with
//	"update Requirement filter .name = ...".
func KeyOfRequirement(r EdgedbRequirement) string {
	if key, ok := idKey(r.ID); ok {
		return key
	}
	return identityKey(r.Organization, r.Project, r.System, r.ModuleID,
		r.Release, r.Library, r.Revision, r.ObjectID, r.Version)
}

// KeyOfTestcase is the identity used to link the graph together.
func KeyOfTestcase(t EdgedbTest) string {
	if key, ok := idKey(t.ID); ok {
		return key
	}
	return identityKey(t.Organization, t.Project, t.System, t.ModuleID,
		t.Release, t.Library, t.Revision, t.ObjectID, t.Version)
}

// KeyOfTestresult is the identity used to link the graph together.
func KeyOfTestresult(t EdgedbTestresult) string {
	if key, ok := idKey(t.ID); ok {
		return key
	}
	return identityKey(t.Organization, t.Project, t.System, t.ModuleID,
		t.Release, t.Library, t.Revision, t.ObjectID, t.Version)
}

// Flatten turns the nested shape into the flat one.
//
//	Returns the graph and, second, what it had to complain about: a key that
//	turns up twice with different content. The link keys of such a node are the
//	union of what every copy carried, which is the best that can be done - but
//	it means the identity does not identify, and the caller should know.
func Flatten(requirements []*EdgedbRequirement) (FlatGraph, []string) {

	f := flattener{
		requirements: map[string]*FlatRequirement{},
		testcases:    map[string]*FlatTestcase{},
		testresults:  map[string]*FlatTestresult{},
		conflicts:    map[string]bool{},
	}
	for i := range requirements {
		f.addRequirement(*requirements[i])
	}
	return f.graph(), f.warnings()
}

// FlatFromRows builds the graph from rows that are already flat.
//
//	This is the counterpart to Flatten for the query
//
//		select Requirement { <scalars>, parentOf: {<IdentityFields>}, ... }
//
//	where the link fields carry nothing but the identity of the node they point
//	at - every one of IdentityFields, or the key does not come out right. Only
//	their key is read; they are not taken for nodes of their own, which is the
//	difference to Flatten - there the nested entries are full copies and do
//	carry content.
func FlatFromRows(
	requirements []*EdgedbRequirement,
	testcases []*EdgedbTest,
	testresults []*EdgedbTestresult,
) FlatGraph {

	var g FlatGraph

	for _, r := range requirements {
		entry := FlatRequirement{Requirement: scalarsOfRequirement(*r)}
		for i := range r.ParentOf {
			entry.ParentKeys = addKey(entry.ParentKeys, KeyOfRequirement(*r.ParentOf[i]))
		}
		for i := range r.ChildOf {
			entry.ChildKeys = addKey(entry.ChildKeys, KeyOfRequirement(*r.ChildOf[i]))
		}
		for i := range r.TestedBy {
			entry.TestcaseKeys = addKey(entry.TestcaseKeys, KeyOfTestcase(*r.TestedBy[i]))
		}
		g.Requirements = append(g.Requirements, entry)
	}

	for _, t := range testcases {
		entry := FlatTestcase{Testcase: scalarsOfTestcase(*t)}
		for i := range t.ResultOf {
			entry.TestresultKeys = addKey(entry.TestresultKeys, KeyOfTestresult(*t.ResultOf[i]))
		}
		for i := range t.TestFor {
			entry.RequirementKeys = addKey(entry.RequirementKeys, KeyOfRequirement(*t.TestFor[i]))
		}
		g.Testcases = append(g.Testcases, entry)
	}

	for _, t := range testresults {
		t.ResultFor = nil
		g.Testresults = append(g.Testresults, FlatTestresult{Testresult: *t})
	}

	return g
}

type flattener struct {
	requirements map[string]*FlatRequirement
	testcases    map[string]*FlatTestcase
	testresults  map[string]*FlatTestresult
	conflicts    map[string]bool
}

// the scalars alone, for deciding whether two nodes of one name agree
func scalarsOfRequirement(r EdgedbRequirement) EdgedbRequirement {
	r.ParentOf, r.ChildOf, r.TestedBy = nil, nil, nil
	return r
}
func scalarsOfTestcase(t EdgedbTest) EdgedbTest {
	t.TestFor, t.ResultOf = nil, nil
	return t
}

func addKey(keys []string, key string) []string {
	if isEmptyKey(key) {
		return keys
	}
	for _, k := range keys {
		if k == key {
			return keys
		}
	}
	return append(keys, key)
}

func (f *flattener) addRequirement(r EdgedbRequirement) {

	key := KeyOfRequirement(r)
	if isEmptyKey(key) {
		return
	}

	scalars := scalarsOfRequirement(r)
	entry, seen := f.requirements[key]
	if !seen {
		entry = &FlatRequirement{Requirement: scalars}
		f.requirements[key] = entry
	} else if !reflect.DeepEqual(entry.Requirement, scalars) {
		f.conflicts[key] = true
	}

	for i := range r.ParentOf {
		entry.ParentKeys = addKey(entry.ParentKeys, KeyOfRequirement(*r.ParentOf[i]))
		f.addRequirement(*r.ParentOf[i])
	}
	for i := range r.ChildOf {
		entry.ChildKeys = addKey(entry.ChildKeys, KeyOfRequirement(*r.ChildOf[i]))
		f.addRequirement(*r.ChildOf[i])
	}
	for i := range r.TestedBy {
		entry.TestcaseKeys = addKey(entry.TestcaseKeys, KeyOfTestcase(*r.TestedBy[i]))
		f.addTestcase(*r.TestedBy[i])
	}
}

func (f *flattener) addTestcase(t EdgedbTest) {

	key := KeyOfTestcase(t)
	if isEmptyKey(key) {
		return
	}

	scalars := scalarsOfTestcase(t)
	entry, seen := f.testcases[key]
	if !seen {
		entry = &FlatTestcase{Testcase: scalars}
		f.testcases[key] = entry
	} else if !reflect.DeepEqual(entry.Testcase, scalars) {
		f.conflicts[key] = true
	}

	for i := range t.ResultOf {
		entry.TestresultKeys = addKey(entry.TestresultKeys, KeyOfTestresult(*t.ResultOf[i]))
		f.addTestresult(*t.ResultOf[i])
	}
	for i := range t.TestFor {
		entry.RequirementKeys = addKey(entry.RequirementKeys, KeyOfRequirement(*t.TestFor[i]))
	}
}

func (f *flattener) addTestresult(t EdgedbTestresult) {

	key := KeyOfTestresult(t)
	if isEmptyKey(key) {
		return
	}
	if _, seen := f.testresults[key]; !seen {
		t.ResultFor = nil
		f.testresults[key] = &FlatTestresult{Testresult: t}
	}
}

// sorted by key, so two runs over the same data give the same graph
func (f *flattener) graph() FlatGraph {

	var g FlatGraph
	for _, key := range sortedKeysOfRequirements(f.requirements) {
		g.Requirements = append(g.Requirements, *f.requirements[key])
	}
	for _, key := range sortedKeysOfTestcases(f.testcases) {
		g.Testcases = append(g.Testcases, *f.testcases[key])
	}
	for _, key := range sortedKeysOfTestresults(f.testresults) {
		g.Testresults = append(g.Testresults, *f.testresults[key])
	}
	return g
}

func (f *flattener) warnings() []string {
	if len(f.conflicts) == 0 {
		return nil
	}
	var out []string
	for key := range f.conflicts {
		out = append(out, "the name "+key+" is carried by nodes that do not agree on their content")
	}
	sort.Strings(out)
	return out
}

func sortedKeysOfRequirements(m map[string]*FlatRequirement) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
func sortedKeysOfTestcases(m map[string]*FlatTestcase) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
func sortedKeysOfTestresults(m map[string]*FlatTestresult) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Nest builds the nested shape back, to the given depth.
//
//	depth is how many levels of parentOf (direction "down") or childOf
//	("up") are put below each requirement. The report query writes out five,
//	so Nest(5, "down") reproduces what it returns today - with the difference
//	that the number is now a number.
//
//	Every requirement comes back as a root, which is what "select Requirement"
//	does. A testedBy with its resultOf is attached at every level, again as the
//	query does it.
//
//	The depth is what keeps this terminating: parentOf and childOf can point in
//	circles, and the value shape cannot hold a circle.
func (g FlatGraph) Nest(depth int, direction string) []*EdgedbRequirement {

	byRequirement := map[string]*FlatRequirement{}
	for i := range g.Requirements {
		byRequirement[KeyOfRequirement(g.Requirements[i].Requirement)] = &g.Requirements[i]
	}
	byTestcase := map[string]*FlatTestcase{}
	for i := range g.Testcases {
		byTestcase[KeyOfTestcase(g.Testcases[i].Testcase)] = &g.Testcases[i]
	}
	byTestresult := map[string]*FlatTestresult{}
	for i := range g.Testresults {
		byTestresult[KeyOfTestresult(g.Testresults[i].Testresult)] = &g.Testresults[i]
	}

	n := nester{
		byRequirement: byRequirement,
		byTestcase:    byTestcase,
		byTestresult:  byTestresult,
		direction:     direction,
	}

	out := make([]*EdgedbRequirement, 0, len(g.Requirements))
	for i := range g.Requirements {
		built := n.build(&g.Requirements[i], depth)
		out = append(out, &built)
	}
	return out
}

type nester struct {
	byRequirement map[string]*FlatRequirement
	byTestcase    map[string]*FlatTestcase
	byTestresult  map[string]*FlatTestresult
	direction     string
}

func (n nester) build(fr *FlatRequirement, depth int) EdgedbRequirement {

	r := fr.Requirement

	for _, key := range fr.TestcaseKeys {
		if tc, ok := n.byTestcase[key]; ok {
			built := n.buildTestcase(tc)
			r.TestedBy = append(r.TestedBy, &built)
		}
	}

	if depth <= 0 {
		return r
	}

	keys := fr.ParentKeys
	if n.direction == "up" {
		keys = fr.ChildKeys
	}
	for _, key := range keys {
		child, ok := n.byRequirement[key]
		if !ok {
			continue
		}
		below := n.build(child, depth-1)
		if n.direction == "up" {
			r.ChildOf = append(r.ChildOf, &below)
		} else {
			r.ParentOf = append(r.ParentOf, &below)
		}
	}
	return r
}

func (n nester) buildTestcase(ftc *FlatTestcase) EdgedbTest {

	tc := ftc.Testcase
	for _, key := range ftc.TestresultKeys {
		if tr, ok := n.byTestresult[key]; ok {
			tc.ResultOf = append(tc.ResultOf, &tr.Testresult)
		}
	}
	return tc
}
