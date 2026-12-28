//go:build unit

package storage

import (
	"reflect"
	"strings"
	"testing"
)

// every field of reference that cloneTree has to follow, named here
//
//	A hand-written copy has one failure mode a json one does not: a field added
//	to the model is simply not copied, and nothing says so - the clone comes
//	back with a nil where the original had a list, and the table is missing
//	something. That is the risk this change was taken on with, so it is pinned.
//
//	Reflection over the three types the walk touches. A new field of a kind
//	that points somewhere fails this test and names itself; a new plain field
//	is carried by the value copy and only has to be counted.
func Test_CloneTree_FollowsEveryReference(t *testing.T) {

	//	what cloneTree follows, by type
	followed := map[string][]string{
		"EdgedbRequirement": {"ParentOf", "ChildOf", "TestedBy"},
		"EdgedbTest":        {"TestFor", "ResultOf", "Implements", "ImplementedBy"},
		"EdgedbTestresult":  {"ResultFor"},
	}

	//	and what it knowingly leaves to the value copy, with the reason
	//
	//	AssignedTo is a component: not part of this tree, and nothing on this
	//	path writes into one. On the testcase it is never filled at all - it is
	//	declared because default.gel declares the link and the component is
	//	carried as the Component field instead, see EdgedbTest.
	//	ImplementedBy is code: the bottom of the V, below every level a
	//	trace is narrowed by, and nothing on this path writes into it.
	shared := map[string][]string{
		"EdgedbRequirement": {"AssignedTo", "ImplementedBy"},
		"EdgedbTest":        {"AssignedTo"},
	}

	for _, sample := range []any{
		EdgedbRequirement{},
		EdgedbTest{},
		EdgedbTestresult{},
	} {
		typ := reflect.TypeOf(sample)
		name := typ.Name()

		known := map[string]bool{}
		for _, f := range followed[name] {
			known[f] = true
		}
		for _, f := range shared[name] {
			known[f] = true
		}

		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)

			//	a field that points somewhere is one the copy has to decide about
			kind := field.Type.Kind()
			points := kind == reflect.Pointer || kind == reflect.Map ||
				(kind == reflect.Slice && field.Type.Elem().Kind() == reflect.Pointer)

			if points && !known[field.Name] {
				t.Errorf("%s.%s points somewhere and cloneTree neither follows it nor "+
					"names it as shared - add it to clone.go and to this test",
					name, field.Name)
			}
			if !points && known[field.Name] {
				t.Errorf("%s.%s is named here but points nowhere any more", name, field.Name)
			}
		}
	}
}

// the count of fields, so a new plain one is noticed too
//
//	A plain field is carried by "*out = *in" and needs nothing - but a field
//	added as a slice of values, or as a struct holding a pointer, would be
//	shared between the copy and the original without this saying anything. The
//	numbers are of 2026-10-10.
func Test_CloneTree_TheModelHasNotGrown(t *testing.T) {

	for _, c := range []struct {
		sample any
		fields int
	}{
		//	43 since 2026-10-13. issue_states and issue_components went out of
		//	default.gel that day, taking the count from 44 to 42, and is_root
		//	came in: a bool, so the value copy carries it and cloneTree has
		//	nothing to follow - which is what this count is here to make
		//	somebody check.
		//
		//	44 since 2026-10-17: safety, a string the value copy carries, on
		//	all three types.
		//	45 since 2026-11-11: ImplementedBy, the code, left shared
		//	46 since 2026-11-16: VerificationMethod, a string the value copy
		//	carries
		//	49 since 2026-12-03: MFeature, MFunction, MSafety - strings the
		//	value copy carries
		//	50 since 2026-12-20: ObjectTitle, a string the value copy carries
		//	56 since 2026-12-27: created_at, created_by, modified_at, modified_by, approved_at,
		//	approved_by - strings the value copy carries
		{EdgedbRequirement{}, 56},
		//	29 since 2026-10-12: AssignedTo, the link default.gel declares and
		//	nothing writes - it was the last name in schema_test.go's
		//	knownDrift, declared in the schema and read by nothing.
		//
		//	32 since 2026-11-10: Implements and ImplementedBy, between a test
		//	procedure and its test cases - links, so cloneTree follows them.
		//	33 since 2026-11-16: Digest, a string the value copy carries.
		//	36 since 2026-12-03: MFeature, MFunction, MSafety, strings.
		//	37 since 2026-12-07: DesignTechnique, a string.
		//	38 since 2026-12-20: ObjectTitle, a string.
		//	44 since 2026-12-27: created_at, created_by, modified_at, modified_by, approved_at,
		//	approved_by - strings the value copy carries
		//	45 since 2026-12-28: ModulePrefix, a string.
		{EdgedbTest{}, 45},
		//	25 since 2026-10-13: feature, function, priority and mpriority,
		//	propagated from the testcase this result came out of. Four strings,
		//	so the value copy carries them and cloneTree has nothing to follow.
		//	29 since 2026-12-03: MFeature, MFunction, MSafety, strings.
		//	30 since 2026-12-20: ObjectTitle, a string.
		//	36 since 2026-12-27: created_at, created_by, modified_at, modified_by, approved_at,
		//	approved_by - strings the value copy carries
		//	38 since 2026-12-28: ModulePrefix and Component, strings.
		{EdgedbTestresult{}, 38},
	} {
		typ := reflect.TypeOf(c.sample)
		if got := typ.NumField(); got != c.fields {
			t.Errorf("%s has %d fields, this test was written for %d - read clone.go "+
				"and decide whether the new one has to be copied", typ.Name(), got, c.fields)
		}
	}
}

// the copy is a copy: writing into it leaves the original alone
//
//	That is what the clone is for. GetRequirements prunes grandchildren by
//	lproject with "...ParentOf = nil" and an append, and the tree it would
//	otherwise prune is the process-wide SyntheticData.
func Test_CloneTree_IsDeep(t *testing.T) {

	original := []*EdgedbRequirement{{
		ObjectKey: "a",
		ParentOf: []*EdgedbRequirement{{
			ObjectKey: "b",
			TestedBy:  []*EdgedbTest{{ObjectKey: "t"}},
		}},
	}}

	clone, err := cloneTree(original, FilterTrace{})
	if err != nil {
		t.Fatal(err)
	}

	clone[0].ParentOf[0].ObjectKey = "written"
	clone[0].ParentOf[0].TestedBy[0].ObjectKey = "written"
	clone[0].ParentOf = nil

	if original[0].ParentOf == nil {
		t.Fatal("the original lost its children")
	}
	if original[0].ParentOf[0].ObjectKey != "b" {
		t.Error("the original requirement was written through the clone")
	}
	if original[0].ParentOf[0].TestedBy[0].ObjectKey != "t" {
		t.Error("the original testcase was written through the clone")
	}
}

// a requirement reached from two parents is one requirement in the copy
//
//	json made two of it, and the deduplication downstream undid that by
//	function and key. The memo keeps the shape the data has.
func Test_CloneTree_SharesWhatTheDataShares(t *testing.T) {

	shared := &EdgedbRequirement{ObjectKey: "shared"}
	original := []*EdgedbRequirement{
		{ObjectKey: "a", ParentOf: []*EdgedbRequirement{shared}},
		{ObjectKey: "b", ParentOf: []*EdgedbRequirement{shared}},
	}

	clone, err := cloneTree(original, FilterTrace{})
	if err != nil {
		t.Fatal(err)
	}

	if clone[0].ParentOf[0] != clone[1].ParentOf[0] {
		t.Error("the shared requirement was copied twice")
	}
	if clone[0].ParentOf[0] == shared {
		t.Error("the shared requirement was not copied at all")
	}
}

// a testcase points at the requirement in the copy, not at the original
//
//	TestFor is json:"-", so the json clone dropped it and every testcase of a
//	clone had none. The walk follows it, and the memo answers with the copy
//	that is already being built - which is also why it does not count as a
//	cycle.
func Test_CloneTree_TestForPointsIntoTheCopy(t *testing.T) {

	parent := &EdgedbRequirement{ObjectKey: "parent"}
	testcase := &EdgedbTest{ObjectKey: "t", TestFor: []*EdgedbRequirement{parent}}
	parent.TestedBy = []*EdgedbTest{testcase}

	clone, err := cloneTree([]*EdgedbRequirement{parent}, FilterTrace{})
	if err != nil {
		t.Fatal(err)
	}

	back := clone[0].TestedBy[0].TestFor
	if len(back) != 1 {
		t.Fatalf("TestFor has %d entries, want 1", len(back))
	}
	if back[0] != clone[0] {
		t.Error("TestFor points at the original, not at the copy")
	}
}

// and a cycle through ParentOf is still refused
//
//	createSubTree walks that edge recursively with nothing to stop it, so a
//	cycle has to fail the request rather than hang it. json.Marshal refused one
//	and three route tests hold this route to that answer.
func Test_CloneTree_RefusesACycle(t *testing.T) {

	cyclic := make([]*EdgedbRequirement, 1)
	cyclic[0] = &EdgedbRequirement{ObjectKey: "cycle"}
	cyclic[0].ParentOf = cyclic

	if _, err := cloneTree(cyclic, FilterTrace{}); err == nil {
		t.Fatal("cloneTree() error = nil, want an error for a cyclic requirement tree")
	}
}

// narrowingTree is one release in miniature: an architecture above the
// libraries, two deliveries under it, and tests of both.
//
//	Level names are the real ones, because InNoBaseline reads the level table:
//	SWE.4 TC is per library and VAL.1 TC is not, so a test carrying no
//	library means "never put in a baseline" under the first and "this level has
//	none" under the second.
func narrowingTree() []*EdgedbRequirement {

	return []*EdgedbRequirement{{
		ObjectKey: "above", Level: "SYS.1",
		ParentOf: []*EdgedbRequirement{
			{ObjectKey: "of-l-1", Level: "SWE.3", Library: "l-1",
				ParentOf: []*EdgedbRequirement{{ObjectKey: "under-l-1", Level: "SWE.3", Library: "l-1"}}},
			{ObjectKey: "of-l-2", Level: "SWE.3", Library: "l-2",
				ParentOf: []*EdgedbRequirement{{ObjectKey: "under-l-2", Level: "SWE.3", Library: "l-2"}}},
		},
		TestedBy: []*EdgedbTest{
			{ObjectKey: "tc-l-1", Level: "SWE.4 TC", Library: "l-1",
				ResultOf: []*EdgedbTestresult{
					{ObjectKey: "tr-l-1", Level: "SWE.4 TR MiL", Library: "l-1"},
					{ObjectKey: "tr-l-2", Level: "SWE.4 TR MiL", Library: "l-2"},
					{ObjectKey: "tr-none", Level: "SWE.4 TR MiL"},
				}},
			{ObjectKey: "tc-l-2", Level: "SWE.4 TC", Library: "l-2"},
			{ObjectKey: "tc-no-baseline", Level: "SWE.4 TC"},
			{ObjectKey: "tc-no-library", Level: "VAL.1 TC"},
		},
	}}
}

// keys reads what a copy holds, so a test says what it wants rather than
// counting what it got.
func keysOfRequirements(in []*EdgedbRequirement) (keys []string) {
	for i := range in {
		keys = append(keys, in[i].ObjectKey)
	}
	return keys
}

func keysOfTestcases(in []*EdgedbTest) (keys []string) {
	for i := range in {
		keys = append(keys, in[i].ObjectKey)
	}
	return keys
}

func keysOfTestresults(in []*EdgedbTestresult) (keys []string) {
	for i := range in {
		keys = append(keys, in[i].ObjectKey)
	}
	return keys
}

func sameKeys(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// the copy is narrowed to one library while it is made
//
//	inLibrary did this after the copy was finished, by writing over ParentOf,
//	TestedBy and ResultOf of every node it kept - so the whole release was
//	copied and most of it then overwritten. Asking before copying is the same
//	answer and not the same work, and this test is what holds the two to being
//	the same answer.
func Test_CloneTree_NarrowsToTheLibrary(t *testing.T) {

	clone, err := cloneTree(narrowingTree(), FilterTrace{Library: "l-1"})
	if err != nil {
		t.Fatal(err)
	}

	if len(clone) != 1 {
		t.Fatalf("the copy has %d roots, want 1", len(clone))
	}

	//	a requirement above the libraries carries none and stays
	if got := keysOfRequirements(clone[0].ParentOf); !sameKeys(got, []string{"of-l-1"}) {
		t.Errorf("children are %v, want [of-l-1]", got)
	}
	//	and so does the tree below the one that stays
	if got := keysOfRequirements(clone[0].ParentOf[0].ParentOf); !sameKeys(got, []string{"under-l-1"}) {
		t.Errorf("grandchildren are %v, want [under-l-1]", got)
	}

	//	a test of another library goes; one with no library goes where the
	//	level is per library and stays where it is not
	if got := keysOfTestcases(clone[0].TestedBy); !sameKeys(got, []string{"tc-l-1", "tc-no-library"}) {
		t.Errorf("tests are %v, want [tc-l-1 tc-no-library]", got)
	}

	//	and the runs under the test that stays
	if got := keysOfTestresults(clone[0].TestedBy[0].ResultOf); !sameKeys(got, []string{"tr-l-1"}) {
		t.Errorf("runs are %v, want [tr-l-1]", got)
	}
}

// the whole tree, for an empty library and for the star
//
//	"*" is what the gui sends for "every one". It used to reach the filter as a
//	library nothing carries, and the gate against that was a condition at the
//	call site; NarrowsLibrary answers it since 2026-11-25, where a star the
//	reporter resolved names its libraries and one it did not names none.
func Test_CloneTree_WithoutALibraryNothingIsNarrowed(t *testing.T) {

	for _, library := range []string{"", "*"} {
		clone, err := cloneTree(narrowingTree(), FilterTrace{Library: library})
		if err != nil {
			t.Fatal(err)
		}

		if got := keysOfRequirements(clone[0].ParentOf); !sameKeys(got, []string{"of-l-1", "of-l-2"}) {
			t.Errorf("library %q: children are %v, want both", library, got)
		}
		if got := keysOfTestcases(clone[0].TestedBy); !sameKeys(got,
			[]string{"tc-l-1", "tc-l-2", "tc-no-baseline", "tc-no-library"}) {
			t.Errorf("library %q: tests are %v, want all four", library, got)
		}
		if got := keysOfTestresults(clone[0].TestedBy[0].ResultOf); !sameKeys(got,
			[]string{"tr-l-1", "tr-l-2", "tr-none"}) {
			t.Errorf("library %q: runs are %v, want all three", library, got)
		}
	}
}

// narrowing reads the data, it does not write into it
//
//	This is the one that matters: the tree being narrowed is the process-wide
//	SyntheticData, and a filter that reached it would narrow the data itself -
//	for this request and every one after it, with nothing to say so.
//
// @implements TC_40@1.1.1
func Test_CloneTree_NarrowingLeavesTheDataAlone(t *testing.T) {

	original := narrowingTree()

	if _, err := cloneTree(original, FilterTrace{Library: "l-1"}); err != nil {
		t.Fatal(err)
	}

	if got := keysOfRequirements(original[0].ParentOf); !sameKeys(got, []string{"of-l-1", "of-l-2"}) {
		t.Errorf("the data now has children %v, want both", got)
	}
	if got := keysOfTestcases(original[0].TestedBy); !sameKeys(got,
		[]string{"tc-l-1", "tc-l-2", "tc-no-baseline", "tc-no-library"}) {
		t.Errorf("the data now has tests %v, want all four", got)
	}
	if got := keysOfTestresults(original[0].TestedBy[0].ResultOf); !sameKeys(got,
		[]string{"tr-l-1", "tr-l-2", "tr-none"}) {
		t.Errorf("the data now has runs %v, want all three", got)
	}
}

// the walk does not enter what it narrows away
//
//	The point of narrowing while walking rather than afterwards: a node the
//	answer does not carry costs nothing. inLibrary allocated it, its subtree,
//	its tests and their runs, and then dropped the slice that held it.
//
//	A cycle is the only sentinel that says so without counting allocations:
//	the walk refuses one, so a cycle below a requirement of another library
//	comes back as an error if the walk went in there and as an answer if it did
//	not. inLibrary ran after the copy, so the copy had already been refused.
//
//	Which is a change in what a cyclic release answers: it now fails for the
//	library whose tree holds the cycle and answers for the others. That is what
//	the guard is for - createSubTree walks the copy, so a cycle outside the
//	copy cannot hang anything.
func Test_CloneTree_DoesNotEnterWhatItNarrowsAway(t *testing.T) {

	original := narrowingTree()

	//	a cycle under the requirement of the other library
	otherLibrary := original[0].ParentOf[1]
	otherLibrary.ParentOf[0].ParentOf = []*EdgedbRequirement{otherLibrary.ParentOf[0]}

	if _, err := cloneTree(original, FilterTrace{Library: "l-1"}); err != nil {
		t.Errorf("narrowing to l-1 walked into l-2 and found its cycle: %v", err)
	}

	if _, err := cloneTree(original, FilterTrace{Library: "l-2"}); err == nil {
		t.Error("narrowing to l-2 has to reach the cycle and refuse it")
	}

	if _, err := cloneTree(original, FilterTrace{}); err == nil {
		t.Error("the whole tree has to reach the cycle and refuse it")
	}
}

// twoLProjectsTree is a release whose two lprojects deliver libraries of the
// same names: storage delivered S1 and then S2, viewer S1 alone.
func twoLProjectsTree() []*EdgedbRequirement {

	return []*EdgedbRequirement{{
		ObjectKey: "above", Level: "SYS.1",
		ParentOf: []*EdgedbRequirement{
			{ObjectKey: "storage-S1", Level: "SWE.3", Project: "storage", Library: "S1"},
			{ObjectKey: "storage-S2", Level: "SWE.3", Project: "storage", Library: "S2"},
			{ObjectKey: "viewer-S1", Level: "SWE.3", Project: "viewer", Library: "S1"},
		},
		TestedBy: []*EdgedbTest{
			{ObjectKey: "tc-storage-S1", Level: "SWE.4 TC", Project: "storage", Library: "S1",
				ResultOf: []*EdgedbTestresult{
					{ObjectKey: "tr-storage-S1", Level: "SWE.4 TR MiL", Project: "storage", Library: "S1"},
					{ObjectKey: "tr-storage-S2", Level: "SWE.4 TR MiL", Project: "storage", Library: "S2"},
				}},
			{ObjectKey: "tc-storage-S2", Level: "SWE.4 TC", Project: "storage", Library: "S2"},
			{ObjectKey: "tc-viewer-S1", Level: "SWE.4 TC", Project: "viewer", Library: "S1"},
		},
	}}
}

// a star keeps the newest library of each lproject, and no other
//
//	Since 2026-11-25: the lprojects of one rproject deliver libraries of
//	their own names, so a star counts each in its own - see
//	FilterTrace.Libraries. And by lproject: where they deliver libraries of
//	the same names, S1 is the newest of viewer and an older one of storage,
//	so storage is not read in it.
func Test_CloneTree_AStarKeepsTheLibrariesItStandsFor(t *testing.T) {

	star := FilterTrace{Library: "*", Libraries: map[string]string{"storage": "S2", "viewer": "S1"}}
	clone, err := cloneTree(twoLProjectsTree(), star)
	if err != nil {
		t.Fatal(err)
	}
	if got := keysOfRequirements(clone[0].ParentOf); !sameKeys(got, []string{"storage-S2", "viewer-S1"}) {
		t.Errorf("children are %v, want [storage-S2 viewer-S1]", got)
	}
	if got := keysOfTestcases(clone[0].TestedBy); !sameKeys(got, []string{"tc-storage-S2", "tc-viewer-S1"}) {
		t.Errorf("tests are %v, want [tc-storage-S2 tc-viewer-S1]", got)
	}

	if !star.HoldsLibraryOf("storage", "S2") || !star.HoldsLibraryOf("viewer", "S1") ||
		star.HoldsLibraryOf("storage", "S1") || star.HoldsLibraryOf("other", "S1") {
		t.Errorf("a star holds each lproject in its own newest library alone")
	}
	if !(FilterTrace{Library: "*"}).HoldsLibraryOf("storage", "S1") {
		t.Errorf("a star that names no library holds every one")
	}
	if got := star.LibrariesOf(); !reflect.DeepEqual(got, []string{"S1", "S2"}) {
		t.Errorf("LibrariesOf = %v, want [S1 S2], sorted and each once", got)
	}
}

// the read narrows a star to the libraries it stands for, each with its own
// lprojects
func Test_ReadScope_AStarIsTheLibrariesItStandsFor(t *testing.T) {

	star := ReadScope{Library: "*", Libraries: map[string]string{"storage": "S2", "viewer": "S1", "mcp": "S2"}}
	want := "((.library = " + quoted("S1") + " and .project in {" + quoted("viewer") + "}) or " +
		"(.library = " + quoted("S2") + " and .project in {" + quoted("mcp") + ", " + quoted("storage") + "}))"
	if got := star.where(TypeTestcase); !strings.Contains(got, want) {
		t.Errorf("where = %s, want %s", got, want)
	}
	if got := (ReadScope{Library: "*"}).where(TypeTestcase); got != "" {
		t.Errorf("a star that names none narrows nothing, where = %s", got)
	}
}

// a read refused with a reason leaves the data set as it was
//
//	The one read the storage refuses itself: a requirement tree with a cycle,
//	which it cannot copy. The refusal names the requirement, and the tree it
//	was refused on is the same afterwards - the cycle still there, no copy
//	written into it.
//
// @implements TC_41@1.1.1
func Test_CloneTree_ARefusedReadLeavesTheDataAlone(t *testing.T) {

	original := narrowingTree()
	cyclic := original[0].ParentOf[0].ParentOf[0]
	cyclic.ParentOf = []*EdgedbRequirement{cyclic}

	_, err := cloneTree(original, FilterTrace{})
	if err == nil {
		t.Fatal("a cyclic tree is copied, want it refused")
	}
	if !strings.Contains(err.Error(), "under-l-1") {
		t.Errorf("refused with %q, want the reason to name under-l-1", err)
	}

	if got := keysOfRequirements(original[0].ParentOf); !sameKeys(got, []string{"of-l-1", "of-l-2"}) {
		t.Errorf("the data now has children %v, want both", got)
	}
	if got := keysOfRequirements(original[0].ParentOf[0].ParentOf); !sameKeys(got, []string{"under-l-1"}) {
		t.Errorf("of-l-1 now has children %v, want under-l-1", got)
	}
	if len(cyclic.ParentOf) != 1 || cyclic.ParentOf[0] != cyclic {
		t.Errorf("the cycle the read was refused on is gone: %v", keysOfRequirements(cyclic.ParentOf))
	}
	if got := keysOfTestcases(original[0].TestedBy); len(got) != 4 {
		t.Errorf("the data now has test cases %v, want the four", got)
	}
}
