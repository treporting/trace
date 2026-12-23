//go:build integration && roundtrip

package storage

import "testing"

// a testresult carries the feature, function and priority of its test
// procedure
//
//	Propagated by the generator since 2026-10-13, so that a TR level is
//	answered from the testresults alone. What has to hold is that the values
//	are there and that they are the test procedure's - a field written empty
//	would pass every filter, which is the fault this whole rule exists
//	against. It walked the test cases until 2026-12-16; a result hangs on the
//	test procedure that ran since the tests were split, so that walk reached
//	none.
func Test_TestresultsCarryTheirTestproceduresFields(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	storage := New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}

	count := func(what, query string) int64 {
		var n int64
		if err := storage.client.QuerySingle(storage.ctx, query, &n); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		t.Logf("%-52s %8d", what, n)
		return n
	}

	//	from the test procedure downwards, because resultFor is not written
	//
	//	The first two forms of this test asked a testresult about .resultFor and
	//	both answered 0 - not because nothing differs, but because that link is
	//	empty: -back-reference is off, so only resultOf is written. A filter on
	//	an empty link matches nothing, so "0 mismatches" meant "nothing was
	//	compared". That is the shape of failure this whole session keeps finding,
	//	and it nearly went into a report as a success.
	//
	//	resultOf hangs on the test procedure and is written, so the walk goes
	//	that way.
	count("Testprocedure", "select count(Testprocedure)")
	count("Testresult", "select count(Testresult)")

	for _, field := range []string{"feature", "function", "mpriority"} {

		compared := count("  testresults reached through a test procedure",
			"select count((for tp in Testprocedure union (select tp.resultOf)))")
		if compared == 0 {
			t.Fatalf("no testresult is reachable from a test procedure, so nothing is compared")
		}

		mismatched := count("  a "+field+" that is not its test procedure's",
			"select count((for tp in Testprocedure union ("+
				"select tp.resultOf filter ."+field+" != tp."+field+")))")
		if mismatched != 0 {
			t.Errorf("%d of %d testresults carry a %s their test procedure does not",
				mismatched, compared, field)
		}
	}
}
