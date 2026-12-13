package storage

// ThroughProcedures carries the results of a test procedure to the test cases
// it carries out, and the procedure to the requirements those cases verify.
//
//	The three ways of testing - test, test case and test procedure as types,
//	and the three links:
//
//	    automated, with a test case     requirement <- case <- procedure <- result
//	    automated, without a test case  requirement <- procedure <- result
//	    by hand                         requirement <- case <- result
//
//	The last two are what every reader already walks: a requirement's
//	testedBy, a test's resultOf. The first one is not - the result hangs off
//	the procedure, which hangs off the case by implements, and no reader
//	follows that link. So the read follows it once, here, and the readers
//	stay as they are: a case gets the results of its procedures, since a
//	verdict belongs to a test case (specs-and-deploy, traceability.md), and a
//	requirement the procedures of its cases, so the procedure column has them.
//	Decided 2026-11-12.
//
//	Each added once: a procedure that carries two cases of one requirement is
//	one procedure of it, and a case reached twice gets each result once.
//	Called after the links are stitched, and by the generator on its own
//	tree; a no-op where no procedure implements a case. A case takes only the
//	results of its own stream, see sameStream.
func ThroughProcedures(requirements []*EdgedbRequirement, tests []*EdgedbTest) {

	for _, tc := range tests {
		added := false
		for _, tp := range tc.ImplementedBy {
			for _, result := range tp.ResultOf {
				if !sameStream(tc, result) {
					continue
				}
				if !containsResult(tc.ResultOf, result) {
					tc.ResultOf = append(tc.ResultOf, result)
					added = true
				}
			}
		}
		//	only where something came: the generated tree holds its runs in
		//	the order they ran, and a test by hand keeps that order
		if added {
			sortTestresults(tc.ResultOf)
		}
	}

	for _, requirement := range requirements {
		var procedures []*EdgedbTest
		for _, tc := range requirement.TestedBy {
			for _, tp := range tc.ImplementedBy {
				if !containsTest(requirement.TestedBy, tp) && !containsTest(procedures, tp) {
					procedures = append(procedures, tp)
				}
			}
		}
		if len(procedures) > 0 {
			requirement.TestedBy = append(requirement.TestedBy, procedures...)
			sortTestcases(requirement.TestedBy)
		}
	}
}

func containsResult(list []*EdgedbTestresult, one *EdgedbTestresult) bool {
	for _, r := range list {
		if r == one {
			return true
		}
	}
	return false
}

// sameStream says whether a result of a procedure belongs to this case of it.
//
//	A procedure is code, written once, and carries the case of every platform;
//	a case is written for one platform and carried out there. So a case takes
//	the results of its own stream and not those of the other platforms - the
//	user's call of 2026-11-30. Without that, a case that never ran on its
//	platform had a result and was not missingTestresult. Where either has no
//	stream, as on a converted branch, there is nothing to tell apart.
func sameStream(tc *EdgedbTest, result *EdgedbTestresult) bool {
	return tc.Stream == "" || result.Stream == "" || tc.Stream == result.Stream
}

// ThroughProcedure says whether a test has this result only by way of a
// procedure that carries it out - a link ThroughProcedures makes on the read.
//
//	A writer leaves it out: the result is the procedure's, and written to the
//	case as well it would hang from two tests, which "result of" (n : 1)
//	does not allow. The next read makes it again.
func ThroughProcedure(test *EdgedbTest, result *EdgedbTestresult) bool {
	for _, tp := range test.ImplementedBy {
		if containsResult(tp.ResultOf, result) {
			return true
		}
	}
	return false
}

func containsTest(list []*EdgedbTest, one *EdgedbTest) bool {
	for _, t := range list {
		if t == one {
			return true
		}
	}
	return false
}
