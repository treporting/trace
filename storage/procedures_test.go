//go:build unit

package storage

import "testing"

// The three ways of testing - test, test case and test procedure as types,
// and the three links - each as the read stitches it and
// then as a reader sees it after ThroughProcedures.
//
//	automated, with a test case     SR_27 <- TC_75, TC_76 <- TestA <- TR_A
//	automated, without a test case  SR_24 <- TestB <- TR_B
//	by hand                         SR_01 <- TC_01 <- TR_01
func Test_ThroughProcedures_TheThreeWaysOfTesting(t *testing.T) {

	resultA := &EdgedbTestresult{ObjectKey: "TR_A", ObjectID: 1}
	resultB := &EdgedbTestresult{ObjectKey: "TR_B", ObjectID: 2}
	result01 := &EdgedbTestresult{ObjectKey: "TR_01", ObjectID: 3}

	tc75 := &EdgedbTest{ObjectKey: "TC_75", ObjectID: 75, Level: "r5tc"}
	tc76 := &EdgedbTest{ObjectKey: "TC_76", ObjectID: 76, Level: "r5tc"}
	testA := &EdgedbTest{ObjectKey: "TestA", ObjectID: 100, Level: "r5tp",
		Implements: []*EdgedbTest{tc75, tc76}, ResultOf: []*EdgedbTestresult{resultA}}
	tc75.ImplementedBy = []*EdgedbTest{testA}
	tc76.ImplementedBy = []*EdgedbTest{testA}

	testB := &EdgedbTest{ObjectKey: "TestB", ObjectID: 101, Level: "r5tp",
		ResultOf: []*EdgedbTestresult{resultB}}
	tc01 := &EdgedbTest{ObjectKey: "TC_01", ObjectID: 1, Level: "r5tc",
		ResultOf: []*EdgedbTestresult{result01}}

	sr27 := &EdgedbRequirement{ObjectKey: "SR_27", TestedBy: []*EdgedbTest{tc75, tc76}}
	sr24 := &EdgedbRequirement{ObjectKey: "SR_24", TestedBy: []*EdgedbTest{testB}}
	sr01 := &EdgedbRequirement{ObjectKey: "SR_01", TestedBy: []*EdgedbTest{tc01}}

	tests := []*EdgedbTest{tc75, tc76, testA, testB, tc01}
	requirements := []*EdgedbRequirement{sr27, sr24, sr01}
	ThroughProcedures(requirements, tests)

	//	a second call adds nothing: each added once
	ThroughProcedures(requirements, tests)

	keysOf := func(list []*EdgedbTest) (keys []string) {
		for _, test := range list {
			keys = append(keys, test.ObjectKey)
		}
		return keys
	}
	resultsOf := func(test *EdgedbTest) (keys []string) {
		for _, result := range test.ResultOf {
			keys = append(keys, result.ObjectKey)
		}
		return keys
	}
	same := func(got, want []string) bool {
		if len(got) != len(want) {
			return false
		}
		for i := range got {
			if got[i] != want[i] {
				return false
			}
		}
		return true
	}

	for _, wanted := range []struct {
		requirement *EdgedbRequirement
		tested      []string
	}{
		{sr27, []string{"TC_75", "TC_76", "TestA"}},
		{sr24, []string{"TestB"}},
		{sr01, []string{"TC_01"}},
	} {
		if got := keysOf(wanted.requirement.TestedBy); !same(got, wanted.tested) {
			t.Errorf("%s is tested by %v, want %v", wanted.requirement.ObjectKey, got, wanted.tested)
		}
	}
	for _, wanted := range []struct {
		test    *EdgedbTest
		results []string
	}{
		{tc75, []string{"TR_A"}},
		{tc76, []string{"TR_A"}},
		{testA, []string{"TR_A"}},
		{testB, []string{"TR_B"}},
		{tc01, []string{"TR_01"}},
	} {
		if got := resultsOf(wanted.test); !same(got, wanted.results) {
			t.Errorf("%s has the results %v, want %v", wanted.test.ObjectKey, got, wanted.results)
		}
	}
}

// One run is one verdict in a row, though it reaches the row through the
// procedure and through each of its cases.
func Test_HasName_IsAWholeName(t *testing.T) {

	for _, wanted := range []struct {
		names, name string
		has         bool
	}{
		{"TR_A,", "TR_A", true},
		{"TR_11,TR_A,", "TR_A", true},
		{"TR_11,", "TR_1", false},
		{"XTR_1,", "TR_1", false},
		{"", "TR_1", false},
	} {
		if got := hasName(wanted.names, wanted.name); got != wanted.has {
			t.Errorf("hasName(%q, %q) = %v, want %v", wanted.names, wanted.name, got, wanted.has)
		}
	}
}

// A procedure written once carries the case of each platform, and each case
// takes the result of its own platform only.
//
//	TestA <- TR_stream-1 (stream-1), TR_PL2 (platform-2)
//	TestA -> TC_stream-1 (stream-1), TC_PL2 (platform-2)
func Test_ThroughProcedures_EachCaseItsOwnStream(t *testing.T) {

	resultStream1 := &EdgedbTestresult{ObjectKey: "TR_stream-1", ObjectID: 1, Stream: "stream-1"}
	pl2 := &EdgedbTestresult{ObjectKey: "TR_PL2", ObjectID: 2, Stream: "platform-2"}
	caseStream1 := &EdgedbTest{ObjectKey: "TC_stream-1", Level: "r5tc", Stream: "stream-1"}
	casePL2 := &EdgedbTest{ObjectKey: "TC_PL2", Level: "r5tc", Stream: "platform-2"}
	testA := &EdgedbTest{ObjectKey: "TestA", Level: "r5tp",
		Implements: []*EdgedbTest{caseStream1, casePL2}, ResultOf: []*EdgedbTestresult{resultStream1, pl2}}
	caseStream1.ImplementedBy = []*EdgedbTest{testA}
	casePL2.ImplementedBy = []*EdgedbTest{testA}

	ThroughProcedures(nil, []*EdgedbTest{caseStream1, casePL2, testA})

	for _, wanted := range []struct {
		test   *EdgedbTest
		result *EdgedbTestresult
	}{
		{caseStream1, resultStream1},
		{casePL2, pl2},
	} {
		if len(wanted.test.ResultOf) != 1 || wanted.test.ResultOf[0] != wanted.result {
			t.Errorf("%s has %d results, want only %s", wanted.test.ObjectKey,
				len(wanted.test.ResultOf), wanted.result.ObjectKey)
		}
		if !ThroughProcedure(wanted.test, wanted.result) {
			t.Errorf("%s: %s is not seen as reached through TestA", wanted.test.ObjectKey, wanted.result.ObjectKey)
		}
	}
	if ThroughProcedure(testA, resultStream1) {
		t.Error("TestA's own result is seen as reached through a procedure")
	}
}
