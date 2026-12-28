package storage

import (
	"fmt"
)

// cloneTree copies a release's requirement tree without going through json.
//
//	cloneRelease marshalled the whole release and unmarshalled it back, which
//	is why one request of maturity/requirements cost what it did: 20.2 MiB of
//	allocation to produce 5.9 MiB of copy, measured - 14.3 MiB of it the detour.
//	The release's json is 3 897 207 bytes, built and parsed on every request.
//
//	A copy is needed at all because the filtering in GetRequirements writes
//	into the tree - "...ParentOf = nil" and an append after it - and the tree
//	it would otherwise write into is the process-wide SyntheticData.
//
//	Memory's alone since 2026-10-13. A branch reads its own rows per request,
//	so there is nothing to protect, and the library narrowing the three
//	predicates below express is a filter in the read there - libraryFilter,
//	which Test_ReadScopeLibrary_IsTheClonerPredicates holds against these
//	three on the live branch so the two statements of one rule cannot drift.
//
//	Memoised by pointer, so a requirement reached from two parents is copied
//	once and both copies point at the same one. json duplicated it, which the
//	deduplication downstream had to undo by function and key anyway.
//
//	A cycle is still an error, and that is not a leftover: createSubTree walks
//	ParentOf recursively with nothing to stop it, so a cycle that reached the
//	copy would hang the request rather than fail it. json.Marshal refused one
//	and three route tests hold this route to that answer. Measured on the
//	generated data there is none to refuse: ChildOf, AssignedTo, ResultOf and
//	ResultFor are all empty, and TestedBy/TestFor is the only back edge there
//	is - 3 891 of them in one release.
type cloner struct {
	requirements map[*EdgedbRequirement]*EdgedbRequirement
	testcases    map[*EdgedbTest]*EdgedbTest
	testresults  map[*EdgedbTestresult]*EdgedbTestresult

	//	the requirements on the way down from the root, for the cycle
	//	above. A node in here is one this walk is still inside; a node in
	//	the map above is one it has finished, which is sharing and not a
	//	cycle.
	onPath map[*EdgedbRequirement]bool

	//	the library the copy is narrowed to, none for the whole tree - one, or
	//	under a star the newest of each lproject, each object by its own
	//	project: see FilterTrace.HoldsLibraryOf
	//
	//	inLibrary did this after the copy was finished, by writing over
	//	ParentOf, TestedBy and ResultOf of every node it kept. So the whole
	//	release was copied and then most of it overwritten: a testcase of
	//	another library was allocated, its results were allocated, and the
	//	slice holding them was replaced. Asking before copying allocates
	//	what the answer carries and nothing else.
	scope FilterTrace
}

// wantRequirement says whether a requirement belongs to the chosen library.
//
//	A requirement above SWE.3 carries no library and stays - a library narrows
//	the delivery, not the architecture above it.
//
//	Less than the rule, which the two below do say: SWE.3 is written per
//	library, so an SWE.3 row with no library belongs to no delivery and ought
//	to be dropped here the way InNoBaseline drops a testcase. It is not, and no
//	generated branch holds such a row - 0 of 15,600 SWE.3 requirements,
//	measured on 2026-10-13 - so this keeps a row that cannot occur. The read
//	path states the rule in full: libraryFilter in read_narrow.go.
func (c *cloner) wantRequirement(in *EdgedbRequirement) bool {
	return !c.scope.NarrowsLibrary() || in.Library == "" || c.scope.HoldsLibraryOf(in.Project, in.Library)
}

// wantTestcase says whether a test belongs to the chosen library.
//
//	An empty library is kept where the level has none - the SYS and vehicle
//	tests - and dropped where it means the run was never put in a baseline.
//	Both used to be kept, so the earlier run of every testcase showed up under
//	every library there is.
func (c *cloner) wantTestcase(in *EdgedbTest) bool {
	if !c.scope.NarrowsLibrary() {
		return true
	}
	if in.Library != "" && !c.scope.HoldsLibraryOf(in.Project, in.Library) {
		return false
	}

	return !InNoBaseline(in.Level, in.Library)
}

// wantTestresult says whether a run was delivered in the chosen library.
func (c *cloner) wantTestresult(in *EdgedbTestresult) bool {
	if !c.scope.NarrowsLibrary() {
		return true
	}
	if InNoBaseline(in.Level, in.Library) {
		return false
	}

	return in.Library == "" || c.scope.HoldsLibraryOf(in.Project, in.Library)
}

// @implements SR_40@1.1.1
func cloneTree(requirements []*EdgedbRequirement, scope FilterTrace) ([]*EdgedbRequirement, error) {

	c := &cloner{
		requirements: map[*EdgedbRequirement]*EdgedbRequirement{},
		testcases:    map[*EdgedbTest]*EdgedbTest{},
		testresults:  map[*EdgedbTestresult]*EdgedbTestresult{},
		onPath:       map[*EdgedbRequirement]bool{},
		scope:        scope,
	}

	return c.childList(requirements)
}

// childList is requirementList for the ParentOf edge, which may not cycle.
//
//	The memo answers every edge before anything else, so the walk terminates on
//	any shape - a back edge reaches a copy that already exists. TestFor is one:
//	a testcase points at the requirement it was written for, 3 891 times in one
//	release, and it is that requirement which is still on the way down. json
//	never met it because the field is json:"-", and dropped it.
//
//	ParentOf is different, and that is why it has this function to itself.
//	createSubTree walks it recursively with nothing to stop it, so a cycle that
//	reached the copy would hang the request rather than fail it. json.Marshal
//	refused one and three route tests hold this route to that answer.
func (c *cloner) childList(in []*EdgedbRequirement) ([]*EdgedbRequirement, error) {

	if in == nil {
		return nil, nil
	}

	var out []*EdgedbRequirement
	for i := range in {
		if c.onPath[in[i]] {
			return nil, fmt.Errorf("cannot clone a cyclic requirement tree: %q is below itself", in[i].ObjectKey)
		}
		if !c.wantRequirement(in[i]) {
			continue
		}
		one, err := c.requirement(in[i])
		if err != nil {
			return nil, err
		}
		if out == nil {
			out = make([]*EdgedbRequirement, 0, len(in))
		}
		out = append(out, one)
	}

	return out, nil
}

func (c *cloner) requirementList(in []*EdgedbRequirement) ([]*EdgedbRequirement, error) {

	if in == nil {
		return nil, nil
	}

	out := make([]*EdgedbRequirement, 0, len(in))
	for i := range in {
		one, err := c.requirement(in[i])
		if err != nil {
			return nil, err
		}
		out = append(out, one)
	}

	return out, nil
}

// requirement copies one node, the value first and then its edges.
//
//	The copy goes into the map before its edges are followed, or a back edge
//	would reach it again and start a second copy of it - which is the cycle
//	json could not have survived either.
func (c *cloner) requirement(in *EdgedbRequirement) (*EdgedbRequirement, error) {

	if in == nil {
		return nil, nil
	}
	if out, found := c.requirements[in]; found {
		return out, nil
	}

	out := new(EdgedbRequirement)
	*out = *in
	c.requirements[in] = out

	c.onPath[in] = true
	defer delete(c.onPath, in)

	var err error
	if out.ParentOf, err = c.childList(in.ParentOf); err != nil {
		return nil, err
	}
	if out.ChildOf, err = c.requirementList(in.ChildOf); err != nil {
		return nil, err
	}
	if out.TestedBy, err = c.testcaseList(in.TestedBy); err != nil {
		return nil, err
	}

	//	AssignedTo is left as the value copy carried it: a component is not
	//	part of this tree and nothing on this path writes into one. json copied
	//	them, and the field is empty in the generated data. ImplementedBy the
	//	same: the code is the bottom of the V and nothing here writes into it.

	return out, nil
}

func (c *cloner) testcaseList(in []*EdgedbTest) ([]*EdgedbTest, error) {

	if in == nil {
		return nil, nil
	}

	var out []*EdgedbTest
	for i := range in {
		if !c.wantTestcase(in[i]) {
			continue
		}
		one, err := c.testcase(in[i])
		if err != nil {
			return nil, err
		}
		if out == nil {
			out = make([]*EdgedbTest, 0, len(in))
		}
		out = append(out, one)
	}

	return out, nil
}

func (c *cloner) testcase(in *EdgedbTest) (*EdgedbTest, error) {

	if in == nil {
		return nil, nil
	}
	if out, found := c.testcases[in]; found {
		return out, nil
	}

	out := new(EdgedbTest)
	*out = *in
	c.testcases[in] = out

	var err error
	if out.TestFor, err = c.requirementList(in.TestFor); err != nil {
		return nil, err
	}
	if out.ResultOf, err = c.testresultList(in.ResultOf); err != nil {
		return nil, err
	}
	//	a test procedure and the test cases it carries out, both ways - the
	//	memo answers the edge back to a copy already made
	if out.Implements, err = c.testcaseList(in.Implements); err != nil {
		return nil, err
	}
	if out.ImplementedBy, err = c.testcaseList(in.ImplementedBy); err != nil {
		return nil, err
	}

	return out, nil
}

func (c *cloner) testresultList(in []*EdgedbTestresult) ([]*EdgedbTestresult, error) {

	if in == nil {
		return nil, nil
	}

	var out []*EdgedbTestresult
	for i := range in {
		if !c.wantTestresult(in[i]) {
			continue
		}
		one, err := c.testresult(in[i])
		if err != nil {
			return nil, err
		}
		if out == nil {
			out = make([]*EdgedbTestresult, 0, len(in))
		}
		out = append(out, one)
	}

	return out, nil
}

func (c *cloner) testresult(in *EdgedbTestresult) (*EdgedbTestresult, error) {

	if in == nil {
		return nil, nil
	}
	if out, found := c.testresults[in]; found {
		return out, nil
	}

	out := new(EdgedbTestresult)
	*out = *in
	c.testresults[in] = out

	var err error
	if out.ResultFor, err = c.testcaseList(in.ResultFor); err != nil {
		return nil, err
	}

	return out, nil
}
