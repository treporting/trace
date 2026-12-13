package storage

// OnLevel picks the requirements a trace starts at, out of the whole release:
// the level is the key of a column of the project's head.
//
//	It reads and collects, it does not write: createSubTree and testedAt both
//	append pointers. That is what lets a caller read the same list twice.
//
//	The head is the project's: it says which column each object's level is.
//
// @implements SR_21@1.1.1
func OnLevel(head Head, level string, requirements []*EdgedbRequirement) []*EdgedbRequirement {

	if level == "" {
		return requirements
	}

	//	a testcase level selects what has such a test, not what is one
	//
	//	A testcase is not in the requirement tree - it hangs from a
	//	requirement - so createSubTree looking for objects at that level found
	//	none and the table came out with nineteen columns and no rows. The
	//	trace is the same trace either way: entering at the requirement a
	//	SWE.4 TC was written for fills the whole chain from SYS.1 down, where
	//	entering at the testcase could only fill the two columns it reaches.
	//
	//	A specification selects the same way as an implementation: both hang
	//	from the requirement they were written for.
	if KindOfColumn(level).IsTest() {
		return testedAt(head, level, requirements)
	}

	st := subTree{Head: head, Level: level}
	createSubTree(&st, requirements)

	return st.Requirements
}

// create subTree from requirements
//
//	create new requirements slice by filtering out on selected level
type subTree struct {
	//	the column, by key - an object's level is resolved to it through Head
	Level        string
	Head         Head
	Requirements []*EdgedbRequirement

	//	which of them are already in, by RequirementKey
	//
	//	It was a loop over Requirements for every candidate, and the key of
	//	both sides was built inside it: four strings per comparison, each
	//	candidate against every one found so far. 14.7 MB of one request of
	//	maturity/requirements, the largest single item in its profile.
	//
	//	The same change on the handler's own deduplication is measured and
	//	stands in ci/check.sh perf beside the old shape: 1.73 MB against
	//	0.033 MB, and 2.5 ms against 0.055 ms.
	//
	//	Same key, so the same objects are kept, and Requirements is appended
	//	to as before - only the asking changed, so the row order of the table
	//	is untouched.
	seen map[string]bool
}

func createSubTree(st *subTree, requirements []*EdgedbRequirement) {

	if st.seen == nil {
		st.seen = map[string]bool{}
	}

	for i := 0; i < len(requirements); i++ {

		if st.Head.KeyOf(requirements[i].Level) == st.Level {

			//	the key once per candidate, not once per comparison
			key := RequirementKey(requirements[i])
			if !st.seen[key] {
				st.seen[key] = true
				st.Requirements = append(st.Requirements, requirements[i])
			}
		} else if len(requirements[i].ParentOf) != 0 {
			// only crawl on children
			createSubTree(st, requirements[i].ParentOf)
		}
	}

}

// hasResultAt says whether a test has a result at this level.
func hasResultAt(head Head, level string, test *EdgedbTest) bool {
	for _, result := range test.ResultOf {
		if head.KeyOf(result.Level) == level {
			return true
		}
	}
	return false
}

// the requirements that carry a testcase of this level, or a test with a
// result at it - a test result level since 2026-12-09
//
// Not createSubTree: that one stops descending as soon as it matches, which
// is right when the level is a level of requirements. A testcase hangs from
// a requirement at a depth that differs per level - a SWE.4 TC from SWE.3, a
// SWE.6 TC from SWE.1, a SYS.4 TC from SYS.3 - so the whole tree is walked.
//
// Deduplicated the same way createSubTree does it, by RequirementKey: the
// tree is a graph since some SYS.2 hang from several SYS.1, so one
// requirement is reached more than once and would be one row per path.
func testedAt(head Head, level string, requirements []*EdgedbRequirement) []*EdgedbRequirement {

	var out []*EdgedbRequirement
	seen := map[string]bool{}

	var walk func(rs []*EdgedbRequirement)
	walk = func(rs []*EdgedbRequirement) {
		for i := range rs {
			for _, tc := range rs[i].TestedBy {
				if head.KeyOf(tc.Level) != level && !hasResultAt(head, level, tc) {
					continue
				}
				key := RequirementKey(rs[i])
				if !seen[key] {
					seen[key] = true
					out = append(out, rs[i])
				}
				break
			}
			walk(rs[i].ParentOf)
		}
	}
	walk(requirements)

	return out
}
