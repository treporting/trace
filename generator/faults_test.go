//go:build unit

package generator

import (
	"strconv"
	"strings"
	"testing"

	"github.com/treporting/trace/storage"
)

// spelledDifferently says whether a priority is one of the priorities in
// another spelling, the fault of the spelling that differs: High for high.
func spelledDifferently(priority string) bool {
	return priority != strings.ToLower(priority) && storage.IsPriority(strings.ToLower(priority))
}

// keyGivenTwice says whether a SYS.1 carries the key of another module, the
// fault of the key given twice: R1F1:1 in module-r1:function-2.
func keyGivenTwice(r *storage.EdgedbRequirement) bool {
	if r.Level != LevelByName()["SYS.1"].Key() {
		return false
	}
	prefix, _, _ := strings.Cut(r.ObjectKey, ":")
	return !strings.HasSuffix(prefix, "F"+strconv.Itoa(numberIn(r.ModuleID)))
}

// a missing object, once in every release
//
//	One SYS.3 below a SYS.2 with a parent, outside the tree of the spelling that
//	differs, names in its source ids the key of its parent with the id 0, which
//	no object has; no other object names anything there.
//
// @implements TC_14@1.1.1
func Test_AMissingObject(t *testing.T) {

	readOnlyData(t, "small")

	keys := map[string]bool{}
	for _, r := range storage.SyntheticData.Requirements {
		keys[r.Project+"|"+r.ObjectKey] = true
	}
	parentsOf := map[*storage.EdgedbRequirement][]*storage.EdgedbRequirement{}
	naming := map[string][]*storage.EdgedbRequirement{} //	project|release
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		for _, child := range r.ParentOf {
			parentsOf[child] = append(parentsOf[child], r)
		}
		if r.SourceIDs != "" {
			naming[r.Project+"|"+r.Release] = append(naming[r.Project+"|"+r.Release], r)
		}
	})

	releases := 0
	for o := range storage.SyntheticData.Organizations {
		for p := range storage.SyntheticData.Organizations[o].RProjects {
			releases += len(storage.SyntheticData.Organizations[o].RProjects[p].Releases)
		}
	}
	if len(naming) != releases {
		t.Fatalf("source ids are filled in %d releases, want every one of the %d", len(naming), releases)
	}
	for release, at := range naming {
		if len(at) != 1 {
			t.Errorf("%s: %d objects fill their source ids, want one", release, len(at))
			continue
		}
		r := at[0]
		parents := parentsOf[r]
		if nameOf(r.Level) != "SYS.3" || len(parents) != 1 {
			t.Errorf("%s: %s, a %s with %d parents, names %q, want a SYS.3", release, r.ObjectKey, nameOf(r.Level), len(parents), r.SourceIDs)
			continue
		}
		//	below a SYS.2 with a parent, and outside the tree of the spelling
		if len(parentsOf[parents[0]]) == 0 || spelledDifferently(r.MPriority) {
			t.Errorf("%s: %s hangs below %s, with %d parents, and writes %q - want a tree of no other fault",
				release, r.ObjectKey, parents[0].ObjectKey, len(parentsOf[parents[0]]), r.MPriority)
		}
		prefix, _, _ := strings.Cut(parents[0].ObjectKey, ":")
		if r.SourceIDs != prefix+":0" {
			t.Errorf("%s: %s names %q, want %q", release, r.ObjectKey, r.SourceIDs, prefix+":0")
		}
		if keys[parents[0].Project+"|"+r.SourceIDs] {
			t.Errorf("%s: %s names %s, which the data set holds", release, r.ObjectKey, r.SourceIDs)
		}
	}

	//	no other object: not a requirement the walk from the roots misses, not
	//	a test case, a test procedure or a test result
	named := map[*storage.EdgedbRequirement]bool{}
	for _, at := range naming {
		for _, r := range at {
			named[r] = true
		}
	}
	for _, r := range storage.SyntheticData.Requirements {
		if r.SourceIDs != "" && !named[r] {
			t.Errorf("%s %s names %q in its source ids", nameOf(r.Level), r.ObjectKey, r.SourceIDs)
		}
	}
	for _, tc := range storage.SyntheticData.Testcases {
		if tc.SourceIDs != "" {
			t.Errorf("%s %s names %q in its source ids", nameOf(tc.Level), tc.ObjectKey, tc.SourceIDs)
		}
	}
	for _, tr := range storage.SyntheticData.Testresults {
		if tr.SourceIDs != "" {
			t.Errorf("%s %s names %q in its source ids", nameOf(tr.Level), tr.ObjectKey, tr.SourceIDs)
		}
	}
}

// a spelling that differs, once in every release
//
//	One SYS.2 with one parent writes the priority of its parent with a
//	capital first letter, and everything below it takes that spelling; no
//	object outside that tree has it.
//
// @implements TC_18@1.1.1
func Test_ASpellingThatDiffers(t *testing.T) {

	readOnlyData(t, "small")

	parentsOf := map[*storage.EdgedbRequirement][]*storage.EdgedbRequirement{}
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		for _, child := range r.ParentOf {
			parentsOf[child] = append(parentsOf[child], r)
		}
	})

	//	where the spelling starts: its parent writes the value the other way
	starts := map[string][]*storage.EdgedbRequirement{} //	project|release
	spelled := 0
	walkFromRoots(func(r *storage.EdgedbRequirement) {
		if !spelledDifferently(r.MPriority) {
			return
		}
		spelled++
		if r.Priority != "Priority = "+r.MPriority {
			t.Errorf("%s has MPriority %q and Priority %q", r.ObjectKey, r.MPriority, r.Priority)
		}
		parents := parentsOf[r]
		if len(parents) == 1 && spelledDifferently(parents[0].MPriority) {
			return
		}
		starts[r.Project+"|"+r.Release] = append(starts[r.Project+"|"+r.Release], r)
	})

	releases := 0
	for o := range storage.SyntheticData.Organizations {
		for p := range storage.SyntheticData.Organizations[o].RProjects {
			releases += len(storage.SyntheticData.Organizations[o].RProjects[p].Releases)
		}
	}
	if len(starts) != releases {
		t.Fatalf("the spelling starts in %d releases, want every one of the %d", len(starts), releases)
	}
	for release, at := range starts {
		if len(at) != 1 {
			t.Errorf("%s: the spelling starts at %d objects, want one", release, len(at))
			continue
		}
		s := at[0]
		parents := parentsOf[s]
		if nameOf(s.Level) != "SYS.2" || len(parents) != 1 {
			t.Errorf("%s: the spelling starts at %s, a %s with %d parents, want a SYS.2 with one",
				release, s.ObjectKey, nameOf(s.Level), len(parents))
			continue
		}
		if strings.ToLower(s.MPriority) != parents[0].MPriority {
			t.Errorf("%s: %s writes %q, its parent %q", release, s.ObjectKey, s.MPriority, parents[0].MPriority)
		}
	}

	//	everything below a start takes the spelling, the test cases written for
	//	it as well, and nothing outside those trees has it
	tree := map[*storage.EdgedbRequirement]bool{}
	treeTests := map[*storage.EdgedbTest]bool{}
	var walk func(r *storage.EdgedbRequirement)
	walk = func(r *storage.EdgedbRequirement) {
		if tree[r] {
			return
		}
		tree[r] = true
		if !spelledDifferently(r.MPriority) {
			t.Errorf("%s %s below a start writes %q", nameOf(r.Level), r.ObjectKey, r.MPriority)
		}
		for _, tc := range r.TestedBy {
			if tc == nil {
				continue
			}
			treeTests[tc] = true
			if !spelledDifferently(tc.MPriority) {
				t.Errorf("%s %s of %s below a start writes %q", nameOf(tc.Level), tc.ObjectKey, r.ObjectKey, tc.MPriority)
			}
		}
		for _, k := range r.ParentOf {
			walk(k)
		}
	}
	for _, at := range starts {
		for _, s := range at {
			walk(s)
		}
	}
	for _, r := range storage.SyntheticData.Requirements {
		if spelledDifferently(r.MPriority) && !tree[r] {
			t.Errorf("%s %s writes %q outside the tree of a start", nameOf(r.Level), r.ObjectKey, r.MPriority)
		}
	}
	for _, tc := range storage.SyntheticData.Testcases {
		if spelledDifferently(tc.MPriority) && !treeTests[tc] {
			t.Errorf("%s %s writes %q outside the tree of a start", nameOf(tc.Level), tc.ObjectKey, tc.MPriority)
		}
	}
	t.Logf("%d requirements spelled differently, starting at %d SYS.2, %d in their trees with %d test cases",
		spelled, len(starts), len(tree), len(treeTests))
}

// a key given twice, once in every release
//
//	The last SYS.1 of function-2 carries the key of the first SYS.1 of
//	function-1, in its own module and with its own id.
//
// @implements TC_20@1.1.1
func Test_AKeyGivenTwice(t *testing.T) {

	readOnlyData(t, "small")

	sys1 := LevelByName()["SYS.1"].Key()
	for o := range storage.SyntheticData.Organizations {
		for p := range storage.SyntheticData.Organizations[o].RProjects {
			for _, release := range storage.SyntheticData.Organizations[o].RProjects[p].Releases {
				var first, last *storage.EdgedbRequirement
				var twice []*storage.EdgedbRequirement
				for _, r := range release.Requirements {
					if r.Level != sys1 {
						continue
					}
					if r.Function == "function-1" && r.ObjectID == 1 {
						first = r
					}
					if r.Function == "function-2" && (last == nil || r.ObjectID > last.ObjectID) {
						last = r
					}
					if keyGivenTwice(r) {
						twice = append(twice, r)
					}
				}
				if first == nil || last == nil {
					t.Fatalf("%s holds no first SYS.1 of function-1 or no SYS.1 of function-2", release.Name)
				}
				if len(twice) != 1 || twice[0] != last {
					t.Errorf("%s: %d SYS.1 carry a key of another module, want the last of function-2", release.Name, len(twice))
					continue
				}
				if last.ObjectKey != first.ObjectKey || last.ModuleID == first.ModuleID || last.ObjectID == first.ObjectID {
					t.Errorf("%s: %s in %s at id %d, the first of function-1 %s in %s at id %d",
						release.Name, last.ObjectKey, last.ModuleID, last.ObjectID,
						first.ObjectKey, first.ModuleID, first.ObjectID)
				}
			}
		}
	}
}

// a missing implementation, once in each lproject and release
//
//	One SWE.3 is implemented by no source code, in every library it stands
//	in, and the function it would share - by its number in the unit, two to
//	a function - implements the other one alone.
//
// @implements TC_19@1.1.1
func Test_AMissingImplementation(t *testing.T) {

	readOnlyData(t, "small")

	swe3 := LevelByName()["SWE.3"].Key()
	type at struct{ release, project string }
	missing := map[at]map[string]bool{} //	the texts without code
	byText := map[string][]*storage.EdgedbRequirement{}
	for _, r := range storage.SyntheticData.Requirements {
		if r.Level != swe3 {
			continue
		}
		byText[r.Release+"|"+r.Project+"|"+r.ObjectText] = append(byText[r.Release+"|"+r.Project+"|"+r.ObjectText], r)
		if len(r.ImplementedBy) == 0 {
			k := at{r.Release, r.Project}
			if missing[k] == nil {
				missing[k] = map[string]bool{}
			}
			missing[k][r.ObjectText] = true
		}
	}

	lprojects := map[at]bool{}
	for _, r := range storage.SyntheticData.Requirements {
		if r.Level == swe3 {
			lprojects[at{r.Release, r.Project}] = true
		}
	}
	if len(missing) != len(lprojects) {
		t.Fatalf("SWE.3 without code in %d lprojects and releases, want every one of the %d", len(missing), len(lprojects))
	}
	for k, texts := range missing {
		if len(texts) != 1 {
			t.Errorf("%s %s: %d SWE.3 without code, want one", k.release, k.project, len(texts))
			continue
		}
		for text := range texts {
			for _, r := range byText[k.release+"|"+k.project+"|"+text] {
				if len(r.ImplementedBy) != 0 {
					t.Errorf("%s in %s has code, though it has none in another library", r.ObjectKey, r.Library)
				}
				//	the other one of its pair is implemented alone
				for _, p := range storage.SyntheticData.Requirements {
					if p.Level != swe3 || p.ModuleID != r.ModuleID || p.Library != r.Library || p.Release != r.Release ||
						p == r || (p.ObjectID+1)/2 != (r.ObjectID+1)/2 {
						continue
					}
					for _, sc := range p.ImplementedBy {
						if len(sc.Implements) != 1 {
							t.Errorf("%s shares %s with %d requirements, want it alone", p.ObjectKey, sc.ObjectKey, len(sc.Implements))
						}
					}
				}
			}
		}
	}
}

// an unknown value, once in every release that holds results
//
//	The first test result of the release writes its verdict as unknown and
//	maps it to unknown, in every library it stands in; no other result does.
//
//	First in the order the release holds them: its roots in turn, of each
//	requirement its test cases before its children, of each test case its
//	results in turn - SYS 1.1_VAL.1 TC.1_VAL.1 TR.1 in every size. That
//	result is of VAL.1, above the lproject, and stands in no library.
//
// @implements TC_16@1.1.1
func Test_AnUnknownVerdict(t *testing.T) {

	readOnlyData(t, "small")

	withResults := 0
	for o := range storage.SyntheticData.Organizations {
		for p := range storage.SyntheticData.Organizations[o].RProjects {
			for _, release := range storage.SyntheticData.Organizations[o].RProjects[p].Releases {
				results := 0
				first := ""                 //	the text of the first result
				unknown := map[string]int{} //	text -> copies
				known := map[string]int{}
				seen := map[*storage.EdgedbTestresult]bool{}
				visited := map[*storage.EdgedbRequirement]bool{}
				var walk func(r *storage.EdgedbRequirement)
				walk = func(r *storage.EdgedbRequirement) {
					if visited[r] {
						return
					}
					visited[r] = true
					for _, tc := range r.TestedBy {
						for _, tr := range tc.ResultOf {
							if seen[tr] {
								continue
							}
							seen[tr] = true
							results++
							if first == "" {
								first = tr.ObjectText
							}
							if tr.Status == "unknown" || tr.MStatus == "unknown" {
								if tr.Status != "unknown" || tr.MStatus != "unknown" {
									t.Errorf("%s: %s writes %q and maps it to %q", release.Name, tr.ObjectText, tr.Status, tr.MStatus)
								}
								unknown[tr.ObjectText]++
							} else {
								known[tr.ObjectText]++
							}
						}
					}
					for _, c := range r.ParentOf {
						walk(c)
					}
				}
				for _, r := range release.Requirements {
					walk(r)
				}
				if results == 0 { //	Test_AReleaseThatHoldsNoResult's
					continue
				}
				withResults++
				if len(unknown) != 1 {
					t.Errorf("%s: %d results write an unknown verdict, want one", release.Name, len(unknown))
					continue
				}
				for text := range unknown {
					if text != first {
						t.Errorf("%s: %s writes the unknown verdict, the first result is %s", release.Name, text, first)
					}
					if known[text] > 0 {
						t.Errorf("%s: %s is unknown in %d copies and known in %d", release.Name, text, unknown[text], known[text])
					}
				}
			}
		}
	}
	if withResults == 0 {
		t.Fatal("no release holds results")
	}
}

// a release that holds no result: its test cases without one, and no
// verdict unknown
//
//	The first release of every rproject runs no test, so the unknown value,
//	which goes on a release's first result, has nowhere to go
//	there. The branch for it in Test_AnUnknownVerdict could not fail: it
//	counted the unknown verdicts of the results, of which there were none.
//
// @implements TC_17@1.1.1
func Test_AReleaseThatHoldsNoResult(t *testing.T) {

	readOnlyData(t, "small")

	without := 0
	for o := range storage.SyntheticData.Organizations {
		for p := range storage.SyntheticData.Organizations[o].RProjects {
			for i, release := range storage.SyntheticData.Organizations[o].RProjects[p].Releases {
				testcases, results := 0, 0
				visited := map[*storage.EdgedbRequirement]bool{}
				var walk func(r *storage.EdgedbRequirement)
				walk = func(r *storage.EdgedbRequirement) {
					if visited[r] {
						return
					}
					visited[r] = true
					for _, tc := range r.TestedBy {
						testcases++
						results += len(tc.ResultOf)
						if tc.Status == "unknown" || tc.MStatus == "unknown" {
							t.Errorf("%s: %s writes %q and maps it to %q", release.Name, tc.ObjectText, tc.Status, tc.MStatus)
						}
					}
					for _, c := range r.ParentOf {
						walk(c)
					}
				}
				for _, r := range release.Requirements {
					walk(r)
				}
				//	the example of the test case: release 1
				if i == 0 {
					if results > 0 {
						t.Errorf("%s, the first release, holds %d results, want none", release.Name, results)
					}
					if testcases == 0 {
						t.Errorf("%s, the first release, holds no test case to go without a result", release.Name)
					}
				}
				if results == 0 && testcases > 0 {
					without++
				}
			}
		}
	}
	if without == 0 {
		t.Fatal("no release holds test cases and no result")
	}
	t.Logf("%d releases hold test cases and no result", without)
}
