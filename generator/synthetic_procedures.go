package generator

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/treporting/trace/storage"
)

// implementCases joins each generated test procedure to the test cases it
// carries out, and hangs their results from the procedure.
//
//	The way "automated, with a test case":
//
//	    requirement <- case <- procedure <- result
//
//	The generator builds a level of procedures beside a level of cases under
//	the same requirement level - SWE.6 TP beside SWE.6 TC - and hung the
//	results from the case, so the procedures stood beside them unjoined and
//	every one of them was missingTestresult. The user's call of 2026-11-30:
//	SWE.6 runs this way alone.
//
//	The results are built under the case, where the stream is known: a case
//	is written per platform and its results run on that platform, while the
//	procedure is code and written once. So they are built where they were
//	and moved here, once the tree stands.
//
//	Under one requirement, the i-th procedure carries the i-th case of every
//	platform - the generator numbers both per requirement, so the pair is
//	R5TPP1:1 and R5TCS1STREAM1:1. A case with no procedure keeps its results, as
//	a test by hand does.
//
//	The results keep the order they ran in, case by case, so the last run of
//	each platform stays last among its own. Before propagateToTestresults, so
//	a result takes the feature and the rest from the test it now belongs to.
//	ThroughProcedures gives the case its results back on the read, by its
//	stream.
//
// @implements SR_39@2.2.1
func implementCases(syntheticData *generated) {

	carries := map[string]string{}
	for _, procedure := range Levels {
		if procedure.Kind != KindTestcase || !procedure.Procedure {
			continue
		}
		for _, c := range Levels {
			if c.Kind == KindTestcase && !c.Procedure && c.Under == procedure.Under {
				carries[procedure.Key()] = c.Key()
			}
		}
	}

	for _, requirement := range syntheticData.Requirements {
		for _, procedureLevel := range slices.Sorted(maps.Keys(carries)) {
			caseLevel := carries[procedureLevel]

			//	by library first: a requirement in no library holds the tests
			//	of every library it was delivered in, one copy each
			proceduresOf := map[string][]*storage.EdgedbTest{}
			casesOf := map[string]map[string][]*storage.EdgedbTest{}
			streamsOf := map[string][]string{}
			for _, test := range requirement.TestedBy {
				switch test.Level {
				case procedureLevel:
					proceduresOf[test.Library] = append(proceduresOf[test.Library], test)
				case caseLevel:
					if casesOf[test.Library] == nil {
						casesOf[test.Library] = map[string][]*storage.EdgedbTest{}
					}
					if _, known := casesOf[test.Library][test.Stream]; !known {
						streamsOf[test.Library] = append(streamsOf[test.Library], test.Stream)
					}
					casesOf[test.Library][test.Stream] = append(casesOf[test.Library][test.Stream], test)
				}
			}

			//	the i-th by its number under the requirement, not by its
			//	place in a library: a procedure enters with the first case it
			//	carries, so a library can hold TP.2 and TC.4 without
			//	TP.1 or TC.3, and pairing by place gave TP.1 the case of TP.2
			//	(trace#125)
			rankOf := map[*storage.EdgedbTest]int{}
			ranked := func(tests []*storage.EdgedbTest) {
				numbers := map[int]bool{}
				for _, t := range tests {
					numbers[numberAfterDot(t.ObjectText)] = true
				}
				order := slices.Sorted(maps.Keys(numbers))
				for _, t := range tests {
					rankOf[t] = slices.Index(order, numberAfterDot(t.ObjectText))
				}
			}
			var allProcedures []*storage.EdgedbTest
			allCases := map[string][]*storage.EdgedbTest{}
			for _, procedures := range proceduresOf {
				allProcedures = append(allProcedures, procedures...)
			}
			for _, byStream := range casesOf {
				for stream, cases := range byStream {
					allCases[stream] = append(allCases[stream], cases...)
				}
			}
			ranked(allProcedures)
			for _, cases := range allCases {
				ranked(cases)
			}

			for library, procedures := range proceduresOf {
				for _, procedure := range procedures {
					for _, stream := range streamsOf[library] {
						var c *storage.EdgedbTest
						for _, candidate := range casesOf[library][stream] {
							if rankOf[candidate] == rankOf[procedure] {
								c = candidate
							}
						}
						if c == nil || slices.Contains(procedure.Implements, c) {
							continue
						}
						procedure.Implements = append(procedure.Implements, c)
						c.ImplementedBy = append(c.ImplementedBy, procedure)
						procedure.ResultOf = append(procedure.ResultOf, c.ResultOf...)
						c.ResultOf = nil
					}
				}
			}
		}
	}
}

// testsOf is every test the requirements of the generated data reach, once.
func testsOf(syntheticData *generated) []*storage.EdgedbTest {

	seen := map[*storage.EdgedbTest]bool{}
	var tests []*storage.EdgedbTest
	for _, requirement := range syntheticData.Requirements {
		for _, test := range requirement.TestedBy {
			if !seen[test] {
				seen[test] = true
				tests = append(tests, test)
			}
		}
	}
	return tests
}

// numberAfterDot is the number at the end of "…_SWE.6 TP.2", its number under
// its requirement.
func numberAfterDot(text string) int {
	n, _ := strconv.Atoi(text[strings.LastIndex(text, ".")+1:])
	return n
}
